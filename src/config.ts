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

const hexColorRx = /^#[0-9a-fA-F]{3,8}$/;
export function sanitizeHex(c: string): string {
  return hexColorRx.test(c) ? c : "#A855F7";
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
