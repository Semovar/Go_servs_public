-- +goose Down
-- Rollback: Remove global_entities table and related foreign keys

-- ================================
-- 1. Drop foreign key constraints
-- ================================

ALTER TABLE banks DROP CONSTRAINT IF EXISTS banks_global_entity_id_fk;
ALTER TABLE categories DROP CONSTRAINT IF EXISTS categories_global_entity_id_fk;
ALTER TABLE supercategories DROP CONSTRAINT IF EXISTS supercategories_global_entity_id_fk;
ALTER TABLE securities DROP CONSTRAINT IF EXISTS securities_global_entity_id_fk;

-- ================================
-- 2. Drop indexes
-- ================================

DROP INDEX IF EXISTS idx_banks_global_entity_id;
DROP INDEX IF EXISTS idx_categories_global_entity_id;
DROP INDEX IF EXISTS idx_supercategories_global_entity_id;
DROP INDEX IF EXISTS idx_securities_global_entity_id;

-- ================================
-- 3. Drop columns
-- ================================

ALTER TABLE banks DROP COLUMN IF EXISTS global_entity_id;
ALTER TABLE categories DROP COLUMN IF EXISTS global_entity_id;
ALTER TABLE supercategories DROP COLUMN IF EXISTS global_entity_id;
ALTER TABLE securities DROP COLUMN IF EXISTS global_entity_id;

-- ================================
-- 4. Drop global_entities table
-- ================================

DROP TABLE IF EXISTS global_entities;

