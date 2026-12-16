import { type BrandConfig, DefaultSupabaseURL } from "./config.js";
import type { Order } from "./orders.js";
import type { LandingPageDoc, VaultEntry } from "./ai.js";

export const DefaultSupabaseSchemaSQL = `-- =============================================================================
-- FreakinADs v2.2.0 — Complete Supabase Cloud Database Schema
-- Run in your Supabase Dashboard SQL Editor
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

CREATE INDEX IF NOT EXISTS idx_vault_category ON public.vault (category);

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
`;

export interface TableSchemaCheck {
  table: string;
  ready: boolean;
  status: number;
  error?: string;
}

export interface SupabaseSchemaStatus {
  configured: boolean;
  url: string;
  allTablesReady: boolean;
  tables: TableSchemaCheck[];
}

export class SupabaseClient {
  private url: string;
  private key: string;

  constructor(url: string, key: string) {
    const u = url.trim().replace(/\/+$/, "");
    this.url = u || DefaultSupabaseURL;
    this.key = key.trim();
  }

  updateCredentials(url: string, key: string): void {
    const u = url.trim().replace(/\/+$/, "");
    if (u) this.url = u;
    else if (!this.url) this.url = DefaultSupabaseURL;
    if (key.trim()) this.key = key.trim();
  }

  getURL(): string {
    return this.url || DefaultSupabaseURL;
  }

  isConfigured(): boolean {
    return Boolean(this.url && this.key);
  }

  private async req(method: string, endpoint: string, body?: unknown, prefer?: string): Promise<Response> {
    if (!this.isConfigured()) {
      throw new Error("supabase is not configured");
    }
    const headers: Record<string, string> = {
      apikey: this.key,
      Authorization: `Bearer ${this.key}`,
      "Content-Type": "application/json",
    };
    if (prefer) headers["Prefer"] = prefer;

    const ctrl = new AbortController();
    const timer = setTimeout(() => ctrl.abort(), 10000);
    try {
      return await fetch(`${this.url}/rest/v1/${endpoint}`, {
        method,
        headers,
        body: body !== undefined ? JSON.stringify(body) : undefined,
        signal: ctrl.signal,
      });
    } finally {
      clearTimeout(timer);
    }
  }

