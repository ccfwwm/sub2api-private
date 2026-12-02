-- Existing assets are dated by the retention reconciler after checking the file.
ALTER TABLE media_artifacts ADD COLUMN delivered_at timestamptz;
ALTER TABLE media_artifacts ALTER COLUMN delivered_at SET DEFAULT now();
ALTER TABLE media_artifacts ADD COLUMN unavailable_reason text;
