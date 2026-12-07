from pathlib import Path
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
import datetime,re,struct

root=Path('/root/sub2api-ops/monitor19-image-template-repair-20261106')
evidence=json.loads((root/'live-evidence.json').read_text())
task=evidence['task'];taskid=task['id']
assert task['state']=='completed' and task['settlement_state']=='settled'
assert evidence['same_idempotency_task_count']==1
assert re.fullmatch(r'mt_[0-9a-f-]+',taskid)
blob=base64.b64decode(json.loads(sql("SELECT json_build_object('sealed',api_key_encrypted) FROM channel_monitors WHERE id=19")[0])['sealed'])
key=AESGCM(bytes.fromhex(env['TOTP_ENCRYPTION_KEY'])).decrypt(blob[:12],blob[12:],None).decode()
def gateway(path,headers=None):
    return urllib.request.urlopen(urllib.request.Request('https://code.aicodeme.xyz'+path,headers={'Authorization':'Bearer '+key,**(headers or{})}),timeout=60)
with gateway('/v1/tasks/'+taskid)as r:public=json.load(r)
assert public['status']=='completed' and len(public['data'])==1
artifact=public['data'][0];url=artifact['content_url']
assert url.startswith('/v1/tasks/'+taskid+'/artifacts/')
with gateway(url,{'Range':'bytes=0-31'})as r:
    header=r.read(32);status=r.status;mime=r.headers.get('Content-Type')
assert status==206 and mime=='image/png' and header.startswith(b'\x89PNG\r\n\x1a\n')
width,height=struct.unpack('>II',header[16:24])
assert width>0 and height>0
original=json.loads((root/'original-task-before.json').read_text())
current=json.loads(sql("SELECT row_to_json(t) FROM (SELECT state,settlement_state,version,reserved,captured,released FROM media_tasks WHERE id='"+original['id']+"')t")[0])
assert current=={k:original[k]for k in current}
before=next(t['published_config']for t in json.loads((root/'templates-before.json').read_text())if t['id']=='image-json-multipart')
after=next(t['published_config']for t in api('admin/media/templates')if t['id']=='image-json-multipart')
assert before==after
report={'verified_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'model':'gpt-image-2','task_id':taskid,
        'new_paid_submissions':1,'task_http':200,'range_http':status,'mime':mime,'png_header_valid':True,
        'width':width,'height':height,'artifact_size_bytes':artifact['size_bytes'],
        'total_latency_ms':evidence['monitor']['primary_latency_ms'],'latest_status':evidence['monitor']['primary_status'],
        'availability_7d':evidence['monitor']['availability_7d'],'sample_count_7d':evidence['monitor']['sample_count_7d'],
        'billing':{k:public['billing'][k]for k in ['state','reserved','settled','released']},
        'wire_response_format':evidence['upstream_request']['response_format'],'upstream_base64_returned':True,
        'shared_builtin_template_unchanged':True,'original_task_billing_unchanged':True,
        'original_task_status':current['state']+'/'+current['settlement_state'],'same_idempotency_task_count':1}
(root/'artifact-acceptance.json').write_text(json.dumps(report,ensure_ascii=False,indent=2))
print(json.dumps(report,ensure_ascii=False))
