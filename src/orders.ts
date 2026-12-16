import fs from "node:fs";
import path from "node:path";
import { orDefault } from "./config.js";
import type { SupabaseClient } from "./supabase.js";

export const StNew = "NEW";
export const StQueued = "QUEUED";
export const StInProgress = "IN_PROGRESS";
export const StReview = "REVIEW";
export const StDelivered = "DELIVERED";
export const StCompleted = "COMPLETED";
export const StCancelled = "CANCELLED";

export const StageOrder = [StNew, StQueued, StInProgress, StReview, StDelivered, StCompleted];

export const StageLabels: Record<string, string> = {
  [StNew]: "Request Received",
  [StQueued]: "In Production Queue",
  [StInProgress]: "Specialist Working On It",
  [StReview]: "QA & Final Review",
  [StDelivered]: "Delivered",
  [StCompleted]: "Confirmed / Closed",
  [StCancelled]: "Cancelled",
};

export const SLAHours: Record<string, number> = {
  LOW: 96,
  MEDIUM: 48,
  HIGH: 24,
  URGENT: 6,
};

export interface OrderItem {
  name: string;
  qty: number;
  unitPrice: number;
  description?: string;
}

export interface TimelineEvent {
  id: number;
  at: string;
  status: string;
  title: string;
  message: string;
  actor: string;
  internal: boolean;
  internalData?: Record<string, unknown>;
}

export interface Order {
  id: string;
  ref: string;
  clientName: string;
  clientEmail: string;
  clientCompany?: string;
  locationId?: string;
  serviceType: string;
  priority: string;
  budget: number;
  currency: string;
  items: OrderItem[];
  requirements: string;
  attachments?: string[];
  status: string;
  assignee?: string;
  deliverableCampaignId?: string;
  deliveryNote?: string;
  deliveredAt?: string;
  createdAt: string;
  updatedAt: string;
  slaHours: number;
  timeline: TimelineEvent[];
  revisionCount: number;
  rating?: number;
  feedback?: string;
  paymentMethod?: string;
  paymentStatus?: string;
  transactionId?: string;
  senderPhone?: string;
  amountBdt?: number;
}

export interface ServiceDef {
  key: string;
  name: string;
  description: string;
  basePrice: number;
  unit: string;
  defaultSlaHours: number;
  autoReply: string;
}

export function defaultCatalog(): ServiceDef[] {
  return [
    {
      key: "google_campaign",
      name: "Google Ads Campaign Build",
      description: "Done-for-you search campaign: keyword research, ad copy, extensions, conversion tracking via GHL.",
      basePrice: 397,
      unit: "campaign",
      defaultSlaHours: 48,
      autoReply: "Your Google Ads build request is confirmed! Our media team has already slotted it into the production pipeline.",
    },
    {
      key: "meta_campaign",
      name: "Meta (FB/IG) Campaign Build",
      description: "Lead-gen or retargeting campaign on Facebook & Instagram with creatives brief and audience stack.",
      basePrice: 347,
      unit: "campaign",
      defaultSlaHours: 48,
      autoReply: "Meta campaign order received — our specialists are assigned automatically and QA begins before delivery.",
    },
    {
      key: "tiktok_campaign",
      name: "TikTok Ads Campaign",
      description: "Short-form video ad campaign with hook-first creative angles and Spark Ads setup.",
      basePrice: 297,
      unit: "campaign",
      defaultSlaHours: 48,
      autoReply: "TikTok ads order locked in! Expect scroll-stopping creatives within your chosen delivery window.",
    },
    {
      key: "ad_creatives",
      name: "Ad Creative Pack",
      description: "Set of high-converting static + video ad creatives tailored to your offer.",
      basePrice: 197,
      unit: "pack",
      defaultSlaHours: 72,
      autoReply: "Creative pack ordered — the design pipeline picked it up instantly.",
    },
    {
      key: "audit_report",
      name: "Ads Audit + Strategy Report",
      description: "Deep-dive audit of your ad accounts with a 90-day scaling roadmap.",
      basePrice: 147,
      unit: "report",
      defaultSlaHours: 48,
      autoReply: "Audit started. Our analysts pull your account data automatically and the report lands in your portal.",
    },
    {
      key: "ghl_tracking",
      name: "GHL Tracking & Attribution Setup",
      description: "Pixel, CAPI, snapshot attribution and pipeline value tracking wired end-to-end.",
      basePrice: 247,
      unit: "setup",
      defaultSlaHours: 24,
      autoReply: "Tracking setup queued — we'll wire pixels, snapshots and pipelines so every dollar is attributed.",
    },
    {
      key: "monthly_manage",
      name: "Monthly Campaign Management",
      description: "Ongoing optimization, bid management, negative keywords, weekly reporting.",
      basePrice: 497,
      unit: "month",
      defaultSlaHours: 24,
      autoReply: "Management plan activated. Your campaigns now have a dedicated specialist watching performance 24/7.",
    },
    {
      key: "custom",
      name: "Custom Ad Request",
      description: "Something else? Describe it and we'll scope, price and deliver it.",
      basePrice: 0,
      unit: "project",
      defaultSlaHours: 48,
      autoReply: "Custom request received! A strategist will review the scope immediately and keep you posted here.",
    },
  ];
}

