-- 003_storefront.sql
-- Adds multi-vertical storefront configuration on store_profile and structured specs on products.
-- Idempotent DDL safe to execute inside a migration transaction.

ALTER TABLE store_profile
    ADD COLUMN IF NOT EXISTS storefront_config JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS specs JSONB NOT NULL DEFAULT '[]'::jsonb;
