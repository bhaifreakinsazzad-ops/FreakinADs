import express, { type NextFunction, type Request, type Response } from "express";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import {
  type BrandConfig,
  cleanEnv,
  DefaultBase,
  DefaultBrand,
  DefaultPort,
  DefaultSupabaseURL,
  type GHLConfig,
  maskIfSet,
  orDefault,
  round2,
} from "./src/config.js";
import { GHLClient, type PlatformInfo } from "./src/ghl.js";
import { OrderStore, publicView, SampleShowcaseOrders, type NewOrderReq } from "./src/orders.js";
import { DefaultSupabaseSchemaSQL, SupabaseClient } from "./src/supabase.js";
import {
  type AIChatReq,
  buildAdCopyPack,
  buildBrandSuggestions,
  buildConciergeReply,
  buildDashboardAudit,
  buildLandingPage,
  buildMediaPlan,
  buildOpsCopilot,
  buildPolishedBrief,
  callPuterDriver,
  fetchPuterModels,
  getCachedModelsCount,
  initLPAndVault,
  landingPages,
  type OCRReceiptReq,
  parseBanglaReceipt,
  saveVault,
  type VaultEntry,
  vaultStore,
} from "./src/ai.js";
import { renderIndexHTML } from "./src/ui.js";
import {
  analyzeAdDocument,
  chatAdStrategist,
  extractHttpError,
  isGeminiConfigured,
  scoreAndDecideAd,
  searchGroundedAdIntel,
  semanticSearchAndMatch,
  transcribeAdAudio,
  type AnalyzeDocReq,
  type DecideAdReq,
  type GeminiChatReq,
  type MarketResearchReq,
  type SemanticSearchReq,
  type TranscribeAudioReq,
} from "./src/gemini.js";

// ---------------------------------------------------------------------------
// Config & Bootstrap
// ---------------------------------------------------------------------------

let dataDir = cleanEnv("DATA_DIR", "");
if (!dataDir) {
  try {
    fs.mkdirSync("data", { recursive: true });
    dataDir = "data";
  } catch {
    dataDir = path.join(os.tmpdir(), "freakinads-data");
  }
}

let sbURL = cleanEnv("SUPABASE_URL", "");
for (const k of ["NEXT_PUBLIC_SUPABASE_URL", "SUPABASE_PROJECT_URL"]) {
  if (!sbURL) sbURL = cleanEnv(k, "");
}
if (!sbURL) sbURL = DefaultSupabaseURL;

let sbKey = cleanEnv("SUPABASE_KEY", "");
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

const cfg: GHLConfig = {
  token: cleanEnv("GHL_TOKEN", ""),
  locationId: cleanEnv("GHL_LOCATION_ID", ""),
  baseUrl: cleanEnv("GHL_BASE_URL", DefaultBase),
  opsToken: cleanEnv("OPS_TOKEN", ""),
  dataDir,
  supabaseUrl: sbURL.replace(/\/+$/, ""),
  supabaseKey: sbKey,
  puterToken: cleanEnv("PUTER_AUTH_TOKEN", ""),
};

const ghl = new GHLClient(cfg);
let sb: SupabaseClient | undefined =
  cfg.supabaseUrl && cfg.supabaseKey ? new SupabaseClient(cfg.supabaseUrl, cfg.supabaseKey) : undefined;

const orders = new OrderStore(cfg.dataDir, sb);
if (sb && sb.isConfigured()) {
  void orders.syncFromSupabase();
}

let brand: BrandConfig = { ...DefaultBrand };
const brandFile = "brand.json";

function upgradeLegacyDefault(b: BrandConfig | null | undefined): BrandConfig | null {
  if (!b) return null;
  if (
    b.name === "FreakinADs" &&
    (b.version === "1.0.0" ||
      b.version === "2.0.0" ||
      b.version === "2.1.0" ||
      b.owner === "BhaiSazzaD" ||
      b.primaryColor === "#7C3AED")
  ) {
    return { ...DefaultBrand };
  }
  return b;
}

