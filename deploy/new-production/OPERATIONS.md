# Sub2API production deployment

**Start with the [中文发布、验收与回滚清单](RELEASE_CN.md).** Use GitHub Actions for routine
releases. Do not manually stop, restart or recreate a serving container. Host installation
instructions below are for provisioning or explicitly scoped maintenance, not release steps.

Production runs on the host known locally as `aicodeme`. After changing hosts, check the connection through **Sub2API Release** from `main` with `verify_only=true` and the current live tag. This exercises the same SSH configuration as release staging, compares the live version with the tag and skips building, publishing and deploying. **Production Deployment** with `action=verify` checks the standalone path.

Repository and `production` environment settings use `DEPLOY_HOST`, `DEPLOY_PORT`, `DEPLOY_USER`, `DEPLOY_SSH_KEY` and `DEPLOY_KNOWN_HOSTS`. Each repository has its own forced-command key. Keep strict host-key verification enabled. Never reuse a key from the retired host.

GitHub builds, scans and publishes the hardened images. From v1.5.0 a formal release stages the validated archive on the host and waits for administrator confirmation. The root-owned gateway pulls immutable image digests, verifies their source revisions and compares the complete migration inventory. It always updates the application and updates documentation only when its image changes. It checks local health, the public version and the PostgreSQL and Redis start times. The application handles in-flight requests during graceful shutdown.

## Online updates

Install the trusted gateway.py, handler.py, hot_release.py and online.py together in /opt/codeme-deploy/sub2api. Back up the previous modules first. Install and enable sub2api-updates.service before deploying v1.5.0. The service exposes only /deployment over a Unix socket in a read-only mount. Keep the parent directory owned by root and the socket restricted to the application group. Restart the service after replacing the modules.

The release workflow uses action=stage. The existing forced SSH command accepts a checksum-bound archive. Staging never launches a container. The first v1.5.0 switch and upgrades from earlier versions use Production Deployment with action=deploy. Subsequent changes can be confirmed by a signed-in administrator. Only newer staged versions with an identical migration inventory appear. A migration requires separate review.

The host worker holds the same operations lock for manual and browser jobs and checks the expected running version again after acquiring it. The five most recent compatible images are selected from contiguous successful receipts. Preserve those images during maintenance. A rollback keeps database writes. Releases before v1.5.0 have no new web controls. After failed_needs_inspection verify both slots, active routes and live version before archiving the online-latest.json pointer to re-enable web operations.

## Hot deployment

The project is `sub2api`. The live containers are `sub2api-app`, `sub2api-docs`, `sub2api-postgres` and `sub2api-redis`. The first two use local `sub2api-app:vX.Y.Z` and `sub2api-docs:vX.Y.Z` tags after digest and source validation. Reused documentation retains its original tag. PostgreSQL and Redis remain outside Compose. Their local tags identify the database and cache versions. Containers originally created by ID retain that ID in the Docker image column.

Install `hot_release.py` beside the root-owned `handler.py`. The host Compose file contains the active application and documentation services, each with a `_blue` or `_green` suffix. The networks, environment files, mounts, service aliases and security limits remain host-managed. A short-lived orphan warning about the retiring slot is expected. Keep both slots until the new route passes verification.

| Service | Stable listener | Blue | Green | Nginx upstream |
| --- | --- | --- | --- | --- |
| app | 127.0.0.1:8081 | 18081 | 28081 | sub2api_backend |
| docs | 127.0.0.1:8082 | 18082 | 28082 | sub2api_docs_backend |

Nginx serves the stable loopback listeners using `sub2api-loopback.conf`. Each upstream includes one root-owned file at `/etc/nginx/snippets/sub2api-active-<service>.conf` containing only the current loopback server directive. The public sites use the same upstreams. The local health response header `X-Sub2API-Peer` identifies the active port.

The gateway starts the candidate on the free port. It checks the image, isolation, health, version and upstream policy before reloading Nginx. It verifies the actual loopback peers and public version, then waits for three consecutive idle samples from the previous application's internal deployment status before retiring it. The shared data directory stays writable for both processes. Leave its drain marker absent during blue/green changes.

If verification fails, the gateway restores the previous upstream, Compose configuration and container names before retiring the rejected slot. If draining exceeds 15 minutes, the previous process remains available for inspection and the job reports `failed_needs_inspection`. Check the live version, peer headers, active request count and job receipt before retiring a leftover slot. A manual rollback uses the same hot switch and checks the receipt's image identities and migration inventory.

For the Image Studio sidebar, place a root-owned `/app/data/.image-studio.json` with read permission for the application's group. Use `origin` for GPTImageWeb's public origin and `secret` for the same server credential configured in GPTImageWeb. The application reads this file at startup when neither `IMAGE_STUDIO_ORIGIN` nor `IMAGE_STUDIO_SECRET` is set. Deploy GPTImageWeb first.

Use `action=deploy` only for an approved release with an identical migration inventory. Use `action=rollback` with a successful host deployment job ID (not an Actions run ID) to restore the previous application and documentation images. Rollback keeps the live database and its writes. An interrupted workflow can leave the detached host job running. Inspect the existing receipt before retrying.

For each new migration, independently review the SQL and compatibility, back up the installed `reviewed_upgrade.py` and install the reviewed version-bound checksums on the host. Run `action=prepare` first. The gateway backs up PostgreSQL, restores it offline, checks protected table fingerprints, applies reviewed migrations to the clone and starts both previous and candidate images against it. Verify the rehearsal succeeded without production changes. Only then run `action=deploy-reviewed` to repeat the rehearsal, apply the approved SQL and switch traffic.

Install the versioned gateway modules and backup units as root before the first deployment. Release archives cannot replace these modules. Daily backups run at 03:00 Beijing time and retain 14 days. On Sunday at 04:00 the recovery job restores the latest backup into a network-isolated PostgreSQL container and verifies table fingerprints. Receipts and backups are private under `/var/lib/codeme-deploy/sub2api`.

## Creative Studio

Set `CREATIVE_STUDIO_ORIGIN`, `CREATIVE_STUDIO_SECRET` and `CREATIVE_STUDIO_KEY_SECRET` in the host-managed application environment. Share only `CREATIVE_STUDIO_SECRET` with the Creative Studio backend. Keep the key-derivation secret stable and backed up alongside the production configuration. Changing it changes which keys Creative Studio can identify.

Deploy both applications to staging first. The public sidebar entry follows the integration config endpoint. Keep the integration variables unset on production until both applications, the production group/model catalog and the rollback have been verified. The integration adds no database migration. When disabling the entry, remove the Creative Studio integration variables and roll back the Creative Studio site independently.
