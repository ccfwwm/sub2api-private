# Migrated production deployment

Production runs on the host known locally as `aicodeme`. After changing hosts, check the connection through **Sub2API Release** from `main` with `verify_only=true` and the current live tag. This exercises the same SSH configuration as automatic deployment, compares the live version with the tag and skips building, publishing and deploying. **Production Deployment** with `action=verify` checks the standalone path.

Repository and `production` environment settings use `DEPLOY_HOST`, `DEPLOY_PORT`, `DEPLOY_USER`, `DEPLOY_SSH_KEY` and `DEPLOY_KNOWN_HOSTS`. Each repository has its own forced-command key. Keep strict host-key verification enabled. Never reuse a key from the retired host.

GitHub builds, scans and publishes the hardened images. A formal release triggers production deployment after publication. The root-owned gateway pulls immutable image digests, verifies their source revisions and compares the complete migration inventory. It always updates the application and updates documentation only when its image changes. It checks local health, the public version and the PostgreSQL and Redis start times. The application handles in-flight requests during graceful shutdown.

For the Image Studio sidebar, place a root-owned `/app/data/.image-studio.json` with read permission for the application's group. Use `origin` for GPTImageWeb's public origin and `secret` for the same server credential configured in GPTImageWeb. The application reads this file at startup when neither `IMAGE_STUDIO_ORIGIN` nor `IMAGE_STUDIO_SECRET` is set. Deploy GPTImageWeb first.

Use `action=deploy` to retry a published release, `action=prepare` for a production-snapshot rehearsal, and `action=rollback` with a successful deployment job ID to restore the previous application and documentation images. Rollback keeps the live database and its writes. An interrupted workflow leaves the detached host job running. Inspect the existing receipt before retrying.

Use `action=deploy-reviewed` for v1.3.67. The installed `reviewed_upgrade.py` authorizes the exact migration SHA-256. The gateway backs up PostgreSQL once, restores it offline, checks protected table fingerprints, applies migration 265 to the clone and starts both the previous and candidate application images against it. Only then does it apply the same SQL to production and switch images. Other migrations need a separate review and a host-installed checksum authorization.

Install the versioned gateway modules and backup units as root before the first deployment. Release archives cannot replace these modules. Daily backups run at 03:00 Beijing time and retain 14 days. On Sunday at 04:00 the recovery job restores the latest backup into a network-isolated PostgreSQL container and verifies table fingerprints. Receipts and backups are private under `/var/lib/codeme-deploy/sub2api`.

## Creative Studio

Set `CREATIVE_STUDIO_ORIGIN`, `CREATIVE_STUDIO_SECRET` and `CREATIVE_STUDIO_KEY_SECRET` in the host-managed application environment. Share only `CREATIVE_STUDIO_SECRET` with the Creative Studio backend. Keep the key-derivation secret stable and backed up alongside the production configuration. Changing it changes which keys Creative Studio can identify.

Deploy both applications to staging first. The public sidebar entry follows the integration config endpoint. Keep the integration variables unset on production until both applications, the production group/model catalog and the rollback have been verified. The integration adds no database migration. When disabling the entry, remove the Creative Studio integration variables and roll back the Creative Studio site independently.
