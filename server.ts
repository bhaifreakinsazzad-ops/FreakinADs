import "dotenv/config";
import fs from "node:fs";
import path from "node:path";
import os from "node:os";
import crypto from "node:crypto";
import dns from "node:dns/promises";
import express, { NextFunction, Request, Response } from "express";
import {
  BrandConfig,
  cleanEnv,
  DefaultBase,
  DefaultBrand,
  DefaultPort,
  DefaultSupabaseURL,
  EnvKeys,
  escapeHtml,
  GHLConfig,
  maskIfSet,
  orDefault,
  round2,
  sanitizeBrandDomain,
  sanitizeHex,
  sanitizeLogoUrl,
  sanitizeWebUrl,
  validateBrandImageDataUrl,
} from "./src/config.js";
import { GHLClient, PlatformInfo } from "./src/ghl.js";
import { OrderStore, publicView, sampleShowcaseOrders } from "./src/orders.js";
import { DefaultSupabaseSchemaSQL, SupabaseClient } from "./src/supabase.js";
import { AIEngine, AIChatReq, OCRReceiptReq, parseBanglaReceipt, VaultEntry } from "./src/ai.js";
import { OpsMonitor, verifyWebhookSignature } from "./src/ops-monitor.js";

const ROOT_DIR = process.cwd();
const TEMPLATE_PATH = path.join(ROOT_DIR, "public", "template.html");
const BRAND_FILE = path.join(ROOT_DIR, "brand.json");
const PAYMENT_QR_PATH = path.join(ROOT_DIR, "assets", "payment-qr.jpg");
const BRAND_LOGO_PATH = path.join(ROOT_DIR, "assets", "brand-logo.jpg");

const indexTemplate = fs.readFileSync(TEMPLATE_PATH, "utf8");
const paymentQRBytes = fs.existsSync(PAYMENT_QR_PATH) ? fs.readFileSync(PAYMENT_QR_PATH) : Buffer.alloc(0);
const brandLogoBytes = fs.existsSync(BRAND_LOGO_PATH) ? fs.readFileSync(BRAND_LOGO_PATH) : Buffer.alloc(0);
let customLogoBytes: Buffer | null = null;
let customLogoMime = "image/jpeg";

function resolveDataDir(): string {
  const configured = cleanEnv(EnvKeys.DataDir, "");
  if (configured) return configured;
  const localData = path.join(ROOT_DIR, "data");
  try {
    fs.mkdirSync(localData, { recursive: true });
    return localData;
  } catch {
    return path.join(os.tmpdir(), "freakinads-data");
  }
}

function resolveSupabaseEnv() {
  let sbURL = cleanEnv(EnvKeys.SupabaseURL, "");
  for (const k of ["NEXT_PUBLIC_SUPABASE_URL", "SUPABASE_PROJECT_URL"]) {
    if (!sbURL) sbURL = cleanEnv(k, "");
  }
  if (!sbURL) sbURL = DefaultSupabaseURL;

  let sbKey = cleanEnv(EnvKeys.SupabaseKey, "");
  for (const k of [
    "SUPABASE_ANON_KEY",
    "SUPABASE_SERVICE_ROLE_KEY",
    "SUPABASE_SERVICE_KEY",
    "NEXT_PUBLIC_SUPABASE_ANON_KEY",
    "NEXT_PUBLIC_SUPABASE_PUBLISHABLE_DEFAULT_KEY",
    "NEXT_PUBLIC_SUPABASE_KEY",
    "SUPABASE_PUBLISHABLE_KEY",
    "SUPABASE_SECRET_KEY",
    "SUPABASE_API_KEY",
  ]) {
    if (!sbKey) sbKey = cleanEnv(k, "");
  }
  return { sbURL: sbURL.replace(/\/+$/, ""), sbKey };
}

const dataDir = resolveDataDir();
const { sbURL, sbKey } = resolveSupabaseEnv();

const cfg: GHLConfig = {
  token: cleanEnv(EnvKeys.Token, ""),
  locationId: cleanEnv(EnvKeys.Location, ""),
  baseUrl: cleanEnv(EnvKeys.BaseURL, DefaultBase),
  opsToken: cleanEnv(EnvKeys.OpsToken, ""),
  dataDir,
  supabaseUrl: sbURL,
  supabaseKey: sbKey,
  puterToken: cleanEnv(EnvKeys.PuterToken, ""),
};

const ghl = new GHLClient(cfg);
let sb: SupabaseClient | null = cfg.supabaseUrl && cfg.supabaseKey ? new SupabaseClient(cfg.supabaseUrl, cfg.supabaseKey) : null;
const orders = new OrderStore(cfg.dataDir, sb);
let brand: BrandConfig = { ...DefaultBrand };

const customLogoExts: Array<{ ext: string; mime: string }> = [
  { ext: "png", mime: "image/png" },
  { ext: "jpg", mime: "image/jpeg" },
  { ext: "webp", mime: "image/webp" },
  { ext: "gif", mime: "image/gif" },
];

function customLogoPath(ext: string): string {
  return path.join(cfg.dataDir, `custom-brand-logo.${ext}`);
}

function loadCustomLogoFromDisk() {
  for (const item of customLogoExts) {
    const p = customLogoPath(item.ext);
    try {
      if (fs.existsSync(p)) {
        const buf = fs.readFileSync(p);
        if (buf.length > 0 && buf.length <= 2 * 1024 * 1024) {
          customLogoBytes = buf;
          customLogoMime = item.mime;
          return;
        }
      }
    } catch {
      // ignore
    }
  }
  customLogoBytes = null;
  customLogoMime = "image/jpeg";
}

function clearCustomLogoFiles() {
  for (const item of customLogoExts) {
    const p = customLogoPath(item.ext);
    try {
      if (fs.existsSync(p)) fs.unlinkSync(p);
    } catch {
      // ignore
    }
  }
  customLogoBytes = null;
  customLogoMime = "image/jpeg";
}

loadCustomLogoFromDisk();

const ai = new AIEngine(
  ghl,
  orders,
  () => sb,
  () => ({ ...brand })
);

const WEBHOOK_SECRET = cleanEnv("WEBHOOK_SECRET", "");
const opsMonitor = new OpsMonitor(cfg.dataDir);

