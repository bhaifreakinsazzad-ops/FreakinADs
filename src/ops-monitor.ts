import fs from "node:fs";
import path from "node:path";
import crypto from "node:crypto";
import os from "node:os";

export type SyncTaskStatus = "IDLE" | "RUNNING" | "SUCCESS" | "WARNING" | "FAILED";
export type WebhookStatus = "RECEIVED" | "PROCESSED" | "IGNORED" | "FAILED";

export interface SyncRunRecord {
  id: string;
  startedAt: string;
  finishedAt: string;
  durationMs: number;
  status: "SUCCESS" | "WARNING" | "FAILED";
  summary: string;
  trigger: "startup" | "schedule" | "manual";
  itemsProcessed: number;
  error?: string;
}

export interface SyncTaskState {
  id: string;
  name: string;
  category: "GHL" | "DATABASE" | "AI" | "WEBHOOKS";
  description: string;
  scheduleLabel: string;
  intervalMs: number;
  enabled: boolean;
  status: SyncTaskStatus;
  lastRunAt: string | null;
  nextRunAt: string | null;
  lastDurationMs: number;
  lastSummary: string;
  lastError: string | null;
  runCount: number;
  successCount: number;
  failureCount: number;
  recentRuns: SyncRunRecord[];
}

export interface WebhookLogEntry {
  id: string;
  receivedAt: string;
  source: string;
  eventType: string;
  method: string;
  path: string;
  status: WebhookStatus;
  httpCode: number;
  durationMs: number;
  signatureValid: boolean | null;
  summary: string;
  headers: Record<string, string>;
  payload: unknown;
  clientIp: string;
  replayCount: number;
  lastReplayedAt: string | null;
  error?: string;
  isTest?: boolean;
}

export interface SyncTaskResult {
  status?: "SUCCESS" | "WARNING";
  summary: string;
  itemsProcessed?: number;
}

interface InternalTaskDef {
  id: string;
  name: string;
  category: "GHL" | "DATABASE" | "AI" | "WEBHOOKS";
  description: string;
  scheduleLabel: string;
  intervalMs: number;
  enabled: boolean;
  handler: () => Promise<SyncTaskResult>;
}

const REDACTED_HEADER_KEYS = new Set([
  "authorization",
  "cookie",
  "set-cookie",
  "x-ops-token",
  "x-puter-token",
  "x-api-key",
  "x-webhook-secret",
  "proxy-authorization",
]);

const MAX_WEBHOOK_LOGS = 200;
const MAX_RUN_HISTORY = 12;
const MAX_PAYLOAD_BYTES = 16 * 1024;

function sanitizeHeaders(headers: Record<string, string | string[] | undefined>): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [rawKey, rawVal] of Object.entries(headers)) {
    const key = rawKey.toLowerCase();
    if (rawVal === undefined) continue;
    if (REDACTED_HEADER_KEYS.has(key) || key.includes("secret") || key.includes("token")) {
      out[key] = "[REDACTED]";
      continue;
    }
    const str = Array.isArray(rawVal) ? rawVal.join(", ") : String(rawVal);
    out[key] = str.length > 200 ? `${str.slice(0, 200)}…` : str;
  }
  return out;
}

function truncatePayload(payload: unknown): unknown {
  if (payload === null || payload === undefined) return null;
  try {
    const serialized = JSON.stringify(payload);
    if (serialized.length <= MAX_PAYLOAD_BYTES) return payload;
    return {
      _truncated: true,
      originalBytes: serialized.length,
      preview: `${serialized.slice(0, 2000)}…`,
    };
  } catch {
    return { _unserializable: true };
  }
}

export function verifyWebhookSignature(rawBody: string, signatureHeader: string | undefined, secret: string): boolean | null {
  if (!secret) return null;
  if (!signatureHeader || !signatureHeader.trim()) return false;
  const cleaned = signatureHeader.trim().replace(/^sha256=/i, "");
  const expected = crypto.createHmac("sha256", secret).update(rawBody, "utf8").digest("hex");
  try {
    const a = Buffer.from(cleaned, "hex");
    const b = Buffer.from(expected, "hex");
    if (a.length !== b.length || a.length === 0) return false;
    return crypto.timingSafeEqual(a, b);
  } catch {
    return false;
  }
}

