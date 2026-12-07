#!/usr/bin/env python3
"""Finite, conservative live CPU-affinity experiment; never restarts containers.

Run as root on Rakserver. Only docker update --cpuset-cpus changes runtime
resources. Memory policy, quotas, application settings and nginx stay unchanged.
All output is root-only and excludes credentials, prompts and error bodies.
"""
from __future__ import annotations

import argparse
import contextlib
import datetime as dt
import hashlib
import json
import os
from pathlib import Path
import signal
import subprocess
import time
from urllib.request import urlopen

CONTAINERS = ('sub2api', 'sub2api-postgres', 'sub2api-redis')
SERVICES = ('sub2api', 'postgres', 'redis')
STATE = Path('/root/sub2api-ops/state')
PRODUCTION = Path('/root/sub2api-deploy')
INTERVAL = 60
OBSERVE_SECONDS = 86400
SETTLE_SECONDS = 300
TERMINAL = {'kept', 'rolled_back', 'rollback_needs_inspection', 'preflight_failed'}


def utc():
    return dt.datetime.now(dt.timezone.utc).isoformat()


def command(args, *, stdin=None, timeout=30):
    result = subprocess.run(args, input=stdin, text=True, capture_output=True, timeout=timeout)
    if result.returncode:
        # Docker/config/SQL stderr can contain private values. Keep it off logs.
        raise RuntimeError(f'{Path(args[0]).name} failed (exit {result.returncode})')
    return result.stdout


def save(path, value):
    temporary = path.with_suffix(path.suffix + '.tmp')
    with temporary.open('w', encoding='utf-8') as f:
        json.dump(value, f, ensure_ascii=False, indent=2)
        f.write('\n')
        f.flush()
        os.fsync(f.fileno())
    os.chmod(temporary, 0o600)
    temporary.replace(path)


def read(path):
    return json.loads(path.read_text(encoding='utf-8'))


def cpus(text):
    result = set()
    for part in text.strip().split(','):
        if not part:
            continue
        bounds = part.split('-')
        result.update(range(int(bounds[0]), int(bounds[-1]) + 1))
    return result


def sql(query):
    output = command(['docker', 'exec', '-i', '-e',
                      'PGOPTIONS=-c default_transaction_read_only=on -c statement_timeout=20000 -c lock_timeout=2000',
                      'sub2api-postgres', 'psql', '-X', '-U', 'sub2api', '-d', 'sub2api',
                      '-Atq', '-v', 'ON_ERROR_STOP=1'], stdin=query, timeout=25)
    return json.loads(output)


def inventory(names=CONTAINERS):
    # Filter at the Docker CLI boundary: do not fetch environment/health logs.
    fmt = ('{"Id":{{json .Id}},"Name":{{json .Name}},"Image":{{json .Image}},'
           '"RestartCount":{{.RestartCount}},"State":{'
           '"Pid":{{.State.Pid}},"StartedAt":{{json .State.StartedAt}},'
           '"Status":{{json .State.Status}},"OOMKilled":{{.State.OOMKilled}},'
           '"Health":{"Status":{{if .State.Health}}{{json .State.Health.Status}}{{else}}null{{end}}}},'
           '"HostConfig":{"CpusetCpus":{{json .HostConfig.CpusetCpus}},'
           '"CpusetMems":{{json .HostConfig.CpusetMems}},"CpuQuota":{{.HostConfig.CpuQuota}},'
           '"NanoCpus":{{.HostConfig.NanoCpus}},"Memory":{{.HostConfig.Memory}}}}')
    objects = [json.loads(line) for line in command(['docker','inspect','--format',fmt,*names]).splitlines()]
    rows = []
    for obj in objects:
        host, state = obj['HostConfig'], obj['State']
        pid = state['Pid']
        status = dict(line.split(':', 1) for line in Path(f'/proc/{pid}/status').read_text().splitlines() if ':' in line)
        group = Path('/sys/fs/cgroup') / Path(f'/proc/{pid}/cgroup').read_text().strip().split('::', 1)[1].lstrip('/')
        rows.append({'name': obj['Name'].lstrip('/'), 'id': obj['Id'], 'pid': pid,
                     'image': obj['Image'], 'started_at': state['StartedAt'],
                     'status': state['Status'], 'health': state.get('Health', {}).get('Status'),
                     'restarts': obj['RestartCount'], 'oom': state['OOMKilled'],
                     'cpus': host['CpusetCpus'], 'mems': host['CpusetMems'],
                     'quota': host['CpuQuota'], 'nano_cpus': host['NanoCpus'],
                     'memory_limit': host['Memory'], 'effective_cpus': status['Cpus_allowed_list'].strip(),
                     'effective_mems': status['Mems_allowed_list'].strip(), 'cgroup': str(group)})
    return rows


