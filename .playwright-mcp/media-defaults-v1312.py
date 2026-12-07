import copy
import datetime
import json
import os
from pathlib import Path
import subprocess
import urllib.request
import uuid

os.umask(0o077)
def sql(query):
    result=subprocess.run(['docker','exec','-i','sub2api-postgres','psql','-XqAt','-v','ON_ERROR_STOP=1','-U','sub2api','-d','sub2api'],input=query,text=True,capture_output=True,check=True)
    return result.stdout.strip()

try:
    with urllib.request.urlopen('http://127.0.0.1:8081/api/v1/settings/public',timeout=20) as response:
        assert json.load(response)['data']['version'].lstrip('v')=='1.3.12'
    query="SELECT coalesce(json_agg(json_build_object('id',id,'concurrency',concurrency,'extra',extra) ORDER BY id),'[]') FROM accounts WHERE platform='imagevideo' AND deleted_at IS NULL"
    before=json.loads(sql(query))
    after=copy.deepcopy(before)
    changed_models=0
    for row in after:
        row['concurrency']=100
        for model in (row['extra'] or {}).get('media_models',[]):
            changed_models+=1
            model['limits']=dict(model.get('limits') or {},max_concurrent_tasks=100)
            model['delivery']=dict(model.get('delivery') or {},poll_seconds=10)
    destination=Path('/root/sub2api-ops/verification/media-ui-v1312/defaults-change.json')
    assert not destination.exists()
    destination.write_text(json.dumps({'before':before,'after':after,'at':datetime.datetime.now(datetime.timezone.utc).isoformat()},ensure_ascii=False))
    tag='q'+uuid.uuid4().hex
    def literal(obj):
        raw=json.dumps(obj,ensure_ascii=False)
        assert '$'+tag+'$' not in raw
        return '$'+tag+'$'+raw+'$'+tag+'$::jsonb'
    statements=["BEGIN; SET LOCAL lock_timeout='3s'; SET LOCAL statement_timeout='30s'; SELECT pg_advisory_xact_lock(hashtextextended('media-config',0));"]
    for old,new in zip(before,after):
        statements.append("DO $block$ DECLARE changed int; BEGIN UPDATE accounts SET concurrency=100,extra="+literal(new['extra'])+" WHERE id="+str(old['id'])+" AND concurrency="+str(old['concurrency'])+" AND extra IS NOT DISTINCT FROM "+literal(old['extra'])+"; GET DIAGNOSTICS changed=ROW_COUNT; IF changed<>1 THEN RAISE EXCEPTION 'media defaults changed concurrently'; END IF; END $block$;")
    statements.append('COMMIT;')
    sql('\n'.join(statements))
    assert json.loads(sql(query))==after
    print(json.dumps({'defaults_updated':True,'accounts':len(after),'models':changed_models,'concurrency':100,'poll_seconds':10}))
except Exception as error:
    print(json.dumps({'defaults_update_failed':type(error).__name__}))
    raise SystemExit(1) from None
