import { GHLConfig } from "./config.js";
import {
  demoAdAccounts,
  demoAdGroups,
  demoAllCampaigns,
  demoLocations,
  demoSnapshots,
} from "./demo.js";

export interface AdAccount {
  id: string;
  name: string;
  type: string;
  status: string;
  balance: number;
  currency: string;
  dailyBudget: number;
  lifetimeSpend: number;
  ownerLocation: string;
}

export interface Campaign {
  id: string;
  name: string;
  adAccountId: string;
  adAccountName: string;
  platform: string;
  status: string;
  objective: string;
  dailyBudget: number;
  lifetimeBudget: number;
  spend: number;
  impressions: number;
  clicks: number;
  leads: number;
  appointments: number;
  pipelineValue: number;
  roi: number;
  startDate: string;
  endDate: string;
  tags: string[];
  locationId: string;
  locationName: string;
  headline?: string;
  adCopy?: string;
  cta?: string;
  landingUrl?: string;
  targetGeo?: string;
}

export interface AdGroup {
  id: string;
  campaignId: string;
  name: string;
  status: string;
  targeting: string;
  budgetShare: number;
  spend: number;
  results: number;
}

export interface SubAccount {
  id: string;
  name: string;
}

export interface ProbeResult {
  ok: boolean;
  code: number;
  ms: number;
  detail: string;
  sample?: Record<string, unknown>;
}

export interface PlatformInfo {
  key: string;
  label: string;
  blurb: string;
  connected: number;
  needsReauth: number;
  broken: boolean;
  status: string;
  lastSync: string;
  supportedByGhl: boolean;
  probe?: ProbeResult;
}

export interface AnalyticsSummary {
  spend: number;
  impressions: number;
  clicks: number;
  leads: number;
  pipelineValue: number;
  roi: number;
  ctr: number;
  cpc: number;
  cpl: number;
}

const ghlPlatforms = [
  { key: "google", label: "Google Ads", blurb: "Search, Display, YouTube & PMax via GHL native sync" },
  { key: "facebook", label: "Meta (Facebook / Instagram)", blurb: "Lead, conversion & retargeting campaigns incl. CTWA" },
  { key: "tiktok", label: "TikTok Ads", blurb: "Short-form video ads & Spark Ads" },
  { key: "linkedin", label: "LinkedIn Ads", blurb: "B2B lead-gen via Sponsored Content (GHL supported)" },
];

function truncate(s: string, n: number): string {
  return s.length <= n ? s : `${s.slice(0, n)}…`;
}

function pick(a: string, b: string): string {
  return a || b;
}

export class GHLClient {
  cfg: GHLConfig;
  private cached: SubAccount[] | null = null;
  private cacheT = 0;
  private demoList: Campaign[] = demoAllCampaigns().map((c) => ({ ...c, tags: [...c.tags] }));

  constructor(cfg: GHLConfig) {
    this.cfg = cfg;
  }

  connected(): boolean {
    return this.cfg.token !== "";
  }

  mode(): string {
    if (this.connected()) {
      return "LIVE (GoHighLevel private integration)";
    }
    return "DEMO (set GHL_TOKEN + GHL_LOCATION_ID to go live)";
  }

