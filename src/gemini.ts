import crypto from "node:crypto";
import { GoogleGenAI } from "@google/genai";
import type { BrandConfig } from "./config.js";
import type { Campaign } from "./ghl.js";
import type { ServiceDef } from "./orders.js";
import type { VaultEntry } from "./ai.js";

// ---------------------------------------------------------------------------
// Module-scope Server-Side Gemini Clients
// ---------------------------------------------------------------------------

function getApiKey(): string {
  return (process.env.GEMINI_API_KEY || "").trim();
}

export function isGeminiConfigured(): boolean {
  return getApiKey().length > 0;
}

const DEFAULT_HEADERS = { "User-Agent": "aistudio-build" };

let _ai: GoogleGenAI | null = null;
let _aiKey = "";
function getAi(): GoogleGenAI {
  const key = getApiKey();
  if (!key) throw new GeminiConfigError();
  if (!_ai || _aiKey !== key) {
    _ai = new GoogleGenAI({ apiKey: key, httpOptions: { headers: DEFAULT_HEADERS } });
    _aiKey = key;
  }
  return _ai;
}

let _decisionsAi: GoogleGenAI | null = null;
let _decisionsKey = "";
function getDecisionsAi(): GoogleGenAI {
  const key = getApiKey();
  if (!key) throw new GeminiConfigError();
  if (!_decisionsAi || _decisionsKey !== key) {
    _decisionsAi = new GoogleGenAI({
      apiKey: key,
      apiVersion: "v1beta",
      httpOptions: { headers: DEFAULT_HEADERS },
    });
    _decisionsKey = key;
  }
  return _decisionsAi;
}

let _audioAi: GoogleGenAI | null = null;
let _audioKey = "";
function getAudioAi(): GoogleGenAI {
  const key = getApiKey();
  if (!key) throw new GeminiConfigError();
  if (!_audioAi || _audioKey !== key) {
    _audioAi = new GoogleGenAI({
      apiKey: key,
      apiVersion: "v1beta",
      httpOptions: { headers: DEFAULT_HEADERS },
    });
    _audioKey = key;
  }
  return _audioAi;
}

export class GeminiConfigError extends Error {
  status = 503;
  constructor() {
    super("GEMINI_API_KEY is not configured. Add GEMINI_API_KEY in Settings > Secrets to enable Gemini intelligence features.");
  }
}

export function extractHttpError(err: unknown): { status: number; message: string } {
  if (err instanceof GeminiConfigError) {
    return { status: err.status, message: err.message };
  }
  const anyErr = err as { status?: number; code?: number; message?: string };
  const rawMsg = anyErr?.message || String(err);
  const status =
    typeof anyErr?.status === "number" && anyErr.status >= 400 && anyErr.status < 600
      ? anyErr.status
      : /PERMISSION_DENIED|API_KEY_INVALID|403/i.test(rawMsg)
      ? 403
      : /RESOURCE_EXHAUSTED|429/i.test(rawMsg)
      ? 429
      : /INVALID_ARGUMENT|400/i.test(rawMsg)
      ? 400
      : 502;
  return { status, message: rawMsg };
}

function stripDataUrlPrefix(b64: string): string {
  const idx = b64.indexOf(",");
  if (b64.startsWith("data:") && idx !== -1) {
    return b64.slice(idx + 1);
  }
  return b64.trim();
}

// ---------------------------------------------------------------------------
// 1. Sort, Score & Decide (gemini-decision-1 via ai.decisions.create)
// ---------------------------------------------------------------------------

export interface DecideAdReq {
  campaignName?: string;
  platform?: string;
  objective?: string;
  dailyBudget?: number;
  headline?: string;
  adCopy?: string;
  offer?: string;
  targetAudience?: string;
  landingUrl?: string;
  imageBase64?: string;
  imageMimeType?: string;
}

