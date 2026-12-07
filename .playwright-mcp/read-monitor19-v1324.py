"""Use after the private helper. Return only operational evidence."""
from pathlib import Path
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
import re, datetime

model='gemini-omni-1.1-flash'
root=Path('/root/sub2api-ops/monitor-repair-20261106')
listing=api('admin/channel-monitors?page_size=100')
item=next(x for x in listing['items'] if x['id']==19)
safe_fields=['id','primary_model','enabled','primary_status','primary_latency_ms','availability_7d',
             'sample_count_7d','sample_count_15d','sample_count_30d','last_result_at','last_checked_at','stale','data_error']
result={'checked_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),
        'monitor':{k:item.get(k)for k in safe_fields}}
p=Path('/root/sub2api-deploy/data/channel-monitor-tasks')/('19-'+hashlib.sha256(model.encode()).hexdigest()+'.state')
if p.exists():
    blob=base64.b64decode(p.read_text().strip())
    task=json.loads(AESGCM(bytes.fromhex(env['TOTP_ENCRYPTION_KEY'])).decrypt(blob[:12],blob[12:],None))
    result['journal']={k:task.get(k)for k in ['state','started_at','completed_at','upstream_id','receipt_version','history_persisted','acceptance_uncertain']}
    taskid=task.get('upstream_id')
    if taskid and re.fullmatch(r'mt_[0-9a-f-]+',taskid):
        result['task']=json.loads(sql("SELECT row_to_json(t) FROM (SELECT id,model,state,settlement_state,reserved,captured,released,created_at,completed_at,(SELECT count(*) FROM media_artifacts a WHERE a.task_id=media_tasks.id AND available) artifact_count FROM media_tasks WHERE id='"+taskid+"')t")[0])
    key=task.get('idempotency_key')
    if key and re.fullmatch(r'monitor-[0-9a-f-]+',key):
        result['same_idempotency_task_count']=json.loads(sql("SELECT json_build_object('count',count(*)) FROM media_tasks WHERE idempotency_key='"+key+"'")[0])['count']
history=api('admin/channel-monitors/19/history?limit=4&model='+urllib.parse.quote(model))
result['history']=history['items']
if item.get('sample_count_7d'):
    user=next(x for x in api('channel-monitors')['items'] if x['id']==19)
    result['user_view']={k:user.get(k)for k in safe_fields}
    result['user_detail']=api('channel-monitors/19/status')
(root/'monitor19-live-evidence.json').write_text(json.dumps(result,ensure_ascii=False))
print(json.dumps(result,ensure_ascii=False))
