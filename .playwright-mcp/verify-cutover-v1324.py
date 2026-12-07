"""Append to the private helper; report only deployment evidence."""
from pathlib import Path
import datetime, os

os.umask(0o077)
root = Path('/root/sub2api-ops')
out = root/'monitor-repair-20261106'
version = 'v1.3.24'
job_id = 'b16e04fad8b94f439aefdd20807883f5'
job = json.loads((root/'state/jobs'/f'{job_id}.json').read_text())
assert job['status'] == 'succeeded', 'Management job has not succeeded'
manifest = json.loads((root/'state/releases'/version/'deployment.json').read_text())
assert manifest['commit'] == 'f150f0d80b9ca8f0175f5486b84c77551f02e7dc'
receipt = {'verified_at': datetime.datetime.now(datetime.timezone.utc).isoformat(),
           'version': version, 'commit': manifest['commit'], 'manager_job': job_id,
           'backup_id': job['backup_id'], 'cutover_mode': 'immediate',
           'status': job['status'], 'application_digest': manifest['digest'],
           'documentation_digest': manifest['docs_digest'], 'public': [],
           'protected_containers_unchanged': True, 'capacity_applied': False}
for name, digest in [('sub2api', manifest['digest']), ('sub2api-docs-web', manifest['docs_digest'])]:
    info = json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]
    image = json.loads(subprocess.check_output(['docker', 'image', 'inspect', info['Image']]))[0]
    assert info['State']['Running'] and any(x.endswith('@'+digest) for x in image.get('RepoDigests', []))
    assert image['Config']['Labels']['org.opencontainers.image.revision'] == manifest['commit']
baseline = json.loads((out/'before-deployment.json').read_text())
for name, old in baseline['protected_containers'].items():
    info = json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]
    assert info['Id'] == old['id'] and info['State']['StartedAt'] == old['started_at']
    assert info['HostConfig']['Memory'] == old['memory_limit']
    assert info['HostConfig']['NanoCpus'] == old['cpu_limit']
rows = json.loads(sql("SELECT jsonb_object_agg(filename,checksum) FROM schema_migrations")[0])
assert rows == manifest['migrations'], 'Live migration checksums differ from released manifest'
receipt.update(migration_count=len(rows), migration_checksums_match=True)
for origin in ['https://code.aicodeme.xyz', 'https://code.aicodeme.cn', 'https://hkcode.aicodeme.xyz']:
    checks = {'origin': origin}
    for path, label in [('/health', 'health_http'), ('/api/v1/settings/public', 'settings_http'),
                        ('/docs/imagevideo', 'documentation_http')]:
        with urllib.request.urlopen(origin+path, timeout=40) as response:
            content = response.read()
            checks[label] = response.status
            assert response.status == 200
            if label == 'settings_http':
                assert str(json.loads(content)['data']['version']).lstrip('v') == version.lstrip('v')
    checks['version'] = version
    receipt['public'].append(checks)
(out/'after-deployment.json').write_text(json.dumps(receipt, ensure_ascii=False, indent=2)+'\n')
print(json.dumps(receipt, ensure_ascii=False))