export async function scoreAndDecideAd(req: DecideAdReq) {
  const decisionsAi = getDecisionsAi();
  const payload = {
    campaignName: req.campaignName || "Untitled Campaign",
    platform: req.platform || "google",
    objective: req.objective || "Leads",
    dailyBudgetUsd: Number(req.dailyBudget || 50),
    headline: req.headline || "",
    adCopy: req.adCopy || "",
    offer: req.offer || "",
    targetAudience: req.targetAudience || "",
    landingUrl: req.landingUrl || "",
  };

  if (
    !payload.campaignName.trim() &&
    !payload.headline.trim() &&
    !payload.adCopy.trim() &&
    !payload.offer.trim() &&
    !req.imageBase64
  ) {
    throw Object.assign(new Error("Provide campaign details, ad copy, or an image creative to evaluate."), { status: 400 });
  }

  const inputBlocks: Array<Record<string, unknown>> = [
    {
      type: "text",
      text: `Ad Campaign Draft JSON:\n${JSON.stringify(payload, null, 2)}\n`,
    },
  ];
  if (req.imageBase64) {
    inputBlocks.push({
      type: "image",
      data: stripDataUrlPrefix(req.imageBase64),
      mime_type: req.imageMimeType || "image/png",
      resolution: "low",
    });
  }

  const rubric = [
    "Weak: vague or generic copy with no clear offer, audience signal, or call to action.",
    "Below Average: identifies a product or service but lacks a compelling hook or concrete value.",
    "Solid: clear offer and audience relevance, usable for testing with minor refinements.",
    "Strong: compelling hook, clear customer benefit, tight audience fit, and explicit call to action.",
    "Elite: high-converting direct-response creative with urgency, differentiation, and optimal channel fit.",
  ];

  const result = await decisionsAi.decisions.create({
    model: "gemini-decision-1",
    input: inputBlocks as never,
    questions: {
      policy_compliant: {
        type: "noul",
        instructions:
          "Does this ad draft comply with standard Google, Meta, and TikTok advertising policies (no deceptive guarantees, prohibited health/financial claims, or discriminatory attributes)?",
        criteria: {
          true_description: "Clean, truthful advertising copy compliant with major ad networks.",
          false_description: "Contains misleading guarantees, prohibited content, or likely policy violations.",
        },
      },
      launch_ready: {
        type: "noul",
        instructions:
          "Does this ad draft contain a specific offer or clear outcome and sufficient targeting/creative detail to launch a paid test?",
        criteria: {
          true_description: "Actionable offer, clear angle, and sufficient context to launch.",
          false_description: "Too sparse, missing offer/CTA, or unclear who the ad targets.",
        },
      },
      recommended_channel: {
        type: "choice",
        instructions: "Which paid acquisition channel fits this offer and creative best?",
        criteria: {
          google_search: "High-intent search queries, local urgent services, and direct solution seekers.",
          meta_feed_reels: "Visual offers, local promos, med-spa, home services, and e-commerce discovery.",
          tiktok_ugc: "Short-form creator-led, impulsive consumer, fitness, beauty, or trend-driven offers.",
          linkedin_b2b: "B2B SaaS, high-ticket executive consulting, legal/agency partnerships.",
          other: "Other specialized placements.",
        },
      },
      funnel_stage: {
        type: "choice",
        instructions: "Which funnel stage does this campaign primarily serve?",
        criteria: {
          awareness: "Broad reach, brand storytelling, or cold audience education.",
          consideration: "Lead magnets, audits, webinars, or comparing solutions.",
          direct_conversion: "Immediate offer, consultation booking, quote request, or purchase.",
          retargeting: "Cart abandonment, warm site visitors, or past lead re-engagement.",
          other: "Mixed or unclear stage.",
        },
      },
      creative_strength: {
        type: "score",
        instructions: "Rate the overall conversion strength and creative clarity of this ad campaign draft.",
        criteria: rubric,
      },
    },
  });

  if (!result.answers) {
    throw Object.assign(new Error("Decision model blocked or returned no answers for this input."), { status: 400 });
  }

  const policy = result.answers.policy_compliant;
  const ready = result.answers.launch_ready;
  const channel = result.answers.recommended_channel;
  const funnel = result.answers.funnel_stage;
  const strength = result.answers.creative_strength;

  const strengthScore = strength?.type === "score" ? strength.score : 0;
  const normalizedScore = Math.round((strengthScore / (rubric.length - 1)) * 100);
  const topStrengthEntry =
    strength?.type === "score"
      ? Object.entries(strength.probabilities).sort(([, a], [, b]) => b - a)[0]
      : undefined;

  return {
    model: "gemini-decision-1",
    policyCompliant:
      policy?.type === "noul"
        ? { probability: policy.noul, confidence: policy.confidence, passed: policy.noul >= 0.65 }
        : null,
    launchReady:
      ready?.type === "noul"
        ? { probability: ready.noul, confidence: ready.confidence, passed: ready.noul >= 0.6 }
        : null,
    recommendedChannel:
      channel?.type === "choice"
        ? {
            choice: channel.choice,
            confidence: channel.confidence,
            probabilities: channel.probabilities,
          }
        : null,
    funnelStage:
      funnel?.type === "choice"
        ? {
            choice: funnel.choice,
            confidence: funnel.confidence,
            probabilities: funnel.probabilities,
          }
        : null,
    creativeStrength:
      strength?.type === "score"
        ? {
            score: strength.score,
            maxScore: rubric.length - 1,
            normalized100: normalizedScore,
            confidence: strength.confidence,
            topLabel: topStrengthEntry ? strength.legend[topStrengthEntry[0]] : "",
            legend: strength.legend,
            probabilities: strength.probabilities,
          }
        : null,
  };
}

