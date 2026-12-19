-- 001_init.sql
-- Initial PostgreSQL 16 relational schema for Fruit Mall (Multi-Vertical Retail Platform).
-- Idempotent DDL: safe to inspect and re-run inside a migration transaction.

-- ---------------------------------------------------------------------------
-- Store Metadata & Singleton Profile
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS store_meta (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    revision BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO store_meta (id, revision)
VALUES (1, 0)
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS store_profile (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    name TEXT NOT NULL DEFAULT '',
    boss_name TEXT NOT NULL DEFAULT '',
    boss_title TEXT NOT NULL DEFAULT '',
    contact TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    wechat TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    latitude TEXT NOT NULL DEFAULT '',
    longitude TEXT NOT NULL DEFAULT '',
    notice TEXT NOT NULL DEFAULT '',
    hours TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    views INT NOT NULL DEFAULT 0,
    likes INT NOT NULL DEFAULT 0,
    customized BOOLEAN NOT NULL DEFAULT FALSE
);

-- ---------------------------------------------------------------------------
-- Catalog: Categories, Products, SKU Stock
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS categories (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    image TEXT NOT NULL DEFAULT '',
    self_operated BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_categories_sort_order
    ON categories (sort_order, id);

CREATE TABLE IF NOT EXISTS products (
    id TEXT PRIMARY KEY,
    category TEXT NOT NULL DEFAULT '',
    name TEXT NOT NULL,
    origin TEXT NOT NULL DEFAULT '',
    tag TEXT NOT NULL DEFAULT '',
    image TEXT NOT NULL DEFAULT '',
    images JSONB NOT NULL DEFAULT '[]'::jsonb,
    description TEXT NOT NULL DEFAULT '',
    skus JSONB NOT NULL DEFAULT '[]'::jsonb,
    price INT NOT NULL DEFAULT 0,
    original_price INT NOT NULL DEFAULT 0,
    sold INT NOT NULL DEFAULT 0,
    rating_avg DOUBLE PRECISION NOT NULL DEFAULT 0,
    review_count INT NOT NULL DEFAULT 0,
    on_sale BOOLEAN NOT NULL DEFAULT TRUE,
    self_operated BOOLEAN NOT NULL DEFAULT FALSE,
    featured BOOLEAN NOT NULL DEFAULT FALSE,
    views INT NOT NULL DEFAULT 0,
    sort_order INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_products_category_onsale
    ON products (category, on_sale, sort_order);

CREATE TABLE IF NOT EXISTS sku_stock (
    sku_id TEXT PRIMARY KEY,
    stock INT NOT NULL DEFAULT 0
);

-- ---------------------------------------------------------------------------
-- Marketing: Campaigns, Points Rewards, Group Buy Sessions
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS campaigns (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL,
    product_id TEXT NOT NULL DEFAULT '',
    sku_id TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    badge TEXT NOT NULL DEFAULT '',
    price INT NOT NULL DEFAULT 0,
    original_price INT NOT NULL DEFAULT 0,
    target_size INT NOT NULL DEFAULT 0,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    ends_at TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_campaigns_active_kind
    ON campaigns (active, kind);

CREATE TABLE IF NOT EXISTS rewards (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL DEFAULT '',
    amount INT NOT NULL DEFAULT 0,
    minimum INT NOT NULL DEFAULT 0,
    used BOOLEAN NOT NULL DEFAULT FALSE,
    points INT NOT NULL DEFAULT 0,
    sort_pos INT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS group_sessions (
    id TEXT PRIMARY KEY,
    campaign_id TEXT NOT NULL DEFAULT '',
    product_id TEXT NOT NULL DEFAULT '',
    sku_id TEXT NOT NULL DEFAULT '',
    product_name TEXT NOT NULL DEFAULT '',
    image TEXT NOT NULL DEFAULT '',
    price INT NOT NULL DEFAULT 0,
    leader_name TEXT NOT NULL DEFAULT '',
    target_size INT NOT NULL DEFAULT 2,
    members JSONB NOT NULL DEFAULT '[]'::jsonb,
    member_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
    status TEXT NOT NULL DEFAULT 'open',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_group_sessions_status_created
    ON group_sessions (status, created_at DESC);

-- ---------------------------------------------------------------------------
-- Dual-Track Auth: Merchants, Merchant Sessions, Customers, Customer Sessions
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS merchants (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL DEFAULT '',
    role TEXT NOT NULL DEFAULT 'staff',
    password_hash TEXT NOT NULL DEFAULT '',
    bound_user_id TEXT NOT NULL DEFAULT '',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_merchants_bound_user
    ON merchants (bound_user_id)
    WHERE bound_user_id <> '';

CREATE TABLE IF NOT EXISTS merchant_sessions (
    token TEXT PRIMARY KEY,
    merchant_id TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_merchant_sessions_merchant
    ON merchant_sessions (merchant_id);

CREATE INDEX IF NOT EXISTS idx_merchant_sessions_expires
    ON merchant_sessions (expires_at);

CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    avatar TEXT NOT NULL DEFAULT '',
    auth_type TEXT NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL DEFAULT '',
    cart JSONB NOT NULL DEFAULT '[]'::jsonb,
    addresses JSONB NOT NULL DEFAULT '[]'::jsonb,
    favorites JSONB NOT NULL DEFAULT '[]'::jsonb,
    history JSONB NOT NULL DEFAULT '[]'::jsonb,
    follow BOOLEAN NOT NULL DEFAULT FALSE,
    points INT NOT NULL DEFAULT 0,
    check_in TEXT NOT NULL DEFAULT '',
    coupons JSONB NOT NULL DEFAULT '[]'::jsonb,
    pass JSONB,
    prizes JSONB NOT NULL DEFAULT '[]'::jsonb
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone_unique
    ON users (phone)
    WHERE phone <> '';

CREATE TABLE IF NOT EXISTS customer_sessions (
    token TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_customer_sessions_user
    ON customer_sessions (user_id);

CREATE INDEX IF NOT EXISTS idx_customer_sessions_expires
    ON customer_sessions (expires_at);

-- ---------------------------------------------------------------------------
-- Commerce: Orders, Inquiries, Verified-Purchase Reviews, BI Ledger
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS orders (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    request_id TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL,
    kind TEXT NOT NULL,
    campaign_id TEXT NOT NULL DEFAULT '',
    items JSONB NOT NULL DEFAULT '[]'::jsonb,
    address JSONB NOT NULL DEFAULT '{}'::jsonb,
    note TEXT NOT NULL DEFAULT '',
    subtotal INT NOT NULL DEFAULT 0,
    freight INT NOT NULL DEFAULT 0,
    coupon_id TEXT NOT NULL DEFAULT '',
    discount INT NOT NULL DEFAULT 0,
    pass_used INT NOT NULL DEFAULT 0,
    applied_pass TEXT NOT NULL DEFAULT '',
    total INT NOT NULL DEFAULT 0,
    tracking TEXT NOT NULL DEFAULT '',
    refund_reason TEXT NOT NULL DEFAULT '',
    previous_state TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_orders_user_request
    ON orders (user_id, request_id)
    WHERE request_id <> '';

CREATE INDEX IF NOT EXISTS idx_orders_user_created
    ON orders (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_orders_status_created
    ON orders (status, created_at DESC);

CREATE TABLE IF NOT EXISTS inquiries (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL DEFAULT '',
    type TEXT NOT NULL DEFAULT '',
    product TEXT NOT NULL DEFAULT '',
    name TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    message TEXT NOT NULL DEFAULT '',
    resolved BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_inquiries_created
    ON inquiries (created_at DESC);

CREATE TABLE IF NOT EXISTS reviews (
    id TEXT PRIMARY KEY,
    product_id TEXT NOT NULL,
    product_name TEXT NOT NULL DEFAULT '',
    product_image TEXT NOT NULL DEFAULT '',
    sku_id TEXT NOT NULL DEFAULT '',
    sku_label TEXT NOT NULL DEFAULT '',
    order_id TEXT NOT NULL DEFAULT '',
    user_id TEXT NOT NULL DEFAULT '',
    author_name TEXT NOT NULL DEFAULT '',
    author_avatar TEXT NOT NULL DEFAULT '',
    is_anonymous BOOLEAN NOT NULL DEFAULT FALSE,
    rating INT NOT NULL,
    freshness INT NOT NULL DEFAULT 0,
    taste INT NOT NULL DEFAULT 0,
    packaging INT NOT NULL DEFAULT 0,
    tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    content TEXT NOT NULL DEFAULT '',
    images JSONB NOT NULL DEFAULT '[]'::jsonb,
    helpful_users JSONB NOT NULL DEFAULT '[]'::jsonb,
    helpful_count INT NOT NULL DEFAULT 0,
    featured BOOLEAN NOT NULL DEFAULT FALSE,
    status TEXT NOT NULL DEFAULT 'visible',
    hide_reason TEXT NOT NULL DEFAULT '',
    append_review JSONB,
    merchant_reply JSONB,
    purchased_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reviews_product_status
    ON reviews (product_id, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_reviews_order_sku
    ON reviews (order_id, sku_id);

CREATE INDEX IF NOT EXISTS idx_reviews_user
    ON reviews (user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS monthly_net_profit (
    month TEXT PRIMARY KEY,
    amount INT NOT NULL DEFAULT 0
);