function registerBackgroundSyncTasks() {
  opsMonitor.registerTask({
    id: "ghl_campaigns_sync",
    name: "GHL Campaigns & Accounts Sync",
    category: "GHL",
    description: "Pulls active campaigns, sub-accounts, and ad accounts from GoHighLevel (or local demo store).",
    scheduleLabel: "Every 5 min",
    intervalMs: 5 * 60 * 1000,
    enabled: true,
    handler: async () => {
      const start = Date.now();
      try {
        const [locs, camps, accts] = await Promise.all([
          ghl.listLocations(),
          ghl.listCampaigns(""),
          ghl.listAdAccounts(""),
        ]);
        opsMonitor.recordGhlMetric(Date.now() - start, null);
        return {
          status: ghl.connected() ? "SUCCESS" : "WARNING",
          itemsProcessed: camps.length + accts.length,
          summary: `${ghl.connected() ? "Live GHL" : "Demo"} sync: ${locs.length} locations, ${camps.length} campaigns, ${accts.length} ad accounts`,
        };
      } catch (err) {
        const msg = err instanceof Error ? err.message : String(err);
        opsMonitor.recordGhlMetric(Date.now() - start, msg);
        throw err;
      }
    },
  });

  opsMonitor.registerTask({
    id: "ghl_platform_probes",
    name: "Multi-Channel Platform Probes",
    category: "GHL",
    description: "Verifies API connectivity across Google Ads, Meta (FB/IG), TikTok, and LinkedIn integrations.",
    scheduleLabel: "Every 10 min",
    intervalMs: 10 * 60 * 1000,
    enabled: true,
    handler: async () => {
      const start = Date.now();
      const board = await buildBoard(true);
      const okCount = board.platforms.filter((p) => p.status === "OPERATIONAL" || (p.probe && p.probe.ok)).length;
      const failedCount = board.platforms.filter((p) => p.status === "PROBE_FAILED" || p.broken).length;
      opsMonitor.recordGhlMetric(Date.now() - start, failedCount > 0 ? `${failedCount} platform probe(s) failing` : null);
      return {
        status: failedCount > 0 ? "WARNING" : "SUCCESS",
        itemsProcessed: board.platforms.length,
        summary: `Probed ${board.platforms.length} channels: ${okCount} healthy, ${failedCount} failing`,
      };
    },
  });

  opsMonitor.registerTask({
    id: "supabase_orders_sync",
    name: "Supabase & Orders Store Sync",
    category: "DATABASE",
    description: "Checks cloud database health and reconciles persisted order desk records.",
    scheduleLabel: "Every 5 min",
    intervalMs: 5 * 60 * 1000,
    enabled: true,
    handler: async () => {
      const totalOrders = orders.list().length;
      if (!sb || !sb.isConfigured()) {
        return {
          status: "WARNING",
          itemsProcessed: totalOrders,
          summary: `Local JSON store active (${totalOrders} orders); Supabase key not configured`,
        };
      }
      const healthy = await sb.health();
      if (!healthy) {
        throw new Error("Supabase health check returned unreachable");
      }
      await orders.syncFromSupabase();
      const syncedCount = orders.list().length;
      return {
        status: "SUCCESS",
        itemsProcessed: syncedCount,
        summary: `Supabase healthy — ${syncedCount} order(s) synced`,
      };
    },
  });

  opsMonitor.registerTask({
    id: "ai_catalog_refresh",
    name: "AI Model Catalog Refresh",
    category: "AI",
    description: "Refreshes cached Puter.js / FreakinAI model registry metadata for the Ad Studio.",
    scheduleLabel: "Every 30 min",
    intervalMs: 30 * 60 * 1000,
    enabled: true,
    handler: async () => {
      const models = await ai.fetchPuterModels();
      return {
        status: "SUCCESS",
        itemsProcessed: models.length,
        summary: `AI catalog verified: ${models.length} models ready (zero-login active)`,
      };
    },
  });

  opsMonitor.registerTask({
    id: "webhook_queue_audit",
    name: "Webhook Log & Health Audit",
    category: "WEBHOOKS",
    description: "Audits recent inbound webhook delivery statuses, error rate, and signature checks.",
    scheduleLabel: "Every 15 min",
    intervalMs: 15 * 60 * 1000,
    enabled: true,
    handler: async () => {
      const ws = opsMonitor.webhookStats();
      const hasFailures = ws.failed > 0;
      return {
        status: hasFailures ? "WARNING" : "SUCCESS",
        itemsProcessed: ws.total,
        summary: `${ws.total} logged events (${ws.processed} processed, ${ws.failed} failed, avg ${ws.avgLatencyMs}ms)`,
      };
    },
  });
}

function processWebhookEvent(source: string, eventType: string, payload: unknown): { ok: boolean; status: "PROCESSED" | "IGNORED" | "FAILED"; summary: string } {
  const safeSrc = source.toLowerCase();
  const safeEvt = (eventType || "generic.event").toLowerCase();
  if (payload && typeof payload === "object" && (payload as { simulateFailure?: boolean }).simulateFailure === true) {
    return { ok: false, status: "FAILED", summary: `Simulated downstream processing failure for ${safeSrc}:${safeEvt}` };
  }
  if (safeSrc === "ghl") {
    if (safeEvt.includes("opportunity") || safeEvt.includes("lead") || safeEvt.includes("contact")) {
      return { ok: true, status: "PROCESSED", summary: `Ingested GHL ${safeEvt} event for attribution queue` };
    }
    if (safeEvt.includes("campaign")) {
      void opsMonitor.runTask("ghl_campaigns_sync", "manual");
      return { ok: true, status: "PROCESSED", summary: `Queued GHL campaign sync from ${safeEvt}` };
    }
    return { ok: true, status: "PROCESSED", summary: `Logged GHL webhook event: ${safeEvt}` };
  }
  if (safeSrc === "bangla_qr" || safeEvt.includes("payment")) {
    const trx = payload && typeof payload === "object" ? String((payload as Record<string, unknown>).transactionId ?? "").trim() : "";
    return {
      ok: true,
      status: "PROCESSED",
      summary: trx ? `Logged payment confirmation webhook (TrxID ${trx.slice(0, 24)})` : `Logged payment webhook (${safeEvt})`,
    };
  }
  if (safeSrc === "meta" || safeSrc === "facebook" || safeSrc === "google" || safeSrc === "tiktok" || safeSrc === "linkedin") {
    return { ok: true, status: "PROCESSED", summary: `Captured ${safeSrc.toUpperCase()} ad platform callback (${safeEvt})` };
  }
  return { ok: true, status: "IGNORED", summary: `Logged unrecognized webhook source "${safeSrc}" (${safeEvt})` };
}

registerBackgroundSyncTasks();

function upgradeLegacyDefault(b: BrandConfig): BrandConfig {
  if (
    b &&
    b.name === "FreakinADs" &&
    (b.version === "1.0.0" || b.version === "2.0.0" || b.version === "2.1.0" || b.owner === "BhaiSazzaD" || b.primaryColor === "#7C3AED")
  ) {
    return { ...DefaultBrand };
  }
  return b;
}

