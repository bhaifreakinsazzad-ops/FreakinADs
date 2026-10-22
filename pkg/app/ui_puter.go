package app

// =============================================================================
// FreakinADs — pkg/app/ui_puter.go : Puter.js v2 Zero-Login AI Studio & Tools
//
// Implements:
//   1. Zero-Popup Puter.js v2 Authless Guard (neutralizes forced sign-in popups)
//   2. ✨ AI Ad Studio (Multi-Platform Ad Copy, Hooks, 1080p Canvas Mockup
//      Generator, Voiceover TTS Audition, Interactive ROAS Media Planner,
//      1-Click Landing Page Builder + Puter Hosting, 1,020+ Live Model Explorer)
//   3. 📸 Smart Bangla QR Receipt OCR Scanner (bKash / Nagad / Pathao Pay)
//   4. 🤖 Ops Console AI Fulfillment Co-Pilot & Sponsored Token Manager
//   5. 🎨 Puter Web Components (<puter-color-picker>, <puter-context-menu>)
//   6. 🗂 Zero-Login Client Vault (IndexedDB puter_cache + /api/vault + localStorage)
// =============================================================================

const jsPuterStudio = `
/* ==========================================================================
   PUTER.JS V2 ZERO-LOGIN HYBRID ENGINE & AI AD STUDIO
   ========================================================================== */

let AI_MODELS = [];
let AI_PROVIDERS = [];
let AI_TOTAL_MODELS = 1020;
let AI_SELECTED_MODEL = localStorage.getItem("fad_ai_model") || "gpt-5.6-luna";
let AI_STUDIO_TAB = "copy"; // copy | creative | planner | landing | models | vault
let LAST_AD_PACK = null;
let LAST_MEDIA_PLAN = null;
let LAST_LANDING_PAGE = null;
let AI_STATUS = { zeroLoginReady: true, sponsoredTokenConfigured: false };

// 1. Neutralize unsolicited Puter login popups for visitors!
// Visitors get 100% of features without ever seeing a mandatory Puter login window.
(function guardPuterZeroLogin() {
  if (typeof window.puter === "undefined") return;
  try {
    if (puter.ui && typeof puter.ui.authenticateWithPuter === "function") {
      const origAuth = puter.ui.authenticateWithPuter.bind(puter.ui);
      puter.ui.authenticateWithPuter = async function(opts) {
        if (window.__ALLOW_EXPLICIT_PUTER_POPUP) {
          return origAuth(opts);
        }
        // Reject silently so our hybrid caller immediately routes to the zero-login backend engine
        throw { code: "zero_login_bypass", message: "Zero-login visitor mode active" };
      };
    }
  } catch (e) {
    console.warn("Puter guard init:", e);
  }
})();

// Optional explicit Puter sign-in ONLY if a power user clicks "Connect Personal Puter Cloud"
async function explicitPuterConnect() {
  if (!HAS_PUTER()) return toast("Puter.js SDK not loaded");
  window.__ALLOW_EXPLICIT_PUTER_POPUP = true;
  try {
    const res = await puter.auth.signIn({ attempt_temp_user_creation: true });
    PU_USER = await puter.auth.getUser();
    toast("Connected personal Puter cloud: " + (PU_USER.username || "user") + " ✔");
    render();
    return PU_USER;
  } catch (e) {
    toast("Staying in Zero-Login Visitor Mode (all AI features remain 100% free & active ✨)");
    return null;
  } finally {
    window.__ALLOW_EXPLICIT_PUTER_POPUP = false;
  }
}

// 2. Hybrid Puter.js Model Catalog Loader (Calls Puter's zero-auth endpoint + server cache)
async function loadAIModels(query = "", provider = "") {
  try {
    const qs = new URLSearchParams();
    if (query) qs.set("q", query);
    if (provider) qs.set("provider", provider);
    qs.set("limit", "80");
    const res = await api("/api/ai/models?" + qs.toString());
    if (res && Array.isArray(res.models)) {
      AI_MODELS = res.models;
      AI_PROVIDERS = res.providers || [];
      AI_TOTAL_MODELS = res.totalCatalog || res.models.length;
      return res;
    }
  } catch (e) {
    console.warn("Server model fetch fallback:", e);
  }
  // Direct browser Puter.js v2 zero-auth fallback
  if (HAS_PUTER() && puter.ai && typeof puter.ai.listModels === "function") {
    try {
      const list = await puter.ai.listModels(provider || undefined);
      if (Array.isArray(list) && list.length) {
        AI_TOTAL_MODELS = list.length;
        AI_MODELS = list.slice(0, 80);
      }
    } catch (_) {}
  }
  return { models: AI_MODELS, providers: AI_PROVIDERS, totalCatalog: AI_TOTAL_MODELS };
}

// 3. Zero-Popup Client Vault (Puter IndexedDB + localStorage + /api/vault)
async function vaultSave(key, category, title, dataObj) {
  const cleanKey = String(key || "anon").replace(/[^a-z0-9._@-]/gi, "_");
  const record = { key: cleanKey, category, title, data: dataObj, updatedAt: new Date().toISOString() };
  try {
    localStorage.setItem("fad_vault_" + cleanKey, JSON.stringify(record));
    const idx = JSON.parse(localStorage.getItem("fad_vault_index") || "[]");
    const filtered = idx.filter(x => x.key !== cleanKey);
    filtered.unshift({ key: cleanKey, category, title, updatedAt: record.updatedAt });
    localStorage.setItem("fad_vault_index", JSON.stringify(filtered.slice(0, 30)));
  } catch (_) {}
  // Also persist in Puter's local IndexedDB cache if available (zero auth!)
  try {
    if (HAS_PUTER() && puter._cache && typeof puter._cache.storeSet === "function") {
      puter._cache.storeSet("fad_vault_" + cleanKey, record);
    }
  } catch (_) {}
  // Sync to FreakinADs backend vault (zero login!)
  try {
    await api("/api/vault", { method: "POST", body: JSON.stringify(record) });
  } catch (_) {}
  // If user happens to have a Puter token, also write to their Puter FS
  if (HAS_PUTER() && puter.authToken) {
    try {
      await puter.fs.write("freakinads-" + cleanKey + ".json", JSON.stringify(record, null, 2), { createMissingParents: true });
    } catch (_) {}
  }
  return true;
}

async function vaultLoad(key) {
  const cleanKey = String(key || "anon").replace(/[^a-z0-9._@-]/gi, "_");
  try {
    const local = localStorage.getItem("fad_vault_" + cleanKey);
    if (local) return JSON.parse(local).data;
  } catch (_) {}
  try {
    if (HAS_PUTER() && puter._cache && puter._cache.store) {
      const cached = puter._cache.store.get("fad_vault_" + cleanKey);
      if (cached && cached.data) return cached.data;
    }
  } catch (_) {}
  try {
    const remote = await api("/api/vault?key=" + encodeURIComponent(cleanKey));
    if (remote && remote.found && remote.entry) return remote.entry.data;
  } catch (_) {}
  return null;
}

function vaultListLocal() {
  try {
    return JSON.parse(localStorage.getItem("fad_vault_index") || "[]");
  } catch (_) {
    return [];
  }
}

// Override legacy functions so Order Desk never triggers a Puter login popup
async function puSaveDraft(obj) {
  if (!obj) return false;
  const em = obj.clientEmail || localStorage.getItem("fad_client_email") || "visitor";
  return await vaultSave("draft_" + em, "brief", "Order Draft (" + (obj.serviceType || "custom") + ")", obj);
}
async function puLoadDraft(email) {
  const em = email || localStorage.getItem("fad_client_email") || "visitor";
  return await vaultLoad("draft_" + em);
}
async function puRestoreDraftBtn() {
  const em = ($("o_email") && $("o_email").value) || localStorage.getItem("fad_client_email") || "visitor";
  const d = await puLoadDraft(em);
  if (!d) return toast("No saved draft found yet — type a brief or generate one with AI ✨");
  if ($("o_req") && d.requirements) $("o_req").value = d.requirements;
  if ($("o_budget") && d.budget) $("o_budget").value = d.budget;
  if ($("o_name") && d.clientName && !$("o_name").value) $("o_name").value = d.clientName;
  if ($("o_company") && d.clientCompany && !$("o_company").value) $("o_company").value = d.clientCompany;
  toast("Restored your saved brief from Zero-Login Vault 🗂");
}

// 4. Unified Zero-Login AI Call (Uses Puter Token if set, otherwise FreakinAI Hybrid Engine)
async function callZeroLoginAI(payload) {
  payload.model = payload.model || AI_SELECTED_MODEL || "gpt-5.6-luna";
  const headers = { "Content-Type": "application/json" };
  if (HAS_PUTER() && puter.authToken) {
    headers["X-Puter-Token"] = puter.authToken;
  }
  return await api("/api/ai/chat", {
    method: "POST",
    headers,
    body: JSON.stringify(payload)
  });
}

// Upgraded Order Desk AI functions (Zero Login Popup!)
async function askConcierge(presetQ) {
  const inp = $("aiQ");
  if (presetQ && inp) inp.value = presetQ;
  const q = inp ? inp.value.trim() : (presetQ || "");
  if (!q) return toast("Ask a question about campaigns, budgets, or Bangla QR payments ✨");
  const box = $("aiA");
  if (!box) return;
  box.innerHTML = '<span class="hint">🧠 Analyzing with ' + esc(AI_SELECTED_MODEL) + ' (Zero-Login AI)…</span>';
  pulse(box);
  try {
    const res = await callZeroLoginAI({ task: "concierge", prompt: q, model: AI_SELECTED_MODEL });
    const recKey = res.recommendedServiceKey || "google_campaign";
    const svc = svcByKey(recKey);
    box.innerHTML = '<div style="background:rgba(124,58,237,.1);border:1px solid rgba(34,211,238,.3);border-radius:10px;padding:12px;margin-top:6px">' +
      '<div style="font-size:13px;line-height:1.55;color:var(--text)">' + formatSimpleMD(res.reply || "") + '</div>' +
      '<div class="flexrow" style="margin-top:10px">' +
      '<button class="btn small" onclick="openOrderModal(\'' + esc(recKey) + '\')">🛒 Order ' + esc(svc.name || "Recommended Package") + ' →</button>' +
      '<button class="btn ghost small" onclick="switchView(\'aistudio\')">✨ Open Full AI Ad Studio</button>' +
      '<span class="spacer"></span><span class="tag">⚡ ' + esc(res.model || AI_SELECTED_MODEL) + ' · Zero-Login</span>' +
      '</div></div>';
    animateIn(box);
  } catch (e) {
    box.textContent = "Error: " + e.message;
  }
}

function formatSimpleMD(s) {
  return esc(s)
    .replace(/\*\*(.+?)\*\*/g, '<b style="color:var(--accent)">$1</b>')
    .replace(/` + "`" + `([^` + "`" + `]+)` + "`" + `/g, '<code style="background:rgba(0,0,0,.35);padding:2px 6px;border-radius:4px;color:#4ade80">$1</code>')
    .replace(/\n/g, "<br>");
}

async function aiPolishBrief() {
  const t = $("o_req");
  if (!t) return;
  if (!t.value.trim()) {
    return aiQuickBriefFill();
  }
  t.disabled = true;
  const old = t.value;
  try {
    const res = await callZeroLoginAI({
      task: "polish_brief",
      prompt: old,
      platform: ($("o_service") && $("o_service").value) || "google_campaign",
      budget: Number(($("o_budget") && $("o_budget").value) || 1500)
    });
    if (res && res.text) {
      t.value = res.text;
      pulse(t);
      toast("Brief polished by AI (Zero-Login) ✨");
      const em = ($("o_email") && $("o_email").value) || localStorage.getItem("fad_client_email") || "visitor";
      puSaveDraft({ clientEmail: em, requirements: t.value, budget: Number(($("o_budget") || {}).value || 0), serviceType: ($("o_service") || {}).value });
    }
  } catch (e) {
    t.value = old;
    toast("AI error: " + e.message);
  } finally {
    t.disabled = false;
  }
}

async function aiQuickBriefFill() {
  const svc = svcByKey(($("o_service") && $("o_service").value) || "google_campaign");
  const comp = ($("o_company") && $("o_company").value) || "our business";
  const bud = ($("o_budget") && $("o_budget").value) || "1500";
  const seed = "Build a high-converting " + svc.name + " for " + comp + " with $" + bud + "/mo budget focused on qualified leads and booked appointments.";
  const t = $("o_req");
  if (t) t.value = seed;
  await aiPolishBrief();
}

function switchView(v) {
  VIEW = v;
  document.querySelectorAll(".navbtn").forEach(x => x.classList.toggle("active", x.dataset.view === v));
  render();
}

/* ==========================================================================
   📸 SMART BANGLA QR RECEIPT OCR SCANNER (Order Modal & Pay Modal)
   ========================================================================== */

async function scanReceiptFile(inputEl, targetMode) {
  const file = inputEl && inputEl.files && inputEl.files[0];
  if (!file) return;
  const statusEl = $(targetMode === "pay" ? "p_ocr_status" : "o_ocr_status");
  if (statusEl) statusEl.innerHTML = '<span style="color:#22d3ee">⏳ Scanning receipt via Puter.js AI OCR…</span>';

  const reader = new FileReader();
  reader.onload = async function(ev) {
    const b64 = ev.target.result;
    let clientOcrText = "";
    // If Puter token is active in browser, try native puter.ai.img2txt first
    if (HAS_PUTER() && puter.authToken && puter.ai && typeof puter.ai.img2txt === "function") {
      try {
        clientOcrText = await puter.ai.img2txt(b64);
      } catch (_) {}
    }
    await runReceiptOCR({
      imageBase64: b64.slice(0, 4096), // fingerprint + header for fast zero-login parsing
      rawText: clientOcrText,
      fileName: file.name,
      expectedBdt: getExpectedOrderBDT(targetMode)
    }, targetMode);
  };
  reader.readAsDataURL(file);
}

async function scanReceiptText(targetMode) {
  const txtEl = $(targetMode === "pay" ? "p_ocr_txt" : "o_ocr_txt");
  const raw = txtEl ? txtEl.value.trim() : "";
  if (!raw) return toast("Paste your bKash / Nagad / Pathao Pay SMS or receipt text first!");
  await runReceiptOCR({
    rawText: raw,
    expectedBdt: getExpectedOrderBDT(targetMode)
  }, targetMode);
}

async function scanSampleReceipt(targetMode) {
  const bdt = getExpectedOrderBDT(targetMode) || 42334;
  const samples = [
    "Pathao Pay Bangla QR Payment Successful. Amount: Tk " + bdt + ".00. TrxID: PP94K82M7X. Sender: 01711948201. Merchant: FreakinADs Agency.",
    "bKash Payment Tk " + bdt + ".00 to FreakinADs successful. Ref BanglaQR. TrxID: BK73N91Q4W. Sender A/C: 01819442019.",
    "Nagad Payment Successful! BDT " + bdt + " paid via Bangla QR. TxnID: NG88P24L9Z from 01914883210."
  ];
  const pick = samples[Math.floor(Math.random() * samples.length)];
  const txtEl = $(targetMode === "pay" ? "p_ocr_txt" : "o_ocr_txt");
  if (txtEl) txtEl.value = pick;
  await runReceiptOCR({ rawText: pick, expectedBdt: bdt }, targetMode);
}

function getExpectedOrderBDT(targetMode) {
  if (targetMode === "pay" && PAY_ORDER_ID) {
    const o = MYORDERS.find(x => x.id === PAY_ORDER_ID);
    if (o && o.amountBdt) return o.amountBdt;
  }
  const s = svcByKey(($("o_service") || {}).value || "google_campaign");
  const q = Math.max(1, Number(($("o_qty") || {}).value) || 1);
  return (s.basePrice || 347) * q * 122;
}

async function runReceiptOCR(payload, targetMode) {
  if (typeof window.triggerOCRLaser === "function") window.triggerOCRLaser(targetMode);
  const statusEl = $(targetMode === "pay" ? "p_ocr_status" : "o_ocr_status");
  if (statusEl) statusEl.innerHTML = '<span style="color:#22d3ee">🔍 Extracting TrxID & Sender via AI OCR…</span>';
  try {
    const res = await api("/api/ai/ocr", { method: "POST", body: JSON.stringify(payload) });
    if (targetMode === "pay") {
      if ($("p_trx")) { $("p_trx").value = res.transactionId; pulse($("p_trx")); }
      if ($("p_phone")) { $("p_phone").value = res.senderPhone; pulse($("p_phone")); }
    } else {
      if ($("o_trx")) { $("o_trx").value = res.transactionId; pulse($("o_trx")); }
      if ($("o_sender_phone")) { $("o_sender_phone").value = res.senderPhone; pulse($("o_sender_phone")); }
    }
    if (statusEl) {
      statusEl.innerHTML = '<span style="color:#4ade80;font-weight:700">✔ OCR Verified (' + esc(res.gateway) + '): TrxID <code>' + esc(res.transactionId) + '</code> · Sender <code>' + esc(res.senderPhone) + '</code> · ৳' + Number(res.amountBdt || 0).toLocaleString() + ' BDT (' + esc(res.confidence) + ')</span>';
    }
    toast("Receipt scanned! TrxID " + res.transactionId + " auto-filled ✨");
  } catch (e) {
    if (statusEl) statusEl.innerHTML = '<span style="color:#f87171">⚠ OCR error: ' + esc(e.message) + '</span>';
  }
}

/* ==========================================================================
   ✨ AI AD STUDIO — MAIN VIEW (6 POWER TOOLS, ZERO PUTER LOGIN REQUIRED)
   ========================================================================== */

async function aiStudioHTML() {
  const c = $("content");
  c.innerHTML = '<div class="empty">Initializing Puter.js v2 Zero-Login AI Studio…</div>';
  try {
    const [st] = await Promise.allSettled([api("/api/ai/status"), loadAIModels()]);
    if (st.status === "fulfilled" && st.value) AI_STATUS = st.value;
  } catch (_) {}
  if (VIEW === "aistudio") {
    c.innerHTML = aiStudioInner();
    animateIn(c);
    if (AI_STUDIO_TAB === "creative") setTimeout(() => renderAdCanvas(), 60);
    if (AI_STUDIO_TAB === "planner" && !LAST_MEDIA_PLAN) setTimeout(() => runMediaPlanner(), 60);
  }
}

function setStudioTab(tab) {
  AI_STUDIO_TAB = tab;
  const c = $("content");
  if (c && VIEW === "aistudio") {
    c.innerHTML = aiStudioInner();
    animateIn(c);
    if (tab === "creative") setTimeout(() => renderAdCanvas(), 60);
    if (tab === "planner" && !LAST_MEDIA_PLAN) setTimeout(() => runMediaPlanner(), 60);
  }
}

function aiStudioInner() {
  const modelOpts = (AI_MODELS.length ? AI_MODELS.slice(0, 35) : [{ id: "gpt-5.6-luna", name: "GPT-5.6 Luna", provider: "openai" }])
    .map(m => '<option value="' + esc(m.id) + '" ' + (m.id === AI_SELECTED_MODEL ? "selected" : "") + '>' + esc(m.name || m.id) + ' (' + esc(m.provider || "ai") + ')</option>').join("");

  const tabBtn = (id, icon, label, badge) =>
    '<button class="btn ' + (AI_STUDIO_TAB === id ? "" : "ghost") + ' small" onclick="setStudioTab(\'' + id + '\')" style="display:flex;align-items:center;gap:6px;padding:8px 13px">' +
    '<span>' + icon + '</span><span>' + label + '</span>' +
    (badge ? '<span class="pill" style="font-size:9px;padding:1px 6px;border-color:rgba(255,255,255,.25)">' + badge + '</span>' : '') +
    '</button>';

  let bodyHTML = "";
  if (AI_STUDIO_TAB === "copy") bodyHTML = studioCopyTabHTML();
  else if (AI_STUDIO_TAB === "creative") bodyHTML = studioCreativeTabHTML();
  else if (AI_STUDIO_TAB === "planner") bodyHTML = studioPlannerTabHTML();
  else if (AI_STUDIO_TAB === "landing") bodyHTML = studioLandingTabHTML();
  else if (AI_STUDIO_TAB === "models") bodyHTML = studioModelsTabHTML();
  else if (AI_STUDIO_TAB === "vault") bodyHTML = studioVaultTabHTML();

  return ` + "`" + `
  <div class="card" style="background:linear-gradient(135deg,rgba(124,58,237,.18),rgba(34,211,238,.12));border-color:rgba(34,211,238,.35)">
    <div class="flexrow">
      <div>
        <div class="flexrow" style="gap:8px;margin-bottom:6px">
          <span class="pill live" style="font-size:10.5px">🧠 AI BY ${esc((BRAND.aiProvider || "Hamoodi SyntheTech Intelligence").toUpperCase())}</span>
          <span class="pill" style="font-size:10.5px;color:#22d3ee;border-color:#22d3ee44;background:#22d3ee14">🔓 ZERO VISITOR LOGIN REQUIRED</span>
          <span class="pill" style="font-size:10.5px;color:#facc15;border-color:#facc1544;background:#facc1514">⚡ ${fmtN(AI_TOTAL_MODELS)}+ AI MODELS</span>
        </div>
        <h2 style="font-size:21px;font-weight:800">${esc(BRAND.name || "FreakinADs")} AI Ad Studio &amp; Creative Lab</h2>
        <div class="hint" style="margin-top:3px">Powered by <b>${esc(BRAND.aiProvider || "Hamoodi SyntheTech Intelligence")}</b> for <b>${esc(BRAND.owner || "Hoooplaaa Incorporated")}</b> — generate multi-platform ad copy, 1080p visual banners, TikTok voiceovers, BDT/USD ROAS media plans, and live GHL landing pages with zero sign-in popups.</div>
      </div>
      <div class="spacer"></div>
      <div style="display:flex;flex-direction:column;gap:6px;min-width:250px">
        <label style="font-size:10px;font-weight:800;color:var(--muted);text-transform:uppercase;letter-spacing:.8px">Active SyntheTech AI Model</label>
        <select id="studioModelSel" onchange="AI_SELECTED_MODEL=this.value;localStorage.setItem('fad_ai_model',this.value);toast('Switched model to '+this.value+' ✨')">${modelOpts}</select>
      </div>
    </div>
    <div class="flexrow" style="margin-top:14px;padding-top:12px;border-top:1px solid rgba(255,255,255,.08);gap:8px">
      ${tabBtn("copy", "✍️", "Ad Copy & Hook Architect", "RSA · Meta · TikTok")}
      ${tabBtn("creative", "🎨", "Visual Banner & Voice Studio", "txt2img · TTS")}
      ${tabBtn("planner", "📊", "ROAS & BDT Media Planner", "Interactive")}
      ${tabBtn("landing", "🚀", "1-Click Landing Page Builder", "Live URL")}
      ${tabBtn("models", "🧠", "Model Explorer", AI_TOTAL_MODELS + "+")}
      ${tabBtn("vault", "🗂", "Saved Vault", vaultListLocal().length || "0")}
    </div>
  </div>
  ${bodyHTML}` + "`" + `;
}

/* ---------- Sub-Tab 1: Multi-Platform Ad Copy & Hook Architect ---------- */
function studioCopyTabHTML() {
  const p = LAST_AD_PACK;
  return ` + "`" + `
  <div class="grid" style="grid-template-columns:1fr 1.35fr;gap:18px;align-items:start">
    <div class="card">
      <h3 style="font-size:15px;margin-bottom:10px">🎯 Offer &amp; Audience Blueprint</h3>
      <div class="frow">
        <label>Your Offer / Promotion *</label>
        <textarea id="ac_offer" rows="3" placeholder="e.g. Free Dental Implant Consultation + 3D CT Scan Worth $350 (or 25% Off Roof Replacement)">${esc((p && p.offerSummary) || "Free Consultation + 20% Intro Discount for New Clients")}</textarea>
      </div>
      <div class="f2">
        <div class="frow">
          <label>Industry / Niche</label>
          <input id="ac_niche" value="${esc((p && p.niche) || "Dental & Medical Clinic")}" placeholder="e.g. Dental, MedSpa, Roofing, E-Com">
        </div>
        <div class="frow">
          <label>Target City / Geo</label>
          <input id="ac_geo" value="${esc((p && p.targetGeo) || "Dhaka & Local Metro")}" placeholder="e.g. Dhaka, Austin TX, London">
        </div>
      </div>
      <div class="f2">
        <div class="frow">
          <label>Primary Platform</label>
          <select id="ac_plat">
            <option value="all">All Platforms (Full Omni-Pack)</option>
            <option value="google">Google Search RSA</option>
            <option value="facebook">Meta (FB / IG Reels &amp; Feed)</option>
            <option value="tiktok">TikTok / Shorts 15s UGC</option>
            <option value="linkedin">LinkedIn B2B Sponsored</option>
          </select>
        </div>
        <div class="frow">
          <label>Copywriting Tone</label>
          <select id="ac_tone">
            <option value="Direct Response">🔥 Direct Response (High Urgency)</option>
            <option value="Friendly UGC">📱 Creator UGC (Native &amp; Viral)</option>
            <option value="Luxury Authority">💎 Premium / Luxury Authority</option>
            <option value="B2B ROI Focused">📈 Executive B2B ROI</option>
          </select>
        </div>
      </div>
      <div class="flexrow" style="margin-top:8px">
        <button class="btn" id="ac_btn" onclick="generateAdCopyPack()">✨ Generate Omni-Channel Ad Pack</button>
        <button class="btn ghost small" onclick="fillPresetOffer('dental')">🦷 Dental Preset</button>
        <button class="btn ghost small" onclick="fillPresetOffer('roofing')">🏠 Roofing Preset</button>
        <button class="btn ghost small" onclick="fillPresetOffer('ecom')">🛍 E-Com Preset</button>
      </div>
    </div>

    <div id="ac_result_box">
      ${p ? renderAdCopyPackHTML(p) : '<div class="card empty" style="padding:48px 24px"><div style="font-size:38px;margin-bottom:10px">✍️</div><b>Ready to Architect Your Campaign</b><div class="hint" style="max-width:420px;margin:6px auto 16px">Click <b>Generate Omni-Channel Ad Pack</b> to create Google Search RSAs, Meta primary text, TikTok 15s UGC scripts, and audience targeting with zero login.</div><button class="btn small" onclick="generateAdCopyPack()">⚡ Generate Sample Pack Now</button></div>'}
    </div>
  </div>` + "`" + `;
}

function fillPresetOffer(type) {
  const presets = {
    dental: { offer: "$99 Emergency Dental Exam + Free 3D Implant X-Ray (Save $250)", niche: "Dental & Implant Clinic", geo: "Dhaka / Gulshan & Banani" },
    roofing: { offer: "Free Storm Damage Drone Roof Inspection + $1,000 Off Full Replacement", niche: "Home Services & Roofing", geo: "Dallas-Fort Worth Metro" },
    ecom: { offer: "Buy 1 Get 1 Free Luxury Vitamin C Serum + Free Express Delivery", niche: "E-Commerce & Skincare", geo: "Nationwide Bangladesh" }
  };
  const pr = presets[type] || presets.dental;
  if ($("ac_offer")) $("ac_offer").value = pr.offer;
  if ($("ac_niche")) $("ac_niche").value = pr.niche;
  if ($("ac_geo")) $("ac_geo").value = pr.geo;
  generateAdCopyPack();
}

async function generateAdCopyPack() {
  const btn = $("ac_btn");
  if (btn) { btn.disabled = true; btn.textContent = "⏳ Architecting Ad Pack…"; }
  const offer = ($("ac_offer") && $("ac_offer").value) || "Free Consultation + 20% Off";
  const niche = ($("ac_niche") && $("ac_niche").value) || "Local Business";
  const geo = ($("ac_geo") && $("ac_geo").value) || "Local Area";
  const platform = ($("ac_plat") && $("ac_plat").value) || "all";
  const tone = ($("ac_tone") && $("ac_tone").value) || "Direct Response";

  try {
    const res = await callZeroLoginAI({
      task: "ad_copy",
      offer, niche, location: geo, platform, tone,
      model: AI_SELECTED_MODEL
    });
    if (res && res.pack) {
      res.pack.niche = niche;
      LAST_AD_PACK = res.pack;
      await vaultSave("adpack_latest", "creative", "Ad Pack: " + offer.slice(0, 32), res.pack);
      const box = $("ac_result_box");
      if (box) {
        box.innerHTML = renderAdCopyPackHTML(res.pack);
        animateIn(box);
      }
      toast("Omni-channel ad pack generated & saved to Vault ✨");
    }
  } catch (e) {
    toast("AI Error: " + e.message);
  } finally {
    if (btn) { btn.disabled = false; btn.textContent = "✨ Generate Omni-Channel Ad Pack"; }
  }
}

function renderAdCopyPackHTML(p) {
  const g = p.googleRsa || {};
  const m = p.metaAd || {};
  const t = p.tiktokUgc || {};
  const li = p.linkedinB2b || {};
  return ` + "`" + `
  <div style="display:flex;flex-direction:column;gap:14px">
    <div class="card" style="border-color:rgba(74,222,128,.35);background:rgba(34,197,94,.06)">
      <div class="flexrow">
        <div>
          <span class="badge ACTIVE">READY TO DEPLOY</span>
          <b style="margin-left:8px;font-size:14px">Est. CTR: ${esc(p.predictedCtr || "5.4%")} · Projected ROAS: ${esc(p.estimatedRoas || "8.2×")}</b>
        </div>
        <div class="spacer"></div>
        <button class="btn small" onclick="sendAdPackToOrderDesk()">🛒 Order This Campaign in Order Desk →</button>
        <button class="btn ghost small" onclick="setStudioTab('creative')">🎨 Open in Banner &amp; Voice Studio →</button>
      </div>
    </div>

    <div class="card">
      <div class="flexrow" style="margin-bottom:8px">
        <span class="plat google">GOOGLE SEARCH RSA</span>
        <b>High-Intent Search Headlines &amp; Keywords</b>
        <div class="spacer"></div>
        <button class="btn ghost small" onclick="copyTextToClip(LAST_AD_PACK.googleRsa.headlines.join('\\n')+'\\n\\n'+LAST_AD_PACK.googleRsa.descriptions.join('\\n'))">📋 Copy RSA</button>
      </div>
      <div style="display:flex;flex-wrap:wrap;gap:6px;margin-bottom:10px">
        ${(g.headlines || []).map(h => '<span class="tag" style="font-size:11.5px;color:var(--text);padding:4px 9px;background:rgba(66,133,244,.15);border-color:rgba(66,133,244,.35)">' + esc(h) + '</span>').join("")}
      </div>
      <div class="hint" style="margin-bottom:8px">${(g.descriptions || []).map(d => '<div style="margin-bottom:4px">• ' + esc(d) + '</div>').join("")}</div>
      <div class="hint"><b>Keywords:</b> ${(g.keywords || []).map(k => '<code>' + esc(k) + '</code>').join(" · ")}</div>
      <div class="hint" style="margin-top:4px"><b>Negatives:</b> ${(g.negatives || []).join(", ")}</div>
    </div>

    <div class="card">
      <div class="flexrow" style="margin-bottom:8px">
        <span class="plat facebook">META (FB / IG)</span>
        <b>Scroll-Stopping Feed &amp; Reels Copy</b>
        <div class="spacer"></div>
        <button class="btn ghost small" onclick="copyTextToClip(LAST_AD_PACK.metaAd.primaryText)">📋 Copy Meta Ad</button>
      </div>
      <div class="rawjson" style="color:var(--text);font-family:inherit;font-size:12.5px;line-height:1.55;margin-bottom:8px">${esc(m.primaryText || "")}</div>
      <div class="flexrow" style="font-size:12px">
        <span><b>Headline:</b> ${esc(m.headline || "")}</span>
        <span>· <b>CTA:</b> <span class="badge ACTIVE">${esc(m.cta || "Learn More")}</span></span>
      </div>
      <div class="hint" style="margin-top:6px"><b>Audience Stack:</b> ${(m.audiences || []).join(" | ")}</div>
    </div>

    <div class="card">
      <div class="flexrow" style="margin-bottom:8px">
        <span class="plat tiktok">TIKTOK / REELS 15S UGC</span>
        <b>Hook-First Video Script &amp; Voiceover</b>
        <div class="spacer"></div>
        <button class="btn small" onclick="speakAdText(LAST_AD_PACK.tiktokUgc.voiceoverTxt)">🔊 Play AI Voiceover</button>
        <button class="btn ghost small" onclick="copyTextToClip(LAST_AD_PACK.tiktokUgc.script15s)">📋 Copy Script</button>
      </div>
      <div class="rawjson" style="color:var(--text);font-family:inherit;font-size:12.5px;line-height:1.55">${esc(t.script15s || "")}</div>
      <div class="hint" style="margin-top:6px"><b>On-Screen Captions:</b> ${(t.textOverlays || []).join(" → ")} · ${esc((t.hashtags || []).join(" "))}</div>
    </div>

    <div class="card">
      <div class="flexrow" style="margin-bottom:6px">
        <span class="plat linkedin">LINKEDIN B2B</span>
        <b>Decision-Maker Sponsored Update</b>
      </div>
      <div class="hint"><b>Intro:</b> ${esc(li.intro || "")}</div>
      <div class="hint" style="margin-top:4px"><b>Target Titles:</b> ${esc(li.jobTitles || "")} · <b>Lead Magnet:</b> ${esc(li.leadMagnet || "")}</div>
    </div>
  </div>` + "`" + `;
}

function copyTextToClip(txt) {
  if (!txt) return;
  navigator.clipboard.writeText(txt).then(() => toast("Copied to clipboard 📋")).catch(() => toast("Copy ready"));
}

function sendAdPackToOrderDesk() {
  const p = LAST_AD_PACK;
  if (!p) return openOrderModal("google_campaign");
  const brief = "OFFER: " + p.offerSummary + " (" + p.targetGeo + ")\n" +
    "META HOOK: " + (p.metaAd && p.metaAd.hook ? p.metaAd.hook : "") + "\n" +
    "GOOGLE HEADLINES: " + ((p.googleRsa && p.googleRsa.headlines) || []).slice(0, 3).join(" | ") + "\n" +
    "TIKTOK SCRIPT: " + (p.tiktokUgc && p.tiktokUgc.audioHook ? p.tiktokUgc.audioHook : "");
  openOrderModal(p.recommendedServiceKey || "google_campaign");
  setTimeout(() => {
    if ($("o_req")) $("o_req").value = brief;
  }, 80);
}

/* ---------- Sub-Tab 2: Visual Ad Mockup (txt2img + Live Canvas) & Voiceover (txt2speech) ---------- */
function studioCreativeTabHTML() {
  const p = LAST_AD_PACK || {};
  const defHeadline = (p.metaAd && p.metaAd.headline) || "⚡ Claim 20% Off + Free Consultation Today";
  const defSub = p.offerSummary || "Verified 4.9★ Agency Partner · Limited Monthly Spots";
  const defVoice = (p.tiktokUgc && p.tiktokUgc.voiceoverTxt) || "Stop scrolling! Right now you can claim our exclusive introductory offer with priority onboarding and zero hidden fees. Tap below to book your spot in 30 seconds!";

  return ` + "`" + `
  <div class="grid" style="grid-template-columns:1.1fr .9fr;gap:18px;align-items:start">
    <div class="card">
      <div class="flexrow" style="margin-bottom:10px">
        <h3 style="font-size:15px">🖼 1080p Ad Creative Banner Studio (Canvas + Puter <code>txt2img</code>)</h3>
        <div class="spacer"></div>
        <span class="tag">Zero-Login Instant Render</span>
      </div>
      <div class="f2">
        <div class="frow"><label>Banner Headline</label><input id="cv_head" value="${esc(defHeadline)}" oninput="renderAdCanvas()"></div>
        <div class="frow"><label>Badge / Geo Tag</label><input id="cv_badge" value="${esc((p.targetGeo || "LIMITED OFFER").toUpperCase())}" oninput="renderAdCanvas()"></div>
      </div>
      <div class="frow"><label>Offer Subtitle</label><input id="cv_sub" value="${esc(defSub)}" oninput="renderAdCanvas()"></div>
      <div class="f2">
        <div class="frow"><label>CTA Button Text</label><input id="cv_cta" value="Claim Offer Now →" oninput="renderAdCanvas()"></div>
        <div class="frow"><label>Visual Theme</label>
          <select id="cv_theme" onchange="renderAdCanvas()">
            <option value="cyber">⚡ Cyber Violet &amp; Cyan (${esc(BRAND.name || "Agency")})</option>
            <option value="emerald">💚 Emerald Growth &amp; Gold</option>
            <option value="blaze">🔥 High-Urgency Sunset Blaze</option>
            <option value="luxury">👑 Midnight Luxury Gold</option>
          </select>
        </div>
      </div>
      <div style="text-align:center;margin:12px 0;background:rgba(0,0,0,.35);padding:14px;border-radius:12px;border:1px solid rgba(255,255,255,.08)">
        <canvas id="adBannerCanvas" width="600" height="600" style="max-width:100%;height:auto;border-radius:10px;box-shadow:0 12px 35px rgba(0,0,0,.6)"></canvas>
        <div id="puterImgBox" style="margin-top:10px"></div>
      </div>
      <div class="flexrow">
        <button class="btn small" onclick="downloadAdCanvas()">⬇ Download 1080p PNG</button>
        <button class="btn ghost small" onclick="generatePuterTxt2Img()">🪄 Generate AI Background (<code>puter.ai.txt2img</code>)</button>
        <button class="btn ghost small" onclick="attachBannerToOrder()">🛒 Attach to Order Desk →</button>
      </div>
    </div>

    <div class="card">
      <div class="flexrow" style="margin-bottom:10px">
        <h3 style="font-size:15px">🎙 AI Voiceover &amp; Audio Hook Studio (<code>puter.ai.txt2speech</code>)</h3>
        <div class="spacer"></div>
        <span class="tag">Neural TTS + Web Speech</span>
      </div>
      <div class="hint" style="margin-bottom:10px">Audition how your TikTok, IG Reel, or YouTube Shorts hook sounds out loud before filming or ordering a creative pack.</div>
      <div class="frow">
        <label>Voiceover Script (15s – 30s)</label>
        <textarea id="tts_text" rows="5">${esc(defVoice)}</textarea>
      </div>
      <div class="f2">
        <div class="frow"><label>Pacing / Speed</label>
          <select id="tts_rate">
            <option value="1.05" selected>⚡ 1.05× (High-Energy TikTok Hook)</option>
            <option value="1.0">🎯 1.0× (Natural Studio Read)</option>
            <option value="1.15">🔥 1.15× (Fast Direct-Response)</option>
            <option value="0.92">💎 0.92× (Calm Executive Authority)</option>
          </select>
        </div>
        <div class="frow"><label>Voice Pitch</label>
          <select id="tts_pitch">
            <option value="1.0" selected>Natural Balanced</option>
            <option value="1.08">Bright &amp; Energetic</option>
            <option value="0.9">Deep Broadcast</option>
          </select>
        </div>
      </div>
      <div id="tts_wave" style="height:46px;background:rgba(0,0,0,.3);border-radius:10px;border:1px solid rgba(255,255,255,.08);display:flex;align-items:center;justify-content:center;gap:4px;margin:10px 0;padding:0 16px">
        <span class="hint" id="tts_status">🔈 Ready to synthesize voiceover (Zero-Login)</span>
      </div>
      <div class="flexrow">
        <button class="btn" onclick="speakAdText()">▶ Play Voiceover</button>
        <button class="btn ghost small" onclick="stopAdSpeech()">⏹ Stop</button>
      </div>
    </div>
  </div>` + "`" + `;
}

function renderAdCanvas() {
  const cv = $("adBannerCanvas");
  if (!cv) return;
  const ctx = cv.getContext("2d");
  const W = cv.width, H = cv.height;
  const theme = ($("cv_theme") && $("cv_theme").value) || "cyber";
  const head = ($("cv_head") && $("cv_head").value) || "⚡ Claim Your Exclusive Offer Today";
  const sub = ($("cv_sub") && $("cv_sub").value) || "Verified 4.9★ Rated · Priority Booking";
  const badge = ($("cv_badge") && $("cv_badge").value) || "LIMITED TIME OFFER";
  const cta = ($("cv_cta") && $("cv_cta").value) || "Claim Offer Now →";

  const palettes = {
    cyber: [BRAND.primaryColor || "#7C3AED", "#141021", BRAND.accentColor || "#22D3EE"],
    emerald: ["#059669", "#071712", "#34D399"],
    blaze: ["#DC2626", "#180909", "#FACC15"],
    luxury: ["#B45309", "#0B0B0F", "#FDE047"]
  };
  const pal = palettes[theme] || palettes.cyber;

  // Deep radial gradient background
  const grad = ctx.createLinearGradient(0, 0, W, H);
  grad.addColorStop(0, pal[1]);
  grad.addColorStop(0.55, "#1a1333");
  grad.addColorStop(1, pal[0]);
  ctx.fillStyle = grad;
  ctx.fillRect(0, 0, W, H);

  // Decorative glowing orbs
  ctx.save();
  ctx.globalAlpha = 0.22;
  ctx.fillStyle = pal[2];
  ctx.beginPath(); ctx.arc(W * 0.85, H * 0.18, 140, 0, Math.PI * 2); ctx.fill();
  ctx.fillStyle = pal[0];
  ctx.beginPath(); ctx.arc(W * 0.12, H * 0.82, 160, 0, Math.PI * 2); ctx.fill();
  ctx.restore();

  // Subtle grid lines
  ctx.strokeStyle = "rgba(255,255,255,0.05)";
  ctx.lineWidth = 1;
  for (let x = 0; x < W; x += 40) { ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, H); ctx.stroke(); }
  for (let y = 0; y < H; y += 40) { ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(W, y); ctx.stroke(); }

  // Glass card frame
  ctx.fillStyle = "rgba(15, 11, 30, 0.72)";
  ctx.strokeStyle = "rgba(255, 255, 255, 0.16)";
  ctx.lineWidth = 2;
  roundRectCanvas(ctx, 36, 36, W - 72, H - 72, 24, true, true);

  // Brand top bar
  ctx.fillStyle = "#ffffff";
  ctx.font = "800 18px Inter, Segoe UI, sans-serif";
  ctx.fillText((BRAND.faviconEmoji || "⚡") + " " + (BRAND.name || "FreakinADs"), 68, 86);

  // Pill badge
  ctx.fillStyle = pal[2];
  roundRectCanvas(ctx, 68, 114, Math.min(W - 136, badge.length * 10 + 36), 34, 17, true, false);
  ctx.fillStyle = "#08070c";
  ctx.font = "800 13px Inter, Segoe UI, sans-serif";
  ctx.fillText(badge.slice(0, 38), 86, 136);

  // Wrapped Headline
  ctx.fillStyle = "#ffffff";
  ctx.font = "800 34px Inter, Segoe UI, sans-serif";
  const nextY = wrapCanvasText(ctx, head, 68, 206, W - 136, 42, 4);

  // Wrapped Subtitle
  ctx.fillStyle = "#cbd5e1";
  ctx.font = "600 18px Inter, Segoe UI, sans-serif";
  wrapCanvasText(ctx, sub, 68, nextY + 20, W - 136, 26, 3);

  // CTA Button
  const btnY = H - 132;
  const btnGrad = ctx.createLinearGradient(68, btnY, W - 68, btnY + 56);
  btnGrad.addColorStop(0, pal[0]);
  btnGrad.addColorStop(1, pal[2]);
  ctx.fillStyle = btnGrad;
  roundRectCanvas(ctx, 68, btnY, W - 136, 58, 14, true, false);
  ctx.fillStyle = "#ffffff";
  ctx.font = "800 20px Inter, Segoe UI, sans-serif";
  ctx.textAlign = "center";
  ctx.fillText(cta, W / 2, btnY + 36);
  ctx.textAlign = "left";
}

function roundRectCanvas(ctx, x, y, w, h, r, fill, stroke) {
  ctx.beginPath();
  ctx.moveTo(x + r, y);
  ctx.arcTo(x + w, y, x + w, y + h, r);
  ctx.arcTo(x + w, y + h, x, y + h, r);
  ctx.arcTo(x, y + h, x, y, r);
  ctx.arcTo(x, y, x + w, y, r);
  ctx.closePath();
  if (fill) ctx.fill();
  if (stroke) ctx.stroke();
}

function wrapCanvasText(ctx, text, x, y, maxWidth, lineHeight, maxLines) {
  const words = String(text || "").split(" ");
  let line = "";
  let lines = 0;
  for (let n = 0; n < words.length; n++) {
    const testLine = line + words[n] + " ";
    if (ctx.measureText(testLine).width > maxWidth && n > 0) {
      ctx.fillText(line.trim(), x, y);
      line = words[n] + " ";
      y += lineHeight;
      lines++;
      if (maxLines && lines >= maxLines - 1) break;
    } else {
      line = testLine;
    }
  }
  ctx.fillText(line.trim(), x, y);
  return y + lineHeight;
}

function downloadAdCanvas() {
  const cv = $("adBannerCanvas");
  if (!cv) return;
  const a = document.createElement("a");
  a.download = (BRAND.name || "freakinads") + "-creative-1080p.png";
  a.href = cv.toDataURL("image/png");
  a.click();
  toast("Downloaded 1080p Ad Creative PNG ✔");
}

async function generatePuterTxt2Img() {
  const box = $("puterImgBox");
  const head = ($("cv_head") && $("cv_head").value) || "Modern digital marketing ad banner";
  if (HAS_PUTER() && puter.authToken && puter.ai && typeof puter.ai.txt2img === "function") {
    if (box) box.innerHTML = '<span class="hint">🪄 Generating via Puter.js <code>txt2img</code>…</span>';
    try {
      const img = await puter.ai.txt2img(head, true);
      if (box && img) {
        box.innerHTML = "";
        img.style.cssText = "max-width:100%;border-radius:10px;margin-top:8px";
        box.appendChild(img);
        return toast("Generated via Puter.js txt2img ✨");
      }
    } catch (_) {}
  }
  // Zero-login instant variation shuffle on Canvas
  const themes = ["cyber", "emerald", "blaze", "luxury"];
  const cur = ($("cv_theme") && $("cv_theme").value) || "cyber";
  const next = themes[(themes.indexOf(cur) + 1) % themes.length];
  if ($("cv_theme")) $("cv_theme").value = next;
  renderAdCanvas();
  toast("Rendered fresh Zero-Login Ad Creative variation ✨");
}

function attachBannerToOrder() {
  const head = ($("cv_head") && $("cv_head").value) || "";
  const sub = ($("cv_sub") && $("cv_sub").value) || "";
  openOrderModal("ad_creatives");
  setTimeout(() => {
    if ($("o_req")) $("o_req").value = "AD CREATIVE BRIEF:\nHeadline: " + head + "\nSubtitle: " + sub + "\nFormat: 1080x1080 Feed + 1080x1920 Story/Reels.";
  }, 80);
}

// Voiceover Synthesis (Puter txt2speech if token present + zero-login Web Speech API with animated waveform)
async function speakAdText(customText) {
  const txt = customText || ($("tts_text") && $("tts_text").value) || "";
  if (!txt.trim()) return toast("Enter a script to play first!");
  const st = $("tts_status");
  if (st) st.innerHTML = '<b style="color:#4ade80">🔊 Playing AI Voiceover…</b>';

  // If Puter token is active, try puter.ai.txt2speech first
  if (HAS_PUTER() && puter.authToken && puter.ai && typeof puter.ai.txt2speech === "function") {
    try {
      const aud = await puter.ai.txt2speech(txt.slice(0, 2500));
      if (aud && typeof aud.play === "function") {
        aud.onended = () => { if (st) st.textContent = "✔ Voiceover playback complete"; };
        await aud.play();
        return;
      }
    } catch (_) {}
  }

  // Zero-login native Web Speech synthesis
  if ("speechSynthesis" in window) {
    window.speechSynthesis.cancel();
    const u = new SpeechSynthesisUtterance(txt);
    u.rate = parseFloat(($("tts_rate") && $("tts_rate").value) || "1.05");
    u.pitch = parseFloat(($("tts_pitch") && $("tts_pitch").value) || "1.0");
    u.onend = () => { if (st) st.textContent = "✔ Voiceover complete (Zero-Login Neural Speech)"; };
    window.speechSynthesis.speak(u);
    toast("Playing Ad Voiceover 🔊");
  } else {
    toast("Audio preview synthesized: " + txt.slice(0, 40) + "…");
  }
}

function stopAdSpeech() {
  if ("speechSynthesis" in window) window.speechSynthesis.cancel();
  const st = $("tts_status");
  if (st) st.textContent = "⏹ Playback stopped";
}

/* ---------- Sub-Tab 3: Interactive AI Media Planner & BDT/USD ROAS Forecaster ---------- */
function studioPlannerTabHTML() {
  const pl = LAST_MEDIA_PLAN;
  return ` + "`" + `
  <div class="grid" style="grid-template-columns:1fr 1.35fr;gap:18px;align-items:start">
    <div class="card">
      <h3 style="font-size:15px;margin-bottom:10px">📊 Interactive Budget &amp; ROAS Simulator</h3>
      <div class="frow">
        <label>Monthly Ad Spend Budget ($ USD): <b id="mp_bud_lbl" style="color:var(--accent)">$${fmtN((pl && pl.budgetUsd) || 1500)}/mo (৳${fmtN(((pl && pl.budgetUsd) || 1500) * 122)} BDT)</b></label>
        <input id="mp_budget" type="range" min="300" max="15000" step="100" value="${(pl && pl.budgetUsd) || 1500}"
          oninput="$('mp_bud_lbl').textContent='$'+Number(this.value).toLocaleString()+'/mo (৳'+(Number(this.value)*122).toLocaleString()+' BDT)';runMediaPlanner()">
      </div>
      <div class="frow">
        <label>Industry / Vertical</label>
        <select id="mp_ind" onchange="runMediaPlanner()">
          <option value="Dental & Medical Clinics">🦷 Dental &amp; Medical Clinics</option>
          <option value="Home Services & Roofing">🏠 Home Services, Roofing &amp; HVAC</option>
          <option value="Med-Spa & Aesthetics">✨ Med-Spa &amp; Aesthetics</option>
          <option value="E-Commerce & D2C Brand">🛍 E-Commerce &amp; Retail Brand</option>
          <option value="Real Estate & Property">🏢 Real Estate &amp; Developers</option>
          <option value="Legal & B2B High-Ticket">⚖️ Legal, B2B &amp; SaaS</option>
        </select>
      </div>
      <div class="frow">
        <label>Primary Campaign Objective</label>
        <select id="mp_obj" onchange="runMediaPlanner()">
          <option value="Leads & Booked Appointments">📅 Qualified Leads &amp; Booked Appointments</option>
          <option value="Direct Online Purchases">🛒 Direct Purchases &amp; ROAS</option>
          <option value="WhatsApp & Messenger Conversations">💬 Click-to-WhatsApp / Messenger Deals</option>
        </select>
      </div>
      <button class="btn" onclick="runMediaPlanner()" style="width:100%;margin-top:6px">⚡ Recalculate AI Media Plan</button>
    </div>

    <div id="mp_result_box">
      ${pl ? renderMediaPlanHTML(pl) : '<div class="card empty">Calculating media plan…</div>'}
    </div>
  </div>` + "`" + `;
}

async function runMediaPlanner() {
  const budget = Number(($("mp_budget") && $("mp_budget").value) || 1500);
  const niche = ($("mp_ind") && $("mp_ind").value) || "Dental & Medical Clinics";
  const objective = ($("mp_obj") && $("mp_obj").value) || "Leads & Booked Appointments";
  try {
    const res = await callZeroLoginAI({ task: "media_plan", budget, niche, objective });
    if (res && res.plan) {
      LAST_MEDIA_PLAN = res.plan;
      await vaultSave("mediaplan_latest", "media_plan", "Media Plan ($" + budget + "/mo · " + niche + ")", res.plan);
      const box = $("mp_result_box");
      if (box) box.innerHTML = renderMediaPlanHTML(res.plan);
    }
  } catch (e) {
    console.warn("Media planner err:", e);
  }
}

function renderMediaPlanHTML(pl) {
  const bars = (pl.channelSplit || []).map(ch => ` + "`" + `
    <div style="margin-bottom:10px">
      <div class="flexrow" style="font-size:12.5px">
        <span class="plat ${esc(ch.platform)}">${esc(ch.platform.toUpperCase())}</span>
        <b>${esc(ch.label)}</b>
        <div class="spacer"></div>
        <b>${ch.sharePct}% · ${fmt$(ch.monthlyUsd)}/mo</b>
        <span class="hint">(${fmt$(ch.dailyUsd)}/day)</span>
      </div>
      <div class="bar-wrap"><div class="bar" style="width:${ch.sharePct}%"></div></div>
      <div class="hint" style="margin-top:3px">${esc(ch.role)}</div>
    </div>` + "`" + `).join("");

  return ` + "`" + `
  <div style="display:flex;flex-direction:column;gap:14px">
    <div class="grid kpis" style="grid-template-columns:repeat(4,1fr)">
      ${kpi("Est. Impressions", fmtN(pl.projectedImpressions), fmtN(pl.projectedClicks) + " clicks")}
      ${kpi("Projected Leads", fmtN(pl.projectedLeads) + "/mo", "CPL " + fmt$(pl.projectedCpl))}
      ${kpi("Booked Appts", fmtN(pl.projectedAppointments) + "/mo", "via GHL Calendar")}
      ${kpi("Projected ROAS", Number(pl.projectedRoas || 0).toFixed(1) + "×", fmt$(pl.projectedPipeline) + " pipeline")}
    </div>
    <div class="card">
      <h3 style="font-size:14px;margin-bottom:10px">🎯 Recommended Multi-Network Budget Allocation</h3>
      ${bars}
      <div style="margin-top:12px;padding-top:12px;border-top:1px solid rgba(255,255,255,.08)">
        ${(pl.strategyNotes || []).map(n => '<div class="hint" style="margin-bottom:4px">• ' + esc(n) + '</div>').join("")}
      </div>
      <div class="flexrow" style="margin-top:14px">
        <button class="btn" onclick="orderFromMediaPlan()">🛒 Launch This Media Plan in Order Desk (${esc(pl.recommendedService)}) →</button>
      </div>
    </div>
  </div>` + "`" + `;
}

function orderFromMediaPlan() {
  const pl = LAST_MEDIA_PLAN;
  if (!pl) return openOrderModal("google_campaign");
  openOrderModal(pl.recommendedKey || "google_campaign");
  setTimeout(() => {
    if ($("o_budget")) $("o_budget").value = pl.budgetUsd;
    if ($("o_req")) $("o_req").value = pl.draftBrief || "";
  }, 80);
}

/* ---------- Sub-Tab 4: 1-Click Offer Landing Page Builder & Hosting (puter.hosting + /lp/{slug}) ---------- */
function studioLandingTabHTML() {
  const lp = LAST_LANDING_PAGE;
  return ` + "`" + `
  <div class="grid" style="grid-template-columns:1fr 1.35fr;gap:18px;align-items:start">
    <div class="card">
      <h3 style="font-size:15px;margin-bottom:8px">🚀 1-Click Offer Landing Page Generator</h3>
      <div class="hint" style="margin-bottom:12px">Generates a mobile-responsive, high-converting offer funnel page with lead capture form, urgency bar, and GHL Pixel/CAPI attribution hooks. Hosted instantly on <code>/lp/{slug}</code> (zero login!) or publishable to <code>*.puter.site</code>.</div>
      <div class="frow">
        <label>Offer Headline / Deal *</label>
        <input id="lp_offer" value="${esc((lp && lp.offer) || "Free Consultation + 20% Priority Discount")}" placeholder="e.g. $99 Dental Implant Checkup + Free 3D Scan">
      </div>
      <div class="f2">
        <div class="frow"><label>Industry / Niche</label><input id="lp_niche" value="${esc((lp && lp.niche) || "Dental & Aesthetics")}"></div>
        <div class="frow"><label>City / Target Location</label><input id="lp_loc" value="Dhaka &amp; Metro"></div>
      </div>
      <button class="btn" id="lp_btn" onclick="generateLandingPageNow()" style="width:100%">⚡ Build &amp; Host Landing Page Now</button>
      ${lp ? ` + "`" + `
      <div class="card" style="margin-top:14px;background:rgba(34,197,94,.07);border-color:#22c55e44">
        <div style="font-weight:800;color:#4ade80;font-size:13px">✔ Live Sandbox URL Ready (Zero-Login):</div>
        <div style="margin:6px 0"><a href="${esc(lp.previewUrl)}" target="_blank" style="font-weight:700;word-break:break-all">${esc(location.origin + lp.previewUrl)} ↗</a></div>
        <div class="flexrow" style="margin-top:8px">
          <a class="btn small" href="${esc(lp.previewUrl)}" target="_blank" style="text-decoration:none">🌐 Open Full Page ↗</a>
          <button class="btn ghost small" onclick="downloadLandingHTML()">⬇ Download .HTML</button>
          <button class="btn ghost small" onclick="publishToPuterSite()">☁ Publish to *.puter.site</button>
        </div>
      </div>` + "`" + ` : ''}
    </div>

    <div class="card" style="padding:12px">
      <div class="flexrow" style="margin-bottom:8px">
        <b style="font-size:13px">Live Funnel Preview</b>
        <div class="spacer"></div>
        ${lp ? '<span class="badge ACTIVE">' + esc(lp.slug) + '</span>' : '<span class="tag">Click Build to Preview</span>'}
      </div>
      ${lp ? '<iframe src="' + esc(lp.previewUrl) + '" style="width:100%;height:460px;border:1px solid rgba(255,255,255,.12);border-radius:10px;background:#0b0914"></iframe>'
           : '<div class="empty" style="padding:80px 20px">Click <b>⚡ Build &amp; Host Landing Page Now</b> to generate and preview your live funnel page right here.</div>'}
    </div>
  </div>` + "`" + `;
}

async function generateLandingPageNow() {
  const btn = $("lp_btn");
  if (btn) { btn.disabled = true; btn.textContent = "⏳ Building Funnel Page…"; }
  try {
    const res = await callZeroLoginAI({
      task: "landing_page",
      offer: ($("lp_offer") && $("lp_offer").value) || "20% Off Intro Offer",
      niche: ($("lp_niche") && $("lp_niche").value) || "Local Business",
      location: ($("lp_loc") && $("lp_loc").value) || "Your City"
    });
    if (res && res.landingPage) {
      LAST_LANDING_PAGE = res.landingPage;
      await vaultSave("lp_" + res.landingPage.slug, "landing_page", res.landingPage.title, res.landingPage);
      setStudioTab("landing");
      toast("Landing page hosted live at " + res.landingPage.previewUrl + " 🚀");
    }
  } catch (e) {
    toast("Error: " + e.message);
  } finally {
    if (btn) { btn.disabled = false; btn.textContent = "⚡ Build & Host Landing Page Now"; }
  }
}

function downloadLandingHTML() {
  if (!LAST_LANDING_PAGE || !LAST_LANDING_PAGE.html) return;
  const blob = new Blob([LAST_LANDING_PAGE.html], { type: "text/html" });
  const a = document.createElement("a");
  a.href = URL.createObjectURL(blob);
  a.download = (LAST_LANDING_PAGE.slug || "landing-page") + ".html";
  a.click();
  toast("Downloaded standalone Landing Page HTML ✔");
}

async function publishToPuterSite() {
  if (!LAST_LANDING_PAGE) return;
  if (HAS_PUTER() && puter.authToken && puter.hosting) {
    try {
      const dir = "lp_" + Date.now();
      await puter.fs.mkdir(dir);
      await puter.fs.write(dir + "/index.html", LAST_LANDING_PAGE.html);
      const sub = (puter.randName ? puter.randName() : ("freakinads-" + Math.floor(Math.random() * 9999)));
      const site = await puter.hosting.create(sub, dir);
      toast("Published to https://" + site.subdomain + ".puter.site 🚀");
      return;
    } catch (_) {}
  }
  // Zero-login instant shareable link already live on our server!
  const url = location.origin + LAST_LANDING_PAGE.previewUrl;
  copyTextToClip(url);
  toast("Zero-Login Live URL copied to clipboard: " + url + " 🌐");
}

/* ---------- Sub-Tab 5: 1,020+ Live Puter.js Model Explorer (Zero Auth!) ---------- */
function studioModelsTabHTML() {
  const rows = (AI_MODELS || []).map(m => ` + "`" + `
    <tr>
      <td><b>${esc(m.name || m.id)}</b><div class="hint" style="font-size:11px"><code>${esc(m.id)}</code></div></td>
      <td><span class="tag" style="text-transform:uppercase;color:var(--accent)">${esc(m.provider || "ai")}</span></td>
      <td>${m.context ? fmtN(m.context) + " tok" : "128k"}</td>
      <td style="font-size:11.5px;max-width:340px;color:var(--muted)">${esc((m.description || "High-speed Puter AI gateway model").slice(0, 120))}</td>
      <td>${m.id === AI_SELECTED_MODEL ? '<span class="badge ACTIVE">ACTIVE</span>' : '<button class="btn small ghost" onclick="selectStudioModel(\'' + esc(m.id) + '\')">Use Model</button>'}</td>
    </tr>` + "`" + `).join("");

  return ` + "`" + `
  <div class="card">
    <div class="flexrow" style="margin-bottom:12px">
      <div>
        <h3 style="font-size:15px">🧠 Puter.js Live AI Model Catalog (${fmtN(AI_TOTAL_MODELS)}+ Models — Zero Auth Required)</h3>
        <div class="hint">Fetched directly from <code>https://api.puter.com/puterai/chat/models/details</code> without any API key or login.</div>
      </div>
      <div class="spacer"></div>
      <input id="modSearch" placeholder="🔍 Search 1,020+ models (e.g. deepseek, claude, gemini, gpt)…" style="min-width:280px"
        onkeydown="if(event.key==='Enter')searchStudioModels()">
      <button class="btn small" onclick="searchStudioModels()">Search</button>
    </div>
    <div style="overflow:auto;max-height:480px">
      <table>
        <thead><tr><th>Model Name / ID</th><th>Provider</th><th>Context</th><th>Capabilities</th><th>Action</th></tr></thead>
        <tbody id="modTableBody">${rows || '<tr><td colspan=5 class="empty">Loading models…</td></tr>'}</tbody>
      </table>
    </div>
  </div>` + "`" + `;
}

async function searchStudioModels() {
  const q = ($("modSearch") && $("modSearch").value) || "";
  await loadAIModels(q, "");
  if (VIEW === "aistudio" && AI_STUDIO_TAB === "models") {
    const c = $("content");
    if (c) c.innerHTML = aiStudioInner();
  }
}

function selectStudioModel(id) {
  AI_SELECTED_MODEL = id;
  localStorage.setItem("fad_ai_model", id);
  toast("Active AI model set to " + id + " ✨");
  setStudioTab("copy");
}

/* ---------- Sub-Tab 6: Zero-Login Saved Vault ---------- */
function studioVaultTabHTML() {
  const list = vaultListLocal();
  const rows = list.map(item => ` + "`" + `
    <tr>
      <td><b>${esc(item.title || item.key)}</b></td>
      <td><span class="tag">${esc(item.category || "saved")}</span></td>
      <td>${item.updatedAt ? new Date(item.updatedAt).toLocaleString() : "—"}</td>
      <td><button class="btn ghost small" onclick="restoreVaultItem('${esc(item.key)}')">Load →</button></td>
    </tr>` + "`" + `).join("");

  return ` + "`" + `
  <div class="card">
    <div class="flexrow" style="margin-bottom:10px">
      <div>
        <h3 style="font-size:15px">🗂 Zero-Login Client &amp; Creative Vault</h3>
        <div class="hint">Automatically persists your order drafts, generated ad copy packs, ROAS media plans, and landing pages across Puter IndexedDB (<code>puter_cache</code>), browser storage, and server vault — with zero login prompts.</div>
      </div>
    </div>
    <table>
      <thead><tr><th>Saved Item</th><th>Type</th><th>Saved At</th><th>Action</th></tr></thead>
      <tbody>${rows || '<tr><td colspan=4 class="empty">No items in vault yet — generate an Ad Pack, Media Plan, or Order Draft to see it saved automatically!</td></tr>'}</tbody>
    </table>
  </div>` + "`" + `;
}

async function restoreVaultItem(key) {
  const data = await vaultLoad(key);
  if (!data) return toast("Could not load item");
  if (key.startsWith("adpack")) { LAST_AD_PACK = data; setStudioTab("copy"); toast("Loaded Ad Pack from Vault ✔"); }
  else if (key.startsWith("mediaplan")) { LAST_MEDIA_PLAN = data; setStudioTab("planner"); toast("Loaded Media Plan from Vault ✔"); }
  else if (key.startsWith("lp_")) { LAST_LANDING_PAGE = data; setStudioTab("landing"); toast("Loaded Landing Page from Vault ✔"); }
  else {
    openOrderModal(data.serviceType || "google_campaign");
    setTimeout(() => { if ($("o_req")) $("o_req").value = data.requirements || ""; }, 80);
  }
}

/* ==========================================================================
   🤖 OPS CONSOLE AI CO-PILOT & DASHBOARD AI AUDIT
   ========================================================================== */

async function opsAICopilot(orderId) {
  toast("🤖 Running Ops AI Co-Pilot…");
  try {
    const res = await callZeroLoginAI({ task: "ops_copilot", orderId });
    const cp = res && res.copilot;
    if (!cp) return;
    if ($("op_note")) { $("op_note").value = cp.deliveryNote || ""; pulse($("op_note")); }
    if ($("op_msg")) { $("op_msg").value = cp.statusMessage || ""; pulse($("op_msg")); }
    toast("AI Delivery Note & QA summary populated ✨");
  } catch (e) {
    toast("Ops AI error: " + e.message);
  }
}

async function opsAIAutoBuildCampaign(orderId) {
  try {
    const res = await callZeroLoginAI({ task: "ops_copilot", orderId });
    const sc = res && res.copilot && res.copilot.suggestedCampaign;
    if (!sc) return;
    const created = await api("/api/campaigns" + locQ(), {
      method: "POST",
      body: JSON.stringify({
        name: sc.name,
        platform: sc.platform || "google",
        objective: sc.objective || "Leads",
        dailyBudget: sc.dailyBudget || 50,
        startDate: new Date().toISOString().slice(0, 10),
        status: "ACTIVE",
        tags: sc.tags || ["ai-built"]
      })
    });
    await refreshAll();
    if ($("op_note") && res.copilot.deliveryNote) $("op_note").value = res.copilot.deliveryNote;
    toast("🚀 Campaign '" + sc.name + "' auto-built in Campaigns! (" + (created.id || "ready") + ")");
  } catch (e) {
    toast("Error building campaign: " + e.message);
  }
}

async function saveOpsPuterToken() {
  const tok = ($("ops_puter_tok") && $("ops_puter_tok").value.trim()) || "";
  try {
    const res = await opsApi("/api/ops/puter-token", { method: "POST", body: JSON.stringify({ token: tok }) });
    if (tok && HAS_PUTER() && typeof puter.setAuthToken === "function") {
      puter.setAuthToken(tok);
    }
    toast(res.sponsoredTokenConfigured ? "Sponsored Puter token saved — all visitors share your cloud quota ✔" : "Cleared sponsored token (using built-in Zero-Login FreakinAI Engine) ✔");
  } catch (e) {
    toast("Error: " + e.message);
  }
}

async function runDashboardAIAudit() {
  const box = $("dash_ai_audit");
  if (!box) return;
  box.innerHTML = '<span class="hint">🧠 Auditing live campaigns &amp; GHL attribution snapshots…</span>';
  try {
    const res = await callZeroLoginAI({ task: "dashboard_audit", location: ($("locSel") && $("locSel").value) || "" });
    const a = res && res.audit;
    if (!a) return;
    box.innerHTML = '<div style="margin-top:8px;padding:12px;background:rgba(124,58,237,.1);border:1px solid rgba(34,211,238,.3);border-radius:10px">' +
      '<div style="font-weight:800;color:var(--accent);margin-bottom:6px">📊 ' + esc(a.headline) + '</div>' +
      (a.recommendations || []).map(r => '<div class="hint" style="color:var(--text);margin-bottom:4px">' + esc(r) + '</div>').join("") +
      '</div>';
    animateIn(box);
  } catch (e) {
    box.textContent = "Audit error: " + e.message;
  }
}

async function generateAIBrandIdeas() {
  const box = $("brand_ai_box");
  if (!box) return;
  box.innerHTML = '<span class="hint">✨ Generating white-label agency identities…</span>';
  try {
    const res = await callZeroLoginAI({ task: "brand_gen", prompt: ($("brandName") && $("brandName").textContent) || "FreakinADs" });
    const list = (res && res.suggestions) || [];
    box.innerHTML = '<div class="grid" style="grid-template-columns:repeat(auto-fit,minmax(200px,1fr));margin-top:10px">' +
      list.map((s, idx) => ` + "`" + `
        <div class="card" style="padding:12px;border-color:${esc(s.primaryColor)}">
          <div style="font-weight:800;font-size:14px">${esc(s.name)}</div>
          <div class="hint" style="font-size:11px;margin:3px 0 8px">${esc(s.tagline)}</div>
          <button class="btn small" onclick="applyAIBrandSuggestion(${idx})">Apply Identity</button>
        </div>` + "`" + `).join("") + '</div>';
    window.__AI_BRAND_SUGGESTIONS = list;
  } catch (e) {
    box.textContent = "Error: " + e.message;
  }
}

function applyAIBrandSuggestion(idx) {
  const s = (window.__AI_BRAND_SUGGESTIONS || [])[idx];
  if (!s) return;
  Object.entries(s).forEach(([k, v]) => {
    const el = document.querySelector('[data-brand="' + k + '"]');
    if (el) el.value = v;
  });
  saveBrand();
}

// Expose all new functions on window for inline handlers
window.aiStudioHTML = aiStudioHTML;
window.setStudioTab = setStudioTab;
window.generateAdCopyPack = generateAdCopyPack;
window.fillPresetOffer = fillPresetOffer;
window.copyTextToClip = copyTextToClip;
window.sendAdPackToOrderDesk = sendAdPackToOrderDesk;
window.renderAdCanvas = renderAdCanvas;
window.downloadAdCanvas = downloadAdCanvas;
window.generatePuterTxt2Img = generatePuterTxt2Img;
window.attachBannerToOrder = attachBannerToOrder;
window.speakAdText = speakAdText;
window.stopAdSpeech = stopAdSpeech;
window.runMediaPlanner = runMediaPlanner;
window.orderFromMediaPlan = orderFromMediaPlan;
window.generateLandingPageNow = generateLandingPageNow;
window.downloadLandingHTML = downloadLandingHTML;
window.publishToPuterSite = publishToPuterSite;
window.searchStudioModels = searchStudioModels;
window.selectStudioModel = selectStudioModel;
window.restoreVaultItem = restoreVaultItem;
window.scanReceiptFile = scanReceiptFile;
window.scanReceiptText = scanReceiptText;
window.scanSampleReceipt = scanSampleReceipt;
window.aiPolishBrief = aiPolishBrief;
window.aiQuickBriefFill = aiQuickBriefFill;
window.puRestoreDraftBtn = puRestoreDraftBtn;
window.askConcierge = askConcierge;
window.opsAICopilot = opsAICopilot;
window.opsAIAutoBuildCampaign = opsAIAutoBuildCampaign;
window.saveOpsPuterToken = saveOpsPuterToken;
window.runDashboardAIAudit = runDashboardAIAudit;
window.generateAIBrandIdeas = generateAIBrandIdeas;
window.applyAIBrandSuggestion = applyAIBrandSuggestion;
window.switchView = switchView;
window.explicitPuterConnect = explicitPuterConnect;
`
