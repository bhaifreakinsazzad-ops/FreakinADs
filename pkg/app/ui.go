package app

// =============================================================================
// FreakinADs — ui.go : embedded white-label single-page app (vanilla JS).
// Brand values are injected via string replacement (never fmt %) so CSS/JS
// percent signs and backticks survive untouched.
// =============================================================================

import (
	"encoding/json"
	"html"
	"net/http"
	"os"
	"regexp"
	"strings"
)

func readFile(p string) ([]byte, error)  { return os.ReadFile(p) }
func writeFile(p string, b []byte) error { return os.WriteFile(p, b, 0o644) }

// ServeIndex renders the SPA shell with the current brand baked in for a
// branded first paint; the app then re-syncs live from /api/brand.
func ServeIndex(w http.ResponseWriter, b BrandConfig) {
	page := strings.NewReplacer(
		"@@NAME@@", html.EscapeString(b.Name),
		"@@EMOJI@@", html.EscapeString(b.FaviconEmoji),
		"@@PRIMARY@@", sanitizeHex(b.PrimaryColor),
		"@@ACCENT@@", sanitizeHex(b.AccentColor),
		"@@SIDEBAR@@", sanitizeHex(b.SidebarBg),
		"@@BG@@", sanitizeHex(b.BackgroundColor),
		"@@SURFACE@@", sanitizeHex(b.SurfaceColor),
		"@@TEXT@@", sanitizeHex(b.TextColor),
		"@@MUTED@@", sanitizeHex(b.MutedColor),
		"@@BRANDJSON@@", brandJSON(b),
	).Replace(shellHTML + jsCore + pageTail)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(page))
}

// sanitizeHex only allows plain hex colors into CSS output.
var hexColorRx = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)

func sanitizeHex(c string) string {
	if !hexColorRx.MatchString(c) {
		return "#7C3AED"
	}
	return c
}

func brandJSON(b BrandConfig) string {
	data, err := json.Marshal(b)
	if err != nil {
		return "{}"
	}
	// "</script>" safety inside JSON strings
	return strings.ReplaceAll(string(data), "</", "<\\/")
}

const shellHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>@@NAME@@ — Ads Manager</title>
<link rel="icon" href="data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'><text y='.9em' font-size='90'>@@EMOJI@@</text></svg>">
<!-- anime.js — UI motion engine (graceful no-op if offline) -->
<script src="https://cdn.jsdelivr.net/npm/animejs@3.2.2/lib/anime.min.js"></script>
<!-- Puter.js — auth, cloud storage & AI for the client portal -->
<script src="https://js.puter.com/v2/"></script>
<style>
:root{
  --primary:@@PRIMARY@@; --accent:@@ACCENT@@; --sidebar:@@SIDEBAR@@; --bg:@@BG@@; --surface:@@SURFACE@@; --text:@@TEXT@@; --muted:@@MUTED@@;
  --radius:14px; --shadow:0 8px 30px rgba(0,0,0,.35);
}
*{box-sizing:border-box;margin:0;padding:0}
body{font-family:'Inter','Segoe UI',system-ui,sans-serif;background:var(--bg);color:var(--text);min-height:100vh}
a{color:var(--accent)}
#app{display:flex;min-height:100vh}
/* Sidebar */
.rail{width:230px;background:var(--sidebar);padding:18px 12px;display:flex;flex-direction:column;gap:4px;position:sticky;top:0;height:100vh;border-right:1px solid rgba(255,255,255,.06)}
.logo{display:flex;align-items:center;gap:10px;padding:8px 10px 18px}
.logo .mark{width:38px;height:38px;border-radius:10px;background:linear-gradient(135deg,var(--primary),var(--accent));display:flex;align-items:center;justify-content:center;font-weight:800;font-size:13px;color:#fff;box-shadow:var(--shadow)}
.logo .nm{font-weight:800;font-size:17px;letter-spacing:.3px}
.logo .tg{font-size:10.5px;color:var(--muted)}
.navbtn{display:flex;align-items:center;gap:10px;width:100%;text-align:left;background:none;border:0;color:var(--text);opacity:.75;padding:10px 12px;border-radius:10px;cursor:pointer;font-size:13.5px;font-weight:600}
.navbtn:hover{background:rgba(255,255,255,.06);opacity:1}
.navbtn.active{background:linear-gradient(90deg,var(--primary),transparent 140%);opacity:1;box-shadow:inset 0 0 0 1px rgba(255,255,255,.12)}
.rail .foot{margin-top:auto;font-size:10.5px;color:var(--muted);padding:10px;line-height:1.5}
/* Main */
.main{flex:1;display:flex;flex-direction:column;min-width:0}
.topbar{display:flex;align-items:center;gap:14px;padding:14px 26px;border-bottom:1px solid rgba(255,255,255,.07);background:rgba(0,0,0,.15);backdrop-filter:blur(6px);position:sticky;top:0;z-index:5}
.topbar h1{font-size:18px;font-weight:800}
.spacer{flex:1}
.pill{font-size:11px;font-weight:700;padding:5px 11px;border-radius:999px;border:1px solid rgba(255,255,255,.15)}
.pill.live{color:#4ade80;border-color:#22c55e55;background:#22c55e14}
.pill.demo{color:#fbbf24;border-color:#f59e0b55;background:#f59e0b14}
select,input,textarea{background:var(--surface);color:var(--text);border:1px solid rgba(255,255,255,.14);border-radius:9px;padding:9px 11px;font-size:13.5px;outline:none}
select:focus,input:focus{border-color:var(--accent)}
button.btn{background:linear-gradient(135deg,var(--primary),var(--accent));color:#fff;border:0;border-radius:9px;padding:9px 16px;font-weight:700;font-size:13px;cursor:pointer;box-shadow:var(--shadow)}
button.btn.ghost{background:transparent;border:1px solid rgba(255,255,255,.18);color:var(--text);box-shadow:none}
button.btn.danger{background:linear-gradient(135deg,#ef4444,#b91c1c)}
button.btn.small{padding:5px 10px;font-size:11.5px;border-radius:7px}
.content{padding:24px 26px;display:flex;flex-direction:column;gap:20px}
/* Cards & grids */
.grid{display:grid;gap:16px}
.kpis{grid-template-columns:repeat(auto-fit,minmax(170px,1fr))}
.card{background:var(--surface);border:1px solid rgba(255,255,255,.08);border-radius:var(--radius);padding:16px;box-shadow:var(--shadow)}
.kpi .lbl{font-size:11px;text-transform:uppercase;letter-spacing:1px;color:var(--muted);font-weight:700}
.kpi .val{font-size:26px;font-weight:800;margin-top:6px}
.kpi .sub{font-size:11.5px;color:var(--muted);margin-top:3px}
.bar-wrap{height:6px;background:rgba(255,255,255,.08);border-radius:99px;margin-top:10px;overflow:hidden}
.bar{height:100%;background:linear-gradient(90deg,var(--primary),var(--accent));border-radius:99px;transition:width .5s}
/* Tables */
table{width:100%;border-collapse:collapse;font-size:13px}
th{color:var(--muted);text-align:left;font-size:11px;text-transform:uppercase;letter-spacing:.8px;padding:9px 10px;border-bottom:1px solid rgba(255,255,255,.1)}
td{padding:11px 10px;border-bottom:1px solid rgba(255,255,255,.05)}
tr:hover td{background:rgba(255,255,255,.03)}
.badge{display:inline-block;font-size:10.5px;font-weight:800;padding:3px 9px;border-radius:99px;letter-spacing:.4px}
.badge.ACTIVE{background:#22c55e22;color:#4ade80}
.badge.PAUSED{background:#f59e0b22;color:#fbbf24}
.badge.DRAFT{background:#64748b33;color:#a3adbd}
.badge.COMPLETED{background:#3b82f622;color:#93c5fd}
.badge.CONNECTED{background:#22c55e22;color:#4ade80}
.badge.NEEDS_REAUTH{background:#ef444422;color:#f87171}
.plat{font-weight:700;font-size:11px;padding:3px 9px;border-radius:7px}
.plat.google{background:#4285F422;color:#8ab4f8}.plat.facebook{background:#1877F222;color:#7baaf7}
.plat.tiktok{background:#22d3ee22;color:#67e8f9}.plat.linkedin{background:#0a66c222;color:#7aa7e0}
.tag{display:inline-block;font-size:10px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.1);color:var(--muted);border-radius:6px;padding:2px 7px;margin-right:4px}
.roi-good{color:#4ade80;font-weight:800}.roi-mid{color:#fbbf24;font-weight:800}.roi-bad{color:#f87171;font-weight:800}
/* Modal */
.modal-bg{position:fixed;inset:0;background:rgba(0,0,0,.6);display:none;align-items:center;justify-content:center;z-index:50;backdrop-filter:blur(3px)}
.modal-bg.open{display:flex}
.modal{background:var(--surface);border:1px solid rgba(255,255,255,.12);border-radius:16px;padding:22px;width:min(560px,92vw);max-height:88vh;overflow:auto;box-shadow:var(--shadow)}
.modal h3{margin-bottom:14px;font-size:16px}
.frow{display:flex;flex-direction:column;gap:5px;margin-bottom:12px}
.frow label{font-size:11px;font-weight:700;color:var(--muted);text-transform:uppercase;letter-spacing:.6px}
.frow input,.frow select{width:100%}
.f2{display:grid;grid-template-columns:1fr 1fr;gap:12px}
.colorrow{display:grid;grid-template-columns:1fr 1fr;gap:10px}
.hint{font-size:11.5px;color:var(--muted);line-height:1.55}
.toast{position:fixed;bottom:22px;right:22px;background:var(--surface);border:1px solid var(--accent);color:var(--text);padding:12px 18px;border-radius:12px;font-size:13px;font-weight:600;box-shadow:var(--shadow);opacity:0;transform:translateY(12px);transition:.3s;z-index:99;pointer-events:none}
.toast.show{opacity:1;transform:none}
.empty{padding:34px;text-align:center;color:var(--muted)}
h2.sec{font-size:14px;text-transform:uppercase;letter-spacing:1.2px;color:var(--muted)}
.flexrow{display:flex;gap:10px;align-items:center;flex-wrap:wrap}
/* Order tracker */
.tracker{display:flex;align-items:flex-start;margin:16px 0 8px;overflow-x:auto;padding-bottom:6px}
.tstep{display:flex;flex-direction:column;align-items:center;gap:5px;min-width:92px;font-size:10px;font-weight:700;color:var(--muted);text-align:center}
.tstep>span{max-width:96px;line-height:1.3}
.tstep:before{content:"";width:26px;height:26px;border-radius:50%;border:2px solid rgba(255,255,255,.18);background:var(--surface);display:block;margin-bottom:2px}
.tstep.done:before{background:linear-gradient(135deg,var(--primary),var(--accent));border-color:transparent}
.tstep.cur{color:var(--text)}
.tstep.cur:before{border-color:var(--accent);box-shadow:0 0 0 4px rgba(255,255,255,.06);animation:pulse 1.6s infinite}
.tline{flex:1;min-width:18px;height:2px;background:rgba(255,255,255,.12);margin:13px 4px 0}
@keyframes pulse{0%,100%{opacity:1}50%{opacity:.5}}
.tlt{display:flex;flex-direction:column;gap:10px;margin-top:8px}
.tlrow{display:flex;gap:10px;align-items:flex-start}
.tldot{width:9px;height:9px;border-radius:50%;background:var(--accent);margin-top:5px;flex-shrink:0}
/* Platform health board */
.dot{width:12px;height:12px;border-radius:50%;display:inline-block}
.dot-ok{background:#4ade80;box-shadow:0 0 0 4px rgba(74,222,128,.18);animation:pulse 1.6s infinite}
.dot-warn{background:#fbbf24;box-shadow:0 0 0 4px rgba(251,191,36,.15)}
.dot-bad{background:#f87171;box-shadow:0 0 0 4px rgba(248,113,113,.15)}
.rawjson{font-size:11px;background:rgba(0,0,0,.25);border-radius:8px;padding:10px;overflow:auto;color:var(--muted);white-space:pre-wrap;word-break:break-all}
.plat-card{transition:transform .25s cubic-bezier(.16,1,.3,1),box-shadow .25s}
.plat-card:hover{transform:translateY(-4px);box-shadow:0 14px 40px rgba(0,0,0,.5)}
@media(max-width:860px){.rail{display:none}}
</style>
</head>
<body>
<div id="app">
  <aside class="rail">
    <div class="logo"><div class="mark" id="logoMark">F!</div><div><div class="nm" id="brandName">…</div><div class="tg" id="brandTag">…</div></div></div>
    <button class="navbtn active" data-view="dashboard">📊 Dashboard</button>
    <button class="navbtn" data-view="campaigns">🚀 Campaigns</button>
    <button class="navbtn" data-view="accounts">🔗 Ad Accounts</button>
    <button class="navbtn" data-view="snapshots">🧾 Attribution</button>
    <button class="navbtn" data-view="platforms">🛰 Platform Health</button>
    <button class="navbtn" data-view="orders">🛒 Order Desk</button>
    <button class="navbtn" data-view="wallet">💳 FreakinWallet <span class="pill" style="font-size:9px;padding:2px 6px;margin-left:auto;color:#22d3ee;border-color:#22d3ee44;background:#22d3ee14">SOON</span></button>
    <button class="navbtn" data-view="ops">🛠 Ops Console</button>
    <button class="navbtn" data-view="branding">🎨 My Branding</button>
    <div class="foot" id="railFoot"></div>
  </aside>
  <div class="main">
    <div class="topbar">
      <h1 id="viewTitle">Dashboard</h1>
      <select id="locSel" title="Client sub-account"></select>
      <div class="spacer"></div>
      <span class="pill" id="connPill">…</span>
      <button class="btn ghost small" onclick="refreshAll()">⟳ Refresh</button>
    </div>
    <div class="content" id="content"><div class="empty">Loading…</div></div>
  </div>
</div>

<!-- Campaign create modal -->
<div class="modal-bg" id="campModal"><div class="modal">
  <h3>➕ New Campaign <span style="font-size:11px;color:var(--muted)">(pushes to GHL Ads Manager)</span></h3>
  <div class="frow"><label>Campaign name</label><input id="c_name" placeholder="e.g. Summer Roof Specials — Search"></div>
  <div class="f2">
    <div class="frow"><label>Platform</label><select id="c_platform"><option value="google">Google Ads</option><option value="facebook">Meta (FB/IG)</option><option value="tiktok">TikTok</option><option value="linkedin">LinkedIn</option></select></div>
    <div class="frow"><label>Objective</label><select id="c_obj"><option>Leads</option><option>Bookings</option><option>Purchase</option><option>Awareness</option></select></div>
  </div>
  <div class="f2">
    <div class="frow"><label>Daily budget ($)</label><input id="c_budget" type="number" min="1" value="50"></div>
    <div class="frow"><label>Start date</label><input id="c_start" type="date"></div>
  </div>
  <div class="frow"><label>Ad account ID (optional)</label><input id="c_account" placeholder="act-…"></div>
  <div class="flexrow" style="margin-top:8px"><button class="btn" onclick="submitCampaign()">Create Campaign</button><button class="btn ghost" onclick="closeModal('campModal')">Cancel</button></div>
</div></div>

<!-- Detail drawer modal -->
<div class="modal-bg" id="detailModal"><div class="modal" style="width:min(680px,94vw)">
  <h3 id="d_title">Campaign</h3>
  <div id="d_body"></div>
  <div class="flexrow" style="margin-top:14px">
    <button class="btn small" id="d_toggle">⏸ Pause</button>
    <button class="btn danger small" id="d_delete">🗑 Delete</button>
    <div class="spacer"></div>
    <button class="btn ghost" onclick="closeModal('detailModal')">Close</button>
  </div>
</div></div>

<!-- New order modal (client Order Desk) -->
<div class="modal-bg" id="orderModal"><div class="modal" style="width:min(640px,94vw)">
  <h3>🛒 Place a Custom Ad Request</h3>
  <div class="hint" style="margin-bottom:12px">Pick a service, describe what you want — our production pipeline confirms instantly and you can track every step right here.</div>
  <div class="f2">
    <div class="frow"><label>Your name *</label><input id="o_name" placeholder="Jane Doe"></div>
    <div class="frow"><label>Email * (used to track orders)</label><input id="o_email" type="email" placeholder="jane@company.com"></div>
  </div>
  <div class="f2">
    <div class="frow"><label>Company</label><input id="o_company" placeholder="Acme Co."></div>
    <div class="frow"><label>Client sub-account</label><select id="o_loc"><option value="">— not linked —</option></select></div>
  </div>
  <div class="frow"><label>Service *</label><select id="o_service"></select></div>
  <div class="f2">
    <div class="frow"><label>Quantity</label><input id="o_qty" type="number" min="1" value="1"></div>
    <div class="frow"><label>Priority</label><select id="o_prio"><option value="LOW">Low (4 days)</option><option value="MEDIUM" selected>Medium (2 days)</option><option value="HIGH">High (24h)</option><option value="URGENT">Urgent (6h · express)</option></select></div>
  </div>
  <div class="frow"><label>Ad budget (monthly, $)</label><input id="o_budget" type="number" min="0" placeholder="e.g. 1500"></div>
  <div class="frow"><label>Describe your custom request *</label><textarea id="o_req" rows="4" placeholder="Offer, target audience, geography, angles, deadlines, links to creatives…"></textarea></div>
  <div class="frow"><label>Attachments / links (comma separated)</label><input id="o_files" placeholder="https://drive.google.com/…"></div>
  <div class="card" id="o_preview" style="margin-bottom:12px;font-size:13px"></div>

  <!-- Bangladeshi Payment Option (Bangla QR / Pathao Pay) -->
  <div class="card" style="margin-bottom:14px;background:rgba(34,211,238,.04);border-color:rgba(34,211,238,.25);padding:14px">
    <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:8px">
      <div style="display:flex;align-items:center;gap:6px">
        <span style="font-size:16px">🇧🇩</span>
        <b style="font-size:12.5px;color:#22D3EE">Payment Method</b>
      </div>
      <span class="pill" style="font-size:10px;color:#4ade80;border-color:#22c55e44;background:#22c55e14">Bangla QR Interoperable</span>
    </div>
    <div class="frow">
      <select id="o_pay_method" onchange="togglePayMethod()">
        <option value="bangla_qr" selected>⚡ Scan Bangla QR (Pathao Pay / bKash / Nagad / Bank Apps)</option>
        <option value="invoice">📄 Pay Later / Agency Invoice (GoHighLevel)</option>
      </select>
    </div>
    <div id="bangla_qr_box" style="margin-top:10px;padding:12px;background:rgba(0,0,0,.3);border-radius:10px;border:1px solid rgba(255,255,255,.06)">
      <div style="display:flex;flex-wrap:wrap;gap:14px;align-items:center">
        <div style="background:#fff;padding:6px;border-radius:10px;display:inline-block;box-shadow:0 6px 20px rgba(0,0,0,.5);flex-shrink:0">
          <img src="/api/payment-qr" alt="Bangla QR" style="width:125px;height:125px;display:block;border-radius:6px;object-fit:cover">
        </div>
        <div style="flex:1;min-width:200px;font-size:12px;line-height:1.5">
          <div style="font-weight:700;color:#EDE9FE;font-size:13px;margin-bottom:2px">Scan & Pay with Any Bangladeshi App</div>
          <div class="hint">Works seamlessly with <b>Pathao Pay, bKash, Nagad, Rocket, Upay</b>, and all Bangla QR banking apps (Citytouch, EBL, BRAC Astha, etc.).</div>
          <div id="o_bdt_calc" style="margin-top:6px;font-size:13px;font-weight:800;color:#4ADE80">Payable: ৳ … BDT ($… USD)</div>
        </div>
      </div>
      <div class="f2" style="margin-top:12px">
        <div class="frow"><label>Transaction ID (TrxID) *</label><input id="o_trx" placeholder="e.g. BL84K92X1M (after payment)"></div>
        <div class="frow"><label>Sender Mobile / Account No. *</label><input id="o_sender_phone" placeholder="017XXXXXXXX"></div>
      </div>
      <div class="hint" style="font-size:11px;margin-top:4px">Your TrxID will be verified automatically by the agency team upon intake.</div>
    </div>
  </div>

  <div class="flexrow"><button class="btn" onclick="submitOrder()">⚡ Submit Request</button><button class="btn ghost" onclick="closeModal('orderModal')">Cancel</button></div>
</div></div>

<!-- Standalone Payment Modal (Bangla QR / Pathao Pay) -->
<div class="modal-bg" id="payModal"><div class="modal" style="width:min(480px,94vw)">
  <h3>⚡ Scan & Pay via Bangla QR</h3>
  <div class="hint" style="margin-bottom:12px">Works with <b>Pathao Pay, bKash, Nagad, Rocket</b>, and all Bangladeshi bank apps.</div>
  <div style="background:#fff;padding:8px;border-radius:12px;margin:0 auto 12px;width:fit-content;box-shadow:0 8px 24px rgba(0,0,0,.5)">
    <img src="/api/payment-qr" alt="Bangla QR" style="width:190px;height:190px;display:block;border-radius:8px;object-fit:cover">
  </div>
  <div id="pay_modal_amount" style="text-align:center;font-size:14.5px;font-weight:800;color:#4ADE80;margin-bottom:12px"></div>
  <input type="hidden" id="p_order_id">
  <div class="frow"><label>Transaction ID (TrxID) *</label><input id="p_trx" placeholder="e.g. BL84K92X1M (from confirmation SMS/app)"></div>
  <div class="frow"><label>Sender Mobile Number *</label><input id="p_phone" placeholder="017XXXXXXXX"></div>
  <div class="flexrow" style="margin-top:14px">
    <button class="btn" onclick="submitPayModal()">Confirm Payment Sent ➤</button>
    <button class="btn ghost" onclick="closeModal('payModal')">Close</button>
  </div>
</div></div>

<!-- Ops fulfill modal -->
<div class="modal-bg" id="opsModal"><div class="modal" style="width:min(760px,95vw)">
  <h3 id="op_title">Order</h3>
  <div id="op_body"></div>
  <div class="flexrow" style="margin-top:14px">
    <button class="btn small" id="op_next">▶ Next stage</button>
    <button class="btn ghost small" id="op_deliver">📦 Deliver</button>
    <button class="btn danger small" id="op_cancel">✖ Cancel</button>
    <div class="spacer"></div>
    <button class="btn ghost" onclick="closeModal('opsModal')">Close</button>
  </div>
</div></div>

<div class="toast" id="toast"></div>

<script type="application/json" id="branddata">@@BRANDJSON@@</script>
<script>`

const jsCore = `
"use strict";
let BRAND={}, STATUS={}, CAMPS=[], ACCOUNTS=[], LOCS=[], SNAPSHOTS=[], VIEW="dashboard", CUR=null;
let CATALOG=[], MYORDERS=[], OPSORDERS=[], OPSSTATS=null, OPS_TOKEN=localStorage.getItem("fad_ops_token")||"";
let TRACK_ID=new URLSearchParams(location.search).get("track")||"";

const $=id=>document.getElementById(id);
const fmt$=(n)=>"$"+Number(n||0).toLocaleString(undefined,{maximumFractionDigits:2});
const fmtN=(n)=>Number(n||0).toLocaleString();
const esc=(s)=>String(s??"").replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
async function api(path,opts={}){
  const ctrl=new AbortController();
  const tid=setTimeout(()=>ctrl.abort(),12000);
  try{
    const r=await fetch(path,{headers:{"Content-Type":"application/json"},signal:ctrl.signal,...opts});
    clearTimeout(tid);
    const j=await r.json();
    if(!r.ok)throw new Error(j.error||r.status);
    return j;
  }catch(err){
    clearTimeout(tid);
    throw err;
  }
}
async function opsApi(path,opts={}){opts.headers={"Content-Type":"application/json","X-Ops-Token":OPS_TOKEN,...(opts.headers||{})};return api(path,opts);}
function toast(msg){const t=$("toast");if(!t)return;t.textContent=msg;t.classList.add("show");setTimeout(()=>t.classList.remove("show"),2600);}
function openModal(id){const el=$(id);if(el)el.classList.add("open");popModal(id);}function closeModal(id){const el=$(id);if(el)el.classList.remove("open")}
function roiClass(v){return v>=10?"roi-good":v>=4?"roi-mid":"roi-bad";}

function applyBrand(b){if(!b)return;BRAND=b;document.title=b.name+" — Ads Manager";
  const bn=$("brandName");if(bn)bn.textContent=b.name;
  const bt=$("brandTag");if(bt)bt.textContent=b.tagline;
  const lm=$("logoMark");if(lm)lm.textContent=b.logoText||(b.name?b.name.slice(0,2):"FA");
  const rf=$("railFoot");if(rf)rf.innerHTML=` + "`" + `<b>${esc(b.owner)}</b><br>${esc(b.resaleNote)}<br><a href="${esc(b.websiteUrl)}" target="_blank">${esc(b.domain)}</a><br>v${esc(b.version)} · ${esc(b.supportEmail)}` + "`" + `;
  const root=document.documentElement.style;
  if(b.primaryColor)root.setProperty("--primary",b.primaryColor);
  if(b.accentColor)root.setProperty("--accent",b.accentColor);
  if(b.sidebarBg)root.setProperty("--sidebar",b.sidebarBg);
  if(b.backgroundColor)root.setProperty("--bg",b.backgroundColor);
  if(b.surfaceColor)root.setProperty("--surface",b.surfaceColor);
  if(b.textColor)root.setProperty("--text",b.textColor);
  if(b.mutedColor)root.setProperty("--muted",b.mutedColor);}
try{const bd=$("branddata");if(bd&&bd.textContent){BRAND=JSON.parse(bd.textContent);applyBrand(BRAND);}}catch(_){}

async function loadShell(){
  try{BRAND=await api("/api/brand");applyBrand(BRAND);}catch(e){console.warn(e);}
  try{
    STATUS=await api("/api/status");
    const p=$("connPill");if(p){p.textContent=STATUS.connected?"● LIVE · GHL":"● DEMO MODE";p.className="pill "+(STATUS.connected?"live":"demo");}
  }catch(e){console.warn(e);}
  try{
    LOCS=await api("/api/locations");
    const sel=$("locSel");if(sel){sel.innerHTML='<option value="">All Clients (Agency)</option>'+(LOCS||[]).map(l=>` + "`" + `<option value="${esc(l.id)}">${esc(l.name)}</option>` + "`" + `).join("");
    sel.onchange=refreshAll;}
  }catch(e){console.warn(e);}
}

async function refreshAll(){
  const q=locQ();
  try{
    const [c,a,s]=await Promise.allSettled([api("/api/campaigns"+q),api("/api/adaccounts"+q),api("/api/snapshots"+q)]);
    CAMPS=c.status==="fulfilled"&&Array.isArray(c.value)?c.value:[];
    ACCOUNTS=a.status==="fulfilled"&&Array.isArray(a.value)?a.value:[];
    SNAPSHOTS=s.status==="fulfilled"&&Array.isArray(s.value)?s.value:[];
  }catch(e){toast("API error: "+e.message);}
  try{
    render();
  }catch(err){
    console.error("render error:",err);
    const c=$("content");if(c)c.innerHTML='<div class="card"><h3>Display error</h3><p class="hint">'+esc(err.message)+'</p><button class="btn small" onclick="refreshAll()">Retry</button></div>';
  }
}
function locQ(){const el=$("locSel");const v=el?el.value:"";return v?("?location="+encodeURIComponent(v)):"";}

document.querySelectorAll(".navbtn").forEach(b=>b.onclick=()=>{VIEW=b.dataset.view;
  document.querySelectorAll(".navbtn").forEach(x=>x.classList.toggle("active",x===b));render();});

function setViewTitle(){$("viewTitle").textContent={dashboard:"Dashboard",campaigns:"Campaigns",accounts:"Connected Ad Accounts",snapshots:"Attribution Snapshots",platforms:"Platform Health — Google · Meta · TikTok · LinkedIn",orders:"Order Desk — Request Custom Ads",wallet:"FreakinWallet — Agency Ad Budget Hub (Coming Soon)",ops:"Ops Console — Fulfillment (Agency Only)",branding:"My Branding — White-Label Studio"}[VIEW];}

function render(){setViewTitle();const c=$("content");
  if(VIEW==="dashboard")c.innerHTML=dashHTML();
  else if(VIEW==="campaigns")c.innerHTML=campsHTML();
  else if(VIEW==="accounts")c.innerHTML=accountsHTML();
  else if(VIEW==="snapshots")c.innerHTML=snapHTML();
  else if(VIEW==="platforms"){platformsHTML();return;}
  else if(VIEW==="orders"){ordersHTML();return;}
  else if(VIEW==="wallet"){c.innerHTML=walletHTML();animateIn(c);return;}
  else if(VIEW==="ops"){opsHTML();return;}
  else c.innerHTML=brandHTML();
  if(VIEW==="dashboard")drawCharts();
  animateIn(c);}

/* ---------- anime.js motion layer (graceful no-op if CDN offline) ---------- */
function hasAnime(){return typeof window.anime==="function";}
function animateIn(scope){
  if(!hasAnime())return;
  const cards=(scope||document).querySelectorAll(".card,.kpi,.navbtn");
  window.anime({targets:cards,opacity:[0,1],translateY:[16,0],scale:[.97,1],
    delay:window.anime.stagger(28,{start:40}),duration:520,easing:"easeOutExpo"});
}
function pulse(el){if(hasAnime()&&el)window.anime({targets:el,scale:[1,1.06,1],duration:450,easing:"easeInOutQuad"});}
function shake(el){if(hasAnime()&&el)window.anime({targets:el,translateX:[-8,8,-6,6,-3,3,0],duration:420,easing:"easeInOutSine"});}
function popModal(id){if(!hasAnime())return;const m=document.querySelector("#"+id+" .modal");
  if(m)window.anime({targets:m,opacity:[0,1],scale:[.9,1],translateY:[24,0],duration:420,easing:"easeOutExpo"});}
function celebrate(){ // confetti burst on deliveries / order confirmations
  if(!hasAnime()||!document.body)return;
  const cols=["#7C3AED","#22D3EE","#f472b6","#facc15","#4ade80"];
  for(let i=0;i<36;i++){
    const d=document.createElement("div");
    d.style.cssText="position:fixed;z-index:999;left:50%;top:40%;width:9px;height:14px;border-radius:2px;pointer-events:none;background:"+cols[i%5];
    document.body.appendChild(d);
    window.anime({targets:d,translateX:()=>window.anime.random(-420,420),translateY:()=>window.anime.random(-320,420),
      rotate:()=>window.anime.random(-540,540),opacity:[1,0],duration:window.anime.random(900,1500),easing:"easeOutExpo",
      complete:()=>d.remove()});
  }
}
// KPI count-up + animated progress bars whenever content re-renders
function fxKpis(){
  if(!hasAnime())return;
  document.querySelectorAll(".kpi .val").forEach(v=>{
    const txt=v.textContent;if(v.dataset.counted)return;
    const m=/^(\$?)[\d,.]+(?!\s*\/)/.exec(txt.replace(/[^\d.,]/g,"")); // skip ratio KPIs like "3 / 4"
    if(!m)return;const num=parseFloat(m[0].replace(/,/g,""));if(isNaN(num)||num<=0)return;
    v.dataset.counted="1";
    const dec=(m[0].split(".")[1]||"").length,suf=txt.slice(txt.indexOf(m[0])+m[0].length);
    const o={n:0};window.anime({targets:o,n:num,duration:900,easing:"easeOutExpo",round:dec?undefined:100,update:()=>{
      v.textContent=m[1]+o.n.toLocaleString(undefined,{minimumFractionDigits:dec,maximumFractionDigits:dec})+suf;}});
  });
  document.querySelectorAll(".bar").forEach(b=>{const w=b.style.width;b.style.width="0%";requestAnimationFrame(()=>{b.style.transition="width 1s cubic-bezier(.16,1,.3,1)";b.style.width=w;});});
}
let FXQ=null;
function startFxLoop(){if(FXQ)return;FXQ=setInterval(fxKpis,1400);}

/* ---------- Dashboard ---------- */
function totals(){return CAMPS.reduce((a,c)=>{a.spend+=c.spend;a.imp+=c.impressions;a.clicks+=c.clicks;a.leads+=c.leads;a.pipe+=c.pipelineValue;a.appt+=(c.appointments||0);return a;},{spend:0,imp:0,clicks:0,leads:0,pipe:0,appt:0});}
function dashHTML(){
  const t=totals(),roi=t.spend?(t.pipe/t.spend):0,ctr=t.imp?(t.clicks/t.imp*100):0,cpl=t.leads?(t.spend/t.leads):0;
  const byLoc={};CAMPS.forEach(c=>{(byLoc[c.locationName]=byLoc[c.locationName]||{spend:0,pipe:0});byLoc[c.locationName].spend+=c.spend;byLoc[c.locationName].pipe+=c.pipelineValue;});
  const maxPipe=Math.max(1,...Object.values(byLoc).map(v=>v.pipe));
  const clientRows=Object.entries(byLoc).sort((a,b)=>b[1].pipe-a[1].pipe).map(([n,v])=>` + "`" + `
    <div class="card"><div style="font-weight:700;font-size:13px">${esc(n)}</div>
    <div class="kpi"><div class="sub">Spend ${fmt$(v.spend)} · Pipeline ${fmt$(v.pipe)}</div></div>
    <div class="bar-wrap"><div class="bar" style="width:${(v.pipe/maxPipe*100).toFixed(1)}%"></div></div></div>` + "`" + `).join("");
  const top=[...CAMPS].sort((a,b)=>b.roi-a.roi).slice(0,5).map(c=>` + "`" + `<tr><td><b>${esc(c.name)}</b></td><td><span class="badge ${c.status}">${c.status}</span></td><td>${fmt$(c.spend)}</td><td>${fmtN(c.leads)}</td><td class="${roiClass(c.roi)}">${c.roi.toFixed(1)}×</td></tr>` + "`" + `).join("");
  return ` + "`" + `
  <div class="grid kpis">
    ${kpi("Total Spend",fmt$(t.spend),"across "+CAMPS.length+" campaigns")}
    ${kpi("Pipeline Value",fmt$(t.pipe),"GHL-attributed revenue")}
    ${kpi("ROAS",roi.toFixed(2)+"×",roi>=5?"crushing it 🚀":"room to scale")}
    ${kpi("Leads",fmtN(t.leads),fmtN(t.appt)+" appointments")}
    ${kpi("CTR",ctr.toFixed(2)+"%","CPL "+fmt$(cpl))}
  </div>
  <div class="grid" style="grid-template-columns:1.2fr .8fr">
    <div class="card"><h2 class="sec" style="margin-bottom:10px">Spend vs Pipeline by Client</h2><canvas id="chartBar" height="150"></canvas></div>
    <div class="card"><h2 class="sec" style="margin-bottom:10px">Budget Split by Platform</h2><canvas id="chartPie" height="150"></canvas></div>
  </div>
  <h2 class="sec">Client Sub-Accounts</h2>
  <div class="grid" style="grid-template-columns:repeat(auto-fit,minmax(220px,1fr))">${clientRows||'<div class="empty">No clients yet.</div>'}</div>
  <div class="card"><h2 class="sec" style="margin-bottom:8px">Top Performers</h2><table><thead><tr><th>Campaign</th><th>Status</th><th>Spend</th><th>Leads</th><th>ROAS</th></tr></thead><tbody>${top}</tbody></table></div>` + "`" + `;
}
function kpi(l,v,s){return ` + "`" + `<div class="card kpi"><div class="lbl">${l}</div><div class="val">${v}</div><div class="sub">${s}</div></div>` + "`" + `;}

function drawCharts(){
  const bc=$("chartBar"),pc=$("chartPie");if(!bc)return;
  const byLoc={};CAMPS.forEach(c=>{(byLoc[c.locationName]=byLoc[c.locationName]||{spend:0,pipe:0});byLoc[c.locationName].spend+=c.spend;byLoc[c.locationName].pipe+=c.pipelineValue;});
  const names=Object.keys(byLoc);
  barChart(bc,names.map(n=>byLoc[n].spend),names.map(n=>byLoc[n].pipe),names,BRAND.primaryColor,BRAND.accentColor);
  const plat={};CAMPS.forEach(c=>plat[c.platform]=(plat[c.platform]||0)+c.dailyBudget);
  pieChart(pc,Object.keys(plat),Object.values(plat));
}
function barChart(cv,a,b,labels,c1,c2){const x=cv.getContext("2d");const W=cv.width=cv.clientWidth;const H=cv.height=170;x.clearRect(0,0,W,H);
  const max=Math.max(1,...a,...b),pad=28,gw=W/(labels.length*2+labels.length);
  x.font="11px Inter";x.fillStyle="#9a8fb8";
  labels.forEach((l,i)=>{const gx=pad+i*(W-pad*2)/labels.length;
    x.fillStyle=c1;x.fillRect(gx,H-18-(a[i]/max)*(H-40),gw*0.8,(a[i]/max)*(H-40));
    x.fillStyle=c2;x.fillRect(gx+gw*0.9,H-18-(b[i]/max)*(H-40),gw*0.8,(b[i]/max)*(H-40));
    x.fillStyle="#9a8fb8";x.fillText(l.split(" ")[0].slice(0,10),gx,H-4);});}
function pieChart(cv,labels,vals){const x=cv.getContext("2d");const W=cv.width=cv.clientWidth,H=cv.height=170;x.clearRect(0,0,W,H);
  const cols=["#7C3AED","#22D3EE","#f472b6","#facc15"];const tot=vals.reduce((s,v)=>s+v,0)||1;let ang=-Math.PI/2;const cx=W*0.32,cy=H/2,r=Math.min(cx,cy)-8;
  vals.forEach((v,i)=>{const frac=v/tot;x.beginPath();x.moveTo(cx,cy);x.arc(cx,cy,r,ang,ang+frac*2*Math.PI);x.closePath();x.fillStyle=cols[i%4];x.fill();
    x.fillStyle="#EDE9FE";x.font="12px Inter";x.fillText(labels[i]+"  "+fmt$(v),W*0.6,30+i*22);ang+=frac*2*Math.PI;});}

/* ---------- Campaigns ---------- */
function campsHTML(){
  const rows=CAMPS.map(c=>` + "`" + `<tr style="cursor:pointer" onclick="openDetail('${esc(c.id)}')">
    <td><b>${esc(c.name)}</b><div style="font-size:11px;color:var(--muted)">${esc(c.locationName)}</div></td>
    <td><span class="plat ${esc(c.platform)}">${esc(c.platform.toUpperCase())}</span></td>
    <td><span class="badge ${c.status}">${c.status}</span></td>
    <td>${fmt$(c.dailyBudget)}/day</td><td>${fmt$(c.spend)}</td><td>${fmtN(c.impressions)}</td><td>${fmtN(c.clicks)}</td><td>${fmtN(c.leads)}</td>
    <td class="${roiClass(c.roi)}">${c.roi.toFixed(1)}×</td>
    <td>${(c.tags||[]).map(t=>'<span class="tag">'+esc(t)+'</span>').join("")}</td></tr>` + "`" + `).join("");
  return ` + "`" + `<div class="flexrow"><button class="btn" onclick="openNewCamp()">➕ Create Campaign</button>
    <input id="campSearch" placeholder="🔍 Search campaigns…" oninput="filterCamps(this.value)" style="min-width:220px">
    <div class="spacer"></div><span class="hint">${STATUS.mode||""}</span></div>
  <div class="card" style="overflow:auto"><table id="campTable"><thead><tr><th>Campaign</th><th>Platform</th><th>Status</th><th>Budget</th><th>Spend</th><th>Impr.</th><th>Clicks</th><th>Leads</th><th>ROAS</th><th>Tags</th></tr></thead><tbody>${rows||'<tr><td colspan=10 class="empty">No campaigns found.</td></tr>'}</tbody></table></div>` + "`" + `;
}
function filterCamps(q){q=q.toLowerCase();document.querySelectorAll("#campTable tbody tr").forEach(tr=>{tr.style.display=tr.textContent.toLowerCase().includes(q)?"":"none";});}
function openNewCamp(){$("c_start").value=new Date().toISOString().slice(0,10);openModal("campModal");}
async function submitCampaign(){
  const body={name:$("c_name").value,platform:$("c_platform").value,objective:$("c_obj").value,dailyBudget:Number($("c_budget").value),startDate:$("c_start").value,adAccountId:$("c_account").value,status:"DRAFT"};
  try{await api("/api/campaigns"+locQ(),{method:"POST",body:JSON.stringify(body)});closeModal("campModal");toast("Campaign created ✔");refreshAll();}
  catch(e){toast("Error: "+e.message);}}

async function openDetail(id){CUR=id;const c=CAMPS.find(x=>x.id===id);if(!c)return;
  $("d_title").textContent=c.name;
  let groups=[];try{groups=await api("/api/adgroups?campaignId="+encodeURIComponent(id));}catch(e){}
  $("d_body").innerHTML=` + "`" + `
   <div class="grid kpis" style="grid-template-columns:repeat(3,1fr);margin-bottom:14px">
     ${kpi("Status",` + "`" + `<span class="badge ${c.status}">${c.status}</span>` + "`" + `,"")}
     ${kpi("ROAS",c.roi.toFixed(1)+"×","pipeline "+fmt$(c.pipelineValue))}
     ${kpi("Spend",fmt$(c.spend),fmt$(c.dailyBudget)+"/day")}
   </div>
   <div class="hint" style="margin-bottom:12px"><b>Objective:</b> ${esc(c.objective)} · <b>Account:</b> ${esc(c.adAccountName)} · <b>Client:</b> ${esc(c.locationName)} · <b>Started:</b> ${esc(c.startDate)}</div>
   <h2 class="sec" style="margin-bottom:8px">Ad Groups</h2>
   <table><thead><tr><th>Group</th><th>Status</th><th>Targeting</th><th>Spend</th><th>Results</th></tr></thead><tbody>
   ${groups.map(g=>` + "`" + `<tr><td><b>${esc(g.name)}</b></td><td><span class="badge ${g.status}">${g.status}</span></td><td style="font-size:11.5px">${esc(g.targeting)}</td><td>${fmt$(g.spend)}</td><td>${fmtN(g.results)}</td></tr>` + "`" + `).join("")||'<tr><td colspan=5 class="empty">No ad groups.</td></tr>'}
   </tbody></table>` + "`" + `;
  $("d_toggle").textContent=c.status==="ACTIVE"?"⏸ Pause":"▶ Activate";
  $("d_toggle").onclick=async()=>{const ns=c.status==="ACTIVE"?"PAUSED":"ACTIVE";
    try{await api("/api/campaigns/"+encodeURIComponent(id)+"/toggle",{method:"POST",body:JSON.stringify({status:ns})});toast("Campaign "+ns.toLowerCase()+" ✔");closeModal("detailModal");refreshAll();}catch(e){toast(e.message);}};
  $("d_delete").onclick=async()=>{if(!confirm("Delete campaign \""+c.name+"\" in GHL?"))return;
    try{await api("/api/campaigns/"+encodeURIComponent(id),{method:"DELETE"});toast("Deleted ✔");closeModal("detailModal");refreshAll();}catch(e){toast(e.message);}};
  openModal("detailModal");}

/* ---------- Accounts ---------- */
function accountsHTML(){
  const rows=ACCOUNTS.map(a=>` + "`" + `<tr><td><b>${esc(a.name)}</b><div style="font-size:11px;color:var(--muted)">${esc(a.id)}</div></td>
   <td><span class="plat ${esc(a.type)}">${esc(a.type.toUpperCase())}</span></td>
   <td><span class="badge ${a.status}">${a.status.replace("_"," ")}</span></td>
   <td>${fmt$(a.balance)}</td><td>${fmt$(a.dailyBudget)}</td><td>${fmt$(a.lifetimeSpend)}</td><td>${esc(a.ownerLocation)}</td></tr>` + "`" + `).join("");
  return ` + "`" + `<div class="flexrow"><span class="hint">Accounts synced from your GoHighLevel Ads Manager${STATUS.connected?" (LIVE token)":" — connect your private integration token to go live"}. Re-auth any yellow account inside GHL under Settings → Integrations.</span></div>
  <div class="card" style="overflow:auto"><table><thead><tr><th>Ad Account</th><th>Type</th><th>Status</th><th>Balance</th><th>Daily Budget</th><th>Lifetime Spend</th><th>Client</th></tr></thead><tbody>${rows||'<tr><td colspan=7 class="empty">No connected accounts.</td></tr>'}</tbody></table></div>` + "`" + `;}

/* ---------- Snapshots ---------- */
function snapHTML(){
  const rows=SNAPSHOTS.map(s=>` + "`" + `<tr><td><b>${esc(s.name)}</b></td><td>${esc((s.createdAt||"").slice(0,10))}</td><td>${fmt$(s.spend)}</td><td>${fmtN(s.leads)}</td><td>${fmt$(s.pipelineValue)}</td><td class="${roiClass(s.roi)}">${Number(s.roi||0).toFixed(1)}×</td></tr>` + "`" + `).join("");
  return ` + "`" + `<div class="card" style="overflow:auto"><h2 class="sec" style="margin-bottom:8px">Attribution Snapshots (GHL last-click pipeline reporting)</h2>
  <table><thead><tr><th>Snapshot</th><th>Date</th><th>Spend</th><th>Leads</th><th>Pipeline</th><th>ROAS</th></tr></thead><tbody>${rows||'<tr><td colspan=6 class="empty">No snapshots.</td></tr>'}</tbody></table></div>` + "`" + `;}

/* ---------- Platform Health (Google / Meta / TikTok / LinkedIn verification) ---------- */
let PLATFORMS=null,PLATERR="";
async function loadPlatforms(){try{PLATFORMS=await api("/api/platforms");PLATERR="";}catch(e){PLATFORMS=null;PLATERR=e.message;}}
const PLAT_ICON={google:"🟦",facebook:"🔵",tiktok:"🎵",linkedin:"💼"};
const PLAT_STATUS_BADGE={OPERATIONAL:"ACTIVE",DEGRADED:"NEEDS_REAUTH",NOT_CONNECTED:"DRAFT",PROBE_FAILED:"NEEDS_REAUTH"};
function platformsHTML(){
  const c=$("content");c.innerHTML='<div class="empty">Checking every ad network GoHighLevel provides…</div>';
  loadPlatforms().then(()=>{if(VIEW==="platforms")c.innerHTML=platformsInner();animateIn(c);fxKpis();});
}
function platformsInner(){
  if(!PLATFORMS)return '<div class="card empty">⚠ Could not load platform board: '+esc(PLATERR)+"</div>";
  const P=PLATFORMS.platforms||[];
  const ok=P.filter(p=>p.status==="OPERATIONAL").length;
  const kpi=(l,v,s)=>` + "`" + `<div class="card kpi"><div class="lbl">${l}</div><div class="val">${v}</div><div class="sub">${s||""}</div></div>` + "`" + `;
  const cards=P.map(p=>` + "`" + `
   <div class="card plat-card" data-plat="${esc(p.key)}">
     <div class="flexrow"><span style="font-size:26px">${PLAT_ICON[p.key]||"📡"}</span>
       <b style="font-size:15px">${esc(p.label)}</b>
       <span class="badge ${PLAT_STATUS_BADGE[p.status]||"DRAFT"}">${esc(p.status.replace("_"," "))}</span>
       <div class="spacer"></div>
       <span class="dot ${p.status==="OPERATIONAL"?"dot-ok":p.status==="DEGRADED"?"dot-warn":"dot-bad"}"></span></div>
     <div class="hint" style="margin-top:8px">${esc(p.blurb)}</div>
     <div class="flexrow" style="margin-top:10px;font-size:12.5px">
       <span>🔗 Linked accounts: <b class="roi-good">${p.connected}</b></span>
       <span>🔑 Need re-auth: <b class="${p.needsReauth?'roi-bad':'roi-good'}">${p.needsReauth}</b></span>
       <div class="spacer"></div><span class="hint">${p.probe?("⏱ "+p.probe.ms+"ms · HTTP "+p.probe.code):"probe pending"}</span></div>
     ${p.probe?` + "`" + `<details style="margin-top:6px"><summary class="hint" style="cursor:pointer">Raw API probe response</summary>
        <pre class="rawjson">${esc(JSON.stringify({code:p.probe.code,ok:p.probe.ok,detail:p.probe.detail},null,1))}</pre></details>` + "`" + `:''}
     ${p.status==="DEGRADED"||p.status==="NOT_CONNECTED"?` + "`" + `<div class="hint" style="margin-top:8px;background:rgba(251,191,36,.07);border:1px solid #f59e0b33;border-radius:8px;padding:8px">🛠 Fix inside GHL: open the client sub-account → Settings → Integrations → ${esc(p.label)} → reconnect / re-authorize the ad account.</div>` + "`" + `:''}
   </div>` + "`" + `).join("");
  return ` + "`" + `
  <div class="grid kpis">
    ${kpi("Networks Verified",ok+" / "+P.length,"all GHL-supported ad platforms")}
    ${kpi("Overall Status",PLATFORMS.allOperational?"✅ ALL GREEN":(ok>0?"⚠ PARTIAL":"🛑 DOWN"),"live from your agency token")}
    ${kpi("Mode",PLATFORMS.mode.startsWith("LIVE")?"LIVE":"DEMO",PLATFORMS.mode)}
    ${kpi("Last Check",new Date(PLATFORMS.checkedAt).toLocaleTimeString(),"click Run Live Probes to refresh")}
  </div>
  <div class="flexrow">
    <button class="btn" id="platRunBtn" onclick="runLiveProbes()">🛰 Run Live Probes (real GHL API calls)</button>
    <button class="btn ghost small" onclick="render()">⟳ Refresh</button>
    <div class="spacer"></div>
    <span class="hint">GoHighLevel Ads Manager supports Google, Meta, TikTok &amp; LinkedIn — this board proves each link is actually working with authenticated API probes against your private integration.</span></div>
  <div class="grid" style="grid-template-columns:repeat(auto-fit,minmax(320px,1fr))">${cards}</div>
  <div class="card"><h2 class="sec" style="margin-bottom:8px">What each status means</h2>
    <table><thead><tr><th>Status</th><th>Meaning</th><th>Action</th></tr></thead><tbody>
    <tr><td><span class="badge ACTIVE">OPERATIONAL</span></td><td>Endpoint responds AND ≥1 healthy linked ad account</td><td>None — ads are deliverable ✔</td></tr>
    <tr><td><span class="badge NEEDS_REAUTH">DEGRADED</span></td><td>API alive but some accounts have expired OAuth tokens</td><td>Reconnect those accounts in GHL</td></tr>
    <tr><td><span class="badge DRAFT">NOT CONNECTED</span></td><td>Integration works but no ad accounts linked for this network</td><td>Link an ad account under Settings → Integrations</td></tr>
    <tr><td><span class="badge NEEDS_REAUTH">PROBE_FAILED</span></td><td>GHL rejected the call (token/scope/network)</td><td>Check private-integration scopes &amp; token validity</td></tr>
    </tbody></table></div>` + "`" + `;
}
async function runLiveProbes(){
  const b=$("platRunBtn");if(b){b.disabled=true;b.textContent="⏳ Probing GHL endpoints…";}
  try{
    await opsApi("/api/ops/platforms/check",{method:"POST"});
    await loadPlatforms();
    const c=$("content");if(VIEW==="platforms"){c.innerHTML=platformsInner();animateIn(c);}
    toast("Live probes complete ✔");
  }catch(e){toast("Probe failed: "+e.message+(OPS_TOKEN?"":" (ops token required — unlock Ops Console first)"));}
  finally{if(b){b.disabled=false;b.textContent="🛰 Run Live Probes (real GHL API calls)";}}
}

/* ---------- Branding studio ---------- */
function brandHTML(){const b=BRAND;
  const inp=(k,l,t="text")=>` + "`" + `<div class="frow"><label>${l}</label><input data-brand="${k}" type="${t}" value="${esc(b[k]||"")}"></div>` + "`" + `;
  const col=(k,l)=>` + "`" + `<div class="frow"><label>${l}</label><input data-brand="${k}" type="color" value="${esc(b[k]||"#000000")}" style="height:40px;padding:3px"></div>` + "`" + `;
  return ` + "`" + `
  <div class="hint card">Personalize every pixel of this Ads Manager for your agency — colors, names and footer apply instantly across the whole app and persist server-side, so each client portal you resell looks 100% like <b>${esc(b.owner)}</b>, never HighLevel.</div>
  <div class="grid" style="grid-template-columns:1fr 1fr">
    <div class="card"><h2 class="sec" style="margin-bottom:12px">Identity</h2>
      ${inp("name","App Name")}${inp("tagline","Tagline")}${inp("owner","Agency Owner")}${inp("logoText","Logo Mark")}
      ${inp("faviconEmoji","Favicon Emoji")}${inp("domain","Custom Domain")}${inp("websiteUrl","Website URL")}${inp("supportEmail","Support Email")}
      ${inp("resaleNote","Footer / Resale Note")}
    </div>
    <div class="card"><h2 class="sec" style="margin-bottom:12px">Theme Colors</h2>
      <div class="colorrow">${col("primaryColor","Primary")}${col("accentColor","Accent")}
      ${col("sidebarBg","Sidebar")}${col("backgroundColor","Background")}
      ${col("surfaceColor","Cards/Surface")}${col("textColor","Text")}${col("mutedColor","Muted Text")}</div>
      <div class="flexrow" style="margin-top:16px">
        <button class="btn" onclick="saveBrand()">💾 Save Branding</button>
        <button class="btn ghost" onclick="resetBrand()">↺ Reset Default</button>
      </div>
      <h2 class="sec" style="margin:16px 0 8px">Presets</h2>
      <div class="flexrow">
        <button class="btn small" onclick="preset('#7C3AED','#22D3EE')">Electric</button>
        <button class="btn small" onclick="preset('#059669','#34D399')">Emerald</button>
        <button class="btn small" onclick="preset('#DC2626','#F97316')">Blaze</button>
        <button class="btn small" onclick="preset('#2563EB','#A855F7')">Ocean</button>
        <button class="btn small" onclick="preset('#D4AF37','#111827')">Luxury Gold</button>
      </div>
    </div>
  </div>` + "`" + `;}
function preset(p,a){document.querySelector('[data-brand=primaryColor]').value=p;document.querySelector('[data-brand=accentColor]').value=a;saveBrand();}
async function saveBrand(){const body={};document.querySelectorAll("[data-brand]").forEach(el=>body[el.dataset.brand]=el.value);
  try{const b=await api("/api/brand",{method:"POST",body:JSON.stringify(body)});applyBrand(b);toast("Branding saved & applied ✔");}catch(e){toast(e.message);}}
async function resetBrand(){const b=await api("/api/brand/reset",{method:"POST"});applyBrand(b);render();toast("Reset to factory brand ✔");}

/* ---------- Puter.js layer: client sign-in, brief AI, cloud-saved drafts ---------- */
const HAS_PUTER=()=>typeof window.puter!=="undefined";
let PU_USER=null;
async function puSignIn(){ // silent if already signed in, popup otherwise
  if(!HAS_PUTER())return null;
  try{PU_USER=await puter.auth.getUser();return PU_USER;}
  catch(e){try{PU_USER=await puter.auth.signUp();return PU_USER;}catch(e2){return null;}}
}
async function puSignOutUi(){if(HAS_PUTER()){try{await puter.auth.signOut();}catch(e){}}PU_USER=null;toast("Signed out of "+(BRAND.name||"portal"));}
// AI helper — answers the client's question using this brand as system prompt.
async function puAskAI(promptText){
  if(!HAS_PUTER()||!puter.ai)throw new Error("Puter AI unavailable (offline?)");
  const sys="You are the concierge bot for '"+(BRAND.name||"our agency")+"', a white-label ads agency running on GoHighLevel. Services: Google/Meta/TikTok/LinkedIn campaign builds, creative packs, audits, tracking setup, monthly management. Be concise (<80 words), friendly, push toward ordering via the Order Desk.";
  return await puter.ai.chat([{role:"system",content:sys},{role:"user",content:promptText}],{model:"gpt-4o-mini"});
}
// Draft persistence — save the client's brief in their Puter cloud drive.
async function puSaveDraft(obj){
  if(!HAS_PUTER()||!obj)return false;
  try{await puter.fs.mkdir("/freakinads",{createMissingParents:true});await puter.fs.mkdir("/freakinads/drafts");}catch(e){}
  try{await puter.fs.write("/freakinads/drafts/brief-"+((obj.clientEmail||"anon").replace(/[^a-z0-9.@-]/gi,"_"))+".json",JSON.stringify(obj,null,2));return true;}
  catch(e){return false;}
}
async function puLoadDraft(email){
  if(!HAS_PUTER()||!email)return null;
  try{const fh=await puter.fs.read("/freakinads/drafts/brief-"+email.replace(/[^a-z0-9.@-]/gi,"_")+".json");return JSON.parse(await fh.text());}
  catch(e){return null;}
}

/* ---------- Order Desk (client-facing; looks fully automated) ---------- */
const STAGE_ORDER=["NEW","QUEUED","IN_PROGRESS","REVIEW","DELIVERED","COMPLETED"];
const STAGE_LABELS={NEW:"Request Received",QUEUED:"In Production Queue",IN_PROGRESS:"Specialist Working On It",REVIEW:"QA & Final Review",DELIVERED:"Delivered",COMPLETED:"Confirmed",CANCELLED:"Cancelled"};

async function loadOrders(){
  const email=localStorage.getItem("fad_client_email")||"";
  try{CATALOG=await api("/api/catalog");}catch(e){CATALOG=[];}
  if(email){try{MYORDERS=await api("/api/orders?email="+encodeURIComponent(email));}catch(e){MYORDERS=[];}}
  if(TRACK_ID&&email){try{const one=await api("/api/orders/"+TRACK_ID);if(one&&!MYORDERS.find(o=>o.id===one.id))MYORDERS.unshift(one);}catch(e){}}
  // Puter.js: silently restore the signed-in client's identity (no typing needed)
  if(HAS_PUTER()&&puter.auth&&puter.auth.isSignedIn){
    try{if(await puter.auth.isSignedIn()){PU_USER=await puter.auth.getUser();
      const em=(PU_USER&&PU_USER.email)||"";
      if(em&&!localStorage.getItem("fad_client_email")){localStorage.setItem("fad_client_email",em);
        try{const l=await api("/api/orders?email="+encodeURIComponent(em));if(l&&l.length)MYORDERS=l;}catch(e){}}}
    }catch(e){}
  }
}
function svcByKey(k){return CATALOG.find(s=>s.key===k)||{name:k,basePrice:0,unit:""}}
function ordersHTML(){
  const c=$("content");c.innerHTML='<div class="empty">Loading Order Desk…</div>';
  loadOrders().then(()=>{
    if(VIEW==="orders"){c.innerHTML=ordersInner();animateIn(c);}
  });
}
function ordersInner(){
  const cards=CATALOG.map(s=>` + "`" + `
   <div class="card" style="display:flex;flex-direction:column;gap:8px">
     <div style="font-weight:800;font-size:14px">${esc(s.name)}</div>
     <div class="hint" style="flex:1">${esc(s.description)}</div>
     <div class="flexrow"><b style="color:var(--accent)">${s.basePrice?fmt$(s.basePrice)+" / "+esc(s.unit):"custom quote"}</b>
       <span class="tag">SLA ${s.defaultSlaHours}h</span><div class="spacer"></div>
       <button class="btn small" onclick="openOrderModal('${esc(s.key)}')">Order →</button></div>
   </div>` + "`" + `).join("");
  const mine=MYORDERS.map(o=>orderCard(o)).join("")||'<div class="empty">No requests yet — order your first custom campaign above 🚀</div>';
  const puBar=HAS_PUTER()?(PU_USER?` + "`" + `
    <span class="pill live" title="Signed in with your Puter account — orders auto-tracked">👤 ${esc(PU_USER.username||PU_USER.email||"client")}</span>
    <button class="btn ghost small" onclick="puSignOutUi()">Sign out</button>` + "`" + `
    :` + "`" + `<button class="btn ghost small" onclick="puSignIn().then(u=>{if(u){toast('Signed in as '+(u.username||'client'));refreshOrdersNow();}})">🔐 Sign in (save briefs to your cloud)</button>` + "`" + `):"";
  return ` + "`" + `
  <div class="hint card">🛎 <b>Automated production pipeline.</b> Every request is instantly confirmed, routed to a specialist queue and tracked live below. You'll see each milestone exactly as it happens${TRACK_ID?' <span class="badge ACTIVE">tracking '+esc((MYORDERS[0]&&MYORDERS[0].ref)||'')+'</span>':''}.</div>
  <div class="flexrow"><button class="btn" onclick="openOrderModal('')">➕ New Custom Request</button>
    <input id="deskEmail" placeholder="🔍 track my orders by email…" value="${esc(localStorage.getItem('fad_client_email')||'')}" style="min-width:260px"
      onkeydown="if(event.key==='Enter'){localStorage.setItem('fad_client_email',this.value);refreshOrdersNow()}">
    <button class="btn ghost small" onclick="localStorage.setItem('fad_client_email',document.getElementById('deskEmail').value);refreshOrdersNow()">Find My Orders</button>
    <div class="spacer"></div>${puBar}</div>
  <h2 class="sec">Service Menu</h2>
  <div class="grid" style="grid-template-columns:repeat(auto-fit,minmax(250px,1fr))">${cards}</div>
  <h2 class="sec">My Requests & Live Status</h2>
  <div style="display:flex;flex-direction:column;gap:14px">${mine}</div>
  <div class="card" style="margin-top:6px"><details><summary style="cursor:pointer;font-weight:700">🤖 Ask the ${esc(BRAND.name||"ads")} concierge (AI — powered by Puter.js)</summary>
    <div class="flexrow" style="margin-top:10px"><input id="aiQ" placeholder="e.g. Which platform is best for a dental implant offer under $1k/mo?" style="flex:1"
      onkeydown="if(event.key==='Enter')askConcierge()">
      <button class="btn small" onclick="askConcierge()">Ask ✨</button></div>
    <div id="aiA" class="hint" style="margin-top:8px;white-space:pre-wrap"></div></details></div>` + "`" + `;
}
async function askConcierge(){
  const q=$("aiQ").value.trim();if(!q)return;const box=$("aiA");
  if(!HAS_PUTER()||!puter.ai){box.textContent="AI needs an internet connection (Puter.js CDN).";return;}
  box.innerHTML='<span class="hint">🧠 Thinking…</span>';pulse(box);
  try{const resp=await puAskAI(q);
    const txt=(resp&&resp.message&&resp.message.content)?(typeof resp.message.content==="string"?resp.message.content:(resp.message.content[0]&&resp.message.content[0].text)||JSON.stringify(resp)):String(resp);
    box.textContent=txt;animateIn(box.parentElement);}
  catch(e){box.textContent="AI unavailable: "+e.message;}
}
async function refreshOrdersNow(){const c=$("content");c.innerHTML='<div class="empty">Loading…</div>';await loadOrders();if(VIEW==="orders")c.innerHTML=ordersInner();}

function orderCard(o){
  const pct=o.progressPct!==undefined?o.progressPct:stagePct(o.status);
  const steps=STAGE_ORDER.map((st,i)=>{
    const done=STAGE_ORDER.indexOf(o.status)>=i||o.status==="COMPLETED";
    const cur=o.status===st;
    return ` + "`" + `<div class="tstep ${done?'done':''} ${cur?'cur':''}" title="${esc(STAGE_LABELS[st])}">${done&&!cur?'✓':i+1}<span>${esc(STAGE_LABELS[st])}</span></div>` + "`" + `;}).join('<div class="tline"></div>');
  const tl=(o.timeline||[]).map(e=>` + "`" + `
    <div class="tlrow"><div class="tldot"></div><div><b>${esc(e.title)}</b>
    <span style="font-size:11px;color:var(--muted)"> · ${new Date(e.at).toLocaleString()}</span>
    <div class="hint">${esc(e.message)}</div></div></div>` + "`" + `).join("");
  const deliv=(o.status==="DELIVERED")?` + "`" + `
    <div class="card" style="background:rgba(34,197,94,.08);border-color:#22c55e55;margin-top:10px">
      <b>📦 Delivery</b><div class="hint" style="margin-top:4px">${esc(o.deliveryNote||"Your campaign has been built and activated in the Ads Manager.")}</div>
      ${o.deliverableCampaignId?deliverableBox(o.deliverableCampaignId):''}
      <div class="flexrow" style="margin-top:10px">
        <select id="rate_${esc(o.id)}"><option value="5">⭐⭐⭐⭐⭐ Amazing</option><option value="4">⭐⭐⭐⭐ Good</option><option value="3">⭐⭐⭐ OK</option><option value="2">⭐⭐ Poor</option><option value="1">⭐ Bad</option></select>
        <button class="btn small" onclick="confirmDelivery('${esc(o.id)}')">✅ Confirm & Close</button>
        <button class="btn ghost small" onclick="askTweak('${esc(o.id)}')">🔁 Request a tweak</button>
      </div></div>` + "`" + `:'';
  let payBox = '';
  if (o.paymentStatus === 'PAID') {
    payBox = '<span class="pill live" style="font-size:11px">✔ Payment Verified</span>';
  } else if (o.paymentStatus === 'PENDING_VERIFICATION') {
    payBox = ` + "`" + `<span class="pill demo" style="font-size:11px" title="TrxID: ${esc(o.transactionId)}">⏳ TrxID: ${esc(o.transactionId)} (Pending Verification)</span>` + "`" + `;
  } else {
    payBox = ` + "`" + `<span class="pill" style="font-size:11px;color:#f87171;border-color:#f8717144;background:#f8717114">❌ Unpaid</span>
      <button class="btn small ghost" onclick="openPayModal('${esc(o.id)}')">⚡ Pay via Bangla QR</button>` + "`" + `;
  }
  return ` + "`" + `
  <div class="card">
    <div class="flexrow"><b style="font-size:15px">${esc(svcByKey(o.serviceType).name)}</b>
      <span class="tag">${esc(o.ref)}</span>
      <span class="badge ${o.status==='DELIVERED'||o.status==='COMPLETED'?'ACTIVE':(o.status==='CANCELLED'?'NEEDS_REAUTH':'PAUSED')}">${esc(STAGE_LABELS[o.status]||o.status)}</span>
      ${payBox}
      <div class="spacer"></div>
      <span class="hint">ETA: ${new Date(o.dueAt||addHrs(o.createdAt,o.slaHours)).toLocaleDateString()}</span></div>
    <div class="tracker">${steps}</div>
    <div class="bar-wrap"><div class="bar" style="width:${stagePct(o.status)}%"></div></div>
    ${o.requirements?'<div class="hint" style="margin-top:8px"><b>Your brief:</b> '+esc(o.requirements)+'</div>':''}
    ${o.transactionId?` + "`" + `<div class="hint" style="margin-top:6px;font-size:12px"><b>Payment Info:</b> TrxID <code>${esc(o.transactionId)}</code> (Sender: ${esc(o.senderPhone||'—')}) · Method: ${esc(o.paymentMethod||'bangla_qr')} ${o.amountBdt?' · ৳'+o.amountBdt.toLocaleString()+' BDT':''}</div>` + "`" + `:''}
    ${deliv}
    <details style="margin-top:10px"><summary class="hint" style="cursor:pointer">Activity timeline (${(o.timeline||[]).length})</summary><div class="tlt">${tl}</div></details>
    <div class="flexrow" style="margin-top:8px"><input id="cm_${esc(o.id)}" placeholder="Message the team / add details…" style="flex:1">
      <button class="btn ghost small" onclick="commentOrder('${esc(o.id)}')">Send ➤</button></div>
  </div>` + "`" + `;
}
function deliverableBox(cid){
  const camp=CAMPS.find(x=>x.id===cid);
  if(!camp)return '<div class="hint" style="margin-top:6px">🚀 Campaign <code>'+esc(cid)+'</code> is live in your Ads Manager.</div>';
  return ` + "`" + `<div class="hint" style="margin-top:6px">🚀 Delivered campaign: <b>${esc(camp.name)}</b> — <span class="badge ${camp.status}">${camp.status}</span> · Spend ${fmt$(camp.spend)} · Leads ${fmtN(camp.leads)} · ROAS ${Number(camp.roi||0).toFixed(1)}×</div>` + "`" + `;
}
function stagePct(st){const i=STAGE_ORDER.indexOf(st);if(st==="COMPLETED")return 100;if(st==="CANCELLED")return 100;return i<0?0:Math.round(i/(STAGE_ORDER.length-1)*100);}
function addHrs(iso,h){const d=new Date(iso);d.setHours(d.getHours()+(h||48));return d.toISOString();}

function openOrderModal(key){
  const sel=$("o_service");
  sel.innerHTML=CATALOG.map(s=>` + "`" + `<option value="${esc(s.key)}" ${s.key===key?'selected':''}>${esc(s.name)}${s.basePrice?' — '+fmt$(s.basePrice)+'/'+esc(s.unit):' — custom quote'}</option>` + "`" + `).join("");
  const loc=$("o_loc");loc.innerHTML='<option value="">— not linked —</option>'+LOCS.map(l=>` + "`" + `<option value="${esc(l.id)}">${esc(l.name)}</option>` + "`" + `).join("");
  updatePreview();sel.onchange=updatePreview;$("o_qty").oninput=updatePreview;
  togglePayMethod();
  // Puter.js: prefill identity from the signed-in client account
  if(PU_USER&&!$("o_email").value){$("o_email").value=localStorage.getItem("fad_client_email")||(PU_USER.email||"");if(PU_USER.username&&!$("o_name").value)$("o_name").value=PU_USER.username;}
  // Puter.js: restore last cloud-saved brief (non-blocking)
  const em2=$("o_email").value||localStorage.getItem("fad_client_email")||"";
  if(em2&&HAS_PUTER()){puLoadDraft(em2).then(d=>{if(d&&!$("o_req").value){$("o_req").value=d.requirements||"";$("o_budget").value=d.budget||"";toast("Restored your saved brief from your cloud 🗂");}}).catch(()=>{});}
  openModal("orderModal");
}
function togglePayMethod(){
  const m=($("o_pay_method")||{}).value;
  if($("bangla_qr_box"))$("bangla_qr_box").style.display=(m==="bangla_qr")?"block":"none";
}
function updatePreview(){
  const s=svcByKey($("o_service").value);const q=Math.max(1,Number($("o_qty").value)||1);
  const usd=s.basePrice?s.basePrice*q:0;const bdt=usd*122;
  $("o_preview").innerHTML=s.basePrice?` + "`" + `💰 Estimated service fee: <b>${fmt$(usd)}</b> (${q} × ${fmt$(s.basePrice)}) · <b>৳ ${bdt.toLocaleString()} BDT</b> — ad spend billed directly by the platforms.` + "`" + `:` + "`" + `📐 Custom scope — we'll confirm pricing within hours of intake.` + "`" + `;
  if($("o_bdt_calc"))$("o_bdt_calc").textContent=s.basePrice?` + "`" + `Payable: ৳ ${bdt.toLocaleString()} BDT ($${usd.toLocaleString()} USD)` + "`" + `:` + "`" + `Custom Quote — verified on intake` + "`" + `;
}
// One-click AI polish of the client's brief before submission (Puter.js AI)
async function aiPolishBrief(){
  const t=$("o_req");if(!t.value.trim())return toast("Write a rough brief first, then let AI polish it ✨");
  if(!HAS_PUTER()||!puter.ai)return toast("AI needs internet (Puter CDN offline)");
  t.disabled=true;const old=t.value;
  try{const r=await puter.ai.chat("Rewrite this ad campaign brief as a crisp professional paragraph for an agency media team. Keep all facts. Under 70 words:\n"+old,{model:"gpt-4o-mini"});
    const txt=(r&&r.message&&r.message.content)?(typeof r.message.content==="string"?r.message.content:(r.message.content[0]&&r.message.content[0].text)||old):String(r);
    t.value=txt;pulse(t);toast("Brief polished by AI ✨");}
  catch(e){t.value=old;toast("AI unavailable: "+e.message);}
  finally{t.disabled=false;}
}
async function submitOrder(){
  const s=svcByKey($("o_service").value);const q=Number($("o_qty").value)||1;
  const usd=s.basePrice?s.basePrice*q:0;const bdt=usd*122;
  const payMethod=($("o_pay_method")||{}).value||"bangla_qr";
  const trx=(($("o_trx")||{}).value||"").trim();
  const phone=(($("o_sender_phone")||{}).value||"").trim();

  const body={clientName:$("o_name").value,clientEmail:$("o_email").value,clientCompany:$("o_company").value,
    locationId:$("o_loc").value,serviceType:$("o_service").value,priority:$("o_prio").value,
    quantity:q,budget:Number($("o_budget").value)||0,
    requirements:$("o_req").value,attachments:$("o_files").value.split(",").map(x=>x.trim()).filter(Boolean),
    paymentMethod:payMethod,transactionId:trx,senderPhone:phone,amountBdt:bdt};
  if(!body.clientName||!body.clientEmail||!body.requirements){toast("Name, email and your request brief are required.");shake($("orderModal").querySelector(".modal"));return;}
  localStorage.setItem("fad_client_email",body.clientEmail);
  puSaveDraft(body); // keep a copy in the client's own cloud drive (Puter.js)
  try{
    const res=await api("/api/orders",{method:"POST",body:JSON.stringify(body)});
    closeModal("orderModal");toast(res.autoReply||"Order placed ✔");celebrate();
    TRACK_ID=res.order.id;history.replaceState(null,"","/?track="+res.order.id+"&email="+encodeURIComponent(body.clientEmail));
    await loadOrders();render();
  }catch(e){toast("Error: "+e.message);}
}
async function commentOrder(id){
  const msg=$("cm_"+id).value.trim();if(!msg)return;
  try{await api("/api/orders/"+id+"/comment",{method:"POST",body:JSON.stringify({message:msg})});toast("Sent to the team ✔");$("cm_"+id).value="";await loadOrders();$("content").innerHTML=ordersInner();}catch(e){toast(e.message);}
}
async function askTweak(id){
  const msg=prompt("What should we tweak?");if(!msg)return;
  try{await api("/api/orders/"+id+"/comment",{method:"POST",body:JSON.stringify({message:msg})});toast("Tweak requested — back in production ✔");await loadOrders();$("content").innerHTML=ordersInner();}catch(e){toast(e.message);}
}
async function confirmDelivery(id){
  const rating=Number(($("rate_"+id)||{}).value||5);
  try{await api("/api/orders/"+id+"/confirm",{method:"POST",body:JSON.stringify({rating,feedback:""})});toast("Confirmed — thanks! ⭐");celebrate();await loadOrders();$("content").innerHTML=ordersInner();}catch(e){toast(e.message);}
}

/* ---------- Ops Console (agency-only manual fulfillment) ---------- */
async function loadOps(){
  OPS_TOKEN=localStorage.getItem("fad_ops_token")||"";
  try{[OPSORDERS,OPSSTATS]=await Promise.all([opsApi("/api/ops/orders"),opsApi("/api/ops/stats")]);}
  catch(e){OPSORDERS=null;OPSERROR=e.message;}
}
let OPSERROR="";
function opsHTML(){
  const c=$("content");
  if(!OPS_TOKEN){
    c.innerHTML=` + "`" + `<div class="card" style="max-width:520px;margin:40px auto">
      <h2 class="sec" style="margin-bottom:12px">🔐 Agency Ops Login</h2>
      <div class="hint" style="margin-bottom:12px">This console shows internal checklists and lets you move client orders through the pipeline. Enter the OPS_TOKEN you set in the server environment.</div>
      <div class="frow"><label>Ops token</label><input id="opsTok" type="password" placeholder="your secret ops token"></div>
      <button class="btn" onclick="opsLogin()">Unlock Console</button></div>` + "`" + `;
    return;
  }
  c.innerHTML='<div class="empty">Loading ops data…</div>';
  loadOps().then(()=>{if(VIEW==="ops")c.innerHTML=opsInner();});
}
function opsLogin(){OPS_TOKEN=$("opsTok").value.trim();localStorage.setItem("fad_ops_token",OPS_TOKEN);render();}
function opsLogout(){localStorage.removeItem("fad_ops_token");OPS_TOKEN="";render();}
function opsInner(){
  if(OPSORDERS===null)return '<div class="card empty">⛔ Ops auth failed: '+esc(OPSERROR||"unauthorized")+' — <a href="#" onclick="opsLogout();return false">re-enter token</a></div>';
  const st=OPSSTATS||{byStatus:{}};
  const queue=OPSORDERS.filter(o=>o.status!=="DELIVERED"&&o.status!=="COMPLETED"&&o.status!=="CANCELLED");
  const done=OPSORDERS.filter(o=>o.status==="DELIVERED"||o.status==="COMPLETED");
  const kpi=(l,v,s)=>` + "`" + `<div class="card kpi"><div class="lbl">${l}</div><div class="val">${v}</div><div class="sub">${s||""}</div></div>` + "`" + `;
  return ` + "`" + `
  <div class="grid kpis">
    ${kpi("Open Orders",st.open||0,(st.overdue||0)+" overdue 🔴")}
    ${kpi("Delivered",st.delivered||0,"lifetime")}
    ${kpi("Pipeline Revenue",fmt$(st.revenue||0),"service fees")}
    ${kpi("Avg Rating",(st.avgRating?st.avgRating.toFixed(1):"—")+" ⭐","client satisfaction")}
  </div>
  <div class="flexrow"><span class="hint">⚙️ Manual work happens here — clients only ever see the polished tracker. Tip: build the actual campaign in <b>Campaigns</b>/GHL first, then link its ID when delivering.</span>
   <div class="spacer"></div><button class="btn ghost small" onclick="render()">⟳ Refresh</button>
   <button class="btn ghost small" onclick="opsLogout()">🚪 Lock</button></div>
  <h2 class="sec">Active Queue (${queue.length})</h2>
  <div class="card" style="overflow:auto"><table><thead><tr><th>Ref / Client</th><th>Service</th><th>Prio</th><th>Status</th><th>SLA</th><th>Value</th><th></th></tr></thead><tbody>
  ${queue.map(o=>` + "`" + `<tr><td><b>${esc(o.ref)}</b><div style="font-size:11px;color:var(--muted)">${esc(o.clientName)} · ${esc(o.clientCompany||"")}</div></td>
    <td>${esc(svcByKey(o.serviceType).name)}</td>
    <td><span class="badge ${o.priority==='URGENT'?'NEEDS_REAUTH':(o.priority==='HIGH'?'PAUSED':'DRAFT')}">${esc(o.priority)}</span></td>
    <td><span class="badge PAUSED">${esc(STAGE_LABELS[o.status]||o.status)}</span></td>
    <td>${oOverdue(o)?'<span class="roi-bad">OVERDUE</span>':'<span class="roi-good">'+oLeft(o)+'</span>'}</td>
    <td>${fmt$(oSubtotal(o))}</td>
    <td><button class="btn small" onclick="openOps('${esc(o.id)}')">Fulfill →</button></td></tr>` + "`" + `).join("")||'<tr><td colspan=7 class="empty">Queue clear 🎉</td></tr>'}
  </tbody></table></div>
  <h2 class="sec">Recent Deliveries (${done.length})</h2>
  <div class="card" style="overflow:auto"><table><thead><tr><th>Ref</th><th>Client</th><th>Service</th><th>Delivered</th><th>Linked Campaign</th><th>Rating</th><th></th></tr></thead><tbody>
  ${done.map(o=>` + "`" + `<tr><td><b>${esc(o.ref)}</b></td><td>${esc(o.clientName)}</td><td>${esc(svcByKey(o.serviceType).name)}</td>
    <td>${o.deliveredAt?new Date(o.deliveredAt).toLocaleDateString():"—"}</td>
    <td>${o.deliverableCampaignId?esc(campName(o.deliverableCampaignId)):"—"}</td>
    <td>${o.rating?"⭐".repeat(o.rating):"—"}</td>
    <td><button class="btn ghost small" onclick="openOps('${esc(o.id)}')">View</button></td></tr>` + "`" + `).join("")||'<tr><td colspan=7 class="empty">Nothing delivered yet.</td></tr>'}
  </tbody></table></div>` + "`" + `;
}
function campName(id){const c=CAMPS.find(x=>x.id===id);return c?c.name:id;}
function oSubtotal(o){return (o.items||[]).reduce((s,i)=>s+i.qty*i.unitPrice,0);}
function oDue(o){return new Date(new Date(o.createdAt).getTime()+(o.slaHours||48)*3600e3);}
function oOverdue(o){return !["DELIVERED","COMPLETED","CANCELLED"].includes(o.status)&&new Date()>oDue(o);}
function oLeft(o){const ms=oDue(o)-new Date();const h=Math.max(0,Math.floor(ms/3600e3));return h>48?Math.round(h/24)+"d left":h+"h left";}

let CUR_OPS=null;
async function openOps(id){
  CUR_OPS=id;let o;try{o=await opsApi("/api/ops/orders/"+id);}catch(e){toast(e.message);return;}
  $("op_title").textContent=o.ref+" — "+svcByKey(o.serviceType).name+" ("+o.clientName+")";
  const internal=(o.timeline||[]).filter(e=>e.internal).map(e=>` + "`" + `<div class="hint" style="background:rgba(251,191,36,.07);border:1px solid #f59e0b33;border-radius:8px;padding:8px;margin-top:6px">🔒 INTERNAL · ${esc(e.title)}: ${esc(e.message)}</div>` + "`" + `).join("");
  const publicTl=(o.timeline||[]).filter(e=>!e.internal).map(e=>` + "`" + `<div class="tlrow"><div class="tldot"></div><div><b>${esc(e.title)}</b> <span style="font-size:11px;color:var(--muted)">${new Date(e.at).toLocaleString()}</span><div class="hint">${esc(e.message)}</div></div></div>` + "`" + `).join("");
  const payBlock = ` + "`" + `
    <div class="card" style="margin-top:10px;background:rgba(34,211,238,.05);border-color:rgba(34,211,238,.2);padding:10px">
      <div style="display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:8px">
        <div>
          <b>💳 Payment:</b> <span class="badge ${o.paymentStatus==='PAID'?'ACTIVE':'PAUSED'}">${esc(o.paymentStatus||'UNPAID')}</span>
          <span style="font-size:12px;color:var(--muted);margin-left:8px">Method: ${esc(o.paymentMethod||'bangla_qr')}</span>
          ${o.amountBdt ? '<span style="font-size:12px;color:#4ade80;margin-left:8px">Amount: ৳'+Number(o.amountBdt).toLocaleString()+' BDT</span>' : ''}
          ${o.transactionId ? '<div style="font-size:12px;margin-top:4px"><b>TrxID:</b> <code style="color:#22d3ee;background:rgba(0,0,0,.3);padding:2px 6px;border-radius:4px">'+esc(o.transactionId)+'</code> · <b>Sender:</b> '+esc(o.senderPhone||'—')+'</div>' : '<div class="hint" style="font-size:11.5px">No TrxID submitted yet.</div>'}
        </div>
        ${o.paymentStatus !== 'PAID' ? '<button class="btn small" style="background:#22c55e;color:#000;font-weight:800" onclick="opsVerifyPayment(\''+esc(o.id)+'\')">✅ Verify Payment</button>' : '<span style="color:#4ade80;font-size:12px;font-weight:700">✔ Verified</span>'}
      </div>
    </div>` + "`" + `;
  $("op_body").innerHTML=` + "`" + `
    <div class="hint"><b>Brief:</b> ${esc(o.requirements||"—")} ${(o.attachments||[]).map(a=>'<a href="'+esc(a)+'" target="_blank">📎'+esc(a.slice(0,30))+'</a>').join(" ")}</div>
    ${payBlock}
    ${internal}
    <div class="f2" style="margin-top:12px">
      <div class="frow"><label>Link GHL campaign (from Campaigns view)</label><select id="op_camp"><option value="">— none —</option>${CAMPS.map(c=>` + "`" + `<option value="${esc(c.id)}">${esc(c.name)} · ${esc(c.locationName)}</option>` + "`" + `).join("")}</select></div>
      <div class="frow"><label>Priority / SLA</label><div class="hint">${esc(o.priority)} · ${o.slaHours}h — due ${oDue(o).toLocaleString()} ${oOverdue(o)?'🔴 OVERDUE':''}</div></div>
    </div>
    <div class="frow"><label>Delivery note (client sees this)</label><textarea id="op_note" rows="2" placeholder="Campaign 'X' is live with $Y/day budget, tracking verified…"></textarea></div>
    <div class="frow"><label>Custom status message (optional)</label><input id="op_msg" placeholder="Overrides the auto-generated client message"></div>
    <h2 class="sec" style="margin:10px 0 6px">Client-visible timeline</h2><div class="tlt">${publicTl}</div>` + "`" + `;
  const nextBtn=$("op_next");
  const idx=STAGE_ORDER.indexOf(o.status);
  const nxt=idx>=0&&idx<STAGE_ORDER.length-2?STAGE_ORDER[idx+1]:null;
  nextBtn.style.display=nxt?"":"none";
  if(nxt)nextBtn.onclick=()=>opsAdvance(o.id,nxt);
  $("op_deliver").style.display=(o.status!=="DELIVERED"&&o.status!=="COMPLETED"&&o.status!=="CANCELLED")?"":"none";
  $("op_deliver").onclick=()=>opsAdvance(o.id,"DELIVERED");
  $("op_cancel").style.display=(o.status==="COMPLETED"||o.status==="CANCELLED")?"none":"";
  $("op_cancel").onclick=async()=>{const reason=prompt("Cancellation reason (client sees this):")||"";
    try{await opsApi("/api/ops/orders/"+o.id+"/cancel",{method:"POST",body:JSON.stringify({reason})});toast("Cancelled");closeModal("opsModal");render();}catch(e){toast(e.message);}};
  openModal("opsModal");
}
async function opsAdvance(id,to){
  const body={status:to,message:$("op_msg")?$("op_msg").value:"",campaignId:$("op_camp")?$("op_camp").value:"",deliveryNote:$("op_note")?$("op_note").value:""};
  try{await opsApi("/api/ops/orders/"+id+"/advance",{method:"POST",body:JSON.stringify(body)});
    toast(to==="DELIVERED"?"Delivered — client portal updated ✔":"Moved to "+STAGE_LABELS[to]+" ✔");
    closeModal("opsModal");await loadOrders();render();}
  catch(e){toast(e.message);}
}

let PAY_ORDER_ID=null;
function openPayModal(orderId){
  PAY_ORDER_ID=orderId;
  const o=MYORDERS.find(x=>x.id===orderId)||{};
  $("p_order_id").value=orderId;
  const amt=o.amountBdt?` + "`" + `Payable: ৳ ${o.amountBdt.toLocaleString()} BDT` + "`" + `:(o.items&&o.items[0]?` + "`" + `Payable: ৳ ${(o.items[0].unitPrice*o.items[0].qty*122).toLocaleString()} BDT` + "`" + `:'');
  $("pay_modal_amount").textContent=amt;
  $("p_trx").value=o.transactionId||"";
  $("p_phone").value=o.senderPhone||"";
  openModal("payModal");
}
async function submitPayModal(){
  const trx=$("p_trx").value.trim();
  const phone=$("p_phone").value.trim();
  if(!trx||!phone){toast("Please enter both Transaction ID and Sender Mobile.");return;}
  try{
    await api("/api/orders/"+PAY_ORDER_ID+"/payment",{method:"POST",body:JSON.stringify({transactionId:trx,senderPhone:phone})});
    toast("Payment details submitted — pending verification ✔");celebrate();
    closeModal("payModal");
    await loadOrders();
    if(VIEW==="orders")$("content").innerHTML=ordersInner();
  }catch(e){toast(e.message);}
}

async function opsVerifyPayment(id){
  try{
    await opsApi("/api/ops/orders/"+id+"/verify-payment",{method:"POST"});
    toast("Payment verified successfully ✔");
    closeModal("opsModal");
    await loadOrders();
    render();
  }catch(e){toast(e.message);}
}

function joinWalletWaitlist(){
  const em=(($("wl_email")||{}).value||"").trim();
  if(!em||!em.includes("@")){toast("Please enter a valid business email.");return;}
  localStorage.setItem("fad_wallet_joined","1");
  toast("You're on the FreakinWallet VIP List! $25 credit reserved 🎉");
  celebrate();
  render();
}

function walletHTML(){
  const userSignedUp=localStorage.getItem("fad_wallet_joined")==="1";
  return ` + "`" + `
  <div style="background:linear-gradient(135deg,rgba(124,58,237,.15),rgba(34,211,238,.12));border:1px solid rgba(34,211,238,.3);border-radius:16px;padding:22px;margin-bottom:20px;position:relative;overflow:hidden">
    <div style="position:absolute;top:-20px;right:-20px;font-size:110px;opacity:.06;user-select:none;pointer-events:none">💳</div>
    <div style="display:flex;align-items:center;gap:10px;margin-bottom:8px;flex-wrap:wrap">
      <span class="pill" style="color:#22D3EE;border-color:#22D3EE55;background:#22D3EE18;font-size:11px">🚀 IN ACTIVE DEVELOPMENT · Q4 2026</span>
      <span class="pill" style="color:#4ADE80;border-color:#4ADE8055;background:#4ADE8018;font-size:11px">🇧🇩 BANGLADESH GATEWAYS READY</span>
    </div>
    <h2 style="font-size:24px;font-weight:800;margin-bottom:6px">FreakinWallet — Agency Ad Budget Hub</h2>
    <p class="hint" style="max-width:640px;font-size:13.5px;color:#EDE9FE;opacity:.9">
      Deposit local Bangladeshi currency (BDT) via bKash, Nagad, Rocket, or Pathao Pay and automatically fund live Google, Meta, and TikTok ad campaigns without international card limits or forex bank halts.
    </p>
  </div>

  <div class="grid kpis" style="grid-template-columns:repeat(auto-fit,minmax(210px,1fr))">
    <div class="card kpi">
      <div class="lbl">Wallet Balance</div>
      <div class="val" style="color:#22D3EE">৳ 0.00 <span style="font-size:13px;color:var(--muted)">BDT</span></div>
      <div class="sub">Equivalent to $0.00 USD</div>
    </div>
    <div class="card kpi">
      <div class="lbl">Pending Deposits</div>
      <div class="val">৳ 0.00</div>
      <div class="sub">Bangla QR / MFS Auto-sync</div>
    </div>
    <div class="card kpi">
      <div class="lbl">Active Ad Credit</div>
      <div class="val" style="color:#4ADE80">৳ 0.00</div>
      <div class="sub">Ready for GHL Campaign Allocation</div>
    </div>
    <div class="card kpi">
      <div class="lbl">Lifetime Funded</div>
      <div class="val">৳ 0.00</div>
      <div class="sub">0 Transaction fees during beta</div>
    </div>
  </div>

  <div class="grid" style="grid-template-columns:1fr 1fr;gap:18px;margin-top:10px">
    <div class="card">
      <h3 style="font-size:15px;margin-bottom:12px;display:flex;align-items:center;gap:8px">
        <span>⚡ Quick Actions</span>
        <span class="pill" style="font-size:10px;padding:2px 8px;background:rgba(255,255,255,.08);color:var(--muted)">Preview</span>
      </h3>
      <div style="display:flex;flex-direction:column;gap:10px">
        <button class="btn" onclick="toast('Deposit portal launches with FreakinWallet in Q4 2026. Use Bangla QR in Order Desk for current orders!')" style="width:100%;text-align:left;padding:12px 16px;display:flex;align-items:center;gap:10px">
          <span>➕ Deposit Funds (bKash / Nagad / Pathao Pay / Card)</span>
          <span style="margin-left:auto;font-size:11px;opacity:.7">Soon</span>
        </button>
        <button class="btn ghost" onclick="toast('Instant GHL account budget injection will be available once your wallet is active.')" style="width:100%;text-align:left;padding:12px 16px;display:flex;align-items:center;gap:10px">
          <span>🚀 Allocate Spend to GHL Sub-Account</span>
          <span style="margin-left:auto;font-size:11px;opacity:.7">Soon</span>
        </button>
        <button class="btn ghost" onclick="toast('Auto-recharge rules protect your campaigns from pausing when balance dips below threshold.')" style="width:100%;text-align:left;padding:12px 16px;display:flex;align-items:center;gap:10px">
          <span>⚙ Auto-Recharge & Spend Safety Thresholds</span>
          <span style="margin-left:auto;font-size:11px;opacity:.7">Soon</span>
        </button>
      </div>
    </div>

    <div class="card">
      <h3 style="font-size:15px;margin-bottom:12px">🇧🇩 Supported Local Payment Methods</h3>
      <div style="display:grid;grid-template-columns:1fr 1fr;gap:10px;font-size:12.5px">
        <div style="background:rgba(255,255,255,.04);border:1px solid rgba(255,255,255,.08);padding:10px;border-radius:10px;display:flex;align-items:center;gap:8px">
          <span style="font-size:16px">📱</span> <b>Pathao Pay & Bangla QR</b>
        </div>
        <div style="background:rgba(255,255,255,.04);border:1px solid rgba(255,255,255,.08);padding:10px;border-radius:10px;display:flex;align-items:center;gap:8px">
          <span style="font-size:16px">🌸</span> <b>bKash Personal & Merchant</b>
        </div>
        <div style="background:rgba(255,255,255,.04);border:1px solid rgba(255,255,255,.08);padding:10px;border-radius:10px;display:flex;align-items:center;gap:8px">
          <span style="font-size:16px">🔥</span> <b>Nagad Islamic & Regular</b>
        </div>
        <div style="background:rgba(255,255,255,.04);border:1px solid rgba(255,255,255,.08);padding:10px;border-radius:10px;display:flex;align-items:center;gap:8px">
          <span style="font-size:16px">🚀</span> <b>DBBL Rocket & NexusPay</b>
        </div>
        <div style="background:rgba(255,255,255,.04);border:1px solid rgba(255,255,255,.08);padding:10px;border-radius:10px;display:flex;align-items:center;gap:8px">
          <span style="font-size:16px">💳</span> <b>Visa / Mastercard / Amex</b>
        </div>
        <div style="background:rgba(255,255,255,.04);border:1px solid rgba(255,255,255,.08);padding:10px;border-radius:10px;display:flex;align-items:center;gap:8px">
          <span style="font-size:16px">🏦</span> <b>NPSB / BEFTN Bank Transfer</b>
        </div>
      </div>
      <div class="hint" style="margin-top:12px;line-height:1.4">
        * Currently active: All payments for custom campaign builds are processed via the <b>Bangla QR (Pathao Pay)</b> scanner in the Order Desk.
      </div>
    </div>
  </div>

  <div class="card" style="margin-top:16px;background:linear-gradient(90deg,rgba(124,58,237,.08),transparent);border-color:rgba(124,58,237,.3)">
    <div style="display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:14px">
      <div>
        <h3 style="font-size:16px;margin-bottom:4px">🎁 Join the FreakinWallet Priority Beta</h3>
        <p class="hint">Be the first to access instant BDT campaign funding + receive $25 bonus ad credit on wallet launch.</p>
      </div>
      <div id="wl_box" style="display:flex;gap:8px;align-items:center">
        ${userSignedUp ? '<span class="pill live" style="font-size:13px;padding:8px 14px">✔ You are on the VIP Beta List (#149)</span>' : '<input id="wl_email" placeholder="Enter your business email" style="min-width:240px"><button class="btn" onclick="joinWalletWaitlist()">Join VIP Beta</button>'}
      </div>
    </div>
  </div>` + "`" + `;
}

/* ---------- boot ---------- */
(async()=>{
  try{
    await loadShell();
    await refreshAll();
  }catch(e){
    console.error("Startup error:",e);
    const c=$("content");
    if(c)c.innerHTML='<div class="empty"><b>Could not load data</b><div class="hint" style="margin-top:8px">'+esc(e.message||e)+'</div><div style="margin-top:14px"><button class="btn small" onclick="refreshAll()">Retry</button></div></div>';
  }
})();
window.closeModal=closeModal;window.refreshAll=refreshAll;window.submitCampaign=submitCampaign;window.openDetail=openDetail;window.openNewCamp=openNewCamp;window.filterCamps=filterCamps;window.saveBrand=saveBrand;window.resetBrand=resetBrand;window.preset=preset;
window.openOrderModal=openOrderModal;window.submitOrder=submitOrder;window.commentOrder=commentOrder;window.askTweak=askTweak;window.confirmDelivery=confirmDelivery;window.refreshOrdersNow=refreshOrdersNow;
window.opsLogin=opsLogin;window.opsLogout=opsLogout;window.openOps=openOps;window.opsAdvance=opsAdvance;window.render=render;
window.platformsHTML=platformsHTML;window.platformsInner=platformsInner;window.runLiveProbes=runLiveProbes;window.loadPlatforms=loadPlatforms;
window.togglePayMethod=togglePayMethod;window.openPayModal=openPayModal;window.submitPayModal=submitPayModal;window.opsVerifyPayment=opsVerifyPayment;window.joinWalletWaitlist=joinWalletWaitlist;
`

const pageTail = `</script>
</body></html>`