export function catalogFind(cat: ServiceDef[], key: string): ServiceDef | undefined {
  return cat.find((s) => s.key === key);
}

export interface NewOrderReq {
  clientName?: string;
  clientEmail?: string;
  clientCompany?: string;
  locationId?: string;
  serviceType?: string;
  priority?: string;
  quantity?: number;
  budget?: number;
  currency?: string;
  requirements?: string;
  attachments?: string[];
  items?: OrderItem[];
  paymentMethod?: string;
  transactionId?: string;
  senderPhone?: string;
  amountBdt?: number;
}

export interface ListFilter {
  status?: string;
  clientEmail?: string;
  locationId?: string;
  search?: string;
}

export interface StoreStats {
  total: number;
  byStatus: Record<string, number>;
  open: number;
  overdue: number;
  delivered: number;
  revenue: number;
  avgRating: number;
}

export function publicView(o: Order): Order {
  return {
    ...o,
    assignee: "",
    timeline: (o.timeline ?? []).filter((ev) => !ev.internal),
  };
}

function orderSubtotal(o: Order): number {
  return (o.items ?? []).reduce((s, i) => s + (i.qty || 0) * (i.unitPrice || 0), 0);
}

function isOrderOverdue(o: Order): boolean {
  if (o.status === StDelivered || o.status === StCompleted || o.status === StCancelled) return false;
  const due = new Date(o.createdAt).getTime() + (o.slaHours || 48) * 3600 * 1000;
  return Date.now() > due;
}

function genID(): string {
  const alphabet = "0123456789abcdefghijklmnopqrstuvwxyz";
  let out = "";
  for (let i = 0; i < 20; i++) {
    out += alphabet[Math.floor(Math.random() * alphabet.length)];
  }
  return out;
}

function genRef(): string {
  const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789";
  let out = "FAD-";
  for (let i = 0; i < 5; i++) {
    out += chars[Math.floor(Math.random() * chars.length)];
  }
  return out;
}

function nextEventID(existing: TimelineEvent[]): number {
  let max = Date.now() * 16;
  for (const e of existing) {
    if (e.id >= max) max = e.id + 1;
  }
  return max;
}

function intakeChecklist(svc: ServiceDef, o: Order): string {
  const prefix = "MANUAL STEPS FOR AGENCY (hidden from client): ";
  switch (svc.key) {
    case "google_campaign":
    case "meta_campaign":
    case "tiktok_campaign":
      return `${prefix}1) Open GHL Ads Manager for sub-account ${orDefault(o.locationId, "(pick client)")}; 2) Build campaign + ad groups + creatives; 3) Set budget $${Number(o.budget || 0).toFixed(2)}/day-equiv; 4) Wire tracking; 5) Link campaign ID when delivering.`;
    case "ad_creatives":
      return `${prefix}1) Design pack per requirements; 2) Export PNG/MP4; 3) Upload to client drive; 4) Paste link in delivery note.`;
    case "audit_report":
      return `${prefix}1) Pull account metrics from dashboard; 2) Write audit doc; 3) Deliver PDF via note link.`;
    case "ghl_tracking":
      return `${prefix}1) Install pixel/CAPI in client site; 2) Create attribution snapshot in GHL; 3) Verify pipeline values flow; 4) Screenshot proof in delivery note.`;
    case "monthly_manage":
      return `${prefix}1) Add client to optimization calendar; 2) First-pass bid/negative work; 3) Schedule weekly reports.`;
    default:
      return `${prefix}1) Scope request against requirements; 2) Execute manually; 3) Deliver with note.`;
  }
}

