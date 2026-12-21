"""Deploy formal Sub2API releases onto the hardened migrated application stack."""
import contextlib
import copy
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import subprocess
import time
import hot_release
from gateway import STATE, atomic, health, inspect, read, run

COMPOSE = Path('/srv/migration-20261117/sub2api/compose.production.json')
APP = 'sub2api-app'
DOCS = 'sub2api-docs'
PG = 'sub2api-postgres'
REDIS = 'sub2api-redis'
ALLOWLIST_ENV = 'SECURITY_URL_ALLOWLIST_UPSTREAM_HOSTS_FILE'
ALLOWLIST_DIR = Path('/var/lib/transithub/sub2api-allowlist')
ALLOWLIST_TARGET = '/run/sub2api-allowlist'
ALLOWLIST_STATUS = 'http://127.0.0.1:8080/internal/upstream-allowlist/status'
PUBLIC_ORIGIN = 'https://code.aicodeme.xyz'
STATEFUL = (PG, REDIS)


def valid_revision(value):
    return re.fullmatch(r'v(0|[1-9][0-9]*)\.[0-9]+\.[0-9]+', value)


def compose():
    return ['docker', 'compose', '-f', str(COMPOSE), '--profile', 'cutover-required']


def verify():
    config = hot_release.load(COMPOSE)
    for service, name in [('app', APP), ('docs', DOCS)]:
        info = inspect(name)
        spec = config['services'][service]
        assert info['State']['Running'] and info['HostConfig']['ReadonlyRootfs']
        assert info['Config']['User'] == '1000:1000'
        assert 'ALL' in info['HostConfig']['CapDrop']
        assert 'no-new-privileges:true' in info['HostConfig']['SecurityOpt']
        assert inspect(spec['image'])['Id'] == info['Image']
    health('http://127.0.0.1:8081/health', attempts=3)
    version = json.loads(health('http://127.0.0.1:8081/api/v1/settings/public', attempts=3))['data']['version']
    health('http://127.0.0.1:8082/health', attempts=3)
    return {'version': 'v' + version.lstrip('v'), 'app_image': inspect(APP)['Image'], 'docs_image': inspect(DOCS)['Image'], 'data_preserved': True}


