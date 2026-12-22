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
