export interface BrandConfig {
  name: string;
  tagline: string;
  owner: string;
  logoText: string;
  faviconEmoji: string;
  primaryColor: string;
  accentColor: string;
  sidebarBg: string;
  backgroundColor: string;
  surfaceColor: string;
  textColor: string;
  mutedColor: string;
  domain: string;
  portalDomain?: string;
  portalDomainStatus?: "unconfigured" | "pending_dns" | "verified";
  portalDomainCheckedAt?: string;
  portalDomainDnsTarget?: string;
  portalSslEnabled?: boolean;
  portalHeadline?: string;
  logoUrl?: string;
  supportEmail: string;
  supportPhone: string;
  websiteUrl: string;
  resaleNote: string;
  aiProvider: string;
  developerCredit: string;
  version: string;
}

export const DefaultBrand: BrandConfig = {
  name: "FreakinADs",
  tagline: "Universal Ads Manager",
  owner: "Hoooplaaa Incorporated",
  logoText: "∞↗",
  faviconEmoji: "🚀",
  primaryColor: "#A855F7",
  accentColor: "#38BDF8",
  sidebarBg: "#101522",
  backgroundColor: "#151B28",
  surfaceColor: "#1D2536",
  textColor: "#F8FAFC",
  mutedColor: "#94A3B8",
  domain: "freakinads.hoooplaaa.space",
  portalDomain: "",
  portalDomainStatus: "unconfigured",
  portalDomainCheckedAt: "",
  portalDomainDnsTarget: "cname.freakinads.hoooplaaa.space",
  portalSslEnabled: true,
  portalHeadline: "Client Campaign & Growth Portal",
  logoUrl: "",
  supportEmail: "hoooplaaaincorporated@gmail.com",
  supportPhone: "+8801778307704",
  websiteUrl: "https://hoooplaaa.space",
  resaleNote: "Digital Sales & Marketing Agency",
  aiProvider: "Hamoodi SyntheTech Intelligence",
  developerCredit: "Copyright & Powered By NotRealEngine, LLC & BhaiSazzaD",
  version: "2.2.0",
};

export interface GHLConfig {
  token: string;
  locationId: string;
  baseUrl: string;
  opsToken: string;
  dataDir: string;
  supabaseUrl: string;
  supabaseKey: string;
  puterToken: string;
}

export const EnvKeys = {
  Token: "GHL_TOKEN",
  Location: "GHL_LOCATION_ID",
  BaseURL: "GHL_BASE_URL",
  OpsToken: "OPS_TOKEN",
  DataDir: "DATA_DIR",
  SupabaseURL: "SUPABASE_URL",
  SupabaseKey: "SUPABASE_KEY",
  PuterToken: "PUTER_AUTH_TOKEN",
  Port: "PORT",
} as const;

export const DefaultBase = "https://services.leadconnectorhq.com";
export const DefaultSupabaseURL = "https://zggbcdhpfyrsuiqmfhzh.supabase.co";
export const DefaultPort = 3000;

export function cleanEnv(key: string, defaultVal = ""): string {
  let val = (process.env[key] ?? "").trim();
  if ((val.startsWith('"') && val.endsWith('"')) || (val.startsWith("'") && val.endsWith("'"))) {
    val = val.slice(1, -1);
  }
  return val === "" ? defaultVal : val;
}

const hexColorRx = /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$/;
export function sanitizeHex(c: string, fallback = "#A855F7"): string {
  const s = String(c ?? "").trim();
  return hexColorRx.test(s) ? s : fallback;
}

const domainRx = /^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$/;
export function sanitizeBrandDomain(raw: string): string {
  let s = String(raw ?? "").trim().toLowerCase();
  if (!s) return "";
  s = s.replace(/^https?:\/\//i, "").split(/[/?#]/)[0].replace(/:\d+$/, "").replace(/\.+$/, "");
  return domainRx.test(s) && s.length <= 253 ? s : "";
}

export function sanitizeWebUrl(raw: string): string {
  const s = String(raw ?? "").trim();
  if (!s) return "";
  try {
    const u = new URL(s);
    if (u.protocol === "https:" || u.protocol === "http:") return u.toString();
  } catch {
    return "";
  }
  return "";
}

export function sanitizeLogoUrl(raw: string): string {
  const s = String(raw ?? "").trim();
  if (!s) return "";
  if (s.startsWith("/api/brand-logo")) return s.slice(0, 128);
  return sanitizeWebUrl(s);
}

const allowedImageMimeMap: Record<string, string> = {
  "image/png": "png",
  "image/jpeg": "jpg",
  "image/webp": "webp",
  "image/gif": "gif",
};

export function validateBrandImageDataUrl(
  dataUrl: string
): { mime: string; ext: string; buffer: Buffer } | null {
  const raw = String(dataUrl ?? "").trim();
  const match = raw.match(/^data:(image\/(?:png|jpeg|webp|gif));base64,([A-Za-z0-9+/=\s]+)$/i);
  if (!match) return null;
  const mime = match[1].toLowerCase();
  const ext = allowedImageMimeMap[mime];
  if (!ext) return null;
  const b64 = match[2].replace(/\s+/g, "");
  const maxBytes = 2 * 1024 * 1024;
  if (b64.length > Math.ceil(maxBytes * 1.4)) return null;
  const buffer = Buffer.from(b64, "base64");
  if (buffer.length === 0 || buffer.length > maxBytes) return null;

  // Verify magic bytes match declared MIME type
  const isPng = buffer.length >= 8 && buffer[0] === 0x89 && buffer[1] === 0x50 && buffer[2] === 0x4e && buffer[3] === 0x47;
  const isJpg = buffer.length >= 3 && buffer[0] === 0xff && buffer[1] === 0xd8 && buffer[2] === 0xff;
  const isGif = buffer.length >= 6 && buffer.subarray(0, 4).toString("ascii") === "GIF8";
  const isWebp =
    buffer.length >= 12 &&
    buffer.subarray(0, 4).toString("ascii") === "RIFF" &&
    buffer.subarray(8, 12).toString("ascii") === "WEBP";

  if (mime === "image/png" && !isPng) return null;
  if (mime === "image/jpeg" && !isJpg) return null;
  if (mime === "image/gif" && !isGif) return null;
  if (mime === "image/webp" && !isWebp) return null;

  return { mime, ext, buffer };
}

export function round2(f: number): number {
  return Math.round(f * 100) / 100;
}

export function maskIfSet(v: string): string {
  if (!v) return "";
  if (v.length <= 6) return "*".repeat(v.length);
  return `${v.slice(0, 4)}…${v.slice(-2)}`;
}

export function orDefault(v: string | undefined | null, d: string): string {
  if (!v || v.trim() === "") return d;
  return v;
}

export function escapeHtml(str: string): string {
  return String(str ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}
