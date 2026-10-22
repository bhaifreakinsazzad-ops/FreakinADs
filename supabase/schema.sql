-- =============================================================================
-- FreakinADs v2.0.0 — Complete Supabase Cloud Database Schema
-- Run this in your Supabase SQL Editor:
--   https://supabase.com/dashboard/project/zggbcdhpfyrsuiqmfhzh/sql/new
-- Project URL: https://zggbcdhpfyrsuiqmfhzh.supabase.co
-- =============================================================================

-- 1. Brand configuration table (stores live-editable white-label branding)
CREATE TABLE IF NOT EXISTS public.brand (
    id TEXT PRIMARY KEY DEFAULT 'default',
    name TEXT NOT NULL,
    tagline TEXT,
    owner TEXT,
    logo_text TEXT,
    favicon_emoji TEXT,
    primary_color TEXT,
    accent_color TEXT,
    sidebar_bg TEXT,
    background_color TEXT,
    surface_color TEXT,
    text_color TEXT,
    muted_color TEXT,
    domain TEXT,
    support_email TEXT,
    website_url TEXT,
    resale_note TEXT,
    version TEXT,
    data JSONB,
    updated_at TIMESTAMPTZ DEFAULT TIMEZONE('utc'::text, NOW())
);

-- 2. Orders table (Client Request Engine, Bangla QR OCR & Ops Console)
CREATE TABLE IF NOT EXISTS public.orders (
    id TEXT PRIMARY KEY,
    ref TEXT NOT NULL,
    client_name TEXT NOT NULL,
    client_email TEXT NOT NULL,
    client_company TEXT,
    location_id TEXT,
    service_type TEXT NOT NULL,
    priority TEXT NOT NULL,
    status TEXT NOT NULL,
    budget NUMERIC DEFAULT 0,
    currency TEXT DEFAULT 'USD',
    assignee TEXT,
    deliverable_campaign_id TEXT,
    delivery_note TEXT,
    rating INT,
    feedback TEXT,
    raw_order JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT TIMEZONE('utc'::text, NOW()),
    updated_at TIMESTAMPTZ DEFAULT TIMEZONE('utc'::text, NOW())
);

CREATE INDEX IF NOT EXISTS idx_orders_client_email ON public.orders (lower(client_email));
CREATE INDEX IF NOT EXISTS idx_orders_ref ON public.orders (lower(ref));

-- 3. Landing Pages table (1-Click AI Offer Funnel Builder hosted at /lp/{slug})
CREATE TABLE IF NOT EXISTS public.landing_pages (
    slug TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    offer TEXT,
    niche TEXT,
    headline TEXT,
    subheadline TEXT,
    cta TEXT,
    preview_url TEXT,
    html TEXT NOT NULL,
    raw_doc JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT TIMEZONE('utc'::text, NOW())
);

-- 4. Zero-Login Visitor & Client Vault table (persists briefs, AI copy packs & media plans)
CREATE TABLE IF NOT EXISTS public.vault (
    key TEXT PRIMARY KEY,
    category TEXT NOT NULL DEFAULT 'brief',
    title TEXT,
    data JSONB NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT TIMEZONE('utc'::text, NOW())
);

CREATE INDEX IF NOT EXISTS idx_vault_category ON public.vault (category);

-- 5. Row Level Security (RLS) & Access Policies
ALTER TABLE public.brand ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.landing_pages ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.vault ENABLE ROW LEVEL SECURITY;

-- Brand policies
DROP POLICY IF EXISTS "Allow read brand" ON public.brand;
CREATE POLICY "Allow read brand" ON public.brand FOR SELECT USING (true);

DROP POLICY IF EXISTS "Allow write brand" ON public.brand;
CREATE POLICY "Allow write brand" ON public.brand FOR ALL USING (true) WITH CHECK (true);

-- Orders policies
DROP POLICY IF EXISTS "Allow read orders" ON public.orders;
CREATE POLICY "Allow read orders" ON public.orders FOR SELECT USING (true);

DROP POLICY IF EXISTS "Allow write orders" ON public.orders;
CREATE POLICY "Allow write orders" ON public.orders FOR ALL USING (true) WITH CHECK (true);

-- Landing Pages policies
DROP POLICY IF EXISTS "Allow read landing_pages" ON public.landing_pages;
CREATE POLICY "Allow read landing_pages" ON public.landing_pages FOR SELECT USING (true);

DROP POLICY IF EXISTS "Allow write landing_pages" ON public.landing_pages;
CREATE POLICY "Allow write landing_pages" ON public.landing_pages FOR ALL USING (true) WITH CHECK (true);

-- Vault policies
DROP POLICY IF EXISTS "Allow read vault" ON public.vault;
CREATE POLICY "Allow read vault" ON public.vault FOR SELECT USING (true);

DROP POLICY IF EXISTS "Allow write vault" ON public.vault;
CREATE POLICY "Allow write vault" ON public.vault FOR ALL USING (true) WITH CHECK (true);

-- 6. Seed default v2.2.0 FreakinADs — Universal Ads Manager brand identity
INSERT INTO public.brand (
    id, name, tagline, owner, logo_text, favicon_emoji,
    primary_color, accent_color, sidebar_bg, background_color, surface_color,
    text_color, muted_color, domain, support_email, website_url, resale_note, version
)
VALUES (
    'default',
    'FreakinADs',
    'Universal Ads Manager',
    'Hoooplaaa Incorporated',
    '∞↗',
    '🚀',
    '#A855F7',
    '#38BDF8',
    '#101522',
    '#151B28',
    '#1D2536',
    '#F8FAFC',
    '#94A3B8',
    'freakinads.hoooplaaa.space',
    'hoooplaaaincorporated@gmail.com',
    'https://hoooplaaa.space',
    'Digital Sales & Marketing Agency',
    '2.2.0'
) ON CONFLICT (id) DO UPDATE SET
    tagline = EXCLUDED.tagline,
    owner = EXCLUDED.owner,
    primary_color = EXCLUDED.primary_color,
    accent_color = EXCLUDED.accent_color,
    sidebar_bg = EXCLUDED.sidebar_bg,
    background_color = EXCLUDED.background_color,
    surface_color = EXCLUDED.surface_color,
    text_color = EXCLUDED.text_color,
    muted_color = EXCLUDED.muted_color,
    domain = EXCLUDED.domain,
    support_email = EXCLUDED.support_email,
    website_url = EXCLUDED.website_url,
    resale_note = EXCLUDED.resale_note,
    version = EXCLUDED.version,
    updated_at = TIMEZONE('utc'::text, NOW());
