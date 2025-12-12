-- +goose Down
-- Migration: Revert job_id back to id

ALTER TABLE optimize_jobs RENAME COLUMN job_id TO id;

