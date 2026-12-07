"""Production configuration repair; no application build or restart."""
from pathlib import Path
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
import copy, datetime, os, shutil

os.umask(0o077)
root=Path('/root/sub2api-ops/monitor19-image-template-repair-20261106')
root.mkdir(mode=0o700,exist_ok=True)
model='gpt-image-2'
m=api('admin/channel-monitors/19')
assert m['primary_model']==model and urllib.parse.urlparse(m['endpoint']).hostname=='code.aicodeme.xyz'
journal=Path('/root/sub2api-deploy/data/channel-monitor-tasks')/('19-'+hashlib.sha256(model.encode()).hexdigest()+'.state')
marker=root/'configured.json'
assert not marker.exists(), 'Repair already configured; inspect receipt instead of repeating'
templates=api('admin/media/templates')
bindings=api('admin/media/bindings')
(root/'monitor-before.json').write_text(json.dumps(m,ensure_ascii=False))
(root/'templates-before.json').write_text(json.dumps(templates,ensure_ascii=False))
(root/'bindings-before.json').write_text(json.dumps(bindings,ensure_ascii=False))
blob=base64.b64decode(journal.read_text())
oldjournal=json.loads(AESGCM(bytes.fromhex(env['TOTP_ENCRYPTION_KEY'])).decrypt(blob[:12],blob[12:],None))
taskid=oldjournal['upstream_id']
assert taskid=='mt_b29b86ca-3b79-4c57-81c4-61741f28ab81'
old=json.loads(sql("SELECT row_to_json(t) FROM (SELECT id,state,settlement_state,version,reserved,captured,released,lease_until,result_path,snapshot FROM media_tasks WHERE id='"+taskid+"')t")[0])
assert old['state']=='unknown' and old['settlement_state']=='manual_review' and old['lease_until'] is None
(root/'original-task-before.json').write_text(json.dumps(old,ensure_ascii=False))
shutil.copy2(journal,root/'original-monitor.state')
for name in ['result-1','request','submission']:
    shutil.copy2(Path('/root/sub2api-deploy/data/media')/taskid/name,root/('original-'+name))
b=(root/'original-result-1').read_bytes()
original=json.loads(AESGCM(hashlib.sha256(('sub2api-media-v1:'+secret).encode()).digest()).decrypt(b[:12],b[12:],b'media-v1'))
source=original['data'][0]['url']
assert urllib.parse.urlparse(source).hostname=='23.82.124.227'
with urllib.request.urlopen(urllib.request.Request(source,headers={'Range':'bytes=0-31'}),timeout=20)as r:
    prefix=r.read(32)
    assert r.status==206 and prefix.startswith(b'\x89PNG\r\n\x1a\n')
# The old request is known to have generated an image. Preserve its unresolved
# billing record; a new scheduled probe is explicit validation, not a retry.
api('admin/channel-monitors/19','PUT',{'enabled':False})

def publish(kind,config):
    assert not any(x['id']==config['id']for x in (templates if kind=='templates' else bindings))
    row=api('admin/media/'+kind,'POST',{'id':config['id'],'expected_version':0,'publish':True,'config':config})
    assert row['published_version']==1
    return row

upstream=copy.deepcopy(next(t['published_config']for t in templates if t['id']=='image-json-multipart'))
upstream.update(id='shumai-gpt-image2-base64',name='Shumai gpt-image-2（Base64 图片产物）',version='1',
                description='Account 2124 / group 66: request Base64 because the provider URL response uses HTTP.')
upstream['rules']=[{'phase':'wire','op':'fixed','target':'response_format','value':'b64_json'}]
upstream['response']['urls']=[]
upstream['response']['base64']=['data[].b64_json']
publish('templates',upstream)
binding={'id':'shumai-gpt-image2-base64-a2124-g66','version':'1','status':'enabled',
         'group_id':66,'account_id':2124,'model':model,'upstream_model':model,
         'template':{'id':upstream['id'],'version':1}}
publish('bindings',binding)

monitor=copy.deepcopy(next(t['published_config']for t in templates if t['id']=='sub2api-monitor-video-recover'))
monitor.update(id='sub2api-monitor-image-recover',name='Sub2API 本站图片监控（异步原任务恢复）',version='1',
               media_types=['image'],operations=['image'],poll_seconds=15)
monitor['submit']['path']='/v1/images/generations'
monitor['recover']['query']['operation']='image'
monitor['response']['mime']='image/png'
publish('templates',monitor)

effective=api('admin/media/bindings/effective?group_id=66')
cap=next(c for c in effective if c['model']==model and c['account_ids']==[2124])
assert cap['template_ref']=={'id':upstream['id'],'version':1}
assert cap['execution_template']['rules'][0]['value']=='b64_json'
body=copy.deepcopy(m['body_override'])
entry=body['media_monitor']['models'][model]
entry['capability'].update(enabled=True,template_ref={'id':monitor['id'],'version':1})
entry['capability']['delivery']['poll_seconds']=15
body['media_monitor']['task_api']=True
policy=copy.deepcopy(m.get('probe_config')or{'defaults':{},'models':{}})
policy.setdefault('models',{}).setdefault(model,{}).update(normal_latency_ms=90000,request_timeout_ms=180000,observation_timeout_ms=3600000)
# Quarantine the exact old receipt after read-only artifact verification.
# Its task and financial records remain intact for a separate reconciliation.
assert journal.resolve().parent==Path('/root/sub2api-deploy/data/channel-monitor-tasks').resolve()
assert (root/'original-monitor.state').read_bytes()==journal.read_bytes()
journal.rename(root/'original-monitor-quarantined.state')
updated=api('admin/channel-monitors/19','PUT',{'body_override':body,'probe_config':policy,'enabled':True})
receipt={'configured_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'monitor_id':19,'model':model,
         'upstream_template':upstream['id']+'@1','binding':binding['id']+'@1','monitor_template':monitor['id']+'@1',
         'original_task':taskid,'original_image_verified':True,'original_task_billing_unchanged':True,
         'original_state':'unknown/manual_review','original_reserved':'0.04000000',
         'old_journal_quarantined':True,'manual_paid_runs':0,'new_validation_trigger':'scheduler-on-enable',
         'shared_builtin_template_unchanged':True,'application_restarted':False,'prompt_preserved':True}
marker.write_text(json.dumps(receipt,ensure_ascii=False,indent=2))
print(json.dumps(receipt,ensure_ascii=False))