def fingerprint():
    files = [PRODUCTION / 'docker-compose.yml', PRODUCTION / 'docker-compose.override.yml',
             STATE / 'active.json', STATE / 'capacity-compose.yml', PRODUCTION / 'data/config.yaml']
    hashes = {str(p): hashlib.sha256(p.read_bytes()).hexdigest() if p.exists() else None for p in files}
    mapping = sql("SELECT COALESCE(json_agg(json_build_array(id,proxy_id) ORDER BY id),'[]') FROM accounts;")
    hashes['account_proxy_mapping'] = hashlib.sha256(json.dumps(mapping).encode()).hexdigest()
    return hashes


@contextlib.contextmanager
def operations_lock():
    import fcntl
    with contextlib.ExitStack() as stack:
        for name in ('operations.lock', 'deployment.lock'):
            lock = stack.enter_context((STATE / name).open('a'))
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        yield


def compose(candidate):
    args = ['docker', 'compose', '--project-name', 'sub2api-deploy', '--project-directory', str(PRODUCTION),
            '--env-file', str(PRODUCTION / '.env'), '-f', str(PRODUCTION / 'docker-compose.yml')]
    if (PRODUCTION / 'docker-compose.override.yml').exists():
        args += ['-f', str(PRODUCTION / 'docker-compose.override.yml')]
    args += ['-f', str(STATE / 'active.json'), '-f', str(candidate)]
    return args