  private async doReq<T>(method: string, path: string, query?: Record<string, string>, body?: unknown): Promise<T> {
    let url = `${this.cfg.baseUrl}${path}`;
    if (query && Object.keys(query).length > 0) {
      url += `?${new URLSearchParams(query).toString()}`;
    }
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 25000);
    try {
      const res = await fetch(url, {
        method,
        headers: {
          Authorization: `Bearer ${this.cfg.token}`,
          Version: "2021-04-15",
          "Content-Type": "application/json",
          Accept: "application/json",
        },
        body: body !== undefined ? JSON.stringify(body) : undefined,
        signal: controller.signal,
      });
      const text = await res.text();
      if (!res.ok) {
        throw new Error(`ghl ${method} ${path} -> HTTP ${res.status}: ${truncate(text, 400)}`);
      }
      if (!text) return {} as T;
      return JSON.parse(text) as T;
    } finally {
      clearTimeout(timer);
    }
  }

  private async rawGet(pathWithQuery: string): Promise<{ statusCode: number; body: string }> {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 25000);
    try {
      const res = await fetch(`${this.cfg.baseUrl}${pathWithQuery}`, {
        method: "GET",
        headers: {
          Authorization: `Bearer ${this.cfg.token}`,
          Version: "2021-04-15",
          Accept: "application/json",
        },
        signal: controller.signal,
      });
      const body = await res.text();
      return { statusCode: res.status, body };
    } finally {
      clearTimeout(timer);
    }
  }

  async listLocations(): Promise<SubAccount[]> {
    if (!this.connected()) return demoLocations();
    if (this.cached && Date.now() - this.cacheT < 5 * 60 * 1000) {
      return this.cached;
    }
    try {
      const out = await this.doReq<{ locations?: Array<{ id: string; name: string }> }>(
        "GET",
        "/v2/agency/locations",
        { fud: "true" }
      );
      const list = (out.locations ?? []).map((l) => ({ id: l.id, name: l.name }));
      this.cached = list;
      this.cacheT = Date.now();
      return list;
    } catch {
      return [{ id: this.cfg.locationId, name: "Primary Location" }];
    }
  }

  async listAdAccounts(locationId: string): Promise<AdAccount[]> {
    const loc = pick(locationId, this.cfg.locationId);
    if (!this.connected()) return demoAdAccounts(loc);
    try {
      const out = await this.doReq<{ accounts?: AdAccount[] }>("GET", `/v2/ads/accounts/${loc}`);
      return out.accounts ?? [];
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      if (msg.includes("404") || msg.includes("403")) return [];
      throw err;
    }
  }

  async listCampaigns(locationId: string): Promise<Campaign[]> {
    if (!this.connected()) {
      const loc = pick(locationId, this.cfg.locationId);
      return loc ? this.demoList.filter((c) => c.locationId === loc) : this.demoList;
    }
    try {
      const out = await this.doReq<{ campaigns?: Campaign[] }>("GET", "/v2/ads/campaigns", {
        locationId: pick(locationId, this.cfg.locationId),
        limit: "100",
      });
      return out.campaigns ?? [];
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      if (msg.includes("404") || msg.includes("403")) return [];
      throw err;
    }
  }

  async createCampaign(loc: string, camp: Partial<Campaign>): Promise<Record<string, unknown>> {
    if (!this.connected()) {
      const locId = pick(camp.locationId || loc, demoLocations()[0]?.id || "loc-demo-1");
      const locObj = demoLocations().find((l) => l.id === locId);
      const plat = camp.platform || "google";
      const acctObj =
        demoAdAccounts(locId).find((a) => a.id === camp.adAccountId) ||
        demoAdAccounts(locId).find((a) => a.type === plat);
      const created: Campaign = {
        id: `demo-camp-${Date.now()}`,
        name: camp.name || "Untitled Campaign",
        adAccountId: camp.adAccountId || acctObj?.id || "act-g-9001",
        adAccountName: acctObj?.name || `${plat.toUpperCase()} Ad Account`,
        platform: plat,
        status: camp.status || "ACTIVE",
        objective: camp.objective || "Leads",
        dailyBudget: Number(camp.dailyBudget) || 50,
        lifetimeBudget: Number(camp.lifetimeBudget) || 0,
        spend: 0,
        impressions: 0,
        clicks: 0,
        leads: 0,
        appointments: 0,
        pipelineValue: 0,
        roi: 0,
        startDate: camp.startDate || new Date().toISOString().slice(0, 10),
        endDate: camp.endDate || "",
        tags: Array.isArray(camp.tags) && camp.tags.length > 0 ? camp.tags : [plat, "new"],
        locationId: locId,
        locationName: locObj?.name || "Agency Account",
        headline: camp.headline,
        adCopy: camp.adCopy,
        cta: camp.cta,
        landingUrl: camp.landingUrl,
        targetGeo: camp.targetGeo,
      };
      this.demoList.unshift(created);
      return { success: true, demo: true, id: created.id, campaign: created };
    }
    const payload = { ...camp, locationId: pick(loc, this.cfg.locationId) };
    return this.doReq<Record<string, unknown>>("POST", "/v2/ads/campaigns", undefined, payload);
  }

  async updateCampaign(id: string, patch: Record<string, unknown>): Promise<Record<string, unknown>> {
    if (!this.connected()) {
      const idx = this.demoList.findIndex((c) => c.id === id);
      if (idx !== -1) {
        this.demoList[idx] = { ...this.demoList[idx], ...(patch as Partial<Campaign>) };
      }
      return { success: true, demo: true };
    }
    return this.doReq<Record<string, unknown>>("PUT", `/v2/ads/campaigns/${id}`, undefined, patch);
  }

  async deleteCampaign(id: string): Promise<Record<string, unknown>> {
    if (!this.connected()) {
      this.demoList = this.demoList.filter((c) => c.id !== id);
      return { success: true, demo: true };
    }
    return this.doReq<Record<string, unknown>>("DELETE", `/v2/ads/campaigns/${id}`);
  }

  async toggleCampaignStatus(id: string, status: string): Promise<Record<string, unknown>> {
    return this.updateCampaign(id, { status });
  }

  async listAdGroups(campaignId: string): Promise<AdGroup[]> {
    if (!this.connected()) return demoAdGroups(campaignId);
    const out = await this.doReq<{ groups?: AdGroup[] }>("GET", "/v2/ads/group", { campaignId });
    return out.groups ?? [];
  }

  async listSnapshots(locationId: string): Promise<Record<string, unknown>[]> {
    if (!this.connected()) return demoSnapshots(pick(locationId, this.cfg.locationId));
    try {
      const out = await this.doReq<{ snapshots?: Record<string, unknown>[] }>(
        "POST",
        "/v2/ads/snapshot/list",
        undefined,
        { locationId: pick(locationId, this.cfg.locationId), limit: 50 }
      );
      return out.snapshots ?? [];
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      if (msg.includes("404") || msg.includes("403")) return [];
      throw err;
    }
  }

  async pipelineValue(locationId: string): Promise<number> {
    if (!this.connected()) return 184350;
    try {
      const out = await this.doReq<{ items?: Array<{ value: number }> }>(
        "GET",
        "/v1/pipelines/opportunities",
        {
          location_id: pick(locationId, this.cfg.locationId),
          status: "won",
          limit: "1000",
        }
      );
      return (out.items ?? []).reduce((sum, it) => sum + (it.value || 0), 0);
    } catch {
      return 0;
    }
  }

  async probePlatform(platform: string, locationId: string): Promise<ProbeResult> {
    const loc = pick(locationId, this.cfg.locationId);
    if (!this.connected()) {
      return {
        ok: true,
        code: 200,
        ms: 42,
        detail: "simulated probe (demo mode — set GHL_TOKEN to run real probes)",
      };
    }
    const candidates = [
      `/v2/ads/${platform}/accounts?${new URLSearchParams({ locationId: loc }).toString()}`,
      `/v2/ads/accounts/${loc}?${new URLSearchParams({ type: platform }).toString()}`,
    ];
    let last: ProbeResult = { ok: false, code: 0, ms: 0, detail: "no probe run" };
    for (const urlPath of candidates) {
      const start = Date.now();
      try {
        const res = await this.rawGet(urlPath);
        const ms = Date.now() - start;
        const ok = res.statusCode >= 200 && res.statusCode < 300;
        last = { ok, code: res.statusCode, ms, detail: truncate(res.body, 240) };
        if (ok) {
          try {
            last.sample = JSON.parse(res.body) as Record<string, unknown>;
          } catch {
            // ignore non-json
          }
          return last;
        }
        if (res.statusCode === 401 || res.statusCode === 403) {
          last.detail = `token rejected (check private-integration scopes): ${last.detail}`;
          return last;
        }
      } catch (err) {
        const ms = Date.now() - start;
        last = { ok: false, code: 0, ms, detail: err instanceof Error ? err.message : String(err) };
      }
    }
    return last;
  }

  async verifyPlatforms(locationId: string): Promise<PlatformInfo[]> {
    let accts: AdAccount[] = [];
    let acctErr: string | null = null;
    try {
      accts = await this.listAdAccounts(locationId);
    } catch (err) {
      acctErr = err instanceof Error ? err.message : String(err);
    }
    const now = new Date().toISOString();
    const out: PlatformInfo[] = [];
    for (const p of ghlPlatforms) {
      const pi: PlatformInfo = {
        key: p.key,
        label: p.label,
        blurb: p.blurb,
        connected: 0,
        needsReauth: 0,
        broken: false,
        status: "NOT_CONNECTED",
        lastSync: now,
        supportedByGhl: true,
      };
      for (const a of accts) {
        if (a.type.toLowerCase() === p.key) {
          const st = a.status.toUpperCase();
          if (st === "CONNECTED" || st === "ACTIVE") pi.connected++;
          else pi.needsReauth++;
        }
      }
      const pr = await this.probePlatform(p.key, locationId);
      pi.broken = !pr.ok;
      pi.probe = pr;
      if (pr.code === 404 && pi.connected === 0) pi.status = "NOT_CONNECTED";
      else if (!pr.ok) pi.status = "PROBE_FAILED";
      else if (pi.connected === 0) pi.status = "NOT_CONNECTED";
      else if (pi.needsReauth > 0) pi.status = "DEGRADED";
      else pi.status = "OPERATIONAL";
      out.push(pi);
    }
    if (acctErr) {
      for (const pi of out) {
        pi.status = "PROBE_FAILED";
        pi.blurb = `account list failed: ${acctErr}`;
      }
    }
    return out;
  }

  async verifyPlatformsNoProbe(locationId: string): Promise<PlatformInfo[]> {
    let accts: AdAccount[] = [];
    let acctErr: string | null = null;
    try {
      accts = await this.listAdAccounts(locationId);
    } catch (err) {
      acctErr = err instanceof Error ? err.message : String(err);
    }
    const now = new Date().toISOString();
    return ghlPlatforms.map((p) => {
      const pi: PlatformInfo = {
        key: p.key,
        label: p.label,
        blurb: p.blurb,
        connected: 0,
        needsReauth: 0,
        broken: false,
        status: "NOT_CONNECTED",
        lastSync: now,
        supportedByGhl: true,
      };
      for (const a of accts) {
        if (a.type.toLowerCase() === p.key) {
          const st = a.status.toUpperCase();
          if (st === "CONNECTED" || st === "ACTIVE") pi.connected++;
          else pi.needsReauth++;
        }
      }
      if (acctErr) pi.status = "PROBE_FAILED";
      else if (pi.connected === 0 && pi.needsReauth === 0) pi.status = "NOT_CONNECTED";
      else if (pi.needsReauth > 0) pi.status = "DEGRADED";
      else pi.status = "OPERATIONAL";
      return pi;
    });
  }
}
