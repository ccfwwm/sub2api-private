import datetime, json, re, subprocess, urllib.error, urllib.request
from pathlib import Path

ROOT=Path('/root/sub2api-ops/verification/media-ui-v1313')
RECEIPT=ROOT/'provider-test.json'
ACCOUNT=2142
MODEL='sd-2.5-满血全参数-720p'

def sql(query):
    return subprocess.check_output(['docker','exec','sub2api-postgres','psql','-XqAt','-U','sub2api','-d','sub2api','-c',query],text=True).strip()

def request(path,headers,body=None):
    return urllib.request.urlopen(urllib.request.Request('http://127.0.0.1:8081/api/v1/admin/accounts/'+str(ACCOUNT)+path,headers=headers,data=body),timeout=25)

def save(report):
    RECEIPT.write_text(json.dumps(report,ensure_ascii=False,indent=2)+'\n')

try:
    if RECEIPT.exists():
        print(json.dumps({'submission_skipped':'receipt_already_exists'}));raise SystemExit(0)
    with urllib.request.urlopen('http://127.0.0.1:8081/api/v1/settings/public',timeout=10) as response:
        assert json.load(response)['data']['version'].lstrip('v')=='1.3.13'
    row=json.loads(sql("SELECT json_build_object('extra',extra,'credentials',credentials) FROM accounts WHERE id=2142 AND deleted_at IS NULL AND platform='imagevideo'"))
    cap=next(c for c in row['extra']['media_models'] if c['model']==MODEL)
    assert cap.get('enabled') and cap.get('upstream_model') and 'video' in cap['operations']
    headers={'x-api-key':sql("SELECT value FROM settings WHERE key='admin_api_key'"),'Content-Type':'application/json'}
    try:
        with request('/tests/latest',headers) as response:
            latest=json.load(response)['data']
            if latest['status'] in ['submitting','in_progress']:
                print(json.dumps({'submission_skipped':'existing_test_running','test_id':latest['test_id']}));raise SystemExit(0)
    except urllib.error.HTTPError as error:
        if error.code!=404:raise
    report={'version':'v1.3.13','account_id':ACCOUNT,'public_model':MODEL,'upstream_model':cap['upstream_model'],'submitted_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'submission_attempts':1,'status':'acceptance_unknown','test_kind':'minimal','automatic_resubmission':False,'credentials_recorded':False}
    save(report)
    payload=json.dumps({'model_id':MODEL,'test_kind':'minimal','operation':'video','prompt':'A fixed camera watching a blue ball slowly roll across a plain white floor.'},ensure_ascii=False).encode()
    with request('/test',headers,payload) as response:
        for line in response:
            if not line.startswith(b'data:'):continue
            event=json.loads(line[5:])
            if event.get('type')=='test_start':
                data=event.get('data',{})
                assert data.get('public_model')==MODEL and data.get('upstream_model')==cap['upstream_model']
                report.update(test_id=data['test_id'],status='submitted',mapping_sse_verified=True)
                save(report);break
            if event.get('type')=='error':
                report.update(status='rejected_before_acceptance',error_kind='application_or_provider_rejected')
                save(report);break
    print(json.dumps(report,ensure_ascii=False))
except Exception as error:
    print(json.dumps({'provider_submit_failed':type(error).__name__,'automatic_resubmission':False}))
    raise SystemExit(1) from None
