# Public releases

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
- After a stable publication, the release workflow calls **Production Deployment**.
  An unchanged migration inventory permits the application-only path. The
  documentation image is reused when its inputs match.
- v1.3.67 uses **Production Deployment** with `action=deploy-reviewed`. See the
  [production operations guide](../deploy/new-production/OPERATIONS.md).
- Production credentials, database dumps, backups and operational logs are never
  release assets. Existing deployment paths keep their names for compatibility.