async function loadBrand() {
  if (sb && sb.isConfigured()) {
    try {
      const remote = await sb.loadBrand();
      if (remote && remote.name) {
        brand = upgradeLegacyDefault(remote);
        console.log(`brand: loaded persisted brand "${brand.name}" from Supabase`);
        return;
      }
    } catch {
      // fallback to local
    }
  }
  try {
    if (fs.existsSync(BRAND_FILE)) {
      const parsed = JSON.parse(fs.readFileSync(BRAND_FILE, "utf8")) as BrandConfig;
      if (parsed && parsed.name) {
        brand = upgradeLegacyDefault(parsed);
        console.log(`brand: loaded persisted brand "${brand.name}"`);
      }
    }
  } catch {
    // ignore
  }
}

function saveBrand(b: BrandConfig) {
  try {
    fs.writeFileSync(BRAND_FILE, JSON.stringify(b, null, 2), "utf8");
  } catch (err) {
    console.warn("brand: could not persist locally:", err);
  }
  if (sb && sb.isConfigured()) {
    void sb.saveBrand(b).catch((err) => console.warn("brand: could not persist to Supabase:", err));
  }
}

function renderIndex(b: BrandConfig): string {
  const brandJsonSafe = JSON.stringify(b).replace(/<\//g, "<\\/");
  const replacements: Record<string, string> = {
    "@@NAME@@": escapeHtml(b.name),
    "@@EMOJI@@": escapeHtml(b.faviconEmoji),
    "@@PRIMARY@@": sanitizeHex(b.primaryColor),
    "@@ACCENT@@": sanitizeHex(b.accentColor),
    "@@SIDEBAR@@": sanitizeHex(b.sidebarBg),
    "@@BG@@": sanitizeHex(b.backgroundColor),
    "@@SURFACE@@": sanitizeHex(b.surfaceColor),
    "@@TEXT@@": sanitizeHex(b.textColor),
    "@@MUTED@@": sanitizeHex(b.mutedColor),
    "@@BRANDJSON@@": brandJsonSafe,
  };
  return indexTemplate.replace(/@@(NAME|EMOJI|PRIMARY|ACCENT|SIDEBAR|BG|SURFACE|TEXT|MUTED|BRANDJSON)@@/g, (m) => replacements[m] ?? m);
}

interface PlatformBoard {
  mode: string;
  checkedAt: string;
  allOperational: boolean;
  platforms: PlatformInfo[];
}

let cachedBoard: PlatformBoard | null = null;

async function buildBoard(liveProbes: boolean): Promise<PlatformBoard> {
  const plats = liveProbes ? await ghl.verifyPlatforms("") : await ghl.verifyPlatformsNoProbe("");
  const allOperational = plats.every((p) => p.status === "OPERATIONAL");
  const board: PlatformBoard = {
    mode: ghl.mode(),
    checkedAt: new Date().toISOString(),
    allOperational,
    platforms: plats,
  };
  cachedBoard = board;
  return board;
}

const app = express();
app.use(
  express.json({
    limit: "15mb",
    verify: (req: Request & { rawBody?: string }, _res: Response, buf: Buffer) => {
      if (req.originalUrl && req.originalUrl.startsWith("/api/webhooks/")) {
        req.rawBody = buf.toString("utf8");
      }
    },
  })
);

// CORS
app.use((req: Request, res: Response, next: NextFunction) => {
  res.setHeader("Access-Control-Allow-Origin", "*");
  res.setHeader("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS");
  res.setHeader("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Ops-Token, X-Puter-Token, X-Webhook-Signature, X-Hub-Signature-256");
  if (req.method === "OPTIONS") {
    res.status(204).end();
    return;
  }
  next();
});

function timingSafeEqualToken(provided: string, expected: string): boolean {
  const a = crypto.createHash("sha256").update(provided, "utf8").digest();
  const b = crypto.createHash("sha256").update(expected, "utf8").digest();
  return crypto.timingSafeEqual(a, b);
}

function opsGuard(req: Request, res: Response, next: NextFunction) {
  if (ghl.cfg.opsToken) {
    let tok = req.header("X-Ops-Token") ?? "";
    if (!tok) {
      const auth = req.header("Authorization") ?? "";
      tok = auth.startsWith("Bearer ") ? auth.slice(7) : "";
    }
    if (!tok || !timingSafeEqualToken(tok.toLowerCase(), ghl.cfg.opsToken.toLowerCase())) {
      res.status(401).json({ error: "invalid or missing ops token" });
      return;
    }
  }
  next();
}

function getLocation(req: Request): string {
  return typeof req.query.location === "string" ? req.query.location : "";
}

// --- Root SPA ---
app.get("/", (_req, res) => {
  res.setHeader("Content-Type", "text/html; charset=utf-8");
  res.send(renderIndex(brand));
});

// --- Branding ---
function buildPortalDnsInstructions(b: BrandConfig) {
  const portalDomain = sanitizeBrandDomain(b.portalDomain ?? "");
  const fallbackTarget = sanitizeBrandDomain(b.domain ?? "") || "freakinads.hoooplaaa.space";
  const expectedCname = sanitizeBrandDomain(b.portalDomainDnsTarget ?? "") || `cname.${fallbackTarget}`;
  const hash = crypto.createHash("sha256").update(`${b.name}|${portalDomain || fallbackTarget}`).digest("hex").slice(0, 16);
  const subLabel = portalDomain ? portalDomain.split(".")[0] : "portal";
  return {
    portalDomain,
    portalUrl: portalDomain ? `https://${portalDomain}` : "",
    status: portalDomain ? (b.portalDomainStatus || "pending_dns") : "unconfigured",
    checkedAt: b.portalDomainCheckedAt || "",
    sslEnabled: b.portalSslEnabled !== false,
    expectedCname,
    records: [
      { type: "CNAME", host: subLabel, value: expectedCname, purpose: "Routes custom client portal traffic" },
      { type: "TXT", host: `_portal-verify.${subLabel}`, value: `fad-verify=${hash}`, purpose: "Domain ownership proof" },
    ],
  };
}

app.get("/api/brand", (_req, res) => {
  res.json(brand);
});

app.post("/api/brand", (req, res) => {
  const incoming = (req.body ?? {}) as Partial<BrandConfig>;
  const merged: BrandConfig = { ...brand };
  const textKeys: Array<keyof BrandConfig> = [
    "name",
    "tagline",
    "owner",
    "logoText",
    "faviconEmoji",
    "supportEmail",
    "supportPhone",
    "resaleNote",
    "aiProvider",
    "developerCredit",
    "portalHeadline",
  ];
  for (const k of textKeys) {
    const val = incoming[k];
    if (typeof val === "string") {
      const trimmed = val.trim().slice(0, 200);
      if (trimmed !== "" || k === "portalHeadline" || k === "logoText") {
        (merged as unknown as Record<string, string>)[k] = trimmed;
      }
    }
  }

  const colorKeys: Array<keyof BrandConfig> = [
    "primaryColor",
    "accentColor",
    "sidebarBg",
    "backgroundColor",
    "surfaceColor",
    "textColor",
    "mutedColor",
  ];
  for (const ck of colorKeys) {
    const val = incoming[ck];
    if (typeof val === "string" && val.trim() !== "") {
      (merged as unknown as Record<string, string>)[ck] = sanitizeHex(val.trim(), String(brand[ck] || DefaultBrand[ck]));
    }
  }

  if (typeof incoming.websiteUrl === "string") {
    const raw = incoming.websiteUrl.trim();
    if (raw === "") {
      merged.websiteUrl = "";
    } else {
      const safe = sanitizeWebUrl(raw);
      if (!safe) {
        res.status(400).json({ error: "Website URL must start with https:// or http://" });
        return;
      }
      merged.websiteUrl = safe;
    }
  }

  if (typeof incoming.logoUrl === "string") {
    const raw = incoming.logoUrl.trim();
    if (raw === "") {
      merged.logoUrl = "";
    } else {
      const safe = sanitizeLogoUrl(raw);
      if (!safe) {
        res.status(400).json({ error: "Logo URL must be a valid https://, http://, or /api/brand-logo path" });
        return;
      }
      merged.logoUrl = safe;
    }
  }

  if (typeof incoming.domain === "string") {
    const raw = incoming.domain.trim();
    if (raw !== "") {
      const safe = sanitizeBrandDomain(raw);
      if (!safe) {
        res.status(400).json({ error: "Invalid platform domain format (example: ads.youragency.com)" });
        return;
      }
      merged.domain = safe;
    }
  }

  if (typeof incoming.portalDomain === "string") {
    const raw = incoming.portalDomain.trim();
    const prev = sanitizeBrandDomain(brand.portalDomain ?? "");
    if (raw === "") {
      merged.portalDomain = "";
      merged.portalDomainStatus = "unconfigured";
      merged.portalDomainCheckedAt = "";
    } else {
      const safe = sanitizeBrandDomain(raw);
      if (!safe) {
        res.status(400).json({ error: "Invalid client portal domain (example: portal.youragency.com)" });
        return;
      }
      merged.portalDomain = safe;
      if (safe !== prev) {
        merged.portalDomainStatus = "pending_dns";
        merged.portalDomainCheckedAt = "";
      }
    }
  }

  if (typeof incoming.portalDomainDnsTarget === "string") {
    const raw = incoming.portalDomainDnsTarget.trim();
    if (raw !== "") {
      const safe = sanitizeBrandDomain(raw);
      if (safe) merged.portalDomainDnsTarget = safe;
    }
  }

  if (typeof incoming.portalSslEnabled === "boolean") {
    merged.portalSslEnabled = incoming.portalSslEnabled;
  }

  brand = merged;
  saveBrand(merged);
  res.json(merged);
});

app.post("/api/brand/logo", (req, res) => {
  const dataUrl = String((req.body as { dataUrl?: string } | undefined)?.dataUrl ?? "");
  const validated = validateBrandImageDataUrl(dataUrl);
  if (!validated) {
    res.status(400).json({ error: "Invalid logo image. Upload a PNG, JPG, WebP, or GIF file under 2 MB." });
    return;
  }
  try {
    fs.mkdirSync(cfg.dataDir, { recursive: true });
    clearCustomLogoFiles();
    fs.writeFileSync(customLogoPath(validated.ext), validated.buffer);
    customLogoBytes = validated.buffer;
    customLogoMime = validated.mime;
    const logoUrl = `/api/brand-logo?v=${Date.now()}`;
    brand = { ...brand, logoUrl };
    saveBrand(brand);
    res.json({ ok: true, logoUrl, brand });
  } catch (err) {
    res.status(500).json({ error: err instanceof Error ? err.message : "Failed to persist logo" });
  }
});

app.delete("/api/brand/logo", (_req, res) => {
  clearCustomLogoFiles();
  brand = { ...brand, logoUrl: "" };
  saveBrand(brand);
  res.json({ ok: true, brand });
});

app.get("/api/brand/domain", (_req, res) => {
  res.json(buildPortalDnsInstructions(brand));
});

app.post("/api/brand/domain/verify", async (req, res) => {
  const rawDom = String((req.body as { portalDomain?: string } | undefined)?.portalDomain ?? brand.portalDomain ?? "").trim();
  const domain = sanitizeBrandDomain(rawDom);
  if (!domain) {
    res.status(400).json({ error: "Enter a valid client portal domain first (example: portal.youragency.com)." });
    return;
  }

  const info = buildPortalDnsInstructions({ ...brand, portalDomain: domain });
  const expected = info.expectedCname.toLowerCase();
  const baseHost = sanitizeBrandDomain(brand.domain || "") || "";
  let cnameRecords: string[] = [];
  let aRecords: string[] = [];

  try {
    const withTimeout = <T>(p: Promise<T>, ms = 4000): Promise<T> =>
      Promise.race([p, new Promise<T>((_, rej) => setTimeout(() => rej(new Error("dns_timeout")), ms))]);
    const [cnameRes, aRes] = await Promise.allSettled([
      withTimeout(dns.resolveCname(domain)),
      withTimeout(dns.resolve4(domain)),
    ]);
    if (cnameRes.status === "fulfilled") cnameRecords = cnameRes.value.map((r) => r.toLowerCase().replace(/\.+$/, ""));
    if (aRes.status === "fulfilled") aRecords = aRes.value;
  } catch {
    // keep empty arrays
  }

  const cnameMatched = cnameRecords.some((r) => r === expected || (baseHost && (r === baseHost || r.endsWith(`.${baseHost}`))));
  const verified = cnameMatched;
  const status: "verified" | "pending_dns" = verified ? "verified" : "pending_dns";
  const checkedAt = new Date().toISOString();

  brand = {
    ...brand,
    portalDomain: domain,
    portalDomainStatus: status,
    portalDomainCheckedAt: checkedAt,
  };
  saveBrand(brand);

  const message = verified
    ? `DNS verified! ${domain} points to ${cnameRecords[0] || expected}.`
    : cnameRecords.length > 0
    ? `CNAME currently points to ${cnameRecords[0]}. Update it to ${expected} and re-verify.`
    : aRecords.length > 0
    ? `A record found (${aRecords[0]}), waiting for CNAME to ${expected}.`
    : `No DNS records detected for ${domain} yet. Add the CNAME & TXT records below and verify again after propagation.`;

  res.json({
    ok: true,
    domain,
    portalUrl: `https://${domain}`,
    status,
    verified,
    checkedAt,
    expectedCname: expected,
    cnameRecords,
    aRecords,
    records: info.records,
    message,
    brand,
  });
});

app.post("/api/brand/reset", (_req, res) => {
  clearCustomLogoFiles();
  brand = { ...DefaultBrand };
  saveBrand(brand);
  res.json(brand);
});

// --- Status ---
async function handleStatus(_req: Request, res: Response) {
  const sbConnected = sb ? await sb.health() : false;
  res.json({
    connected: ghl.connected(),
    mode: ghl.mode(),
    baseUrl: ghl.cfg.baseUrl,
    locationId: maskIfSet(ghl.cfg.locationId),
    tokenSet: ghl.cfg.token !== "",
    brandName: brand.name,
    brandOwner: brand.owner,
    portalDomain: brand.portalDomain || brand.domain,
    version: brand.version,
    supabaseUrl: sb ? sb.url() : DefaultSupabaseURL,
    supabaseConnected: sbConnected,
    supabaseConfigured: Boolean(sb && sb.isConfigured()),
    puterZeroLoginReady: true,
    puterSponsored: ai.puterToken() !== "",
  });
}

app.get("/api", handleStatus);
app.get("/api/status", handleStatus);

// --- Images ---
app.get("/api/payment-qr", (_req, res) => {
  if (paymentQRBytes.length === 0) {
    res.status(404).end();
    return;
  }
  res.setHeader("Content-Type", "image/jpeg");
  res.setHeader("Cache-Control", "public, max-age=86400");
  res.send(paymentQRBytes);
});

function serveBrandLogo(_req: Request, res: Response) {
  if (customLogoBytes && customLogoBytes.length > 0) {
    res.setHeader("Content-Type", customLogoMime);
    res.setHeader("Cache-Control", "no-cache, must-revalidate");
    res.send(customLogoBytes);
    return;
  }
  if (brandLogoBytes.length === 0) {
    res.status(404).end();
    return;
  }
  res.setHeader("Content-Type", "image/jpeg");
  res.setHeader("Cache-Control", "public, max-age=86400");
  res.send(brandLogoBytes);
}
app.get("/api/brand-logo", serveBrandLogo);
app.get("/logo.jpg", serveBrandLogo);
app.get("/og-image.jpg", serveBrandLogo);

// --- AI & Puter Hybrid ---
app.get("/api/ai/status", (_req, res) => {
  res.json(ai.getStatusPayload());
});

app.get("/api/ai/models", async (req, res) => {
  const all = await ai.fetchPuterModels();
  const q = String(req.query.q ?? "").trim().toLowerCase();
  const prov = String(req.query.provider ?? "").trim().toLowerCase();
  const parsedLimit = Number.parseInt(String(req.query.limit ?? "60"), 10);
  const limit = parsedLimit > 0 && parsedLimit <= 500 ? parsedLimit : 60;

  const providersSet = new Set<string>();
  const filtered = [];
  for (const m of all) {
    const p = (m.provider || "other").toLowerCase();
    providersSet.add(p);
    if (prov && p !== prov) continue;
    if (q) {
      const hay = `${m.id} ${m.name} ${m.provider} ${m.description ?? ""}`.toLowerCase();
      if (!hay.includes(q)) continue;
    }
    if (filtered.length < limit) filtered.push(m);
  }
  res.json({
    totalCatalog: all.length,
    returned: filtered.length,
    providers: Array.from(providersSet).sort(),
    models: filtered,
    zeroAuth: true,
  });
});

app.post("/api/ai/chat", async (req, res) => {
  const body = (req.body ?? {}) as AIChatReq;
  const model = body.model || "gpt-5.6-luna";
  const tok = (req.header("X-Puter-Token") ?? "").trim() || ai.puterToken();
  const task = (body.task ?? "").trim().toLowerCase();

  switch (task) {
    case "ad_copy": {
      const pack = await ai.buildAdCopyPack({ ...body, model }, tok);
      res.json({ ok: true, task: "ad_copy", zeroLogin: true, model, pack });
      return;
    }
    case "creative_layout":
    case "ad_layout": {
      const creativePack = await ai.buildCreativeLayouts({ ...body, model }, tok);
      res.json({ ok: true, task: "creative_layout", zeroLogin: true, model, creativePack });
      return;
    }
    case "polish_brief": {
      const text = await ai.buildPolishedBrief({ ...body, model }, tok);
      res.json({ ok: true, task: "polish_brief", zeroLogin: true, model, text });
      return;
    }
    case "media_plan": {
      const plan = ai.buildMediaPlan(body);
      res.json({ ok: true, task: "media_plan", zeroLogin: true, model, plan });
      return;
    }
    case "landing_page": {
      const landingPage = ai.buildLandingPage(body);
      res.json({ ok: true, task: "landing_page", zeroLogin: true, model, landingPage });
      return;
    }
    case "ops_copilot": {
      const copilot = ai.buildOpsCopilot(body);
      res.json({ ok: true, task: "ops_copilot", zeroLogin: true, model, copilot });
      return;
    }
    case "brand_gen": {
      const suggestions = ai.buildBrandSuggestions(body);
      res.json({ ok: true, task: "brand_gen", zeroLogin: true, model, suggestions });
      return;
    }
    case "dashboard_audit": {
      const audit = await ai.buildDashboardAudit(body);
      res.json({ ok: true, task: "dashboard_audit", zeroLogin: true, model, audit });
      return;
    }
    default: {
      const { reply, recommendedServiceKey } = await ai.buildConciergeReply({ ...body, model }, tok);
      res.json({
        ok: true,
        task: orDefault(body.task, "concierge"),
        zeroLogin: true,
        model,
        reply,
        recommendedServiceKey,
      });
    }
  }
});

app.post("/api/ai/ocr", async (req, res) => {
  const body = (req.body ?? {}) as OCRReceiptReq;
  let raw = (body.rawText ?? "").trim();
  let engine = "FreakinAI Receipt OCR + Pattern Engine";
  const tok = (req.header("X-Puter-Token") ?? "").trim() || ai.puterToken();

  if (!raw && body.imageBase64 && tok) {
    const up = await ai.callPuterDriver(tok, "puter-ocr", "ai-ocr", "recognize", { source: body.imageBase64 });
    const resVal = up?.result;
    if (typeof resVal === "string" && resVal.trim()) {
      raw = resVal;
      engine = "Puter.js v2 Cloud OCR (ai-ocr)";
    } else if (resVal && typeof resVal === "object" && typeof (resVal as { text?: string }).text === "string") {
      const t = (resVal as { text: string }).text;
      if (t.trim()) {
        raw = t;
        engine = "Puter.js v2 Cloud OCR (ai-ocr)";
      }
    }
  }

  res.json(parseBanglaReceipt(raw, body.imageBase64 ?? "", body.fileName ?? "", Number(body.expectedBdt || 0), engine));
});

app.get("/api/lp", (_req, res) => {
  const list = Array.from(ai.landingPages.values()).sort(
    (a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
  );
  res.json(list);
});

app.post("/api/lp", (req, res) => {
  const doc = ai.buildLandingPage((req.body ?? {}) as AIChatReq);
  res.status(201).json(doc);
});

app.get("/lp/:slug", (req, res) => {
  const doc = ai.landingPages.get(req.params.slug);
  if (!doc) {
    res.status(404).send("Not Found");
    return;
  }
  res.setHeader("Content-Type", "text/html; charset=utf-8");
  res.send(doc.html);
});

app.get("/api/vault", (req, res) => {
  const key = String(req.query.key ?? "").trim();
  if (key) {
    const entry = ai.vaultStore.get(key);
    if (!entry) {
      res.json({ found: false });
      return;
    }
    res.json({ found: true, entry });
    return;
  }
  const list = Array.from(ai.vaultStore.values()).sort(
    (a, b) => new Date(b.updatedAt).getTime() - new Date(a.updatedAt).getTime()
  );
  res.json(list);
});

app.post("/api/vault", (req, res) => {
  const body = (req.body ?? {}) as Partial<VaultEntry>;
  const key = (body.key ?? "").trim();
  if (!key) {
    res.status(400).json({ error: "key is required" });
    return;
  }
  const entry = ai.saveVaultEntry({
    key,
    category: body.category || "brief",
    title: body.title || "",
    data: body.data ?? {},
    updatedAt: new Date().toISOString(),
  });
  res.json({ ok: true, entry });
});

// --- GHL Agency Data ---
app.get("/api/locations", async (_req, res) => {
  try {
    res.json(await ghl.listLocations());
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.get("/api/adaccounts", async (req, res) => {
  try {
    res.json(await ghl.listAdAccounts(getLocation(req)));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.get("/api/campaigns", async (req, res) => {
  try {
    res.json(await ghl.listCampaigns(getLocation(req)));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/campaigns", async (req, res) => {
  const camp = (req.body ?? {}) as Record<string, unknown>;
  if (!String(camp.name ?? "").trim()) {
    res.status(400).json({ error: "campaign name is required" });
    return;
  }
  try {
    const out = await ghl.createCampaign(getLocation(req), camp);
    res.status(201).json(out);
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/campaigns/:id/toggle", async (req, res) => {
  const status = String((req.body as { status?: string } | undefined)?.status || "PAUSED").toUpperCase();
  try {
    res.json(await ghl.toggleCampaignStatus(req.params.id, status));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.put("/api/campaigns/:id", async (req, res) => {
  try {
    res.json(await ghl.updateCampaign(req.params.id, (req.body ?? {}) as Record<string, unknown>));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.patch("/api/campaigns/:id", async (req, res) => {
  try {
    res.json(await ghl.updateCampaign(req.params.id, (req.body ?? {}) as Record<string, unknown>));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.delete("/api/campaigns/:id", async (req, res) => {
  try {
    res.json(await ghl.deleteCampaign(req.params.id));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.get("/api/adgroups", async (req, res) => {
  const cid = String(req.query.campaignId ?? "");
  if (!cid) {
    res.status(400).json({ error: "campaignId required" });
    return;
  }
  try {
    res.json(await ghl.listAdGroups(cid));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.get("/api/snapshots", async (req, res) => {
  try {
    res.json(await ghl.listSnapshots(getLocation(req)));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.get("/api/summary", async (req, res) => {
  try {
    const loc = getLocation(req);
    const camps = await ghl.listCampaigns(loc);
    const sum = { spend: 0, impressions: 0, clicks: 0, leads: 0, pipelineValue: 0, roi: 0, ctr: 0, cpc: 0, cpl: 0 };
    let active = 0;
    for (const c of camps) {
      sum.spend += c.spend;
      sum.impressions += c.impressions;
      sum.clicks += c.clicks;
      sum.leads += c.leads;
      sum.pipelineValue += c.pipelineValue;
      if (c.status === "ACTIVE") active++;
    }
    if (sum.spend > 0) sum.roi = round2(sum.pipelineValue / sum.spend);
    if (sum.impressions > 0) sum.ctr = round2((sum.clicks / sum.impressions) * 100);
    if (sum.clicks > 0) sum.cpc = round2(sum.spend / sum.clicks);
    if (sum.leads > 0) sum.cpl = round2(sum.spend / sum.leads);

    res.json({
      summary: sum,
      campaigns: camps.length,
      active,
      pipelineWon: await ghl.pipelineValue(loc),
    });
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

// --- Client Order Desk ---
app.get("/api/catalog", (_req, res) => {
  res.json(orders.catalog());
});

app.get("/api/orders", (req, res) => {
  const email = String(req.query.email ?? "").trim();
  if (!email) {
    res.status(400).json({ error: "email or order reference parameter required for client lookups" });
    return;
  }
  if (email.toLowerCase() === "sample" || email.toLowerCase() === "demo") {
    res.json(sampleShowcaseOrders());
    return;
  }
  const list = orders.list({ clientEmail: email });
  res.json(list.map(publicView));
});

app.post("/api/orders", (req, res) => {
  try {
    const { order, autoReply } = orders.create(req.body ?? {});
    res.status(201).json({
      order: publicView(order),
      autoReply,
      trackUrl: `/?track=${order.id}&email=${encodeURIComponent(order.clientEmail)}`,
    });
  } catch (err) {
    res.status(400).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.get("/api/orders/:id", (req, res) => {
  const o = orders.get(req.params.id);
  if (!o) {
    res.status(404).json({ error: "order not found" });
    return;
  }
  res.json(publicView(o));
});

app.post("/api/orders/:id/comment", (req, res) => {
  try {
    const o = orders.clientComment(req.params.id, String((req.body as { message?: string } | undefined)?.message ?? ""));
    res.json(publicView(o));
  } catch (err) {
    res.status(400).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/orders/:id/confirm", (req, res) => {
  const body = (req.body ?? {}) as { rating?: number; feedback?: string };
  try {
    const o = orders.rateAndClose(req.params.id, Number(body.rating ?? 5), String(body.feedback ?? ""));
    res.json(publicView(o));
  } catch (err) {
    res.status(400).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/orders/:id/payment", (req, res) => {
  const body = (req.body ?? {}) as { transactionId?: string; senderPhone?: string; amountBdt?: number };
  try {
    const o = orders.submitPayment(
      req.params.id,
      String(body.transactionId ?? ""),
      String(body.senderPhone ?? ""),
      Number(body.amountBdt ?? 0)
    );
    res.json(publicView(o));
  } catch (err) {
    res.status(400).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

// --- Ops Console ---
app.get("/api/ops/stats", opsGuard, (_req, res) => {
  res.json(orders.stats());
});

app.get("/api/ops/orders", opsGuard, (req, res) => {
  const list = orders.list({
    status: String(req.query.status ?? "").toUpperCase(),
    locationId: String(req.query.location ?? ""),
    search: String(req.query.q ?? ""),
  });
  res.json(list);
});

app.get("/api/ops/orders/:id", opsGuard, (req, res) => {
  const o = orders.get(String(req.params.id));
  if (!o) {
    res.status(404).json({ error: "order not found" });
    return;
  }
  res.json(o);
});

app.post("/api/ops/orders/:id/advance", opsGuard, (req, res) => {
  const body = (req.body ?? {}) as {
    status?: string;
    message?: string;
    campaignId?: string;
    deliveryNote?: string;
    data?: Record<string, unknown>;
  };
  const data: Record<string, unknown> = { ...(body.data ?? {}) };
  if (body.campaignId) data.campaignId = body.campaignId;
  if (body.deliveryNote) data.deliveryNote = body.deliveryNote;
  try {
    const o = orders.advance(String(req.params.id), String(body.status ?? ""), String(body.message ?? ""), data);
    res.json(o);
  } catch (err) {
    res.status(400).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/ops/orders/:id/verify-payment", opsGuard, (req, res) => {
  try {
    res.json(orders.verifyPayment(String(req.params.id)));
  } catch (err) {
    res.status(400).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/ops/orders/:id/cancel", opsGuard, (req, res) => {
  const reason = String((req.body as { reason?: string } | undefined)?.reason ?? "");
  try {
    res.json(orders.cancel(String(req.params.id), reason));
  } catch (err) {
    res.status(400).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/ops/puter-token", opsGuard, (req, res) => {
  const token = String((req.body as { token?: string } | undefined)?.token ?? "");
  ai.setPuterToken(token);
  const tok = ai.puterToken();
  res.json({
    ok: true,
    sponsoredTokenConfigured: tok !== "",
    sponsoredTokenMasked: maskIfSet(tok),
  });
});

app.post("/api/ops/supabase", opsGuard, async (req, res) => {
  const body = (req.body ?? {}) as { url?: string; key?: string };
  const url = (body.url ?? "").trim() || DefaultSupabaseURL;
  const key = (body.key ?? "").trim();

  if (!sb) {
    sb = new SupabaseClient(url, key);
  } else {
    sb.updateCredentials(url, key);
  }
  orders.sb = sb;

  let connected = false;
  let syncedOrders = 0;
  if (sb.isConfigured()) {
    connected = await sb.health();
    await sb.saveBrand(brand).catch(() => {});
    for (const o of orders.list()) {
      try {
        await sb.saveOrder(o);
        syncedOrders++;
      } catch {
        // ignore
      }
    }
    await ai.initLPAndVault();
  }

  res.json({
    ok: true,
    supabaseUrl: sb.url(),
    supabaseConfigured: sb.isConfigured(),
    supabaseConnected: connected,
    syncedOrders,
  });
});

app.get("/api/supabase/schema.sql", (_req, res) => {
  res.setHeader("Content-Type", "text/plain; charset=utf-8");
  res.send(DefaultSupabaseSchemaSQL);
});

// --- Platform verification ---
app.get("/api/platforms", async (_req, res) => {
  if (!cachedBoard) {
    await buildBoard(false);
  }
  res.json(cachedBoard);
});

async function handlePlatformsCheck(_req: Request, res: Response) {
  const board = await buildBoard(true);
  res.json(board);
}
app.get("/api/ops/platforms/check", opsGuard, handlePlatformsCheck);
app.post("/api/ops/platforms/check", opsGuard, handlePlatformsCheck);

// --- Ops Console Monitoring: Sync Tasks, GHL Status & Webhook Logs ---
const safeSourceRx = /^[a-z0-9_-]{2,40}$/i;

async function buildGhlStatusSnapshot(forceProbe = false) {
  const start = Date.now();
  let probeError: string | null = null;
  if (forceProbe || !cachedBoard) {
    try {
      await buildBoard(forceProbe);
      opsMonitor.recordGhlMetric(Date.now() - start, null);
    } catch (err) {
      probeError = err instanceof Error ? err.message : String(err);
      opsMonitor.recordGhlMetric(Date.now() - start, probeError);
    }
  }
  const rt = opsMonitor.runtimeSnapshot();
  const platforms = cachedBoard?.platforms ?? [];
  const operationalCount = platforms.filter((p) => p.status === "OPERATIONAL").length;
  const degradedCount = platforms.filter((p) => p.status === "DEGRADED").length;
  const failedCount = platforms.filter((p) => p.status === "PROBE_FAILED" || p.broken).length;
  return {
    connected: ghl.connected(),
    mode: ghl.mode(),
    baseUrl: ghl.cfg.baseUrl,
    tokenConfigured: ghl.cfg.token !== "",
    tokenPreview: maskIfSet(ghl.cfg.token),
    locationIdConfigured: ghl.cfg.locationId !== "",
    locationIdPreview: maskIfSet(ghl.cfg.locationId),
    opsTokenProtected: ghl.cfg.opsToken !== "",
    webhookSecretConfigured: WEBHOOK_SECRET !== "",
    checkedAt: cachedBoard?.checkedAt ?? new Date().toISOString(),
    lastLatencyMs: rt.lastGhlLatencyMs,
    lastError: probeError ?? rt.lastGhlError,
    allOperational: cachedBoard?.allOperational ?? false,
    summary: { total: platforms.length, operational: operationalCount, degraded: degradedCount, failed: failedCount },
    platforms,
  };
}

app.get("/api/ops/overview", opsGuard, async (_req, res) => {
  const sbConnected = sb ? await sb.health() : false;
  const ghlStatus = await buildGhlStatusSnapshot(false);
  const webhookStats = opsMonitor.webhookStats();
  res.json({
    serverTime: new Date().toISOString(),
    runtime: opsMonitor.runtimeSnapshot(),
    ghl: ghlStatus,
    supabase: {
      url: sb ? sb.url() : DefaultSupabaseURL,
      configured: Boolean(sb && sb.isConfigured()),
      connected: sbConnected,
    },
    puter: {
      zeroLoginReady: true,
      sponsoredConfigured: ai.puterToken() !== "",
      sponsoredPreview: maskIfSet(ai.puterToken()),
    },
    orders: orders.stats(),
    syncTasks: opsMonitor.listTasks(),
    webhookStats,
    recentWebhooks: opsMonitor.listWebhooks({ limit: 50 }),
    webhookEndpointBase: "/api/webhooks",
  });
});

app.get("/api/ops/ghl-status", opsGuard, async (req, res) => {
  const forceProbe = String(req.query.probe ?? "") === "1" || String(req.query.probe ?? "").toLowerCase() === "true";
  res.json(await buildGhlStatusSnapshot(forceProbe));
});

app.get("/api/ops/sync", opsGuard, (_req, res) => {
  res.json({ tasks: opsMonitor.listTasks() });
});

app.post("/api/ops/sync/run-all", opsGuard, async (_req, res) => {
  const tasks = await opsMonitor.runAllTasks("manual");
  res.json({ ok: true, tasks });
});

app.post("/api/ops/sync/:taskId/run", opsGuard, async (req, res) => {
  const taskId = String(req.params.taskId);
  const task = await opsMonitor.runTask(taskId, "manual");
  if (!task) {
    res.status(404).json({ error: `sync task "${taskId}" not found` });
    return;
  }
  res.json({ ok: true, task });
});

app.post("/api/ops/sync/:taskId/toggle", opsGuard, (req, res) => {
  const taskId = String(req.params.taskId);
  const enabled = Boolean((req.body as { enabled?: boolean } | undefined)?.enabled);
  const task = opsMonitor.setTaskEnabled(taskId, enabled);
  if (!task) {
    res.status(404).json({ error: `sync task "${taskId}" not found` });
    return;
  }
  res.json({ ok: true, task });
});

app.get("/api/ops/webhooks", opsGuard, (req, res) => {
  const logs = opsMonitor.listWebhooks({
    source: String(req.query.source ?? ""),
    status: String(req.query.status ?? ""),
    q: String(req.query.q ?? ""),
    limit: Number(req.query.limit ?? 100),
  });
  res.json({ stats: opsMonitor.webhookStats(), logs });
});

app.post("/api/ops/webhooks/test", opsGuard, (req, res) => {
  const start = Date.now();
  const body = (req.body ?? {}) as { source?: string; eventType?: string; payload?: unknown; simulateFailure?: boolean };
  const rawSource = String(body.source ?? "ghl").trim().toLowerCase();
  const source = safeSourceRx.test(rawSource) ? rawSource : "ghl";
  const eventType = String(body.eventType ?? `${source}.test_event`).trim().slice(0, 96);
  const payload = body.payload && typeof body.payload === "object"
    ? { ...(body.payload as Record<string, unknown>), ...(body.simulateFailure ? { simulateFailure: true } : {}) }
    : {
        eventId: `evt_${crypto.randomBytes(4).toString("hex")}`,
        source,
        eventType,
        locationId: maskIfSet(ghl.cfg.locationId) || "loc-demo-1",
        timestamp: new Date().toISOString(),
        ...(body.simulateFailure ? { simulateFailure: true } : {}),
      };
  const outcome = processWebhookEvent(source, eventType, payload);
  const entry = opsMonitor.recordWebhook({
    source,
    eventType,
    method: "POST",
    path: `/api/webhooks/${source}`,
    status: outcome.status,
    httpCode: outcome.ok ? 200 : 500,
    durationMs: Date.now() - start,
    signatureValid: WEBHOOK_SECRET ? true : null,
    summary: `[Test] ${outcome.summary}`,
    headers: { "content-type": "application/json", "x-webhook-source": source, "x-ops-test": "true" },
    payload,
    clientIp: "internal-ops-console",
    error: outcome.ok ? undefined : outcome.summary,
    isTest: true,
  });
  res.status(outcome.ok ? 200 : 502).json({ ok: outcome.ok, entry, stats: opsMonitor.webhookStats() });
});

app.post("/api/ops/webhooks/:id/replay", opsGuard, (req, res) => {
  const id = String(req.params.id);
  const existing = opsMonitor.getWebhook(id);
  if (!existing) {
    res.status(404).json({ error: "webhook log entry not found" });
    return;
  }
  const outcome = processWebhookEvent(existing.source, existing.eventType, existing.payload);
  const updated = opsMonitor.markWebhookReplayed(
    id,
    outcome.ok,
    `[Replayed #${(existing.replayCount || 0) + 1}] ${outcome.summary}`,
    outcome.ok ? undefined : outcome.summary
  );
  res.status(outcome.ok ? 200 : 502).json({ ok: outcome.ok, entry: updated, stats: opsMonitor.webhookStats() });
});

app.delete("/api/ops/webhooks", opsGuard, (_req, res) => {
  const cleared = opsMonitor.clearWebhooks();
  res.json({ ok: true, cleared, stats: opsMonitor.webhookStats() });
});

// Public webhook receiver (optional HMAC verification when WEBHOOK_SECRET is set)
app.post("/api/webhooks/:source", (req: Request & { rawBody?: string }, res: Response) => {
  const start = Date.now();
  const sourceRaw = String(req.params.source ?? "").trim().toLowerCase();
  if (!safeSourceRx.test(sourceRaw)) {
    res.status(400).json({ error: "invalid webhook source identifier" });
    return;
  }
  const payload = req.body ?? {};
  const eventType =
    (typeof payload === "object" && payload && String((payload as Record<string, unknown>).type ?? (payload as Record<string, unknown>).event ?? "")) ||
    req.header("X-Event-Type") ||
    `${sourceRaw}.event`;

  const sigHeader = req.header("X-Webhook-Signature") ?? req.header("X-Hub-Signature-256");
  const rawBody = req.rawBody ?? JSON.stringify(payload);
  const sigValid = verifyWebhookSignature(rawBody, sigHeader, WEBHOOK_SECRET);
  if (WEBHOOK_SECRET && sigValid !== true) {
    opsMonitor.recordWebhook({
      source: sourceRaw,
      eventType: String(eventType),
      method: req.method,
      path: req.path,
      status: "FAILED",
      httpCode: 401,
      durationMs: Date.now() - start,
      signatureValid: false,
      summary: "Rejected webhook: invalid or missing HMAC signature",
      headers: req.headers,
      payload,
      clientIp: req.ip || req.socket.remoteAddress || "unknown",
      error: "invalid_signature",
    });
    res.status(401).json({ error: "invalid webhook signature" });
    return;
  }

  const outcome = processWebhookEvent(sourceRaw, String(eventType), payload);
  const entry = opsMonitor.recordWebhook({
    source: sourceRaw,
    eventType: String(eventType),
    method: req.method,
    path: req.path,
    status: outcome.status,
    httpCode: outcome.ok ? 202 : 500,
    durationMs: Date.now() - start,
    signatureValid: sigValid,
    summary: outcome.summary,
    headers: req.headers,
    payload,
    clientIp: req.ip || req.socket.remoteAddress || "unknown",
    error: outcome.ok ? undefined : outcome.summary,
  });

  res.status(outcome.ok ? 202 : 500).json({ ok: outcome.ok, id: entry.id, status: entry.status });
});

// --- Startup ---
async function start() {
  await loadBrand();
  await orders.syncFromSupabase();
  await ai.initLPAndVault();
  opsMonitor.startScheduler();
  void opsMonitor.runAllTasks("startup");

  const port = Number.parseInt(process.env[EnvKeys.Port] ?? "", 10) || DefaultPort;
  const host = "0.0.0.0";

  app.listen(port, host, () => {
    console.log("======================================================");
    console.log(` ${brand.name} v${brand.version} — ${brand.tagline}`);
    console.log(` by ${brand.owner} · ${brand.domain}`);
    if (sb && sb.isConfigured()) {
      console.log(` Supabase: Connected (${cfg.supabaseUrl})`);
    }
    console.log(` Mode: ${ghl.mode()}`);
    console.log(` http://${host}:${port}`);
    console.log("======================================================");
  });
}

void start();
