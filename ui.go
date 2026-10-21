package main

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

<div class="toast" id="toast"></div>

<script>window.__BRAND__=JSON.parse(document.getElementById("branddata").textContent);applyBrand(window.__BRAND__);</script>
<script type="application/json" id="branddata">@@BRANDJSON@@</script>
<script>`

const jsCore = `
"use strict";
let BRAND={}, STATUS={}, CAMPS=[], ACCOUNTS=[], LOCS=[], SNAPSHOTS=[], VIEW="dashboard", CUR=null;

const $=id=>document.getElementById(id);
const fmt$=(n)=>"$"+Number(n||0).toLocaleString(undefined,{maximumFractionDigits:2});
const fmtN=(n)=>Number(n||0).toLocaleString();
const esc=(s)=>String(s??"").replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
async function api(path,opts={}){const r=await fetch(path,{headers:{"Content-Type":"application/json"},...opts});const j=await r.json();if(!r.ok)throw new Error(j.error||r.status);return j;}
function toast(msg){const t=$("toast");t.textContent=msg;t.classList.add("show");setTimeout(()=>t.classList.remove("show"),2600);}
function openModal(id){$(id).classList.add("open")}function closeModal(id){$(id).classList.remove("open")}
function roiClass(v){return v>=10?"roi-good":v>=4?"roi-mid":"roi-bad";}

function applyBrand(b){BRAND=b;document.title=b.name+" — Ads Manager";
  $("brandName").textContent=b.name;$("brandTag").textContent=b.tagline;$("logoMark").textContent=b.logoText||b.name.slice(0,2);
  $("railFoot").innerHTML=` + "`" + `<b>${esc(b.owner)}</b><br>${esc(b.resaleNote)}<br><a href="${esc(b.websiteUrl)}" target="_blank">${esc(b.domain)}</a><br>v${esc(b.version)} · ${esc(b.supportEmail)}` + "`" + `;
  const root=document.documentElement.style;
  root.setProperty("--primary",b.primaryColor);root.setProperty("--accent",b.accentColor);
  root.setProperty("--sidebar",b.sidebarBg);root.setProperty("--bg",b.backgroundColor);
  root.setProperty("--surface",b.surfaceColor);root.setProperty("--text",b.textColor);root.setProperty("--muted",b.mutedColor);}

async function loadShell(){
  BRAND=await api("/api/brand");applyBrand(BRAND);
  STATUS=await api("/api/status");
  const p=$("connPill");p.textContent=STATUS.connected?"● LIVE · GHL":"● DEMO MODE";p.className="pill "+(STATUS.connected?"live":"demo");
  LOCS=await api("/api/locations");
  const sel=$("locSel");sel.innerHTML='<option value="">All Clients (Agency)</option>'+LOCS.map(l=>` + "`" + `<option value="${esc(l.id)}">${esc(l.name)}</option>` + "`" + `).join("");
  sel.onchange=refreshAll;
}

async function refreshAll(){
  const q=locQ();
  try{
    [CAMPS,ACCOUNTS,SNAPSHOTS]=await Promise.all([api("/api/campaigns"+q),api("/api/adaccounts"+q),api("/api/snapshots"+q)]);
  }catch(e){toast("API error: "+e.message);}
  render();
}
function locQ(){const v=$("locSel").value;return v?("?location="+encodeURIComponent(v)):"";}

document.querySelectorAll(".navbtn").forEach(b=>b.onclick=()=>{VIEW=b.dataset.view;
  document.querySelectorAll(".navbtn").forEach(x=>x.classList.toggle("active",x===b));render();});

function setViewTitle(){$("viewTitle").textContent={dashboard:"Dashboard",campaigns:"Campaigns",accounts:"Connected Ad Accounts",snapshots:"Attribution Snapshots",branding:"My Branding — White-Label Studio"}[VIEW];}

function render(){setViewTitle();const c=$("content");
  if(VIEW==="dashboard")c.innerHTML=dashHTML();
  else if(VIEW==="campaigns")c.innerHTML=campsHTML();
  else if(VIEW==="accounts")c.innerHTML=accountsHTML();
  else if(VIEW==="snapshots")c.innerHTML=snapHTML();
  else c.innerHTML=brandHTML();
  if(VIEW==="dashboard")drawCharts();}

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

/* ---------- boot ---------- */
(async()=>{try{await loadShell();await refreshAll();}catch(e){$("content").innerHTML='<div class="empty">Startup error: '+esc(e.message)+'</div>';}})();
window.closeModal=closeModal;window.refreshAll=refreshAll;window.submitCampaign=submitCampaign;window.openDetail=openDetail;window.openNewCamp=openNewCamp;window.filterCamps=filterCamps;window.saveBrand=saveBrand;window.resetBrand=resetBrand;window.preset=preset;
`

const pageTail = `</script>
</body></html>`
