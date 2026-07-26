-- 003_create_products.down.sql

DROP TABLE IF EXISTS product_tags;
DROP TABLE IF EXISTS product_categories;
DROP INDEX IF EXISTS idx_products_search;
DROP INDEX IF EXISTS idx_products_attributes;
DROP INDEX IF EXISTS idx_products_sku;
DROP INDEX IF EXISTS idx_products_status;
DROP INDEX IF EXISTS idx_products_seller;
DROP TABLE IF EXISTS products;
