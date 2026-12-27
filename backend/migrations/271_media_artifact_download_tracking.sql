-- Track user media access separately from delivery timestamps.
-- Existing artifacts keep delivery-based expiry even after a new download.
ALTER TABLE media_artifacts
    ADD COLUMN IF NOT EXISTS expire_after_download boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS first_accessed_at timestamptz,
    ADD COLUMN IF NOT EXISTS last_accessed_at timestamptz,
    ADD COLUMN IF NOT EXISTS active_downloads integer NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS download_lease_until timestamptz;

ALTER TABLE media_artifacts
    ALTER COLUMN expire_after_download SET DEFAULT true,
    ADD CONSTRAINT media_artifacts_active_downloads_check
    CHECK (active_downloads >= 0);

CREATE INDEX IF NOT EXISTS media_artifacts_download_retention_idx
    ON media_artifacts (available, first_accessed_at);
