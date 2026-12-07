"""Only reads an existing completed monitor task; submits no generation."""
from pathlib import Path
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
import datetime, re

root=Path('/root/sub2api-ops/monitor-repair-20261106')
evidence=json.loads((root/'monitor19-live-evidence.json').read_text())
task=evidence['task']
assert task['state']=='completed' and task['settlement_state']=='settled'
assert evidence['same_idempotency_task_count']==1
taskid=task['id']
assert re.fullmatch(r'mt_[0-9a-f-]+',taskid)
encrypted=json.loads(sql('SELECT json_build_object(\'sealed\',api_key_encrypted) FROM channel_monitors WHERE id=19')[0])['sealed']
blob=base64.b64decode(encrypted)
key=AESGCM(bytes.fromhex(env['TOTP_ENCRYPTION_KEY'])).decrypt(blob[:12],blob[12:],None).decode()
def gateway(path,headers=None):
    return urllib.request.urlopen(urllib.request.Request('https://code.aicodeme.xyz'+path,
        headers={'Authorization':'Bearer '+key,**(headers or {})}),timeout=60)
with gateway('/v1/tasks/'+taskid) as response:
    public=json.load(response)
assert public['status']=='completed' and len(public['data'])==1
artifact=public['data'][0]
url=artifact['content_url']
assert url.startswith('/v1/tasks/'+taskid+'/artifacts/')
with gateway(url,{'Range':'bytes=0-63'}) as response:
    header=response.read(64)
    range_http=response.status
    mime=response.headers.get('Content-Type')
assert range_http==206 and b'ftyp' in header[:32] and mime=='video/mp4'
rows=json.loads(sql("SELECT jsonb_agg(jsonb_build_object('file_path',file_path,'mime',mime_type,'size_bytes',size_bytes,'duration_seconds',duration_seconds)) FROM media_artifacts WHERE task_id='"+taskid+"' AND available")[0])
assert len(rows)==1
local_path=rows[0]['file_path']
assert local_path.startswith(('data/media/'+taskid+'/', '/app/data/media/'+taskid+'/')) and '..' not in Path(local_path).parts
if local_path.startswith('data/'):
    local_path='/app/'+local_path
probe=subprocess.run(['docker','exec','sub2api','ffprobe','-v','error','-show_entries','format=duration:stream=codec_type,width,height',
                      '-of','json',local_path],text=True,capture_output=True,timeout=30)
assert probe.returncode==0, 'ffprobe validation failed'
metadata=json.loads(probe.stdout)
assert any(s.get('codec_type')=='video'for s in metadata['streams'])
receipt={'verified_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'task_id':taskid,
         'generation_submitted':False,'task_http':200,'artifact_range_http':range_http,'artifact_mime':mime,
         'artifact_header_valid':True,'artifact_size_bytes':artifact['size_bytes'],
         'ffprobe':metadata,'billing':{k:public['billing'][k]for k in ['state','reserved','settled','released']},
         'same_idempotency_task_count':1}
(root/'monitor19-artifact-acceptance.json').write_text(json.dumps(receipt))
print(json.dumps(receipt))