def controller():
    from controller import Controller, PROTECTED

    def command(shell, interactive=False):
        return ['docker', 'exec', *(['-i'] if interactive else []), '--env-file',
                '/var/lib/migration-20261117/sub2api/admin.env', PG, 'sh', '-c', shell]

    class MigratedController(Controller):
        def sql(self, query, container=None):
            if container and container != PG:
                return super().sql(query, container)
            return run(command('PGOPTIONS="-c default_transaction_read_only=on -c statement_timeout=30000 -c timezone=UTC" '
                               'psql -X -qAt -v ON_ERROR_STOP=1 -U "$PGUSER" -d "$PGDATABASE"', True),
                       data=query.encode()).decode().strip()

        def backup_database(self, backup):
            # The application role was rotated after migration. Both the snapshot
            # holder and pg_dump must use the separate host-only administrator.
            process = subprocess.Popen(command('PGOPTIONS="-c statement_timeout=30000 -c idle_in_transaction_session_timeout=3600000" '
                                               'psql -X -qAt -v ON_ERROR_STOP=1 -U "$PGUSER" -d "$PGDATABASE"', True),
                                       stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
            try:
                process.stdin.write("BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY; SET LOCAL TIME ZONE 'UTC'; SELECT pg_export_snapshot();\n")
                process.stdin.flush()
                snapshot = process.stdout.readline().strip()
                if not re.fullmatch('[0-9A-Fa-f-]+', snapshot):
                    raise ValueError('cannot export backup snapshot')
                expected = {}
                for table in PROTECTED:
                    process.stdin.write(self.fingerprint_sql(table) + '\n')
                    process.stdin.flush()
                    value = process.stdout.readline().strip()
                    if not re.fullmatch(r'\d+\|[0-9a-f]{32}', value):
                        raise ValueError('cannot fingerprint protected table')
                    expected[table] = value
                with (backup / 'database.dump').open('wb') as out:
                    run(command('pg_dump -U "$PGUSER" -d "$PGDATABASE" -Fc '
                                '--exclude-table-data=public.ops_system_logs --snapshot="$1"') + ['sh', snapshot], stdout=out)
                atomic(backup / 'protected-snapshot.json', expected)
            finally:
                with contextlib.suppress(BrokenPipeError):
                    try:
                        process.communicate('ROLLBACK;\n', timeout=10)
                    except subprocess.TimeoutExpired:
                        process.kill()
                        process.communicate()
                if process.poll() is None:
                    process.kill()
                    process.wait()
            with (backup / 'globals.sql').open('wb') as out:
                run(command('pg_dumpall -U "$PGUSER" --globals-only'), stdout=out)

    return MigratedController({'production_dir': str(COMPOSE.parent), 'state_dir': str(STATE), 'database_container': PG, 'health_urls': []})


def execute_reviewed(files, c, container=None):
    from reviewed_upgrade import apply
    app_role = 'sub2api'
    if container:
        prefix = ['docker', 'exec', container, 'psql', '-X', '-qAt', '-v', 'ON_ERROR_STOP=1', '-U', 'sub2api', '-d', 'sub2api']
    else:
        env = dict(x.split('=', 1) for x in inspect(APP)['Config']['Env'] if '=' in x)
        app_role = env['DATABASE_USER']
        # Administrator credentials remain in the host-only env file. Never
        # deserialize or print them in the release job.
        prefix = ['docker', 'exec', '--env-file', '/var/lib/migration-20261117/sub2api/admin.env', PG,
                  'sh', '-c', 'exec psql -X -qAt -v ON_ERROR_STOP=1 -U "$PGUSER" -d "$PGDATABASE" "$@"', 'sh']

    def execute(settings, sql):
        args = prefix + (['-c', settings] if settings else []) + ['-c', sql]
        run(args, timeout=1900)

    apply(files, execute, lambda sql: c.sql(sql, container), app_role)


def allowlist_rehearsal(source):
    app = hot_release.load(COMPOSE)['services']['app']
    if not app.get('environment', {}).get(ALLOWLIST_ENV):
        return {}, [], None
    expected = ALLOWLIST_TARGET + '/hosts.json'
    mounts = app.get('volumes', [])
    if app['environment'][ALLOWLIST_ENV] != expected or not any(
            mount.get('type') == 'bind' and mount.get('source') == str(ALLOWLIST_DIR)
            and mount.get('target') == ALLOWLIST_TARGET and mount.get('read_only') is True
            for mount in mounts if isinstance(mount, dict)):
        raise ValueError('expected read-only upstream allowlist directory mount')
    snapshot = source / 'probe-allowlist'
    snapshot.mkdir()
    snapshot.chmod(0o755)
    with (ALLOWLIST_DIR / 'hosts.json').open('rb') as policy:
        data = policy.read((256 << 10) + 1)
    if len(data) > 256 << 10:
        raise ValueError('upstream allowlist file exceeds the size limit')
    snapshot_file = snapshot / 'hosts.json'
    snapshot_file.write_bytes(data)
    snapshot_file.chmod(0o644)
    return {ALLOWLIST_ENV: expected}, ['-v', str(snapshot) + ':' + ALLOWLIST_TARGET + ':ro'], hashlib.sha256(data).hexdigest()


def verify_allowlist(container, expected):
    receipt = json.loads(run(['docker', 'exec', container, 'wget', '-qO-', ALLOWLIST_STATUS]))
    if receipt.get('version') != expected:
        raise ValueError('upstream allowlist receipt does not match the expected version')


def pull_release(ref, commit):
    run(['docker', 'pull', ref], timeout=600)
    info = inspect(ref)
    if (info['Config'].get('Labels', {}).get('org.opencontainers.image.revision') != commit
            or info['Config'].get('User') != '1000:1000'
            or info.get('Architecture') != 'amd64' or info.get('Os') != 'linux'):
        raise ValueError('release image platform, revision or runtime user differs')
    return info['Id']


def verify_public(version, deadline):
    while time.monotonic() < deadline:
        try:
            payload = run(['curl', '-fsS', '--max-time', '4', PUBLIC_ORIGIN + '/api/v1/settings/public'],
                          timeout=5)
            if json.loads(payload)['data']['version'].lstrip('v') == version.lstrip('v'):
                return
        except (RuntimeError, ValueError, KeyError, subprocess.TimeoutExpired):
            pass
        time.sleep(2)
    raise ValueError('public application did not return the expected version')


def service_start_times():
    return {name: inspect(name)['State']['StartedAt'] for name in (*STATEFUL, DOCS)}


def deploy(version, source, prepare_only, phase, *, immediate=False, reviewed_release=False):
    from controller import validate_manifest, manifest_images, PROTECTED
    manifest = read(source / 'deployment.json')
    validate_manifest(manifest, version)
    if manifest.get('schema') != 2:
        raise ValueError('production requires a release with hardened images and separate document provenance')
    current = verify()
    if tuple(map(int, version[1:].split('.'))) < tuple(map(int, current['version'][1:].split('.'))):
        raise ValueError('automatic downgrade refused')
    if version == current['version'] and not prepare_only:
        return {**current, 'already_deployed': True}
    c = controller()
    from reviewed_upgrade import validate as validate_upgrade
    before_migrations = c.migrations()
    if before_migrations != manifest['migrations'] and not (prepare_only or reviewed_release):
        raise ValueError('migration inventory differs; use the reviewed migration deployment')
    reviewed = validate_upgrade(version, before_migrations, manifest['migrations'], source / 'migrations')
    for name, digest in manifest['migrations'].items():
        sql = (source / 'migrations' / name).read_text().replace('\r\n', '\n').strip().encode()
        if hashlib.sha256(sql).hexdigest() != digest:
            raise ValueError('immutable migration source checksum mismatch')
    app_ref, docs_ref = manifest_images(manifest, version)
    if not docs_ref:
        raise ValueError('current production requires a documentation image')
    phase('pulling_validated_images')
    app_image = pull_release(app_ref, manifest['commit'])
    docs_info = inspect(current['docs_image'])
    if docs_ref in (docs_info.get('RepoDigests') or []):
        if docs_info['Config'].get('Labels', {}).get('org.opencontainers.image.revision') != manifest['docs_commit']:
            raise ValueError('installed documentation revision differs from the release')
        docs_image = docs_info['Id']
    else:
        docs_image = pull_release(docs_ref, manifest['docs_commit'])
    if not (reviewed or prepare_only):
        c.assert_migrations(manifest)
        return deploy_images(version, source, phase, current, app_image, docs_image, before_migrations)
    phase('backup_and_restore_rehearsal')
    backup = source / 'backup'
    backup.mkdir()
    c.backup_database(backup)
    shutil.copy2(COMPOSE, backup / 'compose.json')
    # No runtime layer is copied from the compromised machine. Exact current
    # application image IDs remain available locally for application rollback.
    atomic(backup / 'images.json', current)
    suffix = secrets.token_hex(5)
    pg = 'codeme-sub-rehearsal-' + suffix
    candidate = pg + '-app'
    redis = pg + '-redis'
    pg_image = inspect(PG)['Image']
    try:
        run(['docker', 'run', '-d', '--name', pg, '--network', 'none', '-e', 'POSTGRES_HOST_AUTH_METHOD=trust', '-e', 'POSTGRES_USER=sub2api', '-e', 'POSTGRES_DB=sub2api', pg_image])
        for _ in range(90):
            if subprocess.run(['docker', 'exec', pg, 'pg_isready', '-h', '127.0.0.1', '-U', 'sub2api', '-d', 'sub2api'], capture_output=True).returncode == 0:
                break
            time.sleep(1)
        else:
            raise ValueError('isolated PostgreSQL did not start')
        with (backup / 'database.dump').open('rb') as f:
            p = subprocess.run(['docker', 'exec', '-i', pg, 'pg_restore', '-U', 'sub2api', '-d', 'sub2api', '--no-owner', '--no-privileges', '--exit-on-error'], stdin=f, capture_output=True, timeout=1800)
            if p.returncode:
                raise ValueError('isolated PostgreSQL restore rehearsal failed')
        expected = read(backup / 'protected-snapshot.json')
        actual = {table: c.sql(c.fingerprint_sql(table), pg) for table in PROTECTED}
        if actual != expected:
            raise ValueError('isolated restore protected-table fingerprints differ')
        phase('reviewed_migration_rehearsal')
        execute_reviewed(reviewed, c, pg)
        if c.migrations(pg) != manifest['migrations']:
            raise ValueError('reviewed clone migration inventory differs')
        probe_data = source / 'probe-data'
        probe_data.mkdir(mode=0o700)
        os.chown(probe_data, 1000, 1000)
        env = dict(x.split('=', 1) for x in inspect(APP)['Config']['Env'] if '=' in x)
        policy_env, policy_mount, policy_version = allowlist_rehearsal(source)
        env.pop(ALLOWLIST_ENV, None)
        env.update(policy_env)
        password = secrets.token_hex(24)
        env.update(DATABASE_HOST='127.0.0.1', DATABASE_PORT='5432', DATABASE_USER='sub2api', DATABASE_DBNAME='sub2api', DATABASE_PASSWORD='', DATABASE_SSLMODE='disable', REDIS_HOST='127.0.0.1', REDIS_PORT='6379', REDIS_PASSWORD=password, AUTO_SETUP='true', IMAGE_DEPLOY_DRAIN_FILE='/app/data/probe-drain')
        (source / 'probe.env').write_text(''.join(k+'='+v+'\n' for k,v in env.items() if '\n' not in v))
        run(['docker', 'run', '-d', '--name', redis, '--network', 'container:' + pg, inspect(REDIS)['Image'], 'redis-server', '--save', '', '--requirepass', password])
        for image in [current['app_image'], app_image]:
            run(['docker', 'run', '-d', '--name', candidate, '--network', 'container:' + pg, '--user', '1000:1000', '--read-only', '--cap-drop', 'ALL', '--security-opt', 'no-new-privileges', '--tmpfs', '/tmp:rw,nosuid,nodev,size=256m', '--env-file', source / 'probe.env', '-v', str(probe_data)+':/app/data', *policy_mount, image])
            for _ in range(90):
                if subprocess.run(['docker', 'exec', candidate, 'wget', '-q', '-T', '2', '-O', '/dev/null', 'http://127.0.0.1:8080/health'], capture_output=True).returncode == 0:
                    break
                time.sleep(2)
            else:
                raise ValueError('new or rollback application failed against the migrated clone')
            run(['docker', 'exec', candidate, 'wget', '-q', '-T', '5', '-O', '/dev/null', 'http://127.0.0.1:8080/api/v1/settings/public'])
            if policy_version and image == app_image:
                verify_allowlist(candidate, policy_version)
            run(['docker', 'stop', '--time', '120', candidate])
            run(['docker', 'rm', candidate])
        if c.migrations(pg) != manifest['migrations']:
            raise ValueError('candidate changed the reviewed migration inventory')
        if c.migrations() != before_migrations:
            raise ValueError('production migration inventory drifted during rehearsal')
    finally:
        for name in (candidate, redis, pg):
            subprocess.run(['docker', 'rm', '-fv', name], capture_output=True)
    if prepare_only:
        return {'version': version, 'backup': str(backup), 'restore_verified': True, 'production_changed': False}
    if reviewed:
        phase('reviewed_production_migrations')
        if c.migrations() != before_migrations:
            raise ValueError('production migration inventory changed before execution')
        execute_reviewed(reviewed, c)
        atomic(source / 'migration-receipt.json', {'version': version, 'files': [f[0] for f in reviewed],
                                                 'before': before_migrations, 'after': c.migrations()})
    c.assert_migrations(manifest)
    result = deploy_images(version, source, phase, current, app_image, docs_image, manifest['migrations'])
    return {**result, 'backup': str(backup), 'restore_verified': True}


def deploy_images(version, source, phase, current, app_image, docs_image, migrations):
    original = hot_release.load(COMPOSE)
    target = copy.deepcopy(original)
    target['services']['app']['image'] = hot_release.tag('app', version, app_image)
    if current['docs_image'] != docs_image:
        target['services']['docs']['image'] = hot_release.tag('docs', version, docs_image)
    services = ['app'] + (['docs'] if current['docs_image'] != docs_image else [])
    atomic(source / 'rollback.json', {'previous': current, 'version': version,
                                      'new_image': app_image, 'services': services,
                                      'migrations': migrations, 'compose': original})
    result = switch_images(version, target, original, services, phase, current['version'])
    return {**result, 'services_recreated': services}


def rollback(ident, phase):
    job = read(STATE / (ident + '.json'))
    if job.get('status') != 'succeeded' or job.get('prepare_only'):
        raise ValueError('rollback requires a successful deployment job')
    receipt = read(STATE / (ident + '-source') / 'rollback.json')
    current = verify()
    if current['version'] != receipt['version'] or current['app_image'] != receipt['new_image']:
        raise ValueError('rollback job does not match the running application')
    if controller().migrations() != receipt['migrations']:
        raise ValueError('production migration inventory differs from the rollback receipt')
    original = hot_release.load(COMPOSE)
    target = copy.deepcopy(original)
    for service in receipt['services']:
        expected = receipt['previous'][service + '_image']
        if inspect(receipt['compose']['services'][service]['image'])['Id'] != expected:
            raise ValueError('rollback image no longer matches the receipt')
        target['services'][service]['image'] = hot_release.tag(service, receipt['previous']['version'], expected)
    return switch_images(receipt['previous']['version'], target, original, receipt['services'],
                         phase, current['version'])


def switch_images(version, target, original, services, phase, previous_version):
    if (COMPOSE.parent / 'data/image-worker-drain').exists():
        raise ValueError('existing drain marker requires inspection')
    # Keep the application graceful-shutdown budget explicit for both the
    # candidate and the retained previous slot during blue/green cutover.
    target['services']['app'].setdefault('environment', {})['SERVER_SHUTDOWN_TIMEOUT_SECONDS'] = '90'
    target['services']['app']['stop_grace_period'] = '100s'
    app = target['services']['app']
    # Docker already manages worker replacement. A second supervisor must not
    # clear live Redis slots or independently replace the deployed executable.
    app['environment'].update(SUB2API_NO_SUPERVISOR='1', SUB2API_SKIP_STARTUP_SLOT_CLEANUP='1')
    mount = '/run/sub2api-updates:/run/sub2api-updates:ro'
    if tuple(map(int, version[1:].split('.'))) >= (1, 5, 0):
        if not Path('/run/sub2api-updates/control.sock').is_socket():
            raise ValueError('online deployment controller is unavailable')
        app['environment']['IMAGE_DEPLOY_SOCKET'] = '/run/sub2api-updates/control.sock'
        if mount not in app.setdefault('volumes', []):
            app['volumes'].append(mount)
    else:
        app['environment'].pop('IMAGE_DEPLOY_SOCKET', None)
        if mount in app.get('volumes', []):
            app['volumes'].remove(mount)
    before = service_start_times()

    def check(expected):
        result = verify()
        if result['version'] != expected:
            raise ValueError('online version mismatch')
        if target['services']['app'].get('environment', {}).get(ALLOWLIST_ENV):
            verify_allowlist(APP, hashlib.sha256((ALLOWLIST_DIR / 'hosts.json').read_bytes()).hexdigest())
        after = service_start_times()
        unchanged = STATEFUL if 'docs' in services else (*STATEFUL, DOCS)
        if any(after[name] != before[name] for name in unchanged):
            raise ValueError('an unrelated service restarted during deployment')
        verify_public(expected, time.monotonic() + 45)
        return result

    def check_policy():
        if target['services']['app'].get('environment', {}).get(ALLOWLIST_ENV):
            verify_allowlist(APP, hashlib.sha256((ALLOWLIST_DIR / 'hosts.json').read_bytes()).hexdigest())

    return hot_release.switch(COMPOSE, compose(), target, original, services,
                              version, previous_version, phase, check, check_policy)
