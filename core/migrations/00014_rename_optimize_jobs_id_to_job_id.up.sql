-- +goose Up
-- Migration: Rename optimize_jobs.id to job_id

ALTER TABLE optimize_jobs RENAME COLUMN id TO job_id;

COMMENT ON COLUMN optimize_jobs.job_id IS 'Job ID (UUID)';

