import datetime, hashlib, json, re, subprocess, urllib.request
from pathlib import Path

VERSION='v1.3.13'
COMMIT='94be784f282c65489124aa8cb44ffb0b9c13fc80'
ROOT=Path('/root/sub2api-ops/verification/media-ui-v1313')

def sql(query):
    return subprocess.check_output(['docker','exec','sub2api-postgres','psql','-XqAt','-U','sub2api','-d','sub2api','-c',query],text=True).strip()

def fetch(url,headers=None,method='GET'):
    request=urllib.request.Request(url,headers=headers or {},method=method)
    with urllib.request.urlopen(request,timeout=40) as response:
        return response.status,response.read()

try:
    baseline=json.loads((ROOT/'before.json').read_text())
    manifest=json.loads((Path('/root/sub2api-ops/state/releases')/VERSION/'deployment.json').read_text())
    assert manifest['commit']==COMMIT
    app=json.loads(subprocess.check_output(['docker','inspect','sub2api']))[0]
    labels=app['Config']['Labels']
    assert labels['org.opencontainers.image.revision']==COMMIT and labels['org.opencontainers.image.version']==VERSION
    assert manifest['digest'] in app['Config']['Image'] or app['Image']==json.loads((Path('/root/sub2api-ops/state/releases')/VERSION/'image-inspect.json').read_text())[0]['Id']
    report={'version':VERSION,'commit':COMMIT,'verified_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'protected_containers_unchanged':True,'public':[]}
    for name,old in baseline['containers'].items():
        info=json.loads(subprocess.check_output(['docker','inspect',name]))[0]
        assert info['Id']==old['id'] and info['State']['StartedAt']==old['started_at']
    task_ids=[old['id'] for old in baseline['tasks']]
    assert all(re.fullmatch(r'[a-zA-Z0-9_-]+',value) for value in task_ids)
    condition=','.join("'"+value+"'" for value in task_ids) or "''"
    current={t['id']:t for t in json.loads(sql("SELECT coalesce(json_agg(json_build_object('id',id,'state',state,'settlement_state',settlement_state,'snapshot_md5',md5(snapshot::text))),'[]') FROM media_tasks WHERE id IN ("+condition+")"))}
    for old in baseline['tasks']:
        assert old['id'] in current and old['snapshot_md5']==current[old['id']]['snapshot_md5']
    report['existing_task_snapshots_unchanged']=len(baseline['tasks'])
    for origin in ['https://code.aicodeme.xyz','https://code.aicodeme.cn','https://hkcode.aicodeme.xyz']:
        health,_=fetch(origin+'/health')
        _,settings=fetch(origin+'/api/v1/settings/public')
        assert json.loads(settings)['data']['version'].lstrip('v')==VERSION.lstrip('v')
        docs,document=fetch(origin+'/docs/imagevideo#video')
        assert docs==200 and b'app.mjs' in document
        _,docs_script=fetch(origin+'/docs/app.mjs')
        assert b'data-files' in docs_script and b'multiple' in docs_script
        _,html=fetch(origin+'/')
        css_paths=re.findall(rb'href="(/assets/[^" ]+\.css)"',html)
        css=b''.join(fetch(origin+path.decode())[1] for path in css_paths)
        assert b'.modal-content-workspace' in css
        report['public'].append({'origin':origin,'health_http':health,'version':VERSION,'docs_http':docs,'workspace_css':True})
    key=sql("SELECT value FROM settings WHERE key='admin_api_key'")
    task_id='mt_47517d24-04a1-4359-9b5e-8dfb74866ffa'
    headers={'x-api-key':key}
    _,raw=fetch('http://127.0.0.1:8081/api/v1/admin/media/tasks/'+task_id,headers)
    result=json.loads(raw)['data']['record']['task']
    assert result['status']=='completed'
    assert sql("SELECT md5(snapshot::text) FROM media_tasks WHERE id='"+task_id+"'")=='a57f035d7979eb8a0d10d8d81a271e0b'
    _,access=fetch('http://127.0.0.1:8081/api/v1/admin/media/tasks/'+task_id+'/artifacts/'+result['data'][0]['key']+'/access',headers,'POST')
    url=json.loads(access)['data']['url']
    status,body=fetch('https://code.aicodeme.xyz'+url,{'Range':'bytes=0-31'})
    assert status==206 and len(body)==32 and b'ftyp' in body
    report['existing_video']={'task_id':task_id,'range_http':status,'range_bytes':len(body),'snapshot_unchanged':True}
    report['app_digest']=manifest['digest'];report['docs_digest']=manifest.get('docs_digest')
    (ROOT/'after.json').write_text(json.dumps(report,ensure_ascii=False,indent=2)+'\n')
    print(json.dumps(report,ensure_ascii=False))
except Exception as error:
    print(json.dumps({'verification_failed':type(error).__name__}))
    raise SystemExit(1) from None
