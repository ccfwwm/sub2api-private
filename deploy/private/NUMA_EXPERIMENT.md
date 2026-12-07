# Rakserver NUMA experiment

This is a finite, single-host configuration experiment, not a capacity increase.
It never restarts containers, changes memory policy/CPU quota/pools, or modifies
Nginx. It is separate from the existing seven-day capacity collector.

`numa_experiment.py` saves the original three container identities and CPU masks,
configuration hashes, a 24-hour grouped request baseline and the existing host
capacity baseline. After five minutes of low-load node sampling, it applies
`docker update --cpuset-cpus` using the current node 1 CPU list to the three
original containers. Five settling minutes are excluded before a full 24-hour
request observation. Root-only samples run every minute and record node CPU
utilization, host/container PSI, health and PostgreSQL wait counts.

The worker validates every existing container task's CPU mask, detects deployment
or account/proxy mapping changes, and rolls back on interference, unexpected
exit, three consecutive health failures or five consecutive minutes of node 1
utilization above 85% together with container CPU PSI `some.avg60` above 5%.
Configuration fingerprints are checked every ten minutes; container identity is
checked every minute. A guard also runs when systemd stops the worker.

After observation it defaults to rollback. Persistence requires at least 98%
resource sample coverage, no gap over 135 seconds, no health failures or combined
CPU saturation/wait sample, and all the following conservative gates:

- Match API path/model/upstream/account/proxy/reasoning effort/service tier/WS mode.
- Each eligible latency group has at least 100 samples on each side; comparable
  groups cover at least 70% of both windows and at least 500 matched samples.
- Exclude groups whose median input length changes by more than 25% (with a
  128-token floor) or cache fraction changes by more than 15 percentage points.
- Weighted relative P50 and P95 improvements both reach 5%; no eligible group
  regresses more than 5%, and every eligible group improves both metrics in at
  least three corresponding six-hour windows with 20 samples per side.
- Logged non-business-limited streaming inference failure rate does not increase,
  globally or within any matched outcome group with at least 100 requests.

These observational gates reduce obvious confounders; they do not establish a
causal performance guarantee. Proxy attribution of successful usage is frozen
from the account mapping because usage rows do not store historical proxy IDs.
Recorded upstream error events include recovered attempts, but are not a complete
retry counter. Request-ID deduplication can undercount WebSocket multi-turn outcomes.

On acceptance the worker writes **only** `cpuset` for `sub2api`, `postgres` and
`redis` into `/root/sub2api-ops/state/capacity-compose.yml`, which the existing
manager appends after the active deployment overlay. It refuses an existing
capacity overlay, holds existing deployment/operation locks for mutations, and
validates the exact Compose chain without printing expanded secrets. It does not
run Compose `up`; the already live affinity is retained without a restart.

On rejection it restores each original CPU mask, or its original effective CPUs
when the configured mask was empty. Thus unrestricted `0-63` can become an explicit
`0-63` Docker mask; the original Compose remains unrestricted. A different
container or a mask changed by another operator is left untouched and reported
as requiring inspection. Memory/CPU quotas are never changed.

## Installed trial (2026-11-12)

Script: `/root/sub2api-ops/numa_experiment_20261112b.py`.
Unit: `sub2api-numa-experiment@20261112b.service`.
Receipts: `/root/sub2api-ops/state/numa-experiment-20261112b/`.
An earlier `20261112` baseline was stopped before any affinity change; its
receipt is preserved separately with status `preflight_failed`.

CPU affinity was applied live at 2026-11-12 14:32:05 UTC (09:32:05 New York).
The scored window is 2026-11-12 09:37:05 through 2026-11-13 09:37:05 New York;
the final query waits another minute for asynchronous logs. Initial verification
confirmed unchanged container PIDs/restart counts, memory policy and quotas,
healthy local/public endpoints, and all existing tasks inside the target CPU set.
The frozen baseline contains 14,054 TTFT samples across 99 latency groups and
14,223 logged streaming inference outcomes (140 failures; 144 recorded failed
attempt events). These outcome counts use the exclusions described above and
are not the total ingress request count. The initial verification receipt is
`initial-verification.json` in the experiment directory. Performance improvement
remains unconfirmed until the full window is evaluated.

The service is enabled so a reboot interrupts the experiment and attempts rollback
instead of silently restarting a new 24-hour experiment. Its maximum runtime is
25 hours. No recurring Codex automation is created.

Read status and the decision (the latter appears after observation):

```sh
systemctl status sub2api-numa-experiment@20261112b.service --no-pager
python3 /root/sub2api-ops/numa_experiment_20261112b.py status \
  --directory /root/sub2api-ops/state/numa-experiment-20261112b
cat /root/sub2api-ops/state/numa-experiment-20261112b/decision.json
```

Stop during observation and restore the original CPU range:

```sh
systemctl stop sub2api-numa-experiment@20261112b.service
```

Explicit rollback also removes an accepted affinity overlay if its content is
still exactly the experiment's own content. Stop the worker first to avoid races:

```sh
systemctl stop sub2api-numa-experiment@20261112b.service
python3 /root/sub2api-ops/numa_experiment_20261112b.py rollback \
  --directory /root/sub2api-ops/state/numa-experiment-20261112b
systemctl disable sub2api-numa-experiment@20261112b.service
```

If a later deployment recreated containers, the rollback receipt names the
identities it refused to touch; review the new deployment before changing them.
Local verification: `python -m unittest discover -s deploy/private -p test_numa_experiment.py`.