export class OpsMonitor {
  private readonly startedAt = new Date().toISOString();
  private readonly startedMs = Date.now();
  private readonly tasks = new Map<string, SyncTaskState>();
  private readonly taskDefs = new Map<string, InternalTaskDef>();
  private webhookLogs: WebhookLogEntry[] = [];
  private webhookFile: string;
  private schedulerTimer: ReturnType<typeof setInterval> | null = null;
  private lastGhlCheckAt: string | null = null;
  private lastGhlLatencyMs = 0;
  private lastGhlError: string | null = null;

  constructor(private readonly dataDir: string) {
    this.webhookFile = path.join(this.dataDir, "webhook_logs.json");
    this.loadWebhookLogs();
  }

  private loadWebhookLogs() {
    try {
      if (fs.existsSync(this.webhookFile)) {
        const parsed = JSON.parse(fs.readFileSync(this.webhookFile, "utf8")) as unknown;
        if (Array.isArray(parsed)) {
          this.webhookLogs = parsed.slice(0, MAX_WEBHOOK_LOGS) as WebhookLogEntry[];
        }
      }
    } catch {
      this.webhookLogs = [];
    }
  }

  private saveWebhookLogs() {
    try {
      fs.mkdirSync(this.dataDir, { recursive: true });
      fs.writeFileSync(this.webhookFile, JSON.stringify(this.webhookLogs.slice(0, MAX_WEBHOOK_LOGS), null, 2), "utf8");
    } catch {
      // ignore read-only or ephemeral FS errors
    }
  }

  registerTask(def: InternalTaskDef) {
    this.taskDefs.set(def.id, def);
    const nextRun = def.enabled ? new Date(Date.now() + def.intervalMs).toISOString() : null;
    this.tasks.set(def.id, {
      id: def.id,
      name: def.name,
      category: def.category,
      description: def.description,
      scheduleLabel: def.scheduleLabel,
      intervalMs: def.intervalMs,
      enabled: def.enabled,
      status: "IDLE",
      lastRunAt: null,
      nextRunAt: nextRun,
      lastDurationMs: 0,
      lastSummary: "Not yet executed",
      lastError: null,
      runCount: 0,
      successCount: 0,
      failureCount: 0,
      recentRuns: [],
    });
  }

  recordGhlMetric(latencyMs: number, error: string | null = null) {
    this.lastGhlCheckAt = new Date().toISOString();
    this.lastGhlLatencyMs = Math.max(0, Math.round(latencyMs));
    this.lastGhlError = error;
  }