// ---------------------------------------------------------------------------
// 2. Analyze Docs & Files (gemini-4-hydrogen via ai.interactions.create)
// ---------------------------------------------------------------------------

export interface AnalyzeDocReq {
  fileName: string;
  mimeType: string;
  base64Data: string;
  mode?: "summarize" | "extract_brief" | "qa";
  question?: string;
}

const ALLOWED_DOC_MIMES = new Set([
  "application/pdf",
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  "application/vnd.openxmlformats-officedocument.presentationml.presentation",
  "text/plain",
  "text/csv",
]);

function inferDocMime(fileName: string, mimeType: string): string {
  const clean = (mimeType || "").trim().toLowerCase();
  if (ALLOWED_DOC_MIMES.has(clean)) return clean;
  const lower = (fileName || "").toLowerCase();
  if (lower.endsWith(".pdf")) return "application/pdf";
  if (lower.endsWith(".docx")) return "application/vnd.openxmlformats-officedocument.wordprocessingml.document";
  if (lower.endsWith(".xlsx")) return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet";
  if (lower.endsWith(".pptx")) return "application/vnd.openxmlformats-officedocument.presentationml.presentation";
  if (lower.endsWith(".csv")) return "text/csv";
  if (lower.endsWith(".txt")) return "text/plain";
  return clean || "application/pdf";
}

