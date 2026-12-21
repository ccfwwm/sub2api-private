"""Local admin bridge. Only CI can stage releases, only the gateway can switch slots."""
import copy
import hashlib
import json
import os
from pathlib import Path
import re
import socketserver
import subprocess
import tempfile
import uuid
from http.server import BaseHTTPRequestHandler

import gateway
import handler
import hot_release
from gateway import STATE, atomic, read

SOCKET = Path('/run/sub2api-updates/control.sock')


def number(tag):
    if not isinstance(tag, str) or not handler.valid_revision(tag) or len(tag) > 48:
        raise ValueError('invalid version')
    return tuple(map(int, tag[1:].split('.')))


def stage(version, archive, digest):
    from controller import validate_manifest
    number(version)
    root = STATE / 'staged'
    root.mkdir(mode=0o700, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=root) as tmp:
        source = Path(tmp) / 'release'
        gateway.extract(archive, source)
        manifest = read(source / 'deployment.json')
        release = read(source / 'release.json')
        validate_manifest(manifest, version)
        if (manifest.get('schema') != 2 or release['tag_name'] != version
                or release['draft'] or release['prerelease']):
            raise ValueError('only formal image releases are allowed')
        record = root / (version + '.json')
        identity = hashlib.sha256((source / 'deployment.json').read_bytes()).hexdigest()
        if record.exists() and read(record)['identity'] != identity:
            raise ValueError('existing version has a different manifest')
        dest = root / (digest + '.tar.gz')
        os.replace(archive, dest)
        atomic(record, dict(version=version, digest=digest, identity=identity,
                            notes=(release.get('body') or '')[:6000],
                            published_at=release.get('published_at'), migrations=manifest['migrations']))
    return {'status': 'staged', 'version': version}


def staged(current, migrations):
    root = STATE / 'staged'
    releases = []
    for path in root.glob('v*.json'):
        item = read(path)
        if (number(item['version']) > number(current) and item['migrations'] == migrations
                and (root / (item['digest'] + '.tar.gz')).is_file()):
            releases.append(item)
    return sorted(releases, key=lambda r: number(r['version']), reverse=True)[:30]


def history(current, migrations):
    # Only follow a contiguous chain of successful, same-schema releases.
    records = {}
    for path in STATE.glob('*-source/rollback.json'):
        ident = path.parent.name.removesuffix('-source')
        if not re.fullmatch('[a-f0-9]{32}', ident):
            continue
        job = read(STATE / (ident + '.json'))
        if job.get('status') != 'succeeded' or job.get('prepare_only'):
            continue
        r = read(path)
        if r['migrations'] == migrations:
            key = (r['version'], r['new_image'])
            if key not in records or job.get('updated', 0) > records[key][0]:
                records[key] = (job.get('updated', 0), r)
    result = []
    while len(result) < 5:
        match = records.get((current['version'], current['app_image']))
        if not match:
            break
        r = match[1]
        prev = r['previous']
        if number(prev['version']) >= number(current['version']):
            break
        if 'docs' not in r['services'] and prev['docs_image'] != current['docs_image']:
            break
        current = prev
        try:
            if all(gateway.inspect(r['compose']['services'][s]['image'])['Id'] == prev[s+'_image']
                   for s in ('app', 'docs')):
                result.append(prev)
        except (RuntimeError, subprocess.TimeoutExpired):
            continue
    return result


def restore(job, phase):
    current = handler.verify()
    migrations = handler.controller().migrations()
    prev = next((v for v in history(current, migrations) if v['version'] == job['history_target']), None)
    if not prev or current['version'] != job['expected_version']:
        raise ValueError('rollback history changed')
    original = hot_release.load(handler.COMPOSE)
    target = copy.deepcopy(original)
    services = ['app']
    if prev['docs_image'] != current['docs_image']:
        services.append('docs')
    for name in services:
        target['services'][name]['image'] = hot_release.tag(name, prev['version'], prev[name+'_image'])
    return handler.switch_images(prev['version'], target, original, services, phase, current['version'])


def latest_job():
    pointer = STATE / 'online-latest.json'
    if not pointer.exists():
        return None
    job = gateway.dispatch(['status', read(pointer)['id']], None)
    return {k: job[k] for k in ('id', 'version', 'status', 'phase', 'action')}


def inventory():
    current = handler.verify()
    migrations = handler.controller().migrations()
    return dict(enabled=True, current=current['version'],
                releases=[{k: r[k] for k in ('version', 'notes', 'published_at')}
                          for r in staged(current['version'], migrations)],
                rollbacks=[p['version'] for p in history(current, migrations)])


def request(data):
    if (data.get('confirm') is not True or data.get('action') not in ('deploy', 'rollback')
            or not isinstance(data.get('version'), str)):
        raise ValueError('invalid action')
    version = data['version']
    number(version)
    last = latest_job()
    if last and (last['status'] not in gateway.TERMINAL or last['status'] == 'failed_needs_inspection'):
        raise ValueError('another deployment is active')
    current = handler.verify()
    if current['version'] != data.get('current_version'):
        raise ValueError('refresh the running version')
    migrations = handler.controller().migrations()
    ident = uuid.uuid4().hex
    job = dict(id=ident, status='queued', phase='received', prepare_only=False,
               action=data['action'], expected_version=current['version'], version=version)
    if data['action'] == 'rollback':
        if version not in [p['version'] for p in history(current, migrations)]:
            raise ValueError('version is not in compatible history')
        job['history_target'] = version
    else:
        release = next((r for r in staged(current['version'], migrations) if r['version'] == version), None)
        if not release:
            raise ValueError('release is not staged')
        source = STATE / 'staged' / (release['digest'] + '.tar.gz')
        with source.open('rb') as f:
            if hashlib.file_digest(f, 'sha256').hexdigest() != release['digest']:
                raise ValueError('archive checksum mismatch')
        os.link(source, STATE / (ident + '.tar.gz'))
        job['revision'] = version
    gateway.submit(job)
    atomic(STATE / 'online-latest.json', dict(id=ident))
    return {'job': latest_job()}


class Control(BaseHTTPRequestHandler):
    def setup(self):
        self.request.settimeout(10)
        super().setup()

    def log_message(self, *args):
        pass

    def reply(self, code, data):
        raw = json.dumps(data, ensure_ascii=False).encode()
        self.send_response(code)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def handle_request(self):
        if self.path != '/deployment':
            return self.reply(404, {})
        try:
            if self.command == 'GET':
                job = latest_job()
                if job and job['status'] not in gateway.TERMINAL:
                    return self.reply(200, dict(enabled=True, job=job, releases=[], rollbacks=[]))
                return self.reply(200, dict(job=job, **inventory()))
            size = int(self.headers.get('Content-Length', '0'))
            if not 0 < size <= 4096:
                raise ValueError('invalid request')
            data = json.loads(self.rfile.read(size))
            if not isinstance(data, dict):
                raise ValueError('invalid request')
            return self.reply(202, request(data))
        except ValueError:
            self.reply(409, {'error': 'Refresh the version list and verify the selected release.'})
        except Exception:
            self.reply(503, {'error': 'Deployment service unavailable.'})

    do_GET = do_POST = handle_request


if __name__ == '__main__':
    os.umask(0o077)
    SOCKET.unlink(missing_ok=True)
    # Serialize requests. The detached worker also locks against CLI deployment.
    with socketserver.UnixStreamServer(str(SOCKET), Control) as server:
        os.chown(SOCKET, 0, 1000)
        os.chmod(SOCKET, 0o660)
        server.serve_forever()