def metrics(start, end):
    # Inputs are internally generated numeric epoch timestamps, never SQL text.
    start, end = float(start), float(end)
    bounds = f"created_at >= to_timestamp({start}) AND created_at < to_timestamp({end})"
    usage_bounds = f"ul.created_at >= to_timestamp({start}) AND ul.created_at < to_timestamp({end})"
    # Snapshot account->proxy mapping is used for success rows (usage_logs has no
    # historical proxy column). The whole experiment is invalidated if it changes.
    query = f"""
    WITH e AS MATERIALIZED (
      SELECT DISTINCT ON (COALESCE(NULLIF(request_id,''),'error:'||id::text))
        COALESCE(NULLIF(request_id,''),'error:'||id::text) AS rid,
        COALESCE(inbound_endpoint,request_path,'') AS path, model,
        COALESCE(upstream_endpoint,'') AS endpoint, account_id, created_at,
        status_code >= 400 AS failed,
        CASE WHEN jsonb_typeof(upstream_errors)='array' THEN jsonb_array_length(upstream_errors) ELSE 0 END AS events
      FROM ops_error_logs WHERE {bounds} AND stream=true AND NOT COALESCE(is_business_limited,false)
        AND NOT COALESCE(is_count_tokens,false)
      ORDER BY COALESCE(NULLIF(request_id,''),'error:'||id::text), (status_code >= 400) DESC, created_at DESC
    ), u AS MATERIALIZED (
      SELECT ul.*, COALESCE(NULLIF(ul.request_id,''),'usage:'||ul.id::text) AS rid,
        COALESCE(ul.inbound_endpoint,'') AS path, COALESCE(ul.upstream_endpoint,'') AS endpoint,
        a.proxy_id
      FROM usage_logs ul LEFT JOIN accounts a ON a.id=ul.account_id
      WHERE {usage_bounds} AND ul.actual_cost > 0 AND ul.stream=true
        AND NOT EXISTS (SELECT 1 FROM e WHERE e.rid=ul.request_id AND e.failed)
    ), latency AS (
      SELECT 'latency' AS kind, b.bucket,
        jsonb_build_array(path,model,endpoint,account_id,proxy_id,
          COALESCE(reasoning_effort,''),COALESCE(service_tier,''),COALESCE(openai_ws_mode,false)) AS dimensions,
        COUNT(*) AS requests, COUNT(first_token_ms) AS samples,
        percentile_cont(.50) WITHIN GROUP (ORDER BY first_token_ms) AS p50,
        percentile_cont(.95) WITHIN GROUP (ORDER BY first_token_ms) AS p95,
        percentile_cont(.99) WITHIN GROUP (ORDER BY first_token_ms) AS p99,
        percentile_cont(.50) WITHIN GROUP (ORDER BY input_tokens) AS input_p50,
        AVG(cache_read_tokens::float / GREATEST(input_tokens+cache_read_tokens,1)) AS cache_fraction,
        0::bigint AS failures, 0::bigint AS logged_attempt_events, 0::bigint AS logged_recovered
      FROM u CROSS JOIN LATERAL (VALUES (-1),(floor(extract(epoch FROM (created_at-to_timestamp({start})))/21600)::int)) b(bucket)
      GROUP BY b.bucket,dimensions
    ), outcomes AS (
      SELECT DISTINCT ON (rid) rid,path,model,endpoint,account_id,created_at,false AS failed,
        0 AS events,false AS recovered FROM u
      UNION ALL
      SELECT rid,path,model,endpoint,account_id,created_at,failed,events,NOT failed FROM e
      WHERE failed OR NOT EXISTS (SELECT 1 FROM u WHERE u.rid=e.rid)
    ), outcome_groups AS (
      SELECT 'outcomes' AS kind,b.bucket,
        jsonb_build_array(o.path,o.model,o.endpoint,o.account_id,a.proxy_id) AS dimensions,
        COUNT(*) AS requests,0::bigint AS samples,
        NULL::float AS p50,NULL::float AS p95,NULL::float AS p99,
        NULL::float AS input_p50,NULL::float AS cache_fraction,
        COUNT(*) FILTER (WHERE o.failed) AS failures,
        SUM(COALESCE(e.events,o.events)) AS logged_attempt_events,
        COUNT(*) FILTER (WHERE COALESCE(e.events,0)>0 AND NOT o.failed OR o.recovered) AS logged_recovered
      FROM outcomes o LEFT JOIN accounts a ON a.id=o.account_id LEFT JOIN e ON e.rid=o.rid
      CROSS JOIN LATERAL (VALUES (-1),(floor(extract(epoch FROM (o.created_at-to_timestamp({start})))/21600)::int)) b(bucket)
      GROUP BY b.bucket,dimensions
    ) SELECT COALESCE(json_agg(t),'[]') FROM (SELECT * FROM latency UNION ALL SELECT * FROM outcome_groups) t;
    """
    return {'start': start, 'end': end, 'rows': sql(query),
            'limitations': ['observational comparison, not randomized',
              'success proxy attribution uses frozen account mapping; historical changes before baseline are unknown',
              'failure rate is for logged non-business-limited inference outcomes, not all ingress traffic',
              'attempt counts are recorded failed-attempt events, not complete retry counts',
              'request IDs deduplicate error rows; websocket multi-turn IDs may undercount outcomes']}


def pressure(text):
    return {row.split()[0]: {k: float(v) for k,v in (part.split('=') for part in row.split()[1:])}
            for row in text.splitlines() if row.strip()}


def cpu_ticks():
    result = {}
    for row in Path('/proc/stat').read_text().splitlines():
        parts = row.split()
        if parts[0].startswith('cpu') and parts[0][3:].isdigit():
            values = list(map(int, parts[1:9]))  # guest times already included in user/nice
            result[int(parts[0][3:])] = [sum(values), values[3]+values[4]]
    return result