export async function analyzeAdDocument(req: AnalyzeDocReq) {
  const ai = getAi();
  const base64Clean = stripDataUrlPrefix(req.base64Data || "");
  if (!base64Clean) {
    throw Object.assign(new Error("Uploaded file content is empty."), { status: 400 });
  }
  const mime = inferDocMime(req.fileName, req.mimeType);
  const bytes = Buffer.from(base64Clean, "base64");
  const mode = req.mode || "summarize";

  // Upload large files (> 12 MB) via Files API; pass smaller files inline.
  let docBlock: Record<string, unknown>;
  if (bytes.byteLength > 12 * 1024 * 1024) {
    const blob = new Blob([bytes], { type: mime });
    const uploaded = await ai.files.upload({
      file: blob,
      config: { mimeType: mime, displayName: req.fileName || "uploaded-doc" },
    });
    docBlock = {
      type: "document",
      uri: uploaded.uri,
      mime_type: uploaded.mimeType || mime,
    };
  } else {
    docBlock = {
      type: "document",
      mime_type: mime,
      data: base64Clean,
    };
  }

  if (mode === "extract_brief") {
    const interaction = await ai.interactions.create({
      model: "gemini-4-hydrogen",
      input: [
        docBlock as never,
        {
          type: "text",
          text:
            `Analyze the attached advertising document (${req.fileName || "file"}) and extract a structured paid-media campaign brief grounded strictly in the document.` +
            (req.question ? ` Focus on: ${req.question}` : ""),
        },
      ],
      system_instruction:
        "You are a senior performance marketing strategist extracting structured campaign briefs from client PDFs, Word specs, Excel performance sheets, and PowerPoint pitch decks.",
      response_format: {
        type: "text",
        mime_type: "application/json",
        schema: {
          type: "object",
          properties: {
            documentSummary: { type: "string" },
            brandOrClient: { type: "string" },
            coreOffer: { type: "string" },
            targetAudience: { type: "string" },
            targetLocations: { type: "string" },
            recommendedMonthlyBudgetUsd: { type: "number" },
            primaryChannels: { type: "array", items: { type: "string" } },
            keyAdHooks: { type: "array", items: { type: "string" } },
            extractedMetrics: { type: "array", items: { type: "string" } },
            actionItems: { type: "array", items: { type: "string" } },
          },
          required: [
            "documentSummary",
            "brandOrClient",
            "coreOffer",
            "targetAudience",
            "targetLocations",
            "recommendedMonthlyBudgetUsd",
            "primaryChannels",
            "keyAdHooks",
            "actionItems",
          ],
        },
      },
      store: false,
    });

    const raw = interaction.output_text?.trim() || "{}";
    let extracted: Record<string, unknown> = {};
    try {
      extracted = JSON.parse(raw) as Record<string, unknown>;
    } catch {
      extracted = { documentSummary: raw };
    }
    return {
      model: "gemini-4-hydrogen",
      mode,
      fileName: req.fileName,
      mimeType: mime,
      extracted,
    };
  }

  const promptText =
    mode === "qa" && (req.question || "").trim()
      ? `Answer this question grounded strictly in the attached document (${req.fileName || "file"}):\n\n${req.question!.trim()}`
      : `Summarize the attached advertising/marketing document (${req.fileName || "file"}): extract key takeaways, target audience insights, metrics/budgets mentioned, and concrete next campaign actions.`;

  const interaction = await ai.interactions.create({
    model: "gemini-4-hydrogen",
    input: [docBlock as never, { type: "text", text: promptText }],
    system_instruction:
      "You are a precise paid-media analyst. Ground every claim, metric, and quote in the uploaded document; clearly state if a requested detail does not appear in the file.",
    store: false,
  });

  return {
    model: "gemini-4-hydrogen",
    mode,
    fileName: req.fileName,
    mimeType: mime,
    answer: interaction.output_text?.trim() || "",
  };
}

// ---------------------------------------------------------------------------
// 3. Smart Search & Match (gemini-embedding-2 via ai.models.embedContent)
// ---------------------------------------------------------------------------

interface CorpusItem {
  id: string;
  kind: "campaign" | "service" | "vault";
  title: string;
  subtitle: string;
  embedText: string;
  meta: Record<string, unknown>;
}

const embeddingCache = new Map<string, number[]>();

function hashText(s: string): string {
  return crypto.createHash("sha1").update(s).digest("hex").slice(0, 12);
}

function cosineSimilarity(a: number[], b: number[]): number {
  const len = Math.min(a.length, b.length);
  if (len === 0) return 0;
  let dot = 0;
  let magA = 0;
  let magB = 0;
  for (let i = 0; i < len; i++) {
    dot += a[i] * b[i];
    magA += a[i] * a[i];
    magB += b[i] * b[i];
  }
  const denom = Math.sqrt(magA) * Math.sqrt(magB);
  return denom > 0 ? dot / denom : 0;
}

export interface SemanticSearchReq {
  query?: string;
  imageBase64?: string;
  imageMimeType?: string;
  audioBase64?: string;
  audioMimeType?: string;
  limit?: number;
}

