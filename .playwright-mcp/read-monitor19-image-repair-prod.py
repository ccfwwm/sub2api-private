from pathlib import Path
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
import datetime,re

root=Path('/root/sub2api-ops/monitor19-image-template-repair-20261106')
model='gpt-image-2'
m=next(x for x in api('admin/channel-monitors?page_size=100')['items']if x['id']==19)
result={'checked_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),
        'monitor':{k:m.get(k)for k in ['id','primary_model','enabled','primary_status','primary_latency_ms','availability_7d','sample_count_7d','last_result_at','last_checked_at','stale','data_error']}}
p=Path('/root/sub2api-deploy/data/channel-monitor-tasks')/('19-'+hashlib.sha256(model.encode()).hexdigest()+'.state')
b=base64.b64decode(p.read_text());task=json.loads(AESGCM(bytes.fromhex(env['TOTP_ENCRYPTION_KEY'])).decrypt(b[:12],b[12:],None))
result['journal']={k:task.get(k)for k in ['state','started_at','completed_at','upstream_id','history_persisted','acceptance_uncertain','message']}
taskid=task.get('upstream_id')
assert re.fullmatch(r'mt_[0-9a-f-]+',taskid)
result['task']=json.loads(sql("SELECT row_to_json(t) FROM (SELECT id,state,settlement_state,reserved,captured,released,account_id,created_at,completed_at,diagnostic,(SELECT count(*) FROM media_artifacts a WHERE a.task_id=media_tasks.id AND available) artifact_count FROM media_tasks WHERE id='"+taskid+"')t")[0])
key=task['idempotency_key'];assert re.fullmatch(r'monitor-[0-9a-f-]+',key)
result['same_idempotency_task_count']=json.loads(sql("SELECT json_build_object('count',count(*)) FROM media_tasks WHERE idempotency_key='"+key+"'")[0])['count']
result['history']=api('admin/channel-monitors/19/history?limit=4&model='+model)['items']
submission=Path('/root/sub2api-deploy/data/media')/taskid/'submission'
if submission.exists():
    b=submission.read_bytes();s=json.loads(AESGCM(hashlib.sha256(('sub2api-media-v1:'+secret).encode()).digest()).decrypt(b[:12],b[12:],b'media-v1'))
    result['upstream_request']={'path':s.get('path'),'response_format':s.get('request',{}).get('response_format'),'response_status_code':s.get('response_status_code')}
    response=s.get('response')or{}
    result['upstream_response']={'data_count':len(response.get('data')or[]),'has_base64':any(bool(x.get('b64_json'))for x in response.get('data',[])if isinstance(x,dict))}
(root/'live-evidence.json').write_text(json.dumps(result,ensure_ascii=False,indent=2))
print(json.dumps(result,ensure_ascii=False))