function defaultStageMessage(to: string, o: Order): string {
  switch (to) {
    case StQueued:
      return "Your request has been automatically routed to the next available specialist slot.";
    case StInProgress:
      return "A media specialist is now actively building your request.";
    case StReview:
      return "Work complete — running quality checks before delivery.";
    case StDelivered:
      return "Delivered! Check the details below. Reply here if any tweaks are needed.";
    case StCompleted:
      return "Order closed. Thanks for confirming — reviews welcome ⭐";
    case StCancelled:
      return "This order was cancelled.";
    default:
      return o.status;
  }
}

export class OrderStore {
  private filePath: string;
  private orders = new Map<string, Order>();
  private seq = 0;
  private catalogList: ServiceDef[] = defaultCatalog();
  sb: SupabaseClient | null = null;

  constructor(dir: string, sb?: SupabaseClient | null) {
    try {
      fs.mkdirSync(dir, { recursive: true });
    } catch {
      // ignore on read-only fs
    }
    this.filePath = path.join(dir, "orders.json");
    if (sb && sb.isConfigured()) {
      this.sb = sb;
    }

    try {
      if (fs.existsSync(this.filePath)) {
        const raw = fs.readFileSync(this.filePath, "utf8");
        const dump = JSON.parse(raw) as { seq?: number; orders?: Record<string, Order> };
        if (dump && dump.orders) {
          this.seq = dump.seq ?? 0;
          for (const [id, o] of Object.entries(dump.orders)) {
            this.orders.set(id, o);
          }
        }
      }
    } catch {
      // ignore load errors
    }
  }

  async syncFromSupabase(): Promise<void> {
    if (!this.sb || !this.sb.isConfigured()) return;
    try {
      const remote = await this.sb.loadOrders();
      for (const [id, ro] of Object.entries(remote)) {
        const existing = this.orders.get(id);
        if (!existing || new Date(ro.updatedAt).getTime() > new Date(existing.updatedAt).getTime()) {
          this.orders.set(id, ro);
        }
      }
    } catch {
      // ignore
    }
  }

  private syncOrderSupabase(o: Order) {
    if (this.sb && this.sb.isConfigured() && o) {
      const copy: Order = JSON.parse(JSON.stringify(o));
      void this.sb.saveOrder(copy).catch(() => {});
    }
  }

  private saveLocked() {
    this.seq++;
    const ordersObj: Record<string, Order> = {};
    for (const [k, v] of this.orders.entries()) {
      ordersObj[k] = v;
    }
    const data = JSON.stringify({ seq: this.seq, orders: ordersObj }, null, " ");
    try {
      const tmp = `${this.filePath}.tmp`;
      fs.writeFileSync(tmp, data, "utf8");
      fs.renameSync(tmp, this.filePath);
    } catch {
      // ignore write errors on ephemeral fs
    }
  }

  private addEvent(
    o: Order,
    status: string,
    title: string,
    message: string,
    actor: string,
    internal: boolean,
    internalData?: Record<string, unknown>
  ) {
    o.timeline.push({
      id: nextEventID(o.timeline),
      at: new Date().toISOString(),
      status,
      title,
      message,
      actor,
      internal,
      internalData,
    });
  }

  catalog(): ServiceDef[] {
    return this.catalogList;
  }

