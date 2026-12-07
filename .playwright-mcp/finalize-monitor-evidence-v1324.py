import json
from pathlib import Path

root = Path(__file__).resolve().parents[1]
private = root/'.playwright-mcp'
docs = root/'docs/multimodal'
evidence = json.loads((private/'production-monitor-acceptance-v1324.json').read_text(encoding='utf-8'))
ui = json.loads((private/'production-monitor-ui-v1324.json').read_text(encoding='utf-8'))
evidence['browser'] = ui
evidence['verification_scope'] = 'Live v1.3.24 application and monitor recovery; capacity change gates are pending.'
(docs/'PRODUCTION_MONITOR_REPAIR_20261106.evidence.json').write_text(
    json.dumps(evidence, ensure_ascii=False, indent=2)+'\n', encoding='utf-8')

path = docs/'CHANNEL_VERIFICATION_CURRENT.json'
current = json.loads(path.read_text(encoding='utf-8'))
current['acceptance_state'] = 'production-v1.3.24-cutover-and-real-video-verified; capacity-gates-pending'
current['verified_at'] = evidence['artifact']['verified_at']
current['source_release_commit'] = evidence['deployment']['commit']
current['new_paid_submissions'] = 1
current['requests_attempted'] = 1
current['environment'] = (
    'Live v1.3.24 immediate cutover and migration 256 verified on all three public origins. '
    'Monitor 19 recovered with one gemini-omni-1.1-flash video submission: completed and settled, '
    '10.026667 seconds at 1280x720, actual MP4 Range retrieval and ffprobe passed. '
    'One terminal sample, availability 100%; pending observations excluded. '
    'Admin and user production browser checks passed, including custom prompt/policy and 7/15/30-day windows. '
    'A separate disabled temporary connection monitor verified asynchronous run receipts and no-sample fields, then was deleted. '
    'Historical cases retained below are previous baseline evidence only. '
    'Capacity settings remain unchanged pending the full seven-day baseline and 30-minute 1.5x peak load gate.')
current['candidate_release_before_v1324'] = current['candidate_release']
current['candidate_release'] = {
    'version': 'v1.3.24', 'published': True, 'production_cutover': True,
    'real_channel_tested': True, 'new_paid_submissions': 1,
    'source_commit': evidence['deployment']['commit'], 'release_build_run_id': 42209971826,
    'application_digest': evidence['deployment']['application_digest'],
    'documentation_digest': evidence['deployment']['documentation_digest'],
    'source_tests_and_lint': 'passed', 'image_smoke_and_restore_rehearsals': 'passed',
    'production_management_job_id': evidence['deployment']['manager_job'],
    'production_backup_id': evidence['deployment']['backup_id'], 'production_cutover_mode': 'immediate'}
current['production_state_before_v1324'] = current['production_state_after_attempts']
current['production_state_after_attempts'] = {
    **evidence['deployment'], 'phase': 'online_verified', 'new_paid_submissions': 1,
    'real_channel_tested': True, 'monitor_id': 19, 'monitor_status': 'operational',
    'availability_7d': 100, 'sample_count_7d': 1,
    'evidence_path': 'docs/multimodal/PRODUCTION_MONITOR_REPAIR_20261106.evidence.json'}
current['cases'].extend([
    {'label': 'monitor19-video-generation-v1324', 'verification': 'real_generation',
     'status': 'completed', 'running_version': 'v1.3.24', 'model': 'gemini-omni-1.1-flash',
     'submission_attempts': 1, 'generation_status': 'completed', 'settlement_state': 'settled',
     'task_id': evidence['artifact']['task_id'], 'total_latency_ms': 92134,
     'availability_7d': 100, 'terminal_samples': 1, 'same_idempotency_task_count': 1,
     'history_persisted': True, 'artifact': evidence['artifact'], 'credentials_recorded': False},
    {'label': 'monitor-async-connection-v1324', 'verification': 'real_connection',
     'status': 'completed', 'running_version': 'v1.3.24', 'submission_attempts': 0,
     'generation_submitted': False, 'receipt': evidence['async_connection'], 'credentials_recorded': False},
])
path.write_text(json.dumps(current, ensure_ascii=False, indent=2)+'\n', encoding='utf-8')
print(json.dumps({'evidence_written': True, 'real_paid_submissions': 1, 'capacity_applied': False}))