  async checkSchemaStatus(): Promise<SupabaseSchemaStatus> {
    const tableNames = ["brand", "orders", "landing_pages", "vault"];
    if (!this.isConfigured()) {
      return {
        configured: false,
        url: this.getURL(),
        allTablesReady: false,
        tables: tableNames.map((table) => ({ table, ready: false, status: 0, error: "not configured" })),
      };
    }

    const tables: TableSchemaCheck[] = [];
    for (const table of tableNames) {
      try {
        const resp = await this.req("GET", `${table}?limit=1`);
        if (resp.ok) {
          tables.push({ table, ready: true, status: resp.status });
        } else {
          const text = await resp.text();
          tables.push({ table, ready: false, status: resp.status, error: text.slice(0, 200) });
        }
      } catch (err) {
        tables.push({
          table,
          ready: false,
          status: 0,
          error: err instanceof Error ? err.message : String(err),
        });
      }
    }

    return {
      configured: true,
      url: this.getURL(),
      allTablesReady: tables.every((t) => t.ready),
      tables,
    };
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
      throw new Error(`supabase save brand failed (${resp.status}): ${await resp.text()}`);
    }
  }

  async loadBrand(): Promise<BrandConfig | null> {
    const resp = await this.req("GET", "brand?id=eq.default&select=*");
    if (!resp.ok) {
      throw new Error(`supabase load brand failed (${resp.status}): ${await resp.text()}`);
    }
    const rows = (await resp.json()) as Array<Record<string, unknown>>;
    if (!rows.length) return null;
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
      throw new Error(`supabase save order failed (${resp.status}): ${await resp.text()}`);
    }
  }

  async loadOrders(): Promise<Record<string, Order>> {
    const resp = await this.req("GET", "orders?select=*");
    if (!resp.ok) {
      throw new Error(`supabase load orders failed (${resp.status}): ${await resp.text()}`);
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
      throw new Error(`supabase save landing_page failed (${resp.status}): ${await resp.text()}`);
    }
  }

  async loadLandingPages(): Promise<Record<string, LandingPageDoc>> {
    const resp = await this.req("GET", "landing_pages?select=*");
    if (!resp.ok) {
      throw new Error(`supabase load landing_pages failed (${resp.status}): ${await resp.text()}`);
    }
    const rows = (await resp.json()) as Array<Record<string, unknown>>;
    const out: Record<string, LandingPageDoc> = {};
    for (const r of rows) {
      const raw = r.raw_doc as LandingPageDoc | undefined;
      if (raw && raw.slug) {
        out[raw.slug] = raw;
      } else if (typeof r.slug === "string" && r.slug) {
        out[r.slug] = {
          slug: r.slug,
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
      throw new Error(`supabase save vault failed (${resp.status}): ${await resp.text()}`);
    }
  }

  async loadVaultEntries(): Promise<Record<string, VaultEntry>> {
    const resp = await this.req("GET", "vault?select=*");
    if (!resp.ok) {
      throw new Error(`supabase load vault failed (${resp.status}): ${await resp.text()}`);
    }
    const rows = (await resp.json()) as Array<Record<string, unknown>>;
    const out: Record<string, VaultEntry> = {};
    for (const r of rows) {
      if (typeof r.key === "string" && r.key) {
        out[r.key] = {
          key: r.key,
          category: String(r.category ?? "brief"),
          title: String(r.title ?? ""),
          data: (r.data as Record<string, unknown>) ?? {},
          updatedAt: new Date().toISOString(),
        };
      }
    }
    return out;
  }

  async tryExecuteSchemaSQL(sql: string): Promise<{ executed: boolean; method?: string; error?: string }> {
    if (!this.isConfigured()) {
      return { executed: false, error: "supabase is not configured" };
    }
    // 1. Check if a custom SQL RPC exists on PostgREST
    for (const rpcName of ["exec_sql", "run_sql", "execute_sql"]) {
      for (const paramName of ["sql", "query", "sql_query"]) {
        try {
          const resp = await this.req("POST", `rpc/${rpcName}`, { [paramName]: sql });
          if (resp.ok) {
            return { executed: true, method: `rpc/${rpcName}` };
          }
        } catch {
          // ignore
        }
      }
    }
    // 2. Check pg-meta query endpoint (normally blocked on hosted Supabase without Management API token)
    try {
      const ctrl = new AbortController();
      const timer = setTimeout(() => ctrl.abort(), 8000);
      try {
        const resp = await fetch(`${this.url}/pg/query`, {
          method: "POST",
          headers: {
            apikey: this.key,
            Authorization: `Bearer ${this.key}`,
            "Content-Type": "application/json",
          },
          body: JSON.stringify({ query: sql }),
          signal: ctrl.signal,
        });
        if (resp.ok) {
          return { executed: true, method: "pg/query" };
        }
      } finally {
        clearTimeout(timer);
      }
    } catch {
      // ignore
    }

    return {
      executed: false,
      error:
        "Supabase service_role REST key cannot run DDL (CREATE TABLE) directly without a Postgres connection string, Management API token, or SQL Editor execution.",
    };
  }

  async inspectOpenAPIPaths(): Promise<string[]> {
    if (!this.isConfigured()) return [];
    try {
      const resp = await this.req("GET", "");
      if (!resp.ok) return [];
      const spec = (await resp.json()) as { paths?: Record<string, unknown> };
      return Object.keys(spec.paths ?? {});
    } catch {
      return [];
    }
  }

  async health(): Promise<boolean> {
    if (!this.isConfigured()) return false;
    try {
      const status = await this.checkSchemaStatus();
      return status.allTablesReady;
    } catch {
      return false;
    }
  }
}