  async runTask(id: string, trigger: "startup" | "schedule" | "manual" = "manual"): Promise<SyncTaskState | null> {
    const def = this.taskDefs.get(id);
    const state = this.tasks.get(id);
    if (!def || !state) return null;
    if (state.status === "RUNNING") return state;

    const startMs = Date.now();
    const startedAt = new Date(startMs).toISOString();
    state.status = "RUNNING";

    try {
      const result = await def.handler();
      const finishedMs = Date.now();
      const durationMs = Math.max(1, finishedMs - startMs);
      const finishedAt = new Date(finishedMs).toISOString();
      const runStatus = result.status === "WARNING" ? "WARNING" : "SUCCESS";

      state.status = runStatus;
      state.lastRunAt = finishedAt;
      state.nextRunAt = state.enabled ? new Date(finishedMs + state.intervalMs).toISOString() : null;
      state.lastDurationMs = durationMs;
      state.lastSummary = result.summary;
      state.lastError = null;
      state.runCount++;
      state.successCount++;

      state.recentRuns.unshift({
        id: `run-${crypto.randomBytes(4).toString("hex")}`,
        startedAt,
        finishedAt,
        durationMs,
        status: runStatus,
        summary: result.summary,
        trigger,
        itemsProcessed: result.itemsProcessed ?? 0,
      });
      if (state.recentRuns.length > MAX_RUN_HISTORY) {
        state.recentRuns = state.recentRuns.slice(0, MAX_RUN_HISTORY);
      }
    } catch (err) {
      const finishedMs = Date.now();
      const durationMs = Math.max(1, finishedMs - startMs);
      const finishedAt = new Date(finishedMs).toISOString();
      const msg = err instanceof Error ? err.message : String(err);

      state.status = "FAILED";
      state.lastRunAt = finishedAt;
      state.nextRunAt = state.enabled ? new Date(finishedMs + state.intervalMs).toISOString() : null;
      state.lastDurationMs = durationMs;
      state.lastSummary = `Failed: ${msg.slice(0, 140)}`;
      state.lastError = msg;
      state.runCount++;
      state.failureCount++;

      state.recentRuns.unshift({
        id: `run-${crypto.randomBytes(4).toString("hex")}`,
        startedAt,
        finishedAt,
        durationMs,
        status: "FAILED",
        summary: state.lastSummary,
        trigger,
        itemsProcessed: 0,
        error: msg,
      });
      if (state.recentRuns.length > MAX_RUN_HISTORY) {
        state.recentRuns = state.recentRuns.slice(0, MAX_RUN_HISTORY);
      }
    }

    return this.cloneTask(state);
  }

  async runAllTasks(trigger: "startup" | "schedule" | "manual" = "manual"): Promise<SyncTaskState[]> {
    const ids = Array.from(this.taskDefs.keys());
    const results: SyncTaskState[] = [];
    for (const id of ids) {
      const res = await this.runTask(id, trigger);
      if (res) results.push(res);
    }
    return results;
  }

  setTaskEnabled(id: string, enabled: boolean): SyncTaskState | null {
    const state = this.tasks.get(id);
    if (!state) return null;
    state.enabled = Boolean(enabled);
    state.nextRunAt = state.enabled ? new Date(Date.now() + state.intervalMs).toISOString() : null;
    return this.cloneTask(state);
  }

  startScheduler() {
    if (this.schedulerTimer) return;
    // Check every 30s if any enabled task is due
    this.schedulerTimer = setInterval(() => {
      const now = Date.now();
      for (const state of this.tasks.values()) {
        if (!state.enabled || state.status === "RUNNING") continue;
        if (!state.nextRunAt) continue;
        const due = new Date(state.nextRunAt).getTime();
        if (now >= due) {
          void this.runTask(state.id, "schedule");
        }
      }
    }, 30_000);
    if (typeof this.schedulerTimer.unref === "function") {
      this.schedulerTimer.unref();
    }
  }

  private cloneTask(t: SyncTaskState): SyncTaskState {
    return { ...t, recentRuns: t.recentRuns.map((r) => ({ ...r })) };
  }

  listTasks(): SyncTaskState[] {
    return Array.from(this.tasks.values()).map((t) => this.cloneTask(t));
  }

  recordWebhook(input: {
    source: string;
    eventType: string;
    method: string;
    path: string;
    status: WebhookStatus;
    httpCode: number;
    durationMs: number;
    signatureValid: boolean | null;
    summary: string;
    headers: Record<string, string | string[] | undefined>;
    payload: unknown;
    clientIp: string;
    error?: string;
    isTest?: boolean;
  }): WebhookLogEntry {
    const entry: WebhookLogEntry = {
      id: `wh-${Date.now()}-${crypto.randomBytes(3).toString("hex")}`,
      receivedAt: new Date().toISOString(),
      source: input.source.slice(0, 64),
      eventType: input.eventType.slice(0, 96),
      method: input.method.slice(0, 12).toUpperCase(),
      path: input.path.slice(0, 160),
      status: input.status,
      httpCode: input.httpCode,
      durationMs: Math.max(1, Math.round(input.durationMs)),
      signatureValid: input.signatureValid,
      summary: input.summary.slice(0, 260),
      headers: sanitizeHeaders(input.headers),
      payload: truncatePayload(input.payload),
      clientIp: input.clientIp || "unknown",
      replayCount: 0,
      lastReplayedAt: null,
      error: input.error,
      isTest: Boolean(input.isTest),
    };
    this.webhookLogs.unshift(entry);
    if (this.webhookLogs.length > MAX_WEBHOOK_LOGS) {
      this.webhookLogs = this.webhookLogs.slice(0, MAX_WEBHOOK_LOGS);
    }
    this.saveWebhookLogs();
    return entry;
  }

