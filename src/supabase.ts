import { BrandConfig, DefaultSupabaseURL } from "./config.js";
import type { Order } from "./orders.js";
import type { LandingPageDoc, VaultEntry } from "./ai.js";

export const DefaultSupabaseSchemaSQL = `-- =============================================================================
-- FreakinADs v2.0.0 — Complete Supabase Cloud Database Schema
-- Run in Supabase SQL Editor: https://supabase.com/dashboard/project/zggbcdhpfyrsuiqmfhzh/sql/new
-- Project URL: https://zggbcdhpfyrsuiqmfhzh.supabase.co
-- =============================================================================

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

CREATE TABLE IF NOT EXISTS public.vault (
    key TEXT PRIMARY KEY,
    category TEXT NOT NULL DEFAULT 'brief',
    title TEXT,
    data JSONB NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT TIMEZONE('utc'::text, NOW())
);

ALTER TABLE public.brand ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.landing_pages ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.vault ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS "Allow read brand" ON public.brand;
CREATE POLICY "Allow read brand" ON public.brand FOR SELECT USING (true);
DROP POLICY IF EXISTS "Allow write brand" ON public.brand;
CREATE POLICY "Allow write brand" ON public.brand FOR ALL USING (true) WITH CHECK (true);

DROP POLICY IF EXISTS "Allow read orders" ON public.orders;
CREATE POLICY "Allow read orders" ON public.orders FOR SELECT USING (true);
DROP POLICY IF EXISTS "Allow write orders" ON public.orders;
CREATE POLICY "Allow write orders" ON public.orders FOR ALL USING (true) WITH CHECK (true);

DROP POLICY IF EXISTS "Allow read landing_pages" ON public.landing_pages;
CREATE POLICY "Allow read landing_pages" ON public.landing_pages FOR SELECT USING (true);
DROP POLICY IF EXISTS "Allow write landing_pages" ON public.landing_pages;
CREATE POLICY "Allow write landing_pages" ON public.landing_pages FOR ALL USING (true) WITH CHECK (true);

DROP POLICY IF EXISTS "Allow read vault" ON public.vault;
CREATE POLICY "Allow read vault" ON public.vault FOR SELECT USING (true);
DROP POLICY IF EXISTS "Allow write vault" ON public.vault;
CREATE POLICY "Allow write vault" ON public.vault FOR ALL USING (true) WITH CHECK (true);
`;

export class SupabaseClient {
  private baseUrl: string;
  private apiKey: string;

  constructor(url: string, key: string) {
    const u = (url ?? "").trim().replace(/\/+$/, "");
    this.baseUrl = u || DefaultSupabaseURL;
    this.apiKey = (key ?? "").trim();
  }

  updateCredentials(url: string, key: string) {
    const u = (url ?? "").trim().replace(/\/+$/, "");
    if (u) {
      this.baseUrl = u;
    } else if (!this.baseUrl) {
      this.baseUrl = DefaultSupabaseURL;
    }
    if ((key ?? "").trim()) {
      this.apiKey = key.trim();
    }
  }

  url(): string {
    return this.baseUrl || DefaultSupabaseURL;
  }

  isConfigured(): boolean {
    return Boolean(this.baseUrl && this.apiKey);
  }

