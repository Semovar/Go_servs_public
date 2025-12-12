-- +goose Up
-- Migration: Add global_entities table and migrate tenant-specific dictionaries
-- This migration creates a centralized global_entities table and links
-- tenant-specific dictionaries (banks, categories, supercategories, securities) to it

-- ================================
-- 1. Create global_entities table
-- ================================
CREATE TABLE IF NOT EXISTS global_entities (
    id BIGSERIAL PRIMARY KEY,
    entity_type TEXT NOT NULL,     -- 'bank', 'category', 'supercategory', 'security'
    name TEXT NOT NULL,
    meta JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMP DEFAULT now(),
    UNIQUE(entity_type, name)
);

CREATE INDEX IF NOT EXISTS idx_global_entities_type ON global_entities(entity_type);
CREATE INDEX IF NOT EXISTS idx_global_entities_name ON global_entities(name);
CREATE INDEX IF NOT EXISTS idx_global_entities_type_name ON global_entities(entity_type, name);

-- ================================
-- 2. Add global_entity_id column to tenant tables
-- ================================

-- Banks
ALTER TABLE banks ADD COLUMN IF NOT EXISTS global_entity_id BIGINT;

-- Categories
ALTER TABLE categories ADD COLUMN IF NOT EXISTS global_entity_id BIGINT;

-- Supercategories
ALTER TABLE supercategories ADD COLUMN IF NOT EXISTS global_entity_id BIGINT;

-- Securities
ALTER TABLE securities ADD COLUMN IF NOT EXISTS global_entity_id BIGINT;

-- ================================
-- 3. Migrate data: populate global_entities
-- ================================

-- Insert unique banks
INSERT INTO global_entities (entity_type, name)
SELECT DISTINCT 'bank' AS entity_type, name
FROM banks
WHERE name IS NOT NULL
ON CONFLICT (entity_type, name) DO NOTHING;

-- Insert unique categories
INSERT INTO global_entities (entity_type, name)
SELECT DISTINCT 'category' AS entity_type, name
FROM categories
WHERE name IS NOT NULL
ON CONFLICT (entity_type, name) DO NOTHING;

-- Insert unique supercategories
INSERT INTO global_entities (entity_type, name)
SELECT DISTINCT 'supercategory' AS entity_type, name
FROM supercategories
WHERE name IS NOT NULL
ON CONFLICT (entity_type, name) DO NOTHING;

-- Insert unique securities
INSERT INTO global_entities (entity_type, name)
SELECT DISTINCT 'security' AS entity_type, name
FROM securities
WHERE name IS NOT NULL
ON CONFLICT (entity_type, name) DO NOTHING;

-- ================================
-- 4. Link tenant tables to global_entities
-- ================================

-- Update banks
UPDATE banks b
SET global_entity_id = ge.id
FROM global_entities ge
WHERE ge.entity_type = 'bank'
  AND ge.name = b.name
  AND b.global_entity_id IS NULL;

-- Update categories
UPDATE categories c
SET global_entity_id = ge.id
FROM global_entities ge
WHERE ge.entity_type = 'category'
  AND ge.name = c.name
  AND c.global_entity_id IS NULL;

-- Update supercategories
UPDATE supercategories sc
SET global_entity_id = ge.id
FROM global_entities ge
WHERE ge.entity_type = 'supercategory'
  AND ge.name = sc.name
  AND sc.global_entity_id IS NULL;

-- Update securities
UPDATE securities s
SET global_entity_id = ge.id
FROM global_entities ge
WHERE ge.entity_type = 'security'
  AND ge.name = s.name
  AND s.global_entity_id IS NULL;

-- ================================
-- 5. Verify all records have global_entity_id (safety check)
-- ================================

DO $$
DECLARE
    banks_null_count INT;
    categories_null_count INT;
    supercategories_null_count INT;
    securities_null_count INT;
BEGIN
    -- Check banks
    SELECT COUNT(*) INTO banks_null_count
    FROM banks
    WHERE global_entity_id IS NULL AND name IS NOT NULL;
    
    IF banks_null_count > 0 THEN
        RAISE EXCEPTION 'Migration failed: % banks records have NULL global_entity_id', banks_null_count;
    END IF;
    
    -- Check categories
    SELECT COUNT(*) INTO categories_null_count
    FROM categories
    WHERE global_entity_id IS NULL AND name IS NOT NULL;
    
    IF categories_null_count > 0 THEN
        RAISE EXCEPTION 'Migration failed: % categories records have NULL global_entity_id', categories_null_count;
    END IF;
    
    -- Check supercategories
    SELECT COUNT(*) INTO supercategories_null_count
    FROM supercategories
    WHERE global_entity_id IS NULL AND name IS NOT NULL;
    
    IF supercategories_null_count > 0 THEN
        RAISE EXCEPTION 'Migration failed: % supercategories records have NULL global_entity_id', supercategories_null_count;
    END IF;
    
    -- Check securities (only if there are records)
    SELECT COUNT(*) INTO securities_null_count
    FROM securities
    WHERE global_entity_id IS NULL AND name IS NOT NULL;
    
    IF securities_null_count > 0 THEN
        RAISE EXCEPTION 'Migration failed: % securities records have NULL global_entity_id', securities_null_count;
    END IF;
END $$;

-- ================================
-- 6. Set NOT NULL constraints (before FK to ensure data integrity)
-- ================================

-- Note: We keep name column for backward compatibility and UI fallback
-- But global_entity_id becomes the primary reference

ALTER TABLE banks ALTER COLUMN global_entity_id SET NOT NULL;
ALTER TABLE categories ALTER COLUMN global_entity_id SET NOT NULL;
ALTER TABLE supercategories ALTER COLUMN global_entity_id SET NOT NULL;
-- Securities can have NULL if empty, but if there are records, they should have FK
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM securities WHERE name IS NOT NULL) THEN
        ALTER TABLE securities ALTER COLUMN global_entity_id SET NOT NULL;
    END IF;
END $$;

-- ================================
-- 7. Add foreign key constraints (after NOT NULL is set)
-- ================================

-- Banks FK
ALTER TABLE banks
    ADD CONSTRAINT banks_global_entity_id_fk
    FOREIGN KEY (global_entity_id)
    REFERENCES global_entities(id)
    ON DELETE RESTRICT;

-- Categories FK
ALTER TABLE categories
    ADD CONSTRAINT categories_global_entity_id_fk
    FOREIGN KEY (global_entity_id)
    REFERENCES global_entities(id)
    ON DELETE RESTRICT;

-- Supercategories FK
ALTER TABLE supercategories
    ADD CONSTRAINT supercategories_global_entity_id_fk
    FOREIGN KEY (global_entity_id)
    REFERENCES global_entities(id)
    ON DELETE RESTRICT;

-- Securities FK (only if there are records with NOT NULL)
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM securities WHERE global_entity_id IS NOT NULL) THEN
        ALTER TABLE securities
            ADD CONSTRAINT securities_global_entity_id_fk
            FOREIGN KEY (global_entity_id)
            REFERENCES global_entities(id)
            ON DELETE RESTRICT;
    END IF;
END $$;

-- ================================
-- 8. Add indexes for performance
-- ================================

CREATE INDEX IF NOT EXISTS idx_banks_global_entity_id ON banks(global_entity_id);
CREATE INDEX IF NOT EXISTS idx_categories_global_entity_id ON categories(global_entity_id);
CREATE INDEX IF NOT EXISTS idx_supercategories_global_entity_id ON supercategories(global_entity_id);
CREATE INDEX IF NOT EXISTS idx_securities_global_entity_id ON securities(global_entity_id);

