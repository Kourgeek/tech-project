-- 001_create_categories.down.sql

DROP INDEX IF EXISTS idx_categories_deleted;
DROP INDEX IF EXISTS idx_categories_slug;
DROP INDEX IF EXISTS idx_categories_parent;
DROP INDEX IF EXISTS idx_categories_path;
DROP TABLE IF EXISTS categories;
