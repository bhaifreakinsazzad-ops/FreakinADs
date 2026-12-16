import "dotenv/config";
import fs from "node:fs";
import path from "node:path";
import os from "node:os";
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
  sanitizeHex,
} from "./src/config.js";
import { GHLClient, PlatformInfo } from "./src/ghl.js";
import { OrderStore, publicView, sampleShowcaseOrders } from "./src/orders.js";
import { DefaultSupabaseSchemaSQL, SupabaseClient } from "./src/supabase.js";
import { AIEngine, AIChatReq, OCRReceiptReq, parseBanglaReceipt, VaultEntry } from "./src/ai.js";

const ROOT_DIR = process.cwd();
const TEMPLATE_PATH = path.join(ROOT_DIR, "public", "template.html");
const BRAND_FILE = path.join(ROOT_DIR, "brand.json");
const PAYMENT_QR_PATH = path.join(ROOT_DIR, "assets", "payment-qr.jpg");
const BRAND_LOGO_PATH = path.join(ROOT_DIR, "assets", "brand-logo.jpg");

const indexTemplate = fs.readFileSync(TEMPLATE_PATH, "utf8");
const paymentQRBytes = fs.existsSync(PAYMENT_QR_PATH) ? fs.readFileSync(PAYMENT_QR_PATH) : Buffer.alloc(0);
const brandLogoBytes = fs.existsSync(BRAND_LOGO_PATH) ? fs.readFileSync(BRAND_LOGO_PATH) : Buffer.alloc(0);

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

const ai = new AIEngine(
  ghl,
  orders,
  () => sb,
  () => ({ ...brand })
);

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
app.use(express.json({ limit: "15mb" }));

// CORS
app.use((req: Request, res: Response, next: NextFunction) => {
  res.setHeader("Access-Control-Allow-Origin", "*");
  res.setHeader("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS");
  res.setHeader("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Ops-Token, X-Puter-Token");
  if (req.method === "OPTIONS") {
    res.status(204).end();
    return;
  }
  next();
});

function opsGuard(req: Request, res: Response, next: NextFunction) {
  if (ghl.cfg.opsToken) {
    let tok = req.header("X-Ops-Token") ?? "";
    if (!tok) {
      const auth = req.header("Authorization") ?? "";
      tok = auth.startsWith("Bearer ") ? auth.slice(7) : "";
    }
    if (tok.toLowerCase() !== ghl.cfg.opsToken.toLowerCase()) {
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
app.get("/api/brand", (_req, res) => {
  res.json(brand);
});

app.post("/api/brand", (req, res) => {
  const incoming = (req.body ?? {}) as Partial<BrandConfig>;
  const merged: BrandConfig = { ...brand };
  const keys: Array<keyof BrandConfig> = [
    "name",
    "tagline",
    "owner",
    "logoText",
    "faviconEmoji",
    "primaryColor",
    "accentColor",
    "sidebarBg",
    "backgroundColor",
    "surfaceColor",
    "textColor",
    "mutedColor",
    "domain",
    "supportEmail",
    "supportPhone",
    "websiteUrl",
    "resaleNote",
    "aiProvider",
    "developerCredit",
  ];
  for (const k of keys) {
    const val = incoming[k];
    if (typeof val === "string" && val !== "") {
      merged[k] = val;
    }
  }
  brand = merged;
  saveBrand(merged);
  res.json(merged);
});

app.post("/api/brand/reset", (_req, res) => {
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

// --- Startup ---
async function start() {
  await loadBrand();
  await orders.syncFromSupabase();
  await ai.initLPAndVault();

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