async function loadBrand(): Promise<void> {
  if (sb && sb.isConfigured()) {
    try {
      const remote = await sb.loadBrand();
      if (remote && remote.name) {
        brand = upgradeLegacyDefault(remote) ?? { ...DefaultBrand };
        console.log(`brand: loaded persisted brand "${brand.name}" from Supabase`);
        return;
      }
      // Brand table exists and returned 0 rows — seed DefaultBrand
      await sb.saveBrand({ ...DefaultBrand });
      console.log(`brand: seeded default brand "${DefaultBrand.name}" in Supabase`);
      return;
    } catch {
      // fallback if table doesn't exist yet
    }
  }
  try {
    if (fs.existsSync(brandFile)) {
      const raw = fs.readFileSync(brandFile, "utf-8");
      if (raw) {
        const parsed = JSON.parse(raw) as BrandConfig;
        if (parsed && parsed.name) {
          brand = upgradeLegacyDefault(parsed) ?? { ...DefaultBrand };
          console.log(`brand: loaded persisted brand "${brand.name}"`);
        }
      }
    }
  } catch {
    // ignore
  }
}

function saveBrand(b: BrandConfig): void {
  try {
    fs.writeFileSync(brandFile, JSON.stringify(b, null, 2), "utf-8");
  } catch (err) {
    console.warn("brand: could not persist locally:", err);
  }
  if (sb && sb.isConfigured()) {
    void sb.saveBrand({ ...b }).catch((err) => {
      console.warn("brand: could not persist to Supabase:", err);
    });
  }
}

void loadBrand();
initLPAndVault(cfg.dataDir, sb);

// Load static asset bytes (with fallback to empty buffer if missing)
function readAsset(name: string): Buffer {
  const candidates = [
    path.resolve(process.cwd(), "assets", name),
    path.resolve(process.cwd(), "public", name),
  ];
  for (const p of candidates) {
    if (fs.existsSync(p)) {
      return fs.readFileSync(p);
    }
  }
  return Buffer.alloc(0);
}

const paymentQRBytes = readAsset("payment-qr.jpg");
const brandLogoBytes = readAsset("brand-logo.jpg");

// Cached platform board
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
  const b: PlatformBoard = {
    mode: ghl.mode(),
    checkedAt: new Date().toISOString(),
    allOperational,
    platforms: plats,
  };
  cachedBoard = b;
  console.log(`platforms: verified ${plats.length} networks (live=${liveProbes})`);
  return b;
}

// ---------------------------------------------------------------------------
// Express App & Middleware
// ---------------------------------------------------------------------------

const app = express();
app.use(express.json({ limit: "35mb" }));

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

function opsGuard(req: Request, res: Response, next: NextFunction): void {
  if (!cfg.opsToken) {
    console.log("ops: OPS_TOKEN not set — allowing console access (set it in production!)");
    next();
    return;
  }
  let tok = req.header("X-Ops-Token") ?? "";
  if (!tok) {
    const auth = req.header("Authorization") ?? "";
    tok = auth.startsWith("Bearer ") ? auth.slice(7) : auth;
  }
  if (tok.toLowerCase() !== cfg.opsToken.toLowerCase()) {
    res.status(401).json({ error: "invalid or missing ops token" });
    return;
  }
  next();
}

function locParam(req: Request): string {
  return typeof req.query.location === "string" ? req.query.location : "";
}

// ---------------------------------------------------------------------------
// Routes
// ---------------------------------------------------------------------------

app.get("/", (_req, res) => {
  res.setHeader("Content-Type", "text/html; charset=utf-8");
  res.send(renderIndexHTML(brand));
});

// Branding
app.get("/api/brand", (_req, res) => {
  res.json(brand);
});