  create(inReq: NewOrderReq): { order: Order; autoReply: string } {
    const clientName = (inReq.clientName ?? "").trim();
    if (!clientName) throw new Error("client name is required");
    const serviceType = (inReq.serviceType ?? "").trim();
    if (!serviceType) throw new Error("service type is required");
    const svc = catalogFind(this.catalogList, serviceType);
    if (!svc) throw new Error(`unknown service type "${serviceType}"`);

    const prio = (inReq.priority ?? "").trim().toUpperCase() || "MEDIUM";
    if (!(prio in SLAHours)) throw new Error("invalid priority");

    let items = inReq.items && inReq.items.length > 0 ? inReq.items.map((it) => ({ ...it })) : [];
    if (items.length === 0) {
      const qty = inReq.quantity && inReq.quantity > 0 ? inReq.quantity : 1;
      let unit = svc.basePrice;
      if (svc.key === "custom" && (inReq.budget ?? 0) > 0) {
        unit = Number(inReq.budget);
      }
      items = [{ name: svc.name, qty, unitPrice: unit, description: inReq.requirements ?? "" }];
    }
    for (const it of items) {
      if (!it.qty || it.qty <= 0) it.qty = 1;
    }

    const now = new Date().toISOString();
    const payMethod = inReq.paymentMethod || "bangla_qr";
    const trxId = (inReq.transactionId ?? "").trim();
    const payStatus = trxId ? "PENDING_VERIFICATION" : "UNPAID";

    const o: Order = {
      id: genID(),
      ref: genRef(),
      clientName,
      clientEmail: (inReq.clientEmail ?? "").trim(),
      clientCompany: (inReq.clientCompany ?? "").trim() || undefined,
      locationId: inReq.locationId || undefined,
      serviceType: svc.key,
      priority: prio,
      budget: Number(inReq.budget || 0),
      currency: orDefault(inReq.currency, "USD"),
      items,
      requirements: inReq.requirements ?? "",
      attachments: inReq.attachments,
      status: StNew,
      createdAt: now,
      updatedAt: now,
      slaHours: SLAHours[prio],
      timeline: [],
      revisionCount: 0,
      paymentMethod: payMethod,
      paymentStatus: payStatus,
      transactionId: trxId || undefined,
      senderPhone: (inReq.senderPhone ?? "").trim() || undefined,
      amountBdt: Number(inReq.amountBdt || 0) || undefined,
    };

    this.orders.set(o.id, o);
    this.addEvent(o, StNew, "Order placed", `Client submitted ${svc.name} via the portal.`, "client", false);
    if (o.transactionId) {
      this.addEvent(
        o,
        StNew,
        "Payment submitted via Bangla QR",
        `Client submitted Transaction ID: ${o.transactionId} (Sender: ${o.senderPhone ?? ""}, ৳${Number(o.amountBdt || 0).toFixed(2)} BDT). Awaiting agency verification.`,
        "client",
        false
      );
    }
    this.addEvent(o, StNew, "Ops intake checklist", intakeChecklist(svc, o), "system", true);
    this.saveLocked();
    this.syncOrderSupabase(o);
    return { order: o, autoReply: svc.autoReply };
  }

