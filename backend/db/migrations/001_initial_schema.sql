-- PriceIQ Database Schema
-- Run this in Supabase SQL Editor

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Platform enum
DO $$ BEGIN
    CREATE TYPE platform_enum AS ENUM ('amazon', 'flipkart', 'meesho', 'myntra', 'snapdeal');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- User profiles (linked to Supabase Auth)
CREATE TABLE IF NOT EXISTS public.profiles (
    id          UUID PRIMARY KEY REFERENCES auth.users(id) ON DELETE CASCADE,
    email       TEXT NOT NULL,
    name        TEXT,
    avatar_url  TEXT,
    fcm_token   TEXT,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW()
);

-- Products
CREATE TABLE IF NOT EXISTS public.products (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        TEXT NOT NULL,
    category    TEXT,
    brand       TEXT,
    image_url   TEXT,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW()
);

-- Platform listings (one product can exist on multiple platforms)
CREATE TABLE IF NOT EXISTS public.platform_listings (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id      UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    platform        platform_enum NOT NULL,
    url             TEXT NOT NULL UNIQUE,
    platform_pid    TEXT,
    seller          TEXT,
    affiliate_url   TEXT,
    is_available    BOOLEAN DEFAULT TRUE,
    last_scraped    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- Price history snapshots
CREATE TABLE IF NOT EXISTS public.price_history (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    listing_id      UUID NOT NULL REFERENCES platform_listings(id) ON DELETE CASCADE,
    price           NUMERIC(12,2) NOT NULL,
    mrp             NUMERIC(12,2),
    discount_pct    NUMERIC(5,2),
    in_stock        BOOLEAN DEFAULT TRUE,
    recorded_at     TIMESTAMPTZ DEFAULT NOW()
);

-- Reviews
CREATE TABLE IF NOT EXISTS public.reviews (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    listing_id        UUID NOT NULL REFERENCES platform_listings(id) ON DELETE CASCADE,
    reviewer_name     TEXT,
    text              TEXT NOT NULL,
    rating            NUMERIC(2,1),
    verified_purchase BOOLEAN DEFAULT FALSE,
    helpful_votes     INT DEFAULT 0,
    review_date       DATE,
    is_fake           BOOLEAN,
    fake_confidence   NUMERIC(4,3),
    classified_at     TIMESTAMPTZ,
    created_at        TIMESTAMPTZ DEFAULT NOW()
);

-- Price drop alerts
CREATE TABLE IF NOT EXISTS public.alerts (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id         UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    product_id      UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    target_price    NUMERIC(12,2) NOT NULL,
    is_active       BOOLEAN DEFAULT TRUE,
    triggered_at    TIMESTAMPTZ,
    notify_email    BOOLEAN DEFAULT TRUE,
    notify_push     BOOLEAN DEFAULT TRUE,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- Price predictions
CREATE TABLE IF NOT EXISTS public.price_predictions (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    listing_id      UUID NOT NULL REFERENCES platform_listings(id) ON DELETE CASCADE,
    predicted_date  DATE NOT NULL,
    predicted_price NUMERIC(12,2) NOT NULL,
    confidence_low  NUMERIC(12,2),
    confidence_high NUMERIC(12,2),
    model_version   TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- User tracked products (many-to-many)
CREATE TABLE IF NOT EXISTS public.user_tracked_products (
    user_id     UUID REFERENCES profiles(id) ON DELETE CASCADE,
    product_id  UUID REFERENCES products(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (user_id, product_id)
);

-- ===================== INDEXES =====================
CREATE INDEX IF NOT EXISTS idx_platform_listings_product ON platform_listings(product_id);
CREATE INDEX IF NOT EXISTS idx_platform_listings_platform ON platform_listings(platform);
CREATE INDEX IF NOT EXISTS idx_price_history_listing ON price_history(listing_id, recorded_at DESC);
CREATE INDEX IF NOT EXISTS idx_reviews_listing ON reviews(listing_id);
CREATE INDEX IF NOT EXISTS idx_reviews_fake ON reviews(listing_id, is_fake);
CREATE INDEX IF NOT EXISTS idx_alerts_user ON alerts(user_id, is_active);
CREATE INDEX IF NOT EXISTS idx_alerts_product ON alerts(product_id, is_active);
CREATE INDEX IF NOT EXISTS idx_predictions_listing ON price_predictions(listing_id, predicted_date);
CREATE INDEX IF NOT EXISTS idx_products_name ON products USING gin(to_tsvector('english', name));

-- ===================== RLS POLICIES =====================

-- Profiles
ALTER TABLE profiles ENABLE ROW LEVEL SECURITY;
CREATE POLICY profiles_select ON profiles FOR SELECT USING (auth.uid() = id);
CREATE POLICY profiles_update ON profiles FOR UPDATE USING (auth.uid() = id);
CREATE POLICY profiles_insert ON profiles FOR INSERT WITH CHECK (auth.uid() = id);

-- Alerts
ALTER TABLE alerts ENABLE ROW LEVEL SECURITY;
CREATE POLICY alerts_select ON alerts FOR SELECT USING (auth.uid() = user_id);
CREATE POLICY alerts_insert ON alerts FOR INSERT WITH CHECK (auth.uid() = user_id);
CREATE POLICY alerts_update ON alerts FOR UPDATE USING (auth.uid() = user_id);
CREATE POLICY alerts_delete ON alerts FOR DELETE USING (auth.uid() = user_id);

-- Tracked products
ALTER TABLE user_tracked_products ENABLE ROW LEVEL SECURITY;
CREATE POLICY tracked_select ON user_tracked_products FOR SELECT USING (auth.uid() = user_id);
CREATE POLICY tracked_insert ON user_tracked_products FOR INSERT WITH CHECK (auth.uid() = user_id);
CREATE POLICY tracked_delete ON user_tracked_products FOR DELETE USING (auth.uid() = user_id);

-- Public read tables (server writes via service_role key)
ALTER TABLE products ENABLE ROW LEVEL SECURITY;
CREATE POLICY products_public_read ON products FOR SELECT USING (true);

ALTER TABLE platform_listings ENABLE ROW LEVEL SECURITY;
CREATE POLICY listings_public_read ON platform_listings FOR SELECT USING (true);

ALTER TABLE price_history ENABLE ROW LEVEL SECURITY;
CREATE POLICY prices_public_read ON price_history FOR SELECT USING (true);

ALTER TABLE reviews ENABLE ROW LEVEL SECURITY;
CREATE POLICY reviews_public_read ON reviews FOR SELECT USING (true);

ALTER TABLE price_predictions ENABLE ROW LEVEL SECURITY;
CREATE POLICY predictions_public_read ON price_predictions FOR SELECT USING (true);

-- ===================== TRIGGERS =====================

-- Auto-update updated_at on profiles
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER profiles_updated_at
    BEFORE UPDATE ON profiles
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER products_updated_at
    BEFORE UPDATE ON products
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- Auto-create profile on signup
CREATE OR REPLACE FUNCTION handle_new_user()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO public.profiles (id, email, name)
    VALUES (NEW.id, NEW.email, COALESCE(NEW.raw_user_meta_data->>'name', ''));
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

CREATE TRIGGER on_auth_user_created
    AFTER INSERT ON auth.users
    FOR EACH ROW EXECUTE FUNCTION handle_new_user();
