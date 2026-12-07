"""Append to the private in-memory admin helper; never prints credentials."""
from pathlib import Path
import copy, os, datetime

os.umask(0o077)
root = Path('/root/sub2api-ops/monitor-repair-20261106')
root.mkdir(exist_ok=True, mode=0o700)
model = 'gemini-omni-1.1-flash'
template_id = 'sub2api-monitor-video-recover'
settings = api('settings/public')
assert str(settings['version']).lstrip('v') == '1.3.24', 'Candidate application is not live'
tpl = next(x for x in api('admin/media/templates') if x['id'] == template_id)
assert tpl['published_version'] == 4
assert (tpl.get('published_config') or {})['response']['urls'] == ['data[].content_url']
old = json.loads(sql("SELECT row_to_json(t) FROM (SELECT id,state,settlement_state,reserved,captured,released FROM media_tasks WHERE id='mt_b7fc895b-6b08-4c66-a68e-2cc9d846b465') t")[0])
assert old['state'] == 'failed' and old['settlement_state'] == 'released'
assert old['captured'] == 0 and old['reserved'] == old['released']
assert (root/'monitor19-before.state').exists()

marker = root/'monitor19-recovery-configured.json'
if marker.exists():
    print(json.dumps({'already_configured': True, **json.loads(marker.read_text())}))
else:
    m = api('admin/channel-monitors/19')
    assert m['primary_model'] == 'gpt-image-2.5', 'Unexpected monitor changed concurrently'
    api('admin/channel-monitors/19', 'PUT', {'enabled': False})
    api('admin/channel-monitors/19/media-tasks/reset', 'POST', {'model': m['primary_model'], 'confirmed': True})
    cap = copy.deepcopy(next(x for x in (api('admin/accounts/2193').get('extra') or {})['media_models'] if x['model'] == model))
    cap.update(profile_id='monitor19-local-video', account_ids=[], group_ids=[], upstream_model=model,
               template_ref={'id': template_id, 'version': 4}, operations=['video'])
    cap.pop('execution_template', None)
    cap.pop('template_rules', None)
    cap['delivery']['poll_seconds'] = 15
    cap['limits']['observation_seconds'] = 3600
    policy = {'defaults': {}, 'models': {model: {'normal_latency_ms': 300000,
              'request_timeout_ms': 180000, 'observation_timeout_ms': 3600000,
              'prompt': 'A peaceful blue mountain lake at sunrise, gentle clouds, no people, no text.'}}}
    body = {'media_monitor': {'mode': 'generation', 'task_api': True,
            'models': {model: {'capability': cap, 'operation': 'video', 'parameters': {'seconds': 10}}}}}
    # One enable/update triggers one scheduled run. No manual paid /run call.
    m = api('admin/channel-monitors/19', 'PUT', {'primary_model': model, 'extra_models': [],
            'body_override_mode': 'replace', 'body_override': body, 'probe_config': policy,
            'enabled': True, 'clear_template': True})
    receipt = {'configured_at': datetime.datetime.now(datetime.timezone.utc).isoformat(),
               'monitor_id': m['id'], 'model': m['primary_model'], 'enabled': m['enabled'],
               'template_id': template_id, 'template_version': 4, 'manual_paid_runs': 0,
               'first_generation_trigger': 'scheduler-on-enable', 'original_task': old}
    marker.write_text(json.dumps(receipt))
    print(json.dumps(receipt))