export async function semanticSearchAndMatch(
  req: SemanticSearchReq,
  campaigns: Campaign[],
  catalog: ServiceDef[],
  vaultItems: VaultEntry[]
) {
  const ai = getAi();
  const qText = (req.query || "").trim();
  const imgB64 = req.imageBase64 ? stripDataUrlPrefix(req.imageBase64) : "";
  const audB64 = req.audioBase64 ? stripDataUrlPrefix(req.audioBase64) : "";

  if (!qText && !imgB64 && !audB64) {
    throw Object.assign(new Error("Enter a search query, or attach an image or audio clip to match."), { status: 400 });
  }

  const corpus: CorpusItem[] = [];
  for (const c of campaigns) {
    const aud = c.targetAudience
      ? `${c.targetAudience.locations?.join(", ") || ""} ${c.targetAudience.interests?.join(", ") || ""} ${c.headline || ""}`
      : c.headline || "";
    corpus.push({
      id: `cmp:${c.id}`,
      kind: "campaign",
      title: c.name,
      subtitle: `${c.platform.toUpperCase()} · ${c.status} · ${c.locationName || "Global"}`,
      embedText: `Ad Campaign: ${c.name}. Platform: ${c.platform}. Objective: ${c.objective}. Client: ${c.locationName}. Tags: ${(c.tags || []).join(", ")}. Audience: ${aud}. Spend $${c.spend}, Leads ${c.leads}, ROAS ${c.roi}x.`,
      meta: {
        campaignId: c.id,
        platform: c.platform,
        status: c.status,
        spend: c.spend,
        leads: c.leads,
        roi: c.roi,
        dailyBudget: c.dailyBudget,
      },
    });
  }

  for (const s of catalog) {
    corpus.push({
      id: `svc:${s.key}`,
      kind: "service",
      title: s.name,
      subtitle: `Service Package · ${s.basePrice > 0 ? `$${s.basePrice}` : "Custom Quote"} · ${s.defaultSlaHours}h SLA`,
      embedText: `Agency Service Package: ${s.name}. Description: ${s.description}. Unit: ${s.unit}. Price: $${s.basePrice}.`,
      meta: { serviceKey: s.key, basePrice: s.basePrice, unit: s.unit },
    });
  }

  for (const v of vaultItems.slice(0, 20)) {
    const snippet = JSON.stringify(v.data).slice(0, 400);
    corpus.push({
      id: `vault:${v.key}`,
      kind: "vault",
      title: v.title || v.key,
      subtitle: `Saved Vault · ${v.category}`,
      embedText: `Saved Ad Asset (${v.category}): ${v.title}. Data: ${snippet}`,
      meta: { vaultKey: v.key, category: v.category },
    });
  }

  // Embed query (text + optional image + optional audio)
  const queryContents: Array<string | { inlineData: { data: string; mimeType: string } }> = [];
  if (qText) queryContents.push(qText);
  if (imgB64) {
    queryContents.push({
      inlineData: { data: imgB64, mimeType: req.imageMimeType || "image/png" },
    });
  }
  if (audB64) {
    queryContents.push({
      inlineData: { data: audB64, mimeType: req.audioMimeType || "audio/mpeg" },
    });
  }

  const queryRes = await ai.models.embedContent({
    model: "gemini-embedding-2",
    contents: queryContents,
  });
  const queryVec = queryRes.embeddings?.[0]?.values ?? [];
  if (queryVec.length === 0) {
    throw new Error("Embedding vector was empty for query.");
  }

  // Compute or retrieve cached corpus embeddings
  const uncached: Array<{ item: CorpusItem; cacheKey: string }> = [];
  const itemVectors = new Map<string, number[]>();

  for (const item of corpus) {
    const cacheKey = `${item.id}:${hashText(item.embedText)}`;
    const hit = embeddingCache.get(cacheKey);
    if (hit) {
      itemVectors.set(item.id, hit);
    } else {
      uncached.push({ item, cacheKey });
    }
  }

  if (uncached.length > 0) {
    const batchRes = await ai.models.embedContent({
      model: "gemini-embedding-2",
      contents: uncached.map((u) => u.item.embedText),
    });
    const vecs = batchRes.embeddings ?? [];
    uncached.forEach((u, idx) => {
      const vals = vecs[idx]?.values;
      if (vals && vals.length > 0) {
        embeddingCache.set(u.cacheKey, vals);
        itemVectors.set(u.item.id, vals);
      }
    });
  }

  const limit = Math.min(20, Math.max(1, Number(req.limit || 8)));
  const ranked = corpus
    .map((item) => {
      const vec = itemVectors.get(item.id) ?? [];
      const similarity = cosineSimilarity(queryVec, vec);
      return {
        id: item.id,
        kind: item.kind,
        title: item.title,
        subtitle: item.subtitle,
        similarity: Number(similarity.toFixed(4)),
        similarityPct: Math.max(0, Math.min(100, Math.round(((similarity + 1) / 2) * 100))),
        meta: item.meta,
      };
    })
    .sort((a, b) => b.similarity - a.similarity)
    .slice(0, limit);

  return {
    model: "gemini-embedding-2",
    corpusSize: corpus.length,
    matches: ranked,
  };
}

