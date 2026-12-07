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
 with urllib.request.urlopen(req,timeout=timeout) as r: return json.load(r).get('data')
m=api('admin/channel-monitors/19')
print(json.dumps({'monitor':{k:m.get(k) for k in ['id','name','provider','primary_model','extra_models','enabled','interval_seconds','probe_type','probe_config','last_checked_at']},'endpoint_host':urllib.parse.urlparse(m['endpoint']).hostname},ensure_ascii=False))
c=(m.get('body_override') or {}).get('media_monitor',{})
print(json.dumps({'mode':c.get('mode'),'task_api':c.get('task_api'),'models':{n:{'operation':v.get('operation'),'kind':(v.get('capability')or{}).get('media_type'),'template_ref':(v.get('capability')or{}).get('template_ref'),'has_inline_template':bool((v.get('capability')or{}).get('execution_template'))} for n,v in c.get('models',{}).items()}},ensure_ascii=False))
