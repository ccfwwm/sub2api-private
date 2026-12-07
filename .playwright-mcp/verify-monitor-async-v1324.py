"""Private production acceptance: a disabled duplicate, model-list request only."""
from pathlib import Path
import datetime, os

os.umask(0o077)
root = Path('/root/sub2api-ops/monitor-repair-20261106')
assert str(api('settings/public')['version']).lstrip('v') == '1.3.24'
request = urllib.request.Request('https://code.aicodeme.xyz/api/v1/admin/channel-monitors/19/duplicate',
    data=b'{}', method='POST', headers={'Authorization': 'Bearer '+token,
    'Content-Type': 'application/json', 'Idempotency-Key': 'monitor-1324-connection-acceptance'})
with urllib.request.urlopen(request, timeout=30) as response:
    duplicate = json.load(response)['data']
monitor_id = duplicate['id']
assert not duplicate['enabled']
receipt = {'monitor_id': monitor_id, 'new_paid_submissions': 0,
           'started_at': datetime.datetime.now(datetime.timezone.utc).isoformat()}
path = root/'async-connection-acceptance.json'
path.write_text(json.dumps(receipt))
try:
    m = api(f'admin/channel-monitors/{monitor_id}', 'PUT', {
        'name': 'v1.3.24 临时连接验收（不生成）', 'enabled': False,
        'primary_model': 'gemini-omni-1.1-flash', 'extra_models': [],
        'body_override_mode': 'replace', 'body_override': {'media_monitor': {'mode': 'connection', 'models': {}}},
        'probe_config': {'defaults': {}, 'models': {}}, 'clear_template': True})
    listing = api('admin/channel-monitors?page_size=100')
    item = next(x for x in listing['items'] if x['id'] == monitor_id)
    assert item['sample_count_7d'] == 0 and item['last_result_at'] is None and not item['data_error']
    receipt['empty_sample_fields'] = {k: item[k] for k in ('sample_count_7d', 'last_result_at', 'data_error')}
    start = time.monotonic()
    run = api(f'admin/channel-monitors/{monitor_id}/run?async=true', 'POST', {})
    receipt.update(run_id=run['run_id'], start_request_ms=round((time.monotonic()-start)*1000))
    deadline = time.monotonic()+40
    while run['state'] == 'running' and time.monotonic() < deadline:
        time.sleep(1)
        run = api(f'admin/channel-monitors/{monitor_id}/runs/{run["run_id"]}')
    assert run['state'] == 'completed', 'Connection acceptance did not complete'
    assert len(run['results']) == 1 and run['results'][0]['status'] in ('operational', 'degraded')
    listing = api('admin/channel-monitors?page_size=100')
    item = next(x for x in listing['items'] if x['id'] == monitor_id)
    assert item['sample_count_7d'] == 1 and item['availability_7d'] == 100
    receipt.update(state=run['state'], result=run['results'][0], sample_count=item['sample_count_7d'],
                   availability_7d=item['availability_7d'], expires_at=run['expires_at'])
finally:
    api(f'admin/channel-monitors/{monitor_id}', 'DELETE')
    receipt['temporary_monitor_deleted'] = True
    path.write_text(json.dumps(receipt, ensure_ascii=False))
print(json.dumps(receipt, ensure_ascii=False))