// ---------------------------------------------------------------------------
// 4. Use Google Search Data (gemini-4-hydrogen + google_search grounding)
// ---------------------------------------------------------------------------

export interface MarketResearchReq {
  query: string;
  niche?: string;
  location?: string;
  platform?: string;
}

export async function searchGroundedAdIntel(req: MarketResearchReq) {
  const ai = getAi();
  const q = (req.query || "").trim();
  if (!q) {
    throw Object.assign(new Error("Enter a market research query (e.g., current CPC benchmarks or competitor offers)."), { status: 400 });
  }

  const contextParts = [
    req.niche ? `Niche: ${req.niche}` : "",
    req.location ? `Target Market/Geo: ${req.location}` : "",
    req.platform ? `Primary Ad Channel: ${req.platform}` : "",
  ]
    .filter(Boolean)
    .join(" | ");

  const fullPrompt = contextParts ? `${contextParts}\n\nResearch Question: ${q}` : q;

  const interaction = await ai.interactions.create({
    model: "gemini-4-hydrogen",
    input: fullPrompt,
    system_instruction:
      "You are a senior paid media intelligence researcher. Use Google Search grounding to retrieve current advertising CPC/CPM benchmarks, platform rules, seasonal buyer insights, and actionable campaign recommendations. Format with crisp headings and bullet points.",
    tools: [{ type: "google_search" }],
    store: false,
  });

  const sourcesMap = new Map<string, { url: string; title?: string }>();
  for (const step of interaction.steps ?? []) {
    if (step.type === "model_output") {
      for (const block of step.content ?? []) {
        if (block.type === "text") {
          for (const ann of block.annotations ?? []) {
            if (ann.type === "url_citation" && ann.url && !sourcesMap.has(ann.url)) {
              sourcesMap.set(ann.url, { url: ann.url, title: ann.title });
            }
          }
        }
      }
    }
  }

  return {
    model: "gemini-4-hydrogen",
    answer: interaction.output_text?.trim() || "",
    sources: Array.from(sourcesMap.values()),
  };
}

// ---------------------------------------------------------------------------
// 5. Multi-Turn Ad Strategist Chatbot (gemini-4-hydrogen / gemini-3.5-flash-lite)
// ---------------------------------------------------------------------------

export interface ChatHistoryTurn {
  role: "user" | "assistant";
  text: string;
}

export interface GeminiChatReq {
  message: string;
  model?: "gemini-4-hydrogen" | "gemini-3.5-flash-lite";
  thinkingLevel?: "low" | "medium" | "high";
  useSearch?: boolean;
  sessionId?: string;
  history?: ChatHistoryTurn[];
  portfolioSummary?: string;
}

// In-memory session map (keyed per browser sessionId) storing verified last interactionId
const chatSessions = new Map<string, { interactionId: string; model: string; updatedAt: number }>();

