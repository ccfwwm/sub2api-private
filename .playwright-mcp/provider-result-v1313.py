import json, re, subprocess, urllib.request
from pathlib import Path

ROOT=Path('/root/sub2api-ops/verification/media-ui-v1313')
try:
    report=json.loads((ROOT/'provider-test.json').read_text())
    if not report.get('test_id'):
        print(json.dumps(report,ensure_ascii=False));raise SystemExit(0)
    key=subprocess.check_output(['docker','exec','sub2api-postgres','psql','-XqAt','-U','sub2api','-d','sub2api','-c',"SELECT value FROM settings WHERE key='admin_api_key'"],text=True).strip()
    request=urllib.request.Request('http://127.0.0.1:8081/api/v1/admin/accounts/'+str(report['account_id'])+'/tests/'+report['test_id'],headers={'x-api-key':key})
    with urllib.request.urlopen(request,timeout=30) as response:
        result=json.load(response)['data']
    assert result['model']==report['public_model'] and result.get('upstream_model')==report['upstream_model']
    report.update(status=result['status'],completed_at=result.get('completed_at'),artifact_count=len(result.get('artifacts') or []),upstream_task_id=result.get('upstream_task_id'),upstream_status=result.get('upstream_status'),config_changed=result.get('config_changed',False))
    if result.get('error'):
        report['error_kind']='upstream_http_'+re.search(r'HTTP (\d+)',result['error']).group(1) if re.search(r'HTTP (\d+)',result['error']) else 'generation_failed'
        report['provider_error_contains_unsupported_model']=bool(re.search(r'不支持.*模型|unsupported.*model|model.*not.*found',result['error'],re.I))
    if result['status']=='completed' and result.get('artifacts'):
        artifact=result['artifacts'][0]
        path=artifact.get('content_url') or '/api/v1/admin/accounts/'+str(report['account_id'])+'/tests/'+report['test_id']+'/artifacts/'+artifact['key']
        request=urllib.request.Request('http://127.0.0.1:8081'+path,headers={'x-api-key':key,'Range':'bytes=0-31'})
        with urllib.request.urlopen(request,timeout=40) as response:
            header=response.read(32)
            report['artifact_http']=response.status;report['artifact_header_valid']=b'ftyp' in header
    (ROOT/'provider-test.json').write_text(json.dumps(report,ensure_ascii=False,indent=2)+'\n')
    print(json.dumps(report,ensure_ascii=False))
except Exception as error:
    print(json.dumps({'provider_result_failed':type(error).__name__}));raise SystemExit(1) from None

