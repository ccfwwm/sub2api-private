# Migrated production deployment

The production target is `206.82.2.46:19565`. Run **Manual Production Deployment** from `main`, with `verify_only=true` to check connectivity and the current hardened application without releasing a version. To deploy, select a published stable `vMAJOR.MINOR.PATCH` release and leave `verify_only=false`.

Repository and `production` environment settings use `DEPLOY_HOST`, `DEPLOY_PORT`, `DEPLOY_USER`, `DEPLOY_SSH_KEY` and `DEPLOY_KNOWN_HOSTS`. Each repository has its own forced-command key. Keep strict host-key verification enabled. Never reuse a key from the retired host.

The root-owned gateway at `/opt/codeme-deploy/sub2api` validates the upload, checks the release revision and immutable migration inventory, rebuilds and scans the runtime, backs up PostgreSQL from one exported snapshot and verifies restoration on an isolated database. By default it waits for an idle window and drains active requests before replacing the application and documentation containers. Set `immediate=true` to start container replacement as soon as preparation succeeds. In this mode the application handles active requests during its graceful shutdown period. Database containers, configuration, persistent mounts, Nginx and firewall stay host-owned. Failed application deployment does not restore a backup over live writes.

For the Image Studio sidebar, place a root-owned `/app/data/.image-studio.json` with read permission for the application's group. Use `origin` for GPTImageWeb's public origin and `secret` for the same server credential configured in GPTImageWeb. The application reads this file at startup when neither `IMAGE_STUDIO_ORIGIN` nor `IMAGE_STUDIO_SECRET` is set. Deploy GPTImageWeb first.

The database migration inventory must exactly match the release. A release containing new schema changes requires a separately reviewed migration procedure; this ordinary deployment refuses it before application cutover. Automatic downgrade is disabled.

The v1.3.26 upstream merge has one separately installed exception: `reviewed_upgrade.py` seals migrations 257–262 by SHA-256. Preparation restores a private snapshot without network access, applies the sealed changes, and starts both the current rollback image and candidate against that migrated clone. Prepare-only never migrates production. Deployment takes a fresh pre-migration backup, executes the same reviewed SQL, and checks the complete inventory before draining. The usage index is built concurrently outside a transaction and must be valid before recording its receipt. Other migrations use short lock timeouts. Existing credentials, prices and feature switches are preserved; forced Ultra Fast defaults to false. Rollback replaces only application/docs images and keeps the additive schema and all live writes.

Durable jobs and private backup/scan receipts are under `/var/lib/codeme-deploy/sub2api`. An interrupted Actions runner does not stop the host job. Inspect the existing job before retrying. The gateway and trusted Dockerfiles in this directory are host installation sources; a normal source upload cannot replace the installed gateway.

## Creative Studio

Set `CREATIVE_STUDIO_ORIGIN`, `CREATIVE_STUDIO_SECRET` and `CREATIVE_STUDIO_KEY_SECRET` in the host-managed application environment. Share only `CREATIVE_STUDIO_SECRET` with the Creative Studio backend. Keep the key-derivation secret stable and backed up alongside the production configuration. Changing it changes which keys Creative Studio can identify.

Deploy both applications to staging first. The public sidebar entry follows the integration config endpoint. Keep the integration variables unset on production until both applications, the production group/model catalog and the rollback have been verified. The integration adds no database migration. When disabling the entry, remove the Creative Studio integration variables and roll back the Creative Studio site independently.