  list(filter: ListFilter = {}): Order[] {
    const out: Order[] = [];
    for (const o of this.orders.values()) {
      if (filter.status && o.status !== filter.status) continue;
      if (filter.clientEmail) {
        const ce = filter.clientEmail.toLowerCase();
        if (
          o.clientEmail.toLowerCase() !== ce &&
          o.ref.toLowerCase() !== ce &&
          o.id.toLowerCase() !== ce
        ) {
          continue;
        }
      }
      if (filter.locationId && o.locationId !== filter.locationId) continue;
      if (filter.search) {
        const hay = `${o.ref} ${o.clientName} ${o.clientCompany ?? ""} ${o.serviceType} ${o.requirements}`.toLowerCase();
        if (!hay.includes(filter.search.toLowerCase())) continue;
      }
      out.push(o);
    }
    out.sort((a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime());
    return out;
  }

  get(id: string): Order | undefined {
    return this.orders.get(id);
  }

  advance(id: string, toRaw: string, actorMsg: string, data: Record<string, unknown> = {}): Order {
    const to = (toRaw ?? "").toUpperCase();
    const o = this.orders.get(id);
    if (!o) throw new Error("order not found");
    if (o.status === StCompleted || o.status === StCancelled) {
      throw new Error(`order is closed (${o.status})`);
    }
    const valid = [StQueued, StInProgress, StReview, StDelivered, StCompleted, StCancelled].includes(to);
    if (!valid) throw new Error(`invalid target status "${to}"`);

    o.status = to;
    o.updatedAt = new Date().toISOString();

    const label = StageLabels[to] ?? to;
    const clientMsg = actorMsg || defaultStageMessage(to, o);
    const title = to === StDelivered ? "Delivered 🎉" : label;
    this.addEvent(o, to, title, clientMsg, "agency", false, data);

    if (to === StDelivered) {
      o.deliveredAt = new Date().toISOString();
    }
    if (to === StInProgress && !o.assignee) {
      o.assignee = "media-team";
    }
    if (to === StDelivered && !o.deliverableCampaignId && typeof data.campaignId === "string") {
      o.deliverableCampaignId = data.campaignId;
    }
    if (to === StDelivered && typeof data.deliveryNote === "string") {
      o.deliveryNote = data.deliveryNote;
    }
    this.saveLocked();
    this.syncOrderSupabase(o);
    return o;
  }

  cancel(id: string, reason: string): Order {
    const o = this.orders.get(id);
    if (!o) throw new Error("order not found");
    if (o.status === StCompleted) throw new Error("completed orders cannot be cancelled");
    o.status = StCancelled;
    o.updatedAt = new Date().toISOString();
    const msg = reason || "Cancelled by agency.";
    this.addEvent(o, StCancelled, "Cancelled", msg, "agency", false);
    this.saveLocked();
    this.syncOrderSupabase(o);
    return o;
  }

  clientComment(id: string, msg: string): Order {
    const o = this.orders.get(id);
    if (!o) throw new Error("order not found");
    if (!msg || !msg.trim()) throw new Error("empty message");
    o.revisionCount++;
    o.updatedAt = new Date().toISOString();
    this.addEvent(o, o.status, "Client update", msg, "client", false);
    if (o.status === StDelivered) {
      o.status = StInProgress;
      this.addEvent(o, StInProgress, "Rework started", "Tweak request accepted — back into production.", "agency", true);
    }
    this.saveLocked();
    this.syncOrderSupabase(o);
    return o;
  }

  rateAndClose(id: string, rating: number, feedback: string): Order {
    const o = this.orders.get(id);
    if (!o) throw new Error("order not found");
    if (o.status !== StDelivered) throw new Error("only delivered orders can be confirmed");
    const r = rating >= 1 && rating <= 5 ? rating : 5;
    o.rating = r;
    o.feedback = feedback;
    o.status = StCompleted;
    o.updatedAt = new Date().toISOString();
    this.addEvent(o, StCompleted, "Confirmed ⭐", `Client confirmed delivery (${r}/5). ${feedback}`, "client", false);
    this.saveLocked();
    this.syncOrderSupabase(o);
    return o;
  }

  submitPayment(id: string, trxIdRaw: string, senderPhone: string, amountBdt: number): Order {
    const o = this.orders.get(id);
    if (!o) throw new Error("order not found");
    const trxId = (trxIdRaw ?? "").trim();
    if (!trxId) throw new Error("transaction ID cannot be empty");
    o.transactionId = trxId;
    o.senderPhone = (senderPhone ?? "").trim();
    o.paymentMethod = "bangla_qr";
    o.paymentStatus = "PENDING_VERIFICATION";
    if (amountBdt > 0) o.amountBdt = amountBdt;
    o.updatedAt = new Date().toISOString();
    this.addEvent(
      o,
      o.status,
      "Payment submitted via Bangla QR",
      `Client submitted Transaction ID: ${o.transactionId} (Sender: ${o.senderPhone ?? ""}, ৳${Number(o.amountBdt || 0).toFixed(2)} BDT). Awaiting agency verification.`,
      "client",
      false
    );
    this.saveLocked();
    this.syncOrderSupabase(o);
    return o;
  }

  verifyPayment(id: string): Order {
    const o = this.orders.get(id);
    if (!o) throw new Error("order not found");
    o.paymentStatus = "PAID";
    o.updatedAt = new Date().toISOString();
    this.addEvent(
      o,
      o.status,
      "Payment verified ✅",
      `Agency confirmed receipt of payment (TrxID: ${o.transactionId ?? ""}).`,
      "agency",
      false
    );
    this.saveLocked();
    this.syncOrderSupabase(o);
    return o;
  }

  stats(): StoreStats {
    const s: StoreStats = {
      total: 0,
      byStatus: {},
      open: 0,
      overdue: 0,
      delivered: 0,
      revenue: 0,
      avgRating: 0,
    };
    let rated = 0;
    let sum = 0;
    for (const o of this.orders.values()) {
      s.total++;
      s.byStatus[o.status] = (s.byStatus[o.status] ?? 0) + 1;
      if (o.status !== StCompleted && o.status !== StCancelled) {
        s.open++;
        if (isOrderOverdue(o)) s.overdue++;
      }
      if (o.status === StDelivered || o.status === StCompleted) {
        s.delivered++;
        s.revenue += orderSubtotal(o);
      }
      if ((o.rating ?? 0) > 0) {
        sum += o.rating ?? 0;
        rated++;
      }
    }
    if (rated > 0) s.avgRating = sum / rated;
    return s;
  }
}

export function sampleShowcaseOrders(): Order[] {
  const now = Date.now();
  const iso = (offsetMs: number) => new Date(now + offsetMs).toISOString();
  const delivAt = iso(-4 * 3600 * 1000);
  return [
    {
      id: "demo-showcase-1",
      ref: "FAD-8K92P",
      clientName: "Dr. Farhana Rahman",
      clientEmail: "sample@client.demo",
      clientCompany: "Apex Dental Clinics",
      locationId: "loc-demo-1",
      serviceType: "google_campaign",
      priority: "HIGH",
      budget: 2400,
      currency: "USD",
      items: [{ name: "Google Ads Campaign Build", qty: 1, unitPrice: 397 }],
      requirements:
        "High-intent Google Search & PMax campaign for $99 Dental Implant Consultation + Free 3D CT Scan. Target 15km radius with call extensions and instant SMS booking.",
      status: StDelivered,
      deliverableCampaignId: "cmp-1001",
      deliveryNote:
        "Your 'Emergency Dental — Search' campaign is live with 3 high-intent ad groups, 15 RSA headlines, negative keyword shield, and verified conversion tracking (13.8× ROAS).",
      deliveredAt: delivAt,
      createdAt: iso(-26 * 3600 * 1000),
      updatedAt: delivAt,
      slaHours: 24,
      revisionCount: 0,
      paymentMethod: "bangla_qr",
      paymentStatus: "PAID",
      transactionId: "PTH9847261A",
      senderPhone: "01755675963",
      amountBdt: 48434,
      timeline: [
        { id: 1, at: iso(-26 * 3600 * 1000), status: StNew, title: "Order placed", message: "Submitted Google Ads Campaign Build with AI-polished brief.", actor: "client", internal: false },
        { id: 2, at: iso(-25 * 3600 * 1000), status: StNew, title: "Payment verified ✅", message: "Bangla QR / Pathao Pay payment verified via AI Receipt OCR (TrxID: PTH9847261A · ৳48,434 BDT).", actor: "agency", internal: false },
        { id: 3, at: iso(-22 * 3600 * 1000), status: StQueued, title: "In Production Queue", message: "Assigned to Senior Search Architect; keyword & competitor audit completed.", actor: "agency", internal: false },
        { id: 4, at: iso(-14 * 3600 * 1000), status: StInProgress, title: "Specialist Working On It", message: "Built 3 ad groups (High-Intent Search, PMax Local, Remarketing) and configured call/lead extensions.", actor: "agency", internal: false },
        { id: 5, at: iso(-6 * 3600 * 1000), status: StReview, title: "QA & Final Review", message: "Conversion pixel, CAPI event deduplication, and negative keyword list verified.", actor: "agency", internal: false },
        { id: 6, at: delivAt, status: StDelivered, title: "Delivered 🎉", message: "Campaign activated and linked to your live performance dashboard!", actor: "agency", internal: false },
      ],
    },
    {
      id: "demo-showcase-2",
      ref: "FAD-3M71X",
      clientName: "Dr. Farhana Rahman",
      clientEmail: "sample@client.demo",
      clientCompany: "Bella Medi-Spa",
      locationId: "loc-demo-3",
      serviceType: "tiktok_campaign",
      priority: "URGENT",
      budget: 1500,
      currency: "USD",
      items: [{ name: "TikTok Ads Campaign", qty: 1, unitPrice: 297 }],
      requirements: "3 scroll-stopping 15s UGC Reels/TikTok hooks for HydraFacial + 20% VIP Voucher with instant lead form.",
      status: StInProgress,
      createdAt: iso(-3 * 3600 * 1000),
      updatedAt: iso(-45 * 60 * 1000),
      slaHours: 6,
      revisionCount: 0,
      paymentMethod: "bangla_qr",
      paymentStatus: "PAID",
      transactionId: "BKS7419028X",
      senderPhone: "01755675963",
      amountBdt: 36234,
      timeline: [
        { id: 10, at: iso(-3 * 3600 * 1000), status: StNew, title: "Order placed", message: "Submitted Express 6h TikTok UGC Campaign build.", actor: "client", internal: false },
        { id: 11, at: iso(-165 * 60 * 1000), status: StQueued, title: "Payment verified ✅", message: "bKash Bangla QR payment verified (TrxID: BKS7419028X · ৳36,234 BDT).", actor: "agency", internal: false },
        { id: 12, at: iso(-45 * 60 * 1000), status: StInProgress, title: "Specialist Working On It", message: "Generating voiceover hooks and configuring Spark Ads audience targeting stack.", actor: "agency", internal: false },
      ],
    },
  ];
}