def sample(previous=None):
    now = time.time()
    nodes = {n: sorted(cpus(Path(f'/sys/devices/system/node/node{n}/cpulist').read_text())) for n in (0,1)}
    ticks = cpu_ticks()
    busy = {}
    if previous:
        for n, ids in nodes.items():
            total = sum(ticks[c][0]-previous['ticks'][c][0] for c in ids)
            idle = sum(ticks[c][1]-previous['ticks'][c][1] for c in ids)
            busy[str(n)] = round(100*(total-idle)/total,3) if total>0 else None
    objects = inventory()
    for obj in objects:
        obj['cpu_pressure'] = pressure(Path(obj['cgroup'],'cpu.pressure').read_text())
        obj['memory_current'] = int(Path(obj['cgroup'],'memory.current').read_text())
        obj['memory_events'] = dict(line.split() for line in Path(obj['cgroup'],'memory.events').read_text().splitlines())
    healthy = False
    started = time.monotonic()
    try:
        with urlopen('http://127.0.0.1:8081/health',timeout=5) as response:
            healthy = response.status==200
    except OSError:
        pass
    health_ms=(time.monotonic()-started)*1000
    pg = sql("""SELECT json_build_object('connections',COUNT(*),
        'active',COUNT(*) FILTER (WHERE state='active'),
        'active_waiting',COUNT(*) FILTER (WHERE state='active' AND wait_event IS NOT NULL),
        'lock_waiting',COUNT(*) FILTER (WHERE state='active' AND wait_event_type='Lock'),
        'io_waiting',COUNT(*) FILTER (WHERE state='active' AND wait_event_type='IO'),
        'slow_active',COUNT(*) FILTER (WHERE state='active' AND query_start<now()-interval '1 second'))
        FROM pg_stat_activity WHERE pid<>pg_backend_pid();""")
    return {'timestamp':now,'utc':utc(),'ticks':ticks,'node_busy_pct':busy,
            'host_cpu_pressure':pressure(Path('/proc/pressure/cpu').read_text()),
            'host_memory_pressure':pressure(Path('/proc/pressure/memory').read_text()),
            'host_io_pressure':pressure(Path('/proc/pressure/io').read_text()),
            'containers':objects,'healthy':healthy,'health_ms':health_ms,
            'postgres':pg}


def append_sample(directory, phase, row):
    with (directory/'samples.jsonl').open('a',encoding='utf-8') as f:
        f.write(json.dumps({'phase':phase,**{k:v for k,v in row.items() if k!='ticks'}})+'\n')


def verify(expected, target):
    actual = inventory()
    before = {row['name']:row for row in expected}
    for row in actual:
        old = before[row['name']]
        for key in ('id','pid','image','started_at','restarts','quota','nano_cpus','memory_limit','mems'):
            if row[key]!=old[key]:
                raise RuntimeError(f'container drift: {row["name"]}/{key}')
        if row['status']!='running' or row['health']=='unhealthy' or row['oom']:
            raise RuntimeError('container unhealthy')
        if target is not None and cpus(row['cpus'])!=cpus(target):
            raise RuntimeError('CPU affinity changed externally')
        if target is None and row['cpus']!=old['cpus']:
            raise RuntimeError('CPU affinity changed before apply')
        if target is not None:
            # Check every existing task, not only container PID 1.
            procs = Path(row['cgroup'],'cgroup.procs').read_text().split()
            for pid in procs:
                for task in Path('/proc',pid,'task').glob('*/status'):
                    try:
                        values = dict(line.split(':',1) for line in task.read_text().splitlines() if ':' in line)
                        if not cpus(values['Cpus_allowed_list']) <= cpus(target):
                            raise RuntimeError('task outside target CPUs')
                    except FileNotFoundError:
                        continue
    return actual


def rollback(directory, reason, *, explicit=False):
    manifest = read(directory/'manifest.json')
    if manifest.get('status') in TERMINAL and not (explicit and manifest['status']=='kept'):
        return manifest
    problems = []
    overlay=STATE/'capacity-compose.yml'
    candidate=directory/'candidate-compose.json'
    if explicit and manifest.get('persistent_overlay'):
        with operations_lock():
            if overlay.exists() and overlay.read_bytes()==candidate.read_bytes():
                overlay.unlink()
            elif overlay.exists():
                problems.append('persistent overlay changed externally; left untouched')
    # Only undo our runtime setting on the exact original containers. Do not
    # overwrite a new deployment or a later operator's affinity setting.
    final_state=[]
    for old in manifest['original']:
        try:
            row = inventory((old['name'],))[0]
        except Exception as exc:
            problems.append(old['name']+': inspect unavailable; '+type(exc).__name__)
            continue
        if row['id']!=old['id'] or cpus(row['cpus'])!=cpus(manifest['target_cpus']):
            if row['id']==old['id'] and row['cpus']==old['cpus']:
                continue
            problems.append(old['name']+': identity/affinity changed; left untouched')
            continue
        restore = old['cpus'] or old['effective_cpus']
        try:
            command(['docker','update','--cpuset-cpus',restore,old['id']])
            restored=inventory((old['name'],))[0]
            if restored['id']!=old['id'] or cpus(restored['effective_cpus'])!=cpus(restore):
                raise RuntimeError('restored CPU mask verification failed')
            final_state.append(restored)
        except Exception as exc:
            problems.append(old['name']+': '+type(exc).__name__)
    manifest.update(status='rollback_needs_inspection' if problems else 'rolled_back',
                    finished_at=utc(),reason=reason,rollback_problems=problems)
    save(directory/'manifest.json',manifest)
    save(directory/'final-state.json',final_state)
    return manifest


