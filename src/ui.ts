import fs from "node:fs";
import path from "node:path";
import type { BrandConfig } from "./config.js";

const TEMPLATE_PATH = path.resolve(process.cwd(), "public", "index.template.html");
let cachedTemplate: string | null = null;

function getTemplate(): string {
  if (cachedTemplate !== null) return cachedTemplate;
  cachedTemplate = fs.readFileSync(TEMPLATE_PATH, "utf-8");
  return cachedTemplate;
}

function escapeHtml(s: string): string {
  return String(s ?? "").replace(/[&<>"']/g, (c) => {
    switch (c) {
      case "&": return "&amp;";
      case "<": return "&lt;";
      case ">": return "&gt;";
      case '"': return "&quot;";
      case "'": return "&#39;";
      default: return c;
    }
  });
}

function sanitizeHex(c: string): string {
  return /^#[0-9a-fA-F]{3,8}$/.test(c) ? c : "#A855F7";
}

function brandJSON(b: BrandConfig): string {
  try {
    return JSON.stringify(b).replace(/<\//g, "<\\/");
  } catch {
    return "{}";
  }
}

export function renderIndexHTML(b: BrandConfig): string {
  const tpl = getTemplate();
  return tpl
    .replaceAll("@@NAME@@", escapeHtml(b.name))
    .replaceAll("@@EMOJI@@", escapeHtml(b.faviconEmoji))
    .replaceAll("@@PRIMARY@@", sanitizeHex(b.primaryColor))
    .replaceAll("@@ACCENT@@", sanitizeHex(b.accentColor))
    .replaceAll("@@SIDEBAR@@", sanitizeHex(b.sidebarBg))
    .replaceAll("@@BG@@", sanitizeHex(b.backgroundColor))
    .replaceAll("@@SURFACE@@", sanitizeHex(b.surfaceColor))
    .replaceAll("@@TEXT@@", sanitizeHex(b.textColor))
    .replaceAll("@@MUTED@@", sanitizeHex(b.mutedColor))
    .replaceAll("@@BRANDJSON@@", brandJSON(b));
}