export async function chatAdStrategist(req: GeminiChatReq, brand: BrandConfig) {
  const ai = getAi();
  const msg = (req.message || "").trim();
  if (!msg) {
    throw Object.assign(new Error("Message cannot be empty."), { status: 400 });
  }

  const chosenModel = req.model === "gemini-3.5-flash-lite" ? "gemini-3.5-flash-lite" : "gemini-4-hydrogen";
  const systemInstruction =
    `You are the Senior Paid Media Strategist inside ${brand.name} (${brand.tagline}), an agency ad manager & client portal. ` +
    `Help advertisers optimize ROAS, lower CPL/CPA, craft Google/Meta/TikTok/LinkedIn creatives, structure budgets (USD & BDT at 1 USD = 122 BDT), and interpret campaign funnel metrics. ` +
    (req.portfolioSummary ? `\nLive Account Snapshot:\n${req.portfolioSummary}\n` : "") +
    `Keep recommendations concrete, actionable, and concise.`;

  const tools = req.useSearch ? [{ type: "google_search" as const }] : undefined;
  const generation_config =
    chosenModel === "gemini-4-hydrogen" && req.thinkingLevel
      ? { thinking_level: req.thinkingLevel }
      : undefined;

  const sessionKey = (req.sessionId || "").trim();
  const existingSession = sessionKey ? chatSessions.get(sessionKey) : undefined;

  let interaction;
  if (existingSession && existingSession.model === chosenModel) {
    try {
      interaction = await ai.interactions.create({
        model: chosenModel,
        input: msg,
        previous_interaction_id: existingSession.interactionId,
        system_instruction: systemInstruction,
        ...(tools ? { tools } : {}),
        ...(generation_config ? { generation_config } : {}),
      });
    } catch {
      // Fallback to stateless history replay if previous_interaction_id expired
      interaction = await replayStatelessChat(ai, chosenModel, systemInstruction, req.history || [], msg, tools, generation_config);
    }
  } else if ((req.history || []).length > 0) {
    interaction = await replayStatelessChat(ai, chosenModel, systemInstruction, req.history || [], msg, tools, generation_config);
  } else {
    interaction = await ai.interactions.create({
      model: chosenModel,
      input: msg,
      system_instruction: systemInstruction,
      ...(tools ? { tools } : {}),
      ...(generation_config ? { generation_config } : {}),
    });
  }

  if (sessionKey && interaction.id) {
    chatSessions.set(sessionKey, { interactionId: interaction.id, model: chosenModel, updatedAt: Date.now() });
    if (chatSessions.size > 200) {
      const oldest = Array.from(chatSessions.entries()).sort((a, b) => a[1].updatedAt - b[1].updatedAt)[0]?.[0];
      if (oldest) chatSessions.delete(oldest);
    }
  }

  const sources: Array<{ url: string; title?: string }> = [];
  const seenUrls = new Set<string>();
  for (const step of interaction.steps ?? []) {
    if (step.type === "model_output") {
      for (const block of step.content ?? []) {
        if (block.type === "text") {
          for (const ann of block.annotations ?? []) {
            if (ann.type === "url_citation" && ann.url && !seenUrls.has(ann.url)) {
              seenUrls.add(ann.url);
              sources.push({ url: ann.url, title: ann.title });
            }
          }
        }
      }
    }
  }

  return {
    model: chosenModel,
    reply: interaction.output_text?.trim() || "",
    interactionId: interaction.id,
    sources,
  };
}

async function replayStatelessChat(
  ai: GoogleGenAI,
  model: string,
  systemInstruction: string,
  history: ChatHistoryTurn[],
  msg: string,
  tools: Array<{ type: "google_search" }> | undefined,
  generation_config: { thinking_level: "low" | "medium" | "high" } | undefined
) {
  const inputSteps: Array<Record<string, unknown>> = [];
  for (const h of history.slice(-12)) {
    if (!h.text?.trim()) continue;
    if (h.role === "user") {
      inputSteps.push({ type: "user_input", content: [{ type: "text", text: h.text }] });
    } else {
      inputSteps.push({ type: "model_output", content: [{ type: "text", text: h.text }] });
    }
  }
  inputSteps.push({ type: "user_input", content: [{ type: "text", text: msg }] });

  return ai.interactions.create({
    model,
    input: inputSteps as never,
    system_instruction: systemInstruction,
    ...(tools ? { tools } : {}),
    ...(generation_config ? { generation_config } : {}),
  });
}

// ---------------------------------------------------------------------------
// 6. Transcribe Audio (gemini-3.5-transcribe via audioAi.interactions.create)
// ---------------------------------------------------------------------------

export interface TranscribeAudioReq {
  audioBase64: string;
  mimeType?: string;
  fileName?: string;
  prompt?: string;
}

export async function transcribeAdAudio(req: TranscribeAudioReq) {
  const audioAi = getAudioAi();
  const data = stripDataUrlPrefix(req.audioBase64 || "");
  if (!data) {
    throw Object.assign(new Error("Audio recording or file is empty."), { status: 400 });
  }
  const mime = (req.mimeType || "").trim() || "audio/webm";
  const prompt =
    (req.prompt || "").trim() ||
    "Transcribe this audio accurately, preserving punctuation, numbers, currency amounts, and advertising/brand terms.";

  const interaction = await audioAi.interactions.create({
    model: "gemini-3.5-transcribe",
    input: [
      {
        type: "audio",
        data,
        mime_type: mime,
      },
      {
        type: "text",
        text: prompt,
      },
    ],
    store: false,
  });

  return {
    model: "gemini-3.5-transcribe",
    fileName: req.fileName || "audio",
    mimeType: mime,
    transcript: interaction.output_text?.trim() || "",
  };
}