def evaluate(before, after, samples):
    reasons=[]
    if after['end']-after['start']<OBSERVE_SECONDS:
        reasons.append('less than 24 hours of request observation')
    rows=[s for s in samples if s.get('phase')=='observing']
    times=sorted(s['timestamp'] for s in rows)
    if len(times)<OBSERVE_SECONDS/INTERVAL*.98 or not times or max([b-a for a,b in zip(times,times[1:])]+[0])>2*INTERVAL+15:
        reasons.append('resource sampling incomplete')
    if any(not s['healthy'] for s in rows):
        reasons.append('application health probe failure')
    if any(s['node_busy_pct'].get('1',0)>85 and max(c['cpu_pressure']['some']['avg60'] for c in s['containers'])>5 for s in rows):
        reasons.append('node 1 saturation with CPU waiting')
    def index(data,kind,bucket):
        return {json.dumps(r['dimensions']):r for r in data['rows'] if r['kind']==kind and r['bucket']==bucket}
    comparisons=[]
    for key,b in index(before,'latency',-1).items():
        a=index(after,'latency',-1).get(key)
        if not a or min(a['samples'],b['samples'])<100 or not b['p50'] or not b['p95']:
            continue
        # Input length and prompt caching are strong TTFT confounders.
        if abs(a['input_p50']-b['input_p50'])>max(b['input_p50']*.25,128) or abs(a['cache_fraction']-b['cache_fraction'])>.15:
            continue
        quarter_gains=[]
        for q in range(4):
            qb,qa=index(before,'latency',q).get(key),index(after,'latency',q).get(key)
            if qb and qa and min(qb['samples'],qa['samples'])>=20 and qb['p50'] and qb['p95']:
                quarter_gains.append(qa['p50']<qb['p50'] and qa['p95']<qb['p95'])
        comparisons.append({'dimensions':a['dimensions'],'before':b,'after':a,
                            'weight':min(a['samples'],b['samples']),
                            'p50_gain':1-a['p50']/b['p50'],'p95_gain':1-a['p95']/b['p95'],
                            'improved_quarters':sum(quarter_gains),'comparable_quarters':len(quarter_gains)})
    total_before=sum(r['samples'] for r in index(before,'latency',-1).values())
    total_after=sum(r['samples'] for r in index(after,'latency',-1).values())
    coverage=min(sum(c['before']['samples'] for c in comparisons)/max(total_before,1),
                 sum(c['after']['samples'] for c in comparisons)/max(total_after,1))
    weight=sum(c['weight'] for c in comparisons)
    gains={metric:sum(c[metric]*c['weight'] for c in comparisons)/max(weight,1) for metric in ('p50_gain','p95_gain')}
    if coverage<.70 or weight<500:
        reasons.append('matched request coverage <70% or matched samples <500')
    if min(gains.values())<.05:
        reasons.append('matched weighted P50/P95 improvements both must reach 5%')
    if any(c['p50_gain']<-.05 or c['p95_gain']<-.05 or c['improved_quarters']<3 for c in comparisons):
        reasons.append('eligible group regressed >5% or did not improve in 3 six-hour quarters')
    def rate(rows):
        n=sum(r['requests'] for r in rows)
        return sum(r['failures'] for r in rows)/n if n else None
    before_out=index(before,'outcomes',-1)
    after_out=index(after,'outcomes',-1)
    error_rates={'before':rate(before_out.values()),'after':rate(after_out.values())}
    if error_rates['before'] is None or error_rates['after'] is None or error_rates['after']>error_rates['before']:
        reasons.append('logged inference failure rate increased or unavailable')
    for key,b in before_out.items():
        a=after_out.get(key)
        if a and min(a['requests'],b['requests'])>=100 and rate([a])>rate([b]):
            reasons.append('matched outcome group failure rate increased')
            break
    return {'keep':not reasons,'reasons':reasons,'matched_coverage':coverage,'matched_weight':weight,
            **gains,'logged_failure_rates':error_rates,'comparisons':comparisons}


