-- =============================================================================
-- FreakinADs — Supabase Database Schema
-- Run this in your Supabase SQL Editor (https://app.supabase.com)
-- Project: https://zggbcdhpfyrsuiqmfhzh.supabase.co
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

-- 2. Orders table (Client Request Engine & Ops Console)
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

-- 3. Row Level Security (RLS) & Access Policies
ALTER TABLE public.brand ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.orders ENABLE ROW LEVEL SECURITY;

-- Brand policies: read is open for branding; write allowed for anon/service key
DROP POLICY IF EXISTS "Allow read brand" ON public.brand;
CREATE POLICY "Allow read brand" ON public.brand FOR SELECT USING (true);

DROP POLICY IF EXISTS "Allow write brand" ON public.brand;
CREATE POLICY "Allow write brand" ON public.brand FOR ALL USING (true) WITH CHECK (true);

-- Orders policies: read/write allowed for anon/service key
DROP POLICY IF EXISTS "Allow read orders" ON public.orders;
CREATE POLICY "Allow read orders" ON public.orders FOR SELECT USING (true);

DROP POLICY IF EXISTS "Allow write orders" ON public.orders;
CREATE POLICY "Allow write orders" ON public.orders FOR ALL USING (true) WITH CHECK (true);

-- Insert default brand if table is empty
INSERT INTO public.brand (id, name, tagline, owner, logo_text, favicon_emoji, primary_color, accent_color, sidebar_bg, background_color, surface_color, text_color, muted_color, domain, support_email, website_url, resale_note, version)
VALUES (
    'default',
    'FreakinADs',
    'Agency Ad Command Center',
    'BhaiSazzaD',
    'F!ADs',
    '⚡',
    '#7C3AED',
    '#22D3EE',
    '#0F0B1E',
    '#141021',
    '#1D1730',
    '#EDE9FE',
    '#9A8FB8',
    'freakinads.bhaisazzad.io',
    'support@bhaisazzad.io',
    'https://bhaisazzad.io',
    'White-label ad management powered by GoHighLevel — built for agencies to manage & resell.',
    '1.0.0'
) ON CONFLICT (id) DO NOTHING;
