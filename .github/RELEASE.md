# Public releases

For managed production follow the [release and rollback checklist](../deploy/new-production/RELEASE_CN.md)
and [host operations guide](../deploy/new-production/OPERATIONS.md). Never restart or recreate
live containers directly. Publishing, staging and switching traffic are separate operations.

Sub2API releases are public from v1.2.19 onward. The existing repository and
package names are retained so production manifests and rollback references remain
valid; `sub2api-private` is now a legacy name, not a visibility requirement.

- The repository, formal GitHub Releases, application image and documentation
  image must be public. Release workflows verify visibility and anonymous pulls.
- Push a stable `vMAJOR.MINOR.PATCH` tag, or dispatch `release.yml` for an existing
  unpublished tag. A published release and its image digest are immutable.
  Commit `docs/multimodal/RELEASE-vMAJOR.MINOR.PATCH.md` before tagging; the
  workflow checks the exact tagged source for these release notes before testing.
- If source tests and image builds passed but publication failed, dispatch
  `finalize-private-release.yml` with the original tag, exact application and docs
  digests, and source build run. It verifies provenance and reruns image checks
  and deployment rehearsals before publishing; it does not move the source tag.
- Since v1.5.0 the normal release workflow calls **Production Deployment** with
  `action=stage`. Success does not mean traffic switched. After approval, use
  `deploy` for identical migration inventories, or track an administrator's
  existing online update. Never submit both.
- New migrations require independent review and host installation of the
  version-bound checksums. Run `prepare`, verify the rehearsal, then run
  `deploy-reviewed`. Confirm the live version, completed drain and rollback receipt.
- Production credentials, database dumps, backups and operational logs are never
  release assets. Existing deployment paths keep their names for compatibility.

## Patch checks and release timing

Use Node 24, pnpm 9, the Go version in `backend/go.mod` and Python 3.12 with
`deploy/private/requirements-test.txt`. Run the following from the repository root.

| Command | What it checks |
| --- | --- |
| `make test-patch` | Select checks from tracked and untracked changes since HEAD. Set PATCH_BASE to compare with another commit. |
| `make test-smoke` | Deployment tests, Go web tests and a small frontend smoke suite. |
| `make check-release` | The committed HEAD version, release notes, upstream identity, channel record and SQL inventory. It creates no tag or public artifact. |
| `make release-frontend && make test-embed` | Lint, critical Vitest cases, locale checks, project type checking, a production build and Go web tests against that build. |

Run `python3 tools/test_patch.py --dry-run` to inspect the selected commands.
A single view runs its named specs, router recovery and type checking. Shared
frontend changes run all Vitest cases and lint. Shared Go inputs widen the
selection to all unit tests. The first failed command stops the local run
and prints elapsed time. CI uses the complete gates independently.

For isolated candidate rehearsal, `verify-candidate.yml` requires both image
digests and the embedded version. It verifies the exact application source,
documentation provenance and previous release inventory before rehearsal.

For an authorized release, Actions compares the complete SQL inventory to the
previous public release before the parallel source checks start. The host still
compares against the actual production database. Public SQL attachments and
their checksums come from the same source as the inventory. They cannot
authorize migrations.

The `test` job aggregates six required jobs. The image job accepts the verified
frontend archive only from this run and checks its SHA-256 before the build.
Local Docker builds use the source builder by default. Recovery checks the
original documentation revision, build inputs and digest when release images
reuse unchanged documentation.

Measure elapsed time from workflow start to completion of the `test` gate,
then to successful `stage`. The duration of the short aggregation job alone
does not measure test time. Compare medians for equivalent patch releases,
recording runner queue time, cache hits, failed attempts and total runner
minutes separately. Initial goals are 13 minutes through tests and 20 minutes
through staging. These are performance goals, never permission to skip a gate.

### Optional public delivery check

After the approved rollout, use the same frontend build as the deployed version.
Run from the repository root with Node 24. The first command checks the three
public entry points, compares the fingerprinted entry script with the local file
and reports HTTP/2 timings in milliseconds. TCP includes DNS and any local proxy.
The first request includes connection setup.

```sh
node tools/measure_web_delivery.cjs "v$(cat backend/cmd/server/VERSION)"
```

To check and warm the Hong Kong edge for login, keys and usage, set up
[the local browser benchmark](../docs/multimodal/WEB_PERFORMANCE_CN.md) first.
The hk profile uses 320 ms of simulated latency with an independent 165 ms
mock API delay. Browser scheduling can overlap these delays. The second command
requires the live version and asset contents to match the local build.

```sh
sample=$(mktemp)
node tools/measure_web.cjs backend/internal/web/dist 1 hk usage-return > "$sample" &&
  node tools/measure_web_delivery.cjs "v$(cat backend/cmd/server/VERSION)" "$sample"
```

The delivery tool sends no credentials. Only hashed JS and CSS from the local
sample qualify for additional checks. It never purges caches, requests private
usage data, switches traffic or changes server settings. A delivery error calls
for investigation. Do not resubmit deployment to repeat these checks.