def capacity_baseline(end):
    path=Path('/root/sub2api-ops/capacity-baseline-v2.jsonl')
    rows=[]
    if path.exists():
        for line in path.open():
            row=json.loads(line)
            timestamp=dt.datetime.fromisoformat(row['timestamp']).timestamp()
            if end-OBSERVE_SECONDS<=timestamp<end:
                rows.append(row)
    def maximum(section,key):
        return max((r.get(section,{}).get(key,0) or 0 for r in rows),default=None)
    return {'source':str(path),'samples':len(rows),'start':end-OBSERVE_SECONDS,'end':end,
            'host_cpu_max_pct':maximum('host','cpu_pct'),
            'host_iowait_max_pct':maximum('host','iowait_pct'),
            'pg_active_waiting_max':maximum('postgres','waiting_queries'),
            'pg_lock_waiting_max':maximum('postgres','lock_waiting_queries'),
            'pg_io_waiting_max':maximum('postgres','io_waiting_queries'),
            'pg_connections_max':maximum('postgres','connections'),
            'probe_failures':sum(r.get('app',{}).get('healthy') is False for r in rows),
            'collection_error_samples':sum(bool(r.get('errors')) for r in rows)}


def finalize(directory,manifest):
    end=manifest['observe_end']
    after=metrics(manifest['observe_start'],end)
    save(directory/'after.json',after)
    samples=[json.loads(line) for line in (directory/'samples.jsonl').read_text().splitlines()]
    decision=evaluate(read(directory/'before.json'),after,samples)
    save(directory/'decision.json',decision)
    if not decision['keep']:
        return rollback(directory,'acceptance criteria not met; see decision.json')
    with operations_lock():
        verify(manifest['original'],manifest['target_cpus'])
        if fingerprint()!=manifest['fingerprint']:
            raise RuntimeError('configuration or account/proxy drift')
        candidate=directory/'candidate-compose.json'
        destination=STATE/'capacity-compose.yml'
        if destination.exists():
            raise RuntimeError('capacity overlay exists; do not overwrite')
        command(compose(candidate)+['config','--quiet'])
        # O_EXCL prevents replacing a concurrent operator's configuration.
        try:
            with destination.open('x',encoding='utf-8') as f:
                f.write(candidate.read_text())
            os.chmod(destination,0o600)
            command(compose(destination)+['config','--quiet'])
            manifest.update(status='kept',finished_at=utc(),persistent_overlay=str(destination),
                            reason='all conservative observation gates passed; no container recreation')
            save(directory/'manifest.json',manifest)
        except Exception:
            if destination.exists() and destination.read_bytes()==candidate.read_bytes():
                destination.unlink()
            raise
        save(directory/'final-state.json',inventory())
        return manifest


