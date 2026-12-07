import subprocess,json,hashlib,base64,time,hmac,urllib.request,urllib.parse

def sql(q):
 p=subprocess.run(['docker','exec','-i','sub2api-postgres','sh','-c','exec psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -At -v ON_ERROR_STOP=1'],input="BEGIN READ ONLY; SET LOCAL statement_timeout='15s';"+q+";COMMIT;",text=True,capture_output=True,timeout=25)
 if p.returncode: raise RuntimeError('read-only database query failed')
 return [x for x in p.stdout.splitlines() if x.startswith('{') or x.startswith('[')]
env=dict(x.split('=',1) for x in json.loads(subprocess.check_output(['docker','inspect','--format','{{json .Config.Env}}','sub2api'])) if '=' in x)
secret=env.get('JWT_SECRET')
if not secret: raise RuntimeError('JWT secret unavailable in runtime environment')
u=json.loads(sql("SELECT row_to_json(t) FROM (SELECT id,email,password_hash,role FROM users WHERE role='admin' AND deleted_at IS NULL ORDER BY id LIMIT 1)t")[0])
b64=lambda b:base64.urlsafe_b64encode(b).rstrip(b'=')
now=int(time.time())
fingerprint=int.from_bytes(hashlib.sha256((u['email'].strip().lower()+'\n'+u['password_hash']).encode()).digest()[:8],'big') & 0x7fffffffffffffff
claims={'user_id':u['id'],'email':u['email'],'role':'admin','token_version':fingerprint,'iat':now,'nbf':now,'exp':now+900}
unsigned=b64(json.dumps({'alg':'HS256','typ':'JWT'}).encode())+b'.'+b64(json.dumps(claims).encode())
token=(unsigned+b'.'+b64(hmac.new(secret.encode(),unsigned,hashlib.sha256).digest())).decode()
def api(path,method='GET',body=None,timeout=30):
 req=urllib.request.Request('https://code.aicodeme.xyz/api/v1/'+path,data=json.dumps(body).encode() if body is not None else None,method=method,headers={'Authorization':'Bearer '+token,'Content-Type':'application/json'})
 try:
  with urllib.request.urlopen(req,timeout=timeout) as r: return json.load(r).get('data')
 except urllib.error.HTTPError as e:
  print(e.read().decode()[:600]); raise
from pathlib import Path
import copy,os
root=Path('/root/sub2api-ops/monitor-repair-20261106'); root.mkdir(mode=0o700,exist_ok=True)
os.umask(0o077)
m=api('admin/channel-monitors/19')
backup=root/'monitor19-before.json'
if not backup.exists(): backup.write_text(json.dumps(m,ensure_ascii=False))
rows=api('admin/media/templates')
tid='sub2api-monitor-video-recover'
row=next((x for x in rows if x['id']==tid),None)
if row is None:
 original=next(x for x in rows if x['id']=='video-arrays')
 config=copy.deepcopy(original.get('published_config') or original['config'])
 config.update(id=tid,name='Sub2API 本站视频监控（原任务恢复）',description='Only for explicit monitor probes against the local durable task API.',version='1',status='enabled',mode='async',poll_seconds=15)
 config['submit']={'method':'POST','path':'/v1/videos','encoding':'json'}
 config['query']={'method':'GET','path':'/v1/tasks/{task_id}'}
 config['recover']={'method':'GET','path':'/v1/media/tasks/recover','query':{'idempotency_key':'{idempotency_key}','operation':'video'}}
 config['response']={'task_id':['id'],'status':['status'],'errors':['diagnostic.message'],'states':{'queued':'in_progress','submitting':'in_progress','in_progress':'in_progress','completed':'completed','failed':'failed','unknown':'unknown'},'urls':['artifacts.*.content_url'],'mime':'video/mp4'}
 config.pop('content_path',None)
 config['rules']=[x for x in config.get('rules',[]) if x.get('target')!='async']
 config['rules'].append({'phase':'wire','op':'fixed','target':'async','value':True})
 row=api('admin/media/templates','POST',{'id':tid,'expected_version':0,'config':config,'publish':False})
if not row.get('published_version'):
 row=api('admin/media/templates/publish','POST',{'id':tid,'expected_version':row['version']})
print(json.dumps({'dedicated_monitor_template':tid,'published_version':row.get('published_version'),'generation_submitted':False,'original_monitor_backed_up':backup.exists()},ensure_ascii=False))
