# Sub2API v1.3.68

- Add an opt-in GPTImageWeb importer and legacy image API support for migrated keys. Existing media keys retain the native task protocol.
- Support per-output reservations and settlement, R2 publication, and legacy task IDs for image generation and editing.
- Mark digest-only keys in the management interface. Their original values cannot be displayed again.
- Apply migration 266 through the reviewed deployment process. The application does not import keys or switch traffic on startup.
- Migration pricing changes include the former enterprise image tier moving from 0.03 to 0.04 per delivered image. The native 4K tier costs 0.40 per delivered image. Reference images are free.
