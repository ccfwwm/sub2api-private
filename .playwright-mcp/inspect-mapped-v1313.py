import json, subprocess, urllib.parse, urllib.request

def sql(query):
    return subprocess.check_output(['docker','exec','sub2api-postgres','psql','-XqAt','-U','sub2api','-d','sub2api','-c',query],text=True).strip()

try:
    rows=json.loads(sql("SELECT coalesce(json_agg(json_build_object('id',id,'name',name,'credentials',credentials,'extra',extra)),'[]') FROM accounts WHERE deleted_at IS NULL AND platform='imagevideo' AND lower(name) LIKE '%sunlai%'") )
    for row in rows:
        caps=[c for c in row['extra'].get('media_models',[]) if 'sd-2.5' in c.get('model','').lower()]
        if not caps: continue
        credentials=row['credentials']
        report={'account_id':row['id'],'host':urllib.parse.urlparse(credentials.get('base_url','')).hostname,'models':[]}
        for cap in caps:
            report['models'].append({'public_model':cap.get('model'),'upstream_model':cap.get('upstream_model'),'legacy_mapping':credentials.get('model_mapping',{}).get(cap.get('model')),'template_ref':cap.get('template_ref'),'enabled':cap.get('enabled'),'duration':cap.get('duration')})
        request=urllib.request.Request(credentials['base_url'].rstrip('/')+'/v1/models',headers={'Authorization':'Bearer '+credentials['api_key']})
        try:
            with urllib.request.urlopen(request,timeout=25) as response:
                catalog=json.load(response)
                ids=[str(m.get('id','')) for m in catalog.get('data',[]) if isinstance(m,dict)]
                report['catalog_http']=response.status
                report['related_catalog_models']=[m for m in ids if 'sd2.5' in m.lower() or 'sd-2.5' in m.lower()]
                report['mapped_present']={c['model']:c.get('upstream_model') in ids for c in caps}
        except Exception as error:
            report['catalog_error']=type(error).__name__
        print(json.dumps(report,ensure_ascii=False))
except Exception as error:
    print(json.dumps({'inspection_failed':type(error).__name__}))
    raise SystemExit(1) from None
