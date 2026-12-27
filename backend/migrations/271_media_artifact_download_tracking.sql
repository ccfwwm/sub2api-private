-- Track user media access separately from delivery timestamps.
-- Existing rows remain compatible because all new fields are nullable or
-- have safe zero-value defaults.
ALTER TABLE media_artifacts
    ADD COLUMN IF NOT EXISTS first_accessed_at timestamptz,
    ADD COLUMN IF NOT EXISTS last_accessed_at timestamptz,
    ADD COLUMN IF NOT EXISTS active_downloads integer NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS download_lease_until timestamptz;

ALTER TABLE media_artifacts
    DROP CONSTRAINT IF EXISTS media_artifacts_active_downloads_check;

ALTER TABLE media_artifacts
    ADD CONSTRAINT media_artifacts_active_downloads_check
    CHECK (active_downloads >= 0);

CREATE INDEX IF NOT EXISTS media_artifacts_download_retention_idx
    ON media_artifacts (available, first_accessed_at);
