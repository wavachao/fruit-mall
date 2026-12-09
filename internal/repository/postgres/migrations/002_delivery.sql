-- 002_delivery.sql
-- Adds structured delivery configuration on store_profile and fulfillment tracking on orders.
-- Idempotent DDL safe to execute inside a migration transaction.

ALTER TABLE store_profile
    ADD COLUMN IF NOT EXISTS delivery_config JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS delivery JSONB;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS wechat_openid TEXT NOT NULL DEFAULT '';