def execute(directory):
    path=directory/'manifest.json'
    if path.exists():
        # Starting an interrupted worker never silently begins a second trial.
        return rollback(directory,'worker restarted/interrupted')
    os.umask(0o077)
    directory.mkdir(parents=True,exist_ok=False,mode=0o700)
    manifest={'status':'preflight','created_at':utc(),'directory':str(directory)}
    try:
        node=Path('/sys/devices/system/node/node1/cpulist').read_text().strip()
        node_mem=Path('/sys/devices/system/node/node1/meminfo').read_text()
        memory_total=next(int(line.split(':',1)[1].split()[0]) for line in node_mem.splitlines() if 'MemTotal:' in line)
        if not node or memory_total<=0:
            raise RuntimeError('target NUMA topology unavailable')
        original=inventory()
        if any(row['cpus'] or row['effective_mems']!='1' for row in original):
            raise RuntimeError('unexpected initial CPU or memory affinity')
        manifest.update(original=original,target_cpus=node,fingerprint=fingerprint(),
                        policy={'duration_seconds':OBSERVE_SECONDS,'settle_seconds':SETTLE_SECONDS,
                          'minimum_improvement':.05,'minimum_matched_coverage':.70,
                          'minimum_matched_samples':500,'minimum_samples_per_group':100,
                          'minimum_improved_six_hour_quarters':3})
        if manifest['fingerprint'][str(STATE/'capacity-compose.yml')] is not None:
            raise RuntimeError('existing capacity overlay requires separate integration')
        save(path,manifest)
        save(directory/'candidate-compose.json',{'services':{service:{'cpuset':node} for service in SERVICES}})
        command(compose(directory/'candidate-compose.json')+['config','--quiet'])
        save(directory/'capacity-before.json',capacity_baseline(time.time()))
        previous=None
        # Capture five minutes of node-specific baseline without changing CPUs.
        for _ in range(6):
            row=sample(previous)
            append_sample(directory,'baseline',row)
            previous=row
            if not row['healthy'] or max(row['node_busy_pct'].values(),default=0)>30:
                raise RuntimeError('not a low-load healthy window')
            if _<5:
                time.sleep(INTERVAL)
        baseline_end=time.time()-60  # allow asynchronous usage/error logs to settle
        save(directory/'before.json',metrics(baseline_end-OBSERVE_SECONDS,baseline_end))
        with operations_lock():
            verify(original,None)
            if fingerprint()!=manifest['fingerprint']:
                raise RuntimeError('configuration changed during baseline')
            manifest.update(status='applying',applied_at=utc())
            save(path,manifest)  # rollback receipt exists before first mutation
            for obj in original:
                command(['docker','update','--cpuset-cpus',node,obj['id']])
            verify(original,node)
        applied=time.time()
        manifest.update(status='observing',observe_start=applied+SETTLE_SECONDS,
                        observe_end=applied+SETTLE_SECONDS+OBSERVE_SECONDS)
        save(path,manifest)
        failures=0
        saturation=0
        counter=0
        while time.time()<manifest['observe_end']:
            tick=time.monotonic()
            row=sample(previous)
            phase='observing' if row['timestamp']>=manifest['observe_start'] else 'settling'
            append_sample(directory,phase,row)
            previous=row
            verify(original,node)
            failures=failures+1 if not row['healthy'] else 0
            saturated=(row['node_busy_pct'].get('1',0)>85 and
                       max(c['cpu_pressure']['some']['avg60'] for c in row['containers'])>5)
            saturation=saturation+1 if saturated else 0
            if failures>=3 or saturation>=5:
                raise RuntimeError('health/sustained CPU-wait guard fired')
            if counter%10==0:
                if fingerprint()!=manifest['fingerprint']:
                    raise RuntimeError('configuration or account/proxy mapping changed')
            if counter%60==0:
                save(directory/'progress.json',{'status':phase,'updated_at':utc(),
                     'observe_start':manifest['observe_start'],'observe_end':manifest['observe_end'],
                     'node_busy_pct':row['node_busy_pct'],'health_ms':row['health_ms']})
            counter+=1
            time.sleep(max(1,INTERVAL-(time.monotonic()-tick)))
        # Flush delay for async logs, outside the observation interval.
        time.sleep(60)
        return finalize(directory,manifest)
    except BaseException as exc:
        if path.exists() and read(path).get('status') in ('applying','observing'):
            result=rollback(directory,type(exc).__name__+': '+str(exc))
        else:
            manifest.update(status='preflight_failed',finished_at=utc(),reason=type(exc).__name__+': '+str(exc))
            save(path,manifest)
            result=manifest
        if isinstance(exc,KeyboardInterrupt):
            raise
        return result


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action',choices=('run','rollback','guard','status'))
    parser.add_argument('--directory',type=Path,required=True)
    args=parser.parse_args()
    os.umask(0o077)
    # Only explicit root experiment directories; never accept arbitrary paths.
    if args.directory.parent.resolve()!=STATE.resolve() or not args.directory.name.startswith('numa-experiment-'):
        parser.error('directory must be /root/sub2api-ops/state/numa-experiment-*')
    signal.signal(signal.SIGTERM,lambda *_: (_ for _ in ()).throw(KeyboardInterrupt()))
    if args.action=='run':
        result=execute(args.directory)
    elif args.action in ('rollback','guard'):
        if not (args.directory/'manifest.json').exists():
            return
        result=rollback(args.directory,'manual rollback' if args.action=='rollback' else 'systemd failure guard',
                        explicit=args.action=='rollback')
    else:
        result=read(args.directory/'manifest.json')
    print(json.dumps(result,ensure_ascii=False))


if __name__=='__main__':
    main()
