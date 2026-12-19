"""Loopback-only blue/green releases. Nginx retains the old workers for active streams."""
import json
import os
from pathlib import Path
import re
import subprocess
import time

from gateway import atomic, health, inspect, read, run

PORTS = {'app': (18081, 28081), 'docs': (18082, 28082)}
SNIPPETS = Path('/etc/nginx/snippets')
STATUS = 'http://127.0.0.1:8080/internal/deployment/status'


def tag(service, version, image):
    if service not in PORTS or not re.fullmatch(r'v[0-9]+[.][0-9]+[.][0-9]+', version):
        raise ValueError('unexpected service or release tag')
    name = f'sub2api-{service}:{version}'
    existing = subprocess.run(['docker', 'image', 'inspect', '--format', '{{.Id}}', name],
                              capture_output=True, text=True, timeout=15)
    if existing.returncode == 0:
        if existing.stdout.strip() != image:
            raise ValueError('local version tag already identifies another image')
    else:
        run(['docker', 'tag', image, name])
    if inspect(name)['Id'] != image:
        raise ValueError('tagged image differs from the verified digest')
    return name


def port(service, spec):
    for value in PORTS[service]:
        if spec['ports'] == [f'127.0.0.1:{value}:8080']:
            return value
    raise ValueError('unexpected slot binding')


def key(service, spec):
    return service + ('_blue' if port(service, spec) == PORTS[service][0] else '_green')


def save(path, config):
    # Separate Compose service identities prevent Compose from stopping the live slot.
    atomic(path, {**config, 'services': {key(k, v): v for k, v in config['services'].items()}})


def load(path):
    config = read(path)
    services = config['services']
    actual = {name.split('_')[0]: spec for name, spec in services.items()}
    if set(actual) != set(PORTS) or set(services) != {key(k, v) for k, v in actual.items()}:
        raise ValueError('invalid active slot inventory')
    return {**config, 'services': actual}


def snippet(service):
    return SNIPPETS / f'sub2api-active-{service}.conf'


def route(config, service):
    return f"server 127.0.0.1:{port(service, config['services'][service])};\n"


def reload_routes(config, services):
    for service in services:
        path = snippet(service)
        temp = path.with_suffix('.next')
        temp.write_text(route(config, service))
        os.replace(temp, path)
    run(['nginx', '-t'])
    run(['systemctl', 'reload', 'nginx'])
    # Reload is asynchronous. The private listeners expose the actual chosen peer.
    for service in services:
        peer = port(service, config['services'][service])
        local = 8081 if service == 'app' else 8082
        for _ in range(40):
            response = subprocess.run(['curl', '--noproxy', '*', '-fsS', '--max-time', '2',
                                       '-D', '-', '-o', '/dev/null', f'http://127.0.0.1:{local}/health'],
                                      capture_output=True)
            if response.returncode == 0 and f'x-sub2api-peer: 127.0.0.1:{peer}'.encode() in response.stdout.lower().splitlines():
                break
            time.sleep(.25)
        else:
            raise ValueError('ingress did not switch to expected peer')


def ready(config, services, version):
    for service in services:
        spec = config['services'][service]
        origin = f'http://127.0.0.1:{port(service, spec)}'
        health(origin + '/health', attempts=30)
        info = inspect(spec['container_name'])
        if (info['Image'] != inspect(spec['image'])['Id'] or not info['State']['Running']
                or not info['HostConfig']['ReadonlyRootfs'] or info['Config']['User'] != '1000:1000'
                or 'ALL' not in info['HostConfig']['CapDrop']
                or 'no-new-privileges:true' not in info['HostConfig']['SecurityOpt']):
            raise ValueError('candidate image or isolation differs')
        if service == 'app':
            data = json.loads(health(origin + '/api/v1/settings/public', attempts=5))['data']
            if data['version'].lstrip('v') != version.lstrip('v'):
                raise ValueError('candidate release version mismatch')


def drain(container):
    # No shared marker: the two instances use the same data mount. New requests
    # have already switched to the other port. Require several idle samples.
    idle = 0
    deadline = time.monotonic() + 900
    while time.monotonic() < deadline:
        time.sleep(1)
        receipt = json.loads(run(['docker', 'exec', container, 'wget', '-qO-', STATUS], timeout=10))
        idle = idle + 1 if receipt['active'] == 0 else 0
        if idle >= 3:
            return
    raise ValueError('previous instance still has active requests; retained for inspection')


def retire(old):
    if 'app' in old:
        drain(old['app'])
    for ident in old.values():
        run(['docker', 'stop', '--time', '100', ident], timeout=120)
        run(['docker', 'rm', ident])


def switch(path, command, target, original, services, version, previous, phase, check, policy):
    old = {}
    for name in services:
        spec = target['services'][name]
        if snippet(name).read_text() != route(original, name):
            raise ValueError('active upstream differs from Compose')
        blue, green = PORTS[name]
        other = green if port(name, spec) == blue else blue
        spec['ports'] = [f'127.0.0.1:{other}:8080']
    started = routed = False
    try:
        phase('starting_candidate')
        for name in services:
            canonical = original['services'][name]['container_name']
            ident = inspect(canonical)['Id']
            run(['docker', 'rename', ident, canonical + '-previous'])
            old[name] = ident
        save(path, target)
        started = True
        run(command + ['up', '-d', '--no-deps', '--pull', 'never',
                       *(key(n, target['services'][n]) for n in services)], timeout=145)
        ready(target, services, version)
        policy()
        phase('switching_ingress')
        routed = True
        reload_routes(target, services)
        result = check(version)
    except Exception as error:
        phase('application_rollback')
        try:
            if routed:
                reload_routes(original, services)
            save(path, original)
            rejected = {}
            for name, ident in old.items():
                canonical = original['services'][name]['container_name']
                if started:
                    found = run(['docker', 'ps', '-aq', '--no-trunc', '--filter', f'name=^/{canonical}$']).decode().strip()
                    if found:
                        candidate = inspect(found)
                        if candidate['Config']['Labels'].get('com.docker.compose.service') != key(name, target['services'][name]):
                            raise ValueError('unexpected container at candidate name')
                        run(['docker', 'rename', found, canonical + '-rejected'])
                        rejected[name] = found
                run(['docker', 'rename', ident, canonical])
            check(previous)
            if routed:
                retire(rejected)
            else:
                for ident in rejected.values():
                    run(['docker', 'rm', '-f', ident])
            error.deploy_status = 'failed_rolled_back'
        except Exception:
            error.deploy_status = 'failed_needs_inspection'
        raise
    phase('draining_previous')
    try:
        retire(old)
    except Exception as error:
        error.deploy_status = 'failed_needs_inspection'
        raise
    return result