  listWebhooks(filter?: { source?: string; status?: string; q?: string; limit?: number }): WebhookLogEntry[] {
    const src = (filter?.source ?? "").trim().toLowerCase();
    const st = (filter?.status ?? "").trim().toUpperCase();
    const q = (filter?.q ?? "").trim().toLowerCase();
    const limit = Math.min(200, Math.max(1, Number(filter?.limit) || 100));

    return this.webhookLogs
      .filter((w) => {
        if (src && src !== "all" && w.source.toLowerCase() !== src) return false;
        if (st && st !== "ALL" && w.status !== st) return false;
        if (q) {
          const hay = `${w.id} ${w.source} ${w.eventType} ${w.summary} ${w.error ?? ""} ${JSON.stringify(w.payload ?? "")}`.toLowerCase();
          if (!hay.includes(q)) return false;
        }
        return true;
      })
      .slice(0, limit);
  }

  getWebhook(id: string): WebhookLogEntry | undefined {
    return this.webhookLogs.find((w) => w.id === id);
  }

  markWebhookReplayed(id: string, ok: boolean, summary: string, error?: string): WebhookLogEntry | null {
    const entry = this.webhookLogs.find((w) => w.id === id);
    if (!entry) return null;
    entry.replayCount = (entry.replayCount || 0) + 1;
    entry.lastReplayedAt = new Date().toISOString();
    entry.status = ok ? "PROCESSED" : "FAILED";
    entry.httpCode = ok ? 200 : 500;
    entry.summary = summary.slice(0, 260);
    entry.error = error;
    this.saveWebhookLogs();
    return entry;
  }

  clearWebhooks(): number {
    const count = this.webhookLogs.length;
    this.webhookLogs = [];
    this.saveWebhookLogs();
    return count;
  }

  webhookStats() {
    const total = this.webhookLogs.length;
    const processed = this.webhookLogs.filter((w) => w.status === "PROCESSED").length;
    const failed = this.webhookLogs.filter((w) => w.status === "FAILED").length;
    const ignored = this.webhookLogs.filter((w) => w.status === "IGNORED").length;
    const received = this.webhookLogs.filter((w) => w.status === "RECEIVED").length;
    const bySource: Record<string, number> = {};
    for (const w of this.webhookLogs) {
      bySource[w.source] = (bySource[w.source] || 0) + 1;
    }
    const avgLatencyMs = total
      ? Math.round(this.webhookLogs.reduce((s, w) => s + (w.durationMs || 0), 0) / total)
      : 0;
    return { total, processed, failed, ignored, received, avgLatencyMs, bySource };
  }

  runtimeSnapshot() {
    const mem = process.memoryUsage();
    const uptimeSec = Math.floor((Date.now() - this.startedMs) / 1000);
    return {
      startedAt: this.startedAt,
      uptimeSec,
      nodeVersion: process.version,
      platform: os.platform(),
      arch: os.arch(),
      memoryRssMb: Math.round((mem.rss / 1024 / 1024) * 10) / 10,
      memoryHeapUsedMb: Math.round((mem.heapUsed / 1024 / 1024) * 10) / 10,
      memoryHeapTotalMb: Math.round((mem.heapTotal / 1024 / 1024) * 10) / 10,
      loadAvg1m: Math.round((os.loadavg()[0] || 0) * 100) / 100,
      lastGhlCheckAt: this.lastGhlCheckAt,
      lastGhlLatencyMs: this.lastGhlLatencyMs,
      lastGhlError: this.lastGhlError,
    };
  }
}
