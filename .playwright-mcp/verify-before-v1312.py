import datetime
import json
from pathlib import Path
import subprocess
import urllib.request

def sql(query):
    return subprocess.check_output(['docker','exec','sub2api-postgres','psql','-XqAt','-U','sub2api','-d','sub2api','-c',query],text=True).strip()

def fetch(path, headers=None, method='GET'):
    request=urllib.request.Request(path,headers=headers or {},method=method)
    with urllib.request.urlopen(request,timeout=40) as response:
        return response.status,response.read()

try:
    root=Path('/root/sub2api-ops/verification/media-ui-v1312')
    root.mkdir(parents=True,exist_ok=True,mode=0o700)
    key=sql("SELECT value FROM settings WHERE key='admin_api_key'")
    headers={'x-api-key':key}
    task_id='mt_47517d24-04a1-4359-9b5e-8dfb74866ffa'
    status,raw=fetch('http://127.0.0.1:8081/api/v1/admin/media/tasks/'+task_id,headers)
    result=json.loads(raw)['data']['record']['task']
    assert result['status']=='completed'
    artifact=result['data'][0]
    _,access=fetch('http://127.0.0.1:8081/api/v1/admin/media/tasks/'+task_id+'/artifacts/'+artifact['key']+'/access',headers,'POST')
    url=json.loads(access)['data']['url']
    ranged,body=fetch('https://code.aicodeme.xyz'+url,{'Range':'bytes=0-31'})
    assert ranged==206 and len(body)==32 and b'ftyp' in body
    snapshot=sql("SELECT md5(snapshot::text) FROM media_tasks WHERE id='"+task_id+"'")
    report={'version':'v1.3.12','status':'recorded','acceptance_state':'pre-release-read-only-verified-no-new-generation',
      'verified_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'new_paid_submissions':0,'credentials_recorded':False,
      'environment':'Production v1.3.11 existing completed video and public authenticated artifact verified read-only. New template CRUD, mapped-model wire requests, uploads and UI are validated with isolated PostgreSQL, mock providers and browser fixtures. This does not claim a new provider generation.',
      'cases':[{'label':'existing-completed-video-and-public-artifact','verification':'real_connection','status':'completed','http':status,'task_id':task_id,'artifact_range_http':ranged,'artifact_range_bytes':len(body),'snapshot_md5':snapshot}]}
    baseline={'checked_at':report['verified_at'],'containers':{},'tasks':json.loads(sql("SELECT coalesce(json_agg(json_build_object('id',id,'state',state,'settlement_state',settlement_state,'snapshot_md5',md5(snapshot::text))),'[]') FROM media_tasks WHERE settlement_state IN ('held','pending_usage','manual_review')"))}
    for name in ['sub2api-postgres','sub2api-redis']:
        info=json.loads(subprocess.check_output(['docker','inspect',name]))[0]
        baseline['containers'][name]={'id':info['Id'],'started_at':info['State']['StartedAt']}
    (root/'before.json').write_text(json.dumps(baseline,indent=2))
    (root/'channel-verification.json').write_text(json.dumps(report,ensure_ascii=False,indent=2)+'\n')
    print(json.dumps(report,ensure_ascii=False))
except Exception as error:
    print(json.dumps({'verification_failed':type(error).__name__}))
    raise SystemExit(1) from None