  private async req(method: string, endpoint: string, body?: unknown, prefer?: string): Promise<Response> {
    if (!this.isConfigured()) {
      throw new Error("supabase is not configured");
    }
    const headers: Record<string, string> = {
      apikey: this.apiKey,
      Authorization: `Bearer ${this.apiKey}`,
      "Content-Type": "application/json",
    };
    if (prefer) {
      headers.Prefer = prefer;
    }
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 10000);
    try {
      return await fetch(`${this.baseUrl}/rest/v1/${endpoint}`, {
        method,
        headers,
        body: body !== undefined ? JSON.stringify(body) : undefined,
        signal: controller.signal,
      });
    } finally {
      clearTimeout(timer);
    }
  }

  async saveBrand(b: BrandConfig): Promise<void> {
    const row = {
      id: "default",
      name: b.name,
      tagline: b.tagline,
      owner: b.owner,
      logo_text: b.logoText,
      favicon_emoji: b.faviconEmoji,
      primary_color: b.primaryColor,
      accent_color: b.accentColor,
      sidebar_bg: b.sidebarBg,
      background_color: b.backgroundColor,
      surface_color: b.surfaceColor,
      text_color: b.textColor,
      muted_color: b.mutedColor,
      domain: b.domain,
      support_email: b.supportEmail,
      website_url: b.websiteUrl,
      resale_note: b.resaleNote,
      version: b.version,
      data: b,
    };
    const resp = await this.req("POST", "brand?on_conflict=id", [row], "resolution=merge-duplicates");
    if (!resp.ok) {
      const txt = await resp.text();
      throw new Error(`supabase save brand failed (${resp.status}): ${txt}`);
    }
  }

  async loadBrand(): Promise<BrandConfig | null> {
    const resp = await this.req("GET", "brand?id=eq.default&select=*");
    if (!resp.ok) {
      const txt = await resp.text();
      throw new Error(`supabase load brand failed (${resp.status}): ${txt}`);
    }
    const rows = (await resp.json()) as Array<Record<string, unknown>>;
    if (!rows || rows.length === 0) return null;
    const r = rows[0];
    const data = r.data as BrandConfig | undefined;
    if (data && data.name) return data;
    return {
      name: String(r.name ?? ""),
      tagline: String(r.tagline ?? ""),
      owner: String(r.owner ?? ""),
      logoText: String(r.logo_text ?? ""),
      faviconEmoji: String(r.favicon_emoji ?? ""),
      primaryColor: String(r.primary_color ?? ""),
      accentColor: String(r.accent_color ?? ""),
      sidebarBg: String(r.sidebar_bg ?? ""),
      backgroundColor: String(r.background_color ?? ""),
      surfaceColor: String(r.surface_color ?? ""),
      textColor: String(r.text_color ?? ""),
      mutedColor: String(r.muted_color ?? ""),
      domain: String(r.domain ?? ""),
      supportEmail: String(r.support_email ?? ""),
      supportPhone: "",
      websiteUrl: String(r.website_url ?? ""),
      resaleNote: String(r.resale_note ?? ""),
      aiProvider: "",
      developerCredit: "",
      version: String(r.version ?? ""),
    };
  }

  async saveOrder(o: Order): Promise<void> {
    const row = {
      id: o.id,
      ref: o.ref,
      client_name: o.clientName,
      client_email: o.clientEmail,
      client_company: o.clientCompany ?? "",
      location_id: o.locationId ?? "",
      service_type: o.serviceType,
      priority: o.priority,
      status: o.status,
      budget: o.budget,
      currency: o.currency,
      assignee: o.assignee,
      deliverable_campaign_id: o.deliverableCampaignId,
      delivery_note: o.deliveryNote,
      rating: o.rating,
      feedback: o.feedback,
      raw_order: o,
    };
    const resp = await this.req("POST", "orders?on_conflict=id", [row], "resolution=merge-duplicates");
    if (!resp.ok) {
      const txt = await resp.text();
      throw new Error(`supabase save order failed (${resp.status}): ${txt}`);
    }
  }

  async loadOrders(): Promise<Record<string, Order>> {
    const resp = await this.req("GET", "orders?select=*");
    if (!resp.ok) {
      const txt = await resp.text();
      throw new Error(`supabase load orders failed (${resp.status}): ${txt}`);
    }
    const rows = (await resp.json()) as Array<{ raw_order?: Order }>;
    const out: Record<string, Order> = {};
    for (const r of rows) {
      if (r.raw_order && r.raw_order.id) {
        out[r.raw_order.id] = r.raw_order;
      }
    }
    return out;
  }

  async saveLandingPage(doc: LandingPageDoc): Promise<void> {
    if (!doc || !this.isConfigured()) return;
    const row = {
      slug: doc.slug,
      title: doc.title,
      offer: doc.offer,
      niche: doc.niche,
      headline: doc.headline,
      subheadline: doc.subheadline,
      cta: doc.cta,
      preview_url: doc.previewUrl,
      html: doc.html,
      raw_doc: doc,
    };
    const resp = await this.req("POST", "landing_pages?on_conflict=slug", [row], "resolution=merge-duplicates");
    if (!resp.ok) {
      const txt = await resp.text();
      throw new Error(`supabase save landing_page failed (${resp.status}): ${txt}`);
    }
  }

  async loadLandingPages(): Promise<Record<string, LandingPageDoc>> {
    const resp = await this.req("GET", "landing_pages?select=*");
    if (!resp.ok) {
      const txt = await resp.text();
      throw new Error(`supabase load landing_pages failed (${resp.status}): ${txt}`);
    }
    const rows = (await resp.json()) as Array<Record<string, unknown>>;
    const out: Record<string, LandingPageDoc> = {};
    for (const r of rows) {
      const rawDoc = r.raw_doc as LandingPageDoc | undefined;
      if (rawDoc && rawDoc.slug) {
        out[rawDoc.slug] = rawDoc;
      } else if (r.slug) {
        out[String(r.slug)] = {
          slug: String(r.slug),
          title: String(r.title ?? ""),
          offer: String(r.offer ?? ""),
          niche: String(r.niche ?? ""),
          headline: String(r.headline ?? ""),
          subheadline: String(r.subheadline ?? ""),
          cta: String(r.cta ?? ""),
          previewUrl: String(r.preview_url ?? ""),
          html: String(r.html ?? ""),
          createdAt: String(r.created_at ?? new Date().toISOString()),
        };
      }
    }
    return out;
  }

  async saveVaultEntry(v: VaultEntry): Promise<void> {
    if (!v || !this.isConfigured()) return;
    const row = {
      key: v.key,
      category: v.category,
      title: v.title,
      data: v.data,
    };
    const resp = await this.req("POST", "vault?on_conflict=key", [row], "resolution=merge-duplicates");
    if (!resp.ok) {
      const txt = await resp.text();
      throw new Error(`supabase save vault failed (${resp.status}): ${txt}`);
    }
  }

  async loadVaultEntries(): Promise<Record<string, VaultEntry>> {
    const resp = await this.req("GET", "vault?select=*");
    if (!resp.ok) {
      const txt = await resp.text();
      throw new Error(`supabase load vault failed (${resp.status}): ${txt}`);
    }
    const rows = (await resp.json()) as Array<{ key?: string; category?: string; title?: string; data?: Record<string, unknown> }>;
    const out: Record<string, VaultEntry> = {};
    for (const r of rows) {
      if (r.key) {
        out[r.key] = {
          key: r.key,
          category: r.category ?? "brief",
          title: r.title ?? "",
          data: r.data ?? {},
          updatedAt: new Date().toISOString(),
        };
      }
    }
    return out;
  }

  async health(): Promise<boolean> {
    if (!this.isConfigured()) return false;
    try {
      const resp = await this.req("GET", "brand?limit=1");
      return resp.status < 400 || resp.status === 404;
    } catch {
      return false;
    }
  }
}