app.post("/api/brand", (req, res) => {
  const incoming = (req.body ?? {}) as Partial<BrandConfig>;
  const merged: BrandConfig = { ...brand };
  const keys: (keyof BrandConfig)[] = [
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

// Status
async function handleStatus(_req: Request, res: Response): Promise<void> {
  const sbUrl = sb && sb.getURL() ? sb.getURL() : DefaultSupabaseURL;
  const sbHealthy = sb ? await sb.health() : false;
  res.json({
    connected: ghl.connected(),
    mode: ghl.mode(),
    baseUrl: cfg.baseUrl,
    locationId: maskIfSet(cfg.locationId),
    tokenSet: cfg.token !== "",
    brandName: brand.name,
    brandOwner: brand.owner,
    version: brand.version,
    supabaseUrl: sbUrl,
    supabaseConnected: sbHealthy,
    supabaseConfigured: Boolean(sb && sb.isConfigured()),
    puterZeroLoginReady: true,
    puterSponsored: cfg.puterToken.trim() !== "",
    geminiConfigured: isGeminiConfigured(),
  });
}

app.get("/api", handleStatus);
app.get("/api/status", handleStatus);

// Binary Assets
app.get("/api/payment-qr", (_req, res) => {
  res.setHeader("Content-Type", "image/jpeg");
  res.setHeader("Cache-Control", "public, max-age=86400");
  res.send(paymentQRBytes);
});

const serveBrandLogo = (_req: Request, res: Response) => {
  res.setHeader("Content-Type", "image/jpeg");
  res.setHeader("Cache-Control", "public, max-age=86400");
  res.send(brandLogoBytes);
};
app.get("/api/brand-logo", serveBrandLogo);
app.get("/logo.jpg", serveBrandLogo);
app.get("/og-image.jpg", serveBrandLogo);

app.use("/client-assets", express.static(path.join(process.cwd(), "public", "assets")));

// Zero-Login Puter.js v2 Hybrid AI, OCR, Landing Pages & Vault
app.get("/api/ai/status", (_req, res) => {
  const tok = cfg.puterToken.trim();
  res.json({
    zeroLoginReady: true,
    puterSdkVersion: "v2",
    aiTechnologyProvider: "Hamoodi SyntheTech Intelligence",
    agencyOwner: "Hoooplaaa Incorporated",
    developerCredit: "Copyright & Powered By NotRealEngine, LLC & BhaiSazzaD",
    sponsoredTokenConfigured: tok !== "",
    sponsoredTokenMasked: maskIfSet(tok),
    engine: "Hamoodi SyntheTech Intelligence · Puter.js v2 Authless Hybrid Engine",
    availableModels: getCachedModelsCount(),
    capabilities: [
      "ai.chat (Ad Copy, Brief Polish, Concierge, Ops Co-Pilot)",
      "ai.txt2img + Canvas Studio (1080p Visual Ad Creatives)",
      "ai.img2txt (Bangla QR Receipt OCR — Pathao Pay / bKash / Nagad)",
      "ai.txt2speech (Ad Script Voiceover Studio)",
      "ai.listModels (1,020+ Live AI Models Catalog — 0 Auth)",
      "hosting + /lp/{slug} (1-Click Offer Landing Page Builder)",
      "kv + fs + IndexedDB Vault (Zero-Popup Draft & Creative Persistence)",
      "ui Web Components (<puter-color-picker>, <puter-font-picker>, <puter-context-menu>)",
    ],
  });
});

app.get("/api/ai/models", async (req, res) => {
  const all = await fetchPuterModels();
  const q = String(req.query.q ?? "").trim().toLowerCase();
  const prov = String(req.query.provider ?? "").trim().toLowerCase();
  let limit = 60;
  const rawLimit = Number(req.query.limit);
  if (!Number.isNaN(rawLimit) && rawLimit > 0 && rawLimit <= 500) {
    limit = rawLimit;
  }

  const providersMap = new Set<string>();
  const filtered = [];
  for (const m of all) {
    const p = (m.provider || "other").toLowerCase();
    providersMap.add(p);
    if (prov && p !== prov) continue;
    if (q) {
      const hay = `${m.id} ${m.name} ${m.provider} ${m.description ?? ""}`.toLowerCase();
      if (!hay.includes(q)) continue;
    }
    if (filtered.length < limit) {
      filtered.push(m);
    }
  }
  const providers = Array.from(providersMap).sort();
  res.json({
    totalCatalog: all.length,
    returned: filtered.length,
    providers,
    models: filtered,
    zeroAuth: true,
  });
});

app.post("/api/ai/chat", async (req, res) => {
  const body = (req.body ?? {}) as AIChatReq;
  const model = body.model || "gpt-5.6-luna";
  const reqWithModel: AIChatReq = { ...body, model };
  const tok = (req.header("X-Puter-Token") ?? "").trim() || cfg.puterToken.trim();
  const task = (body.task ?? "").trim().toLowerCase();

  switch (task) {
    case "ad_copy": {
      const pack = await buildAdCopyPack(reqWithModel, brand, tok);
      res.json({ ok: true, task: "ad_copy", zeroLogin: true, model, pack });
      return;
    }
    case "polish_brief": {
      const text = await buildPolishedBrief(reqWithModel, brand, tok);
      res.json({ ok: true, task: "polish_brief", zeroLogin: true, model, text });
      return;
    }
    case "media_plan": {
      const plan = buildMediaPlan(reqWithModel);
      res.json({ ok: true, task: "media_plan", zeroLogin: true, model, plan });
      return;
    }
    case "landing_page": {
      const landingPage = buildLandingPage(reqWithModel, brand, cfg.dataDir, sb);
      res.json({ ok: true, task: "landing_page", zeroLogin: true, model, landingPage });
      return;
    }
    case "ops_copilot": {
      const copilot = buildOpsCopilot(reqWithModel, brand, orders);
      res.json({ ok: true, task: "ops_copilot", zeroLogin: true, model, copilot });
      return;
    }
    case "brand_gen": {
      const suggestions = buildBrandSuggestions(reqWithModel, brand);
      res.json({ ok: true, task: "brand_gen", zeroLogin: true, model, suggestions });
      return;
    }
    case "dashboard_audit": {
      const audit = await buildDashboardAudit(reqWithModel, ghl);
      res.json({ ok: true, task: "dashboard_audit", zeroLogin: true, model, audit });
      return;
    }
    default: {
      const { reply, recommendedServiceKey } = await buildConciergeReply(reqWithModel, brand, orders, tok);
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
  const tok = (req.header("X-Puter-Token") ?? "").trim() || cfg.puterToken.trim();

  if (!raw && body.imageBase64 && tok) {
    try {
      const up = await callPuterDriver(tok, "puter-ocr", "ai-ocr", "recognize", {
        source: body.imageBase64,
      });
      if (typeof up.result === "string" && up.result.trim()) {
        raw = up.result;
        engine = "Puter.js v2 Cloud OCR (ai-ocr)";
      } else if (up.result && typeof up.result === "object") {
        const textVal = (up.result as Record<string, unknown>).text;
        if (typeof textVal === "string" && textVal.trim()) {
          raw = textVal;
          engine = "Puter.js v2 Cloud OCR (ai-ocr)";
        }
      }
    } catch {
      // fallback
    }
  }

  const resp = parseBanglaReceipt(raw, body.imageBase64 ?? "", body.fileName ?? "", body.expectedBdt ?? 0, engine);
  res.json(resp);
});

// ---------------------------------------------------------------------------
// Server-Side Gemini Intelligence Suite Routes
// ---------------------------------------------------------------------------

app.get("/api/gemini/status", (_req, res) => {
  res.json({
    configured: isGeminiConfigured(),
    models: {
      decision: "gemini-decision-1",
      documents: "gemini-4-hydrogen",
      embeddings: "gemini-embedding-2",
      searchGrounding: "gemini-4-hydrogen",
      chat: ["gemini-4-hydrogen", "gemini-3.5-flash-lite"],
      transcribe: "gemini-3.5-transcribe",
    },
  });
});

app.post("/api/gemini/decide-ad", async (req, res) => {
  try {
    const out = await scoreAndDecideAd((req.body ?? {}) as DecideAdReq);
    res.json({ ok: true, ...out });
  } catch (err) {
    const { status, message } = extractHttpError(err);
    res.status(status).json({ error: message });
  }
});

app.post("/api/gemini/analyze-doc", async (req, res) => {
  try {
    const out = await analyzeAdDocument((req.body ?? {}) as AnalyzeDocReq);
    res.json({ ok: true, ...out });
  } catch (err) {
    const { status, message } = extractHttpError(err);
    res.status(status).json({ error: message });
  }
});

app.post("/api/gemini/semantic-search", async (req, res) => {
  try {
    const [campaigns] = await Promise.all([ghl.listCampaigns(locParam(req))]);
    const catalog = orders.catalog();
    const vaultItems = Array.from(vaultStore.values());
    const out = await semanticSearchAndMatch(
      (req.body ?? {}) as SemanticSearchReq,
      campaigns,
      catalog,
      vaultItems
    );
    res.json({ ok: true, ...out });
  } catch (err) {
    const { status, message } = extractHttpError(err);
    res.status(status).json({ error: message });
  }
});

app.post("/api/gemini/market-research", async (req, res) => {
  try {
    const out = await searchGroundedAdIntel((req.body ?? {}) as MarketResearchReq);
    res.json({ ok: true, ...out });
  } catch (err) {
    const { status, message } = extractHttpError(err);
    res.status(status).json({ error: message });
  }
});

app.post("/api/gemini/chat", async (req, res) => {
  try {
    const body = (req.body ?? {}) as GeminiChatReq;
    let portfolioSummary = body.portfolioSummary || "";
    if (!portfolioSummary) {
      const camps = await ghl.listCampaigns(locParam(req));
      const active = camps.filter((c) => c.status === "ACTIVE").length;
      const spend = camps.reduce((a, c) => a + c.spend, 0);
      const leads = camps.reduce((a, c) => a + c.leads, 0);
      const pipe = camps.reduce((a, c) => a + c.pipelineValue, 0);
      const roas = spend > 0 ? (pipe / spend).toFixed(2) : "0";
      const top = [...camps].sort((a, b) => b.roi - a.roi)[0];
      portfolioSummary =
        `${camps.length} campaigns (${active} active), total spend $${spend.toFixed(0)}, ` +
        `${leads} leads, $${pipe.toFixed(0)} pipeline (${roas}x ROAS)` +
        (top ? `. Top campaign: "${top.name}" (${top.platform.toUpperCase()}, ${top.roi.toFixed(1)}x ROAS).` : ".");
    }
    const out = await chatAdStrategist({ ...body, portfolioSummary }, brand);
    res.json({ ok: true, ...out });
  } catch (err) {
    const { status, message } = extractHttpError(err);
    res.status(status).json({ error: message });
  }
});

app.post("/api/gemini/transcribe", async (req, res) => {
  try {
    const out = await transcribeAdAudio((req.body ?? {}) as TranscribeAudioReq);
    res.json({ ok: true, ...out });
  } catch (err) {
    const { status, message } = extractHttpError(err);
    res.status(status).json({ error: message });
  }
});

app.get("/api/lp", (_req, res) => {
  const list = Array.from(landingPages.values()).sort(
    (a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
  );
  res.json(list);
});

app.post("/api/lp", (req, res) => {
  const body = (req.body ?? {}) as AIChatReq;
  const doc = buildLandingPage(body, brand, cfg.dataDir, sb);
  res.status(201).json(doc);
});

app.get("/lp/:slug", (req, res) => {
  const slug = String(req.params.slug ?? "").replace(/^\/+|\/+$/g, "");
  const doc = landingPages.get(slug);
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
    const entry = vaultStore.get(key);
    if (!entry) {
      res.json({ found: false });
      return;
    }
    res.json({ found: true, entry });
    return;
  }
  const list = Array.from(vaultStore.values()).sort(
    (a, b) => new Date(b.updatedAt).getTime() - new Date(a.updatedAt).getTime()
  );
  res.json(list);
});

app.post("/api/vault", (req, res) => {
  const inEntry = (req.body ?? {}) as Partial<VaultEntry>;
  const key = (inEntry.key ?? "").trim();
  if (!key) {
    res.status(400).json({ error: "key is required" });
    return;
  }
  const entry: VaultEntry = {
    key,
    category: inEntry.category || "brief",
    title: inEntry.title || key,
    data: inEntry.data ?? {},
    updatedAt: new Date().toISOString(),
  };
  vaultStore.set(key, entry);
  saveVault(cfg.dataDir);
  if (sb && sb.isConfigured()) {
    void sb.saveVaultEntry(entry).catch(() => {});
  }
  res.json({ ok: true, entry });
});

// GHL Agency & Ads Routes
app.get("/api/locations", async (_req, res) => {
  try {
    res.json(await ghl.listLocations());
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.get("/api/adaccounts", async (req, res) => {
  try {
    res.json(await ghl.listAdAccounts(locParam(req)));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.get("/api/campaigns", async (req, res) => {
  try {
    res.json(await ghl.listCampaigns(locParam(req)));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.get("/api/client/timeseries", async (req, res) => {
  try {
    const days = Number(req.query.days ?? 14) || 14;
    const statusFilter = String(req.query.status ?? "ALL").toUpperCase();
    const platformFilter = String(req.query.platform ?? "ALL").toLowerCase();
    const q = String(req.query.q ?? "").trim().toLowerCase();
    let list = await ghl.listCampaigns(locParam(req));
    list = list.filter((c) => {
      if (statusFilter !== "ALL" && String(c.status || "").toUpperCase() !== statusFilter) return false;
      if (platformFilter !== "all" && String(c.platform || "").toLowerCase() !== platformFilter) return false;
      if (q) {
        const hay = [c.name, c.locationName, c.adAccountName, c.platform, c.objective, ...(c.tags || [])]
          .join(" ")
          .toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
    res.json({
      days,
      campaignsCount: list.length,
      series: ghl.buildCampaignTimeSeries(list, days),
    });
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/campaigns", async (req, res) => {
  const camp = (req.body ?? {}) as Record<string, unknown>;
  if (typeof camp.name !== "string" || !camp.name.trim()) {
    res.status(400).json({ error: "campaign name is required" });
    return;
  }
  try {
    const out = await ghl.createCampaign(locParam(req), camp);
    res.status(201).json(out);
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/campaigns/:id/toggle", async (req, res) => {
  const status = String((req.body as { status?: string })?.status || "PAUSED").toUpperCase();
  try {
    res.json(await ghl.toggleCampaignStatus(String(req.params.id), status));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

const handleUpdateCampaign = async (req: Request, res: Response) => {
  try {
    res.json(await ghl.updateCampaign(String(req.params.id), (req.body ?? {}) as Record<string, unknown>));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
};
app.put("/api/campaigns/:id", handleUpdateCampaign);
app.patch("/api/campaigns/:id", handleUpdateCampaign);

app.delete("/api/campaigns/:id", async (req, res) => {
  try {
    res.json(await ghl.deleteCampaign(String(req.params.id)));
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
    res.json(await ghl.listSnapshots(locParam(req)));
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.get("/api/summary", async (req, res) => {
  try {
    const camps = await ghl.listCampaigns(locParam(req));
    const sum = {
      spend: 0,
      impressions: 0,
      clicks: 0,
      leads: 0,
      pipelineValue: 0,
      roi: 0,
      ctr: 0,
      cpc: 0,
      cpl: 0,
    };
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

    const pipelineWon = await ghl.pipelineValue(locParam(req));
    res.json({
      summary: sum,
      campaigns: camps.length,
      active,
      pipelineWon,
    });
  } catch (err) {
    res.status(502).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

// Client Order Desk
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
    res.json(SampleShowcaseOrders());
    return;
  }
  const list = orders.list({ clientEmail: email }).map(publicView);
  res.json(list);
});

app.post("/api/orders", (req, res) => {
  try {
    const { order, autoReply } = orders.create((req.body ?? {}) as NewOrderReq);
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
  const o = orders.get(String(req.params.id));
  if (!o) {
    res.status(404).json({ error: "order not found" });
    return;
  }
  res.json(publicView(o));
});

app.post("/api/orders/:id/comment", (req, res) => {
  const msg = String((req.body as { message?: string })?.message ?? "");
  try {
    const o = orders.clientComment(String(req.params.id), msg);
    res.json(publicView(o));
  } catch (err) {
    res.status(400).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/orders/:id/confirm", (req, res) => {
  const body = (req.body ?? {}) as { rating?: number; feedback?: string };
  try {
    const o = orders.rateAndClose(String(req.params.id), Number(body.rating ?? 5), body.feedback ?? "");
    res.json(publicView(o));
  } catch (err) {
    res.status(400).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/orders/:id/payment", (req, res) => {
  const body = (req.body ?? {}) as { transactionId?: string; senderPhone?: string; amountBdt?: number };
  try {
    const o = orders.submitPayment(
      String(req.params.id),
      body.transactionId ?? "",
      body.senderPhone ?? "",
      body.amountBdt
    );
    res.json(publicView(o));
  } catch (err) {
    res.status(400).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

// Agency Ops Console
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
    const o = orders.advance(String(req.params.id), body.status ?? "", body.message ?? "", data);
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
  const reason = String((req.body as { reason?: string })?.reason ?? "");
  try {
    res.json(orders.cancel(String(req.params.id), reason));
  } catch (err) {
    res.status(400).json({ error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/ops/puter-token", opsGuard, (req, res) => {
  const tok = String((req.body as { token?: string })?.token ?? "").trim();
  cfg.puterToken = tok;
  res.json({
    ok: true,
    sponsoredTokenConfigured: tok !== "",
    sponsoredTokenMasked: maskIfSet(tok),
  });
});

app.get("/api/ops/supabase/status", opsGuard, async (_req, res) => {
  const schema = sb
    ? await sb.checkSchemaStatus()
    : {
        configured: false,
        url: cfg.supabaseUrl,
        allTablesReady: false,
        tables: [],
      };
  const openApiPaths = sb ? await sb.inspectOpenAPIPaths() : [];
  const dbEnvKeys = Object.keys(process.env).filter((k) =>
    /^(SUPABASE|POSTGRES|PG|DATABASE)/i.test(k)
  );
  res.json({
    schema,
    openApiPaths,
    dbEnvKeys,
  });
});

app.post("/api/ops/supabase/prepare", opsGuard, async (_req, res) => {
  if (!sb || !sb.isConfigured()) {
    res.status(400).json({ ok: false, error: "Supabase URL and key are not configured" });
    return;
  }

  let schema = await sb.checkSchemaStatus();
  let ddlResult: { executed: boolean; method?: string; error?: string } | undefined;

  if (!schema.allTablesReady) {
    ddlResult = await sb.tryExecuteSchemaSQL(DefaultSupabaseSchemaSQL);
    if (ddlResult.executed) {
      schema = await sb.checkSchemaStatus();
    }
  }

  let brandSynced = false;
  let syncedOrders = 0;
  if (schema.allTablesReady) {
    try {
      await sb.saveBrand(brand);
      brandSynced = true;
    } catch {
      // ignore
    }
    for (const o of orders.list()) {
      try {
        await sb.saveOrder(o);
        syncedOrders++;
      } catch {
        // ignore
      }
    }
    initLPAndVault(cfg.dataDir, sb);
  }

  res.json({
    ok: schema.allTablesReady,
    schema,
    ddlResult,
    brandSynced,
    syncedOrders,
    sqlEndpoint: "/api/supabase/schema.sql",
  });
});

app.post("/api/ops/supabase", opsGuard, async (req, res) => {
  const body = (req.body ?? {}) as { url?: string; key?: string };
  const url = (body.url ?? "").trim() || (sb ? sb.getURL() : DefaultSupabaseURL);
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
    try {
      await sb.saveBrand(brand);
    } catch {
      // ignore
    }
    for (const o of orders.list()) {
      try {
        await sb.saveOrder(o);
        syncedOrders++;
      } catch {
        // ignore
      }
    }
    initLPAndVault(cfg.dataDir, sb);
  }

  res.json({
    ok: true,
    supabaseUrl: sb.getURL(),
    supabaseConfigured: sb.isConfigured(),
    supabaseConnected: connected,
    syncedOrders,
  });
});

app.get("/api/supabase/schema.sql", (_req, res) => {
  res.setHeader("Content-Type", "text/plain; charset=utf-8");
  res.send(DefaultSupabaseSchemaSQL);
});

// Platform Verification
app.get("/api/platforms", async (_req, res) => {
  const b = cachedBoard ?? (await buildBoard(false));
  res.json(b);
});

const handlePlatformsCheck = async (_req: Request, res: Response) => {
  res.json(await buildBoard(true));
};
app.post("/api/ops/platforms/check", opsGuard, handlePlatformsCheck);
app.get("/api/ops/platforms/check", opsGuard, handlePlatformsCheck);

// ---------------------------------------------------------------------------
// Start Server
// ---------------------------------------------------------------------------

const port = Number(process.env.PORT) || DefaultPort;
app.listen(port, "0.0.0.0", () => {
  console.log("======================================================");
  console.log(` ${brand.name} v${brand.version} — ${brand.tagline}`);
  console.log(` by ${brand.owner} · ${brand.domain}`);
  if (sb && sb.isConfigured()) {
    console.log(` Supabase: Connected (${cfg.supabaseUrl})`);
  }
  console.log(` Mode: ${ghl.mode()}`);
  console.log(` http://0.0.0.0:${port}`);
  console.log("======================================================");
});
