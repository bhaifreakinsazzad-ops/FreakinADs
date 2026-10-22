package app

// =============================================================================
// FreakinADs — pkg/app/ui_motion.go
//
// Million-Dollar SaaS UI/UX & Tri-Engine Interactive Motion Layer:
//   1. Three.js WebGL Engine:
//      - Interactive 3D Holographic Ad Attribution Globe (#threeGlobeCanvas)
//      - Ambient GPU Constellation & Brand-Reactive Nebula (#bgWebGL)
//   2. Motion.dev Spring & Scroll Engine:
//      - Spring-physics view/card entrances, inView() viewport stagger,
//        scroll-linked top progress bar, 3D card perspective tilt & magnetic CTAs
//   3. Anime.js Choreography & SVG Engine:
//      - Interactive 4-Stage Value-Flow SVG Pipeline (strokeDashoffset pulses),
//        SVG circular KPI ring gauges, OCR laser-scan sweep & confetti physics
//   4. Global ⌘K Command Palette & 60-Second Guided Interactive Product Tour
// =============================================================================

const cssMillionDollar = `
/* ---------- Million-Dollar SaaS Typography & Luxury Glassmorphism ---------- */
@import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800&family=JetBrains+Mono:wght@500;700&family=Plus+Jakarta+Sans:wght@600;700;800&display=swap');

:root {
  color-scheme: dark;
  --brand-cyan: #38BDF8;
  --brand-orchid: #A855F7;
  --brand-magenta: #EC4899;
  --brand-coral: #FF7E5F;
  --brand-ads-gradient: linear-gradient(95deg, #A855F7 0%, #EC4899 52%, #FF7E5F 100%);
  --brand-loop-gradient: linear-gradient(135deg, #38BDF8 0%, #A855F7 52%, #FF7E5F 100%);
  --glass-border: rgba(148, 163, 184, 0.14);
  --glass-highlight: rgba(248, 250, 252, 0.18);
  --glow-primary: rgba(168, 85, 247, 0.36);
  --glow-accent: rgba(56, 189, 248, 0.30);
}

.brand-ads-grad {
  background: var(--brand-ads-gradient);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  font-weight: 800;
}

html {
  scroll-behavior: smooth;
}

body {
  font-family: 'Inter', 'Plus Jakarta Sans', -apple-system, BlinkMacSystemFont, system-ui, sans-serif;
  background-color: var(--bg);
  background-image:
    radial-gradient(ellipse 75% 50% at 18% -8%, rgba(56, 189, 248, 0.16), transparent 60%),
    radial-gradient(ellipse 70% 50% at 85% 12%, rgba(236, 72, 153, 0.15), transparent 58%),
    radial-gradient(ellipse 65% 45% at 52% 104%, rgba(255, 126, 95, 0.12), transparent 60%);
  background-attachment: fixed;
  overflow-x: hidden;
  selection-background-color: var(--primary);
}

h1, h2, h3, .logo .nm, .kpi .val {
  font-family: 'Plus Jakarta Sans', 'Inter', system-ui, sans-serif;
  letter-spacing: -0.02em;
}

code, pre, .rawjson, .mono-num {
  font-family: 'JetBrains Mono', ui-monospace, SFMono-Regular, monospace;
}

.kpi .val, td {
  font-variant-numeric: tabular-nums;
}

/* Ambient Three.js WebGL Canvas */
#bgWebGL {
  position: fixed;
  inset: 0;
  width: 100vw;
  height: 100vh;
  z-index: 0;
  pointer-events: none;
  opacity: 0.72;
  transition: opacity 0.5s ease;
}
body.webgl-off #bgWebGL {
  opacity: 0;
}

#app {
  position: relative;
  z-index: 1;
}

/* Motion.dev Top Scroll Progress Bar */
#scrollProgressBar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: linear-gradient(90deg, #38BDF8, #A855F7, #EC4899, #FF7E5F);
  transform-origin: 0% 50%;
  transform: scaleX(0);
  z-index: 120;
  box-shadow: 0 0 14px var(--accent);
  pointer-events: none;
}

/* Upgraded Frosted Sidebar Rail (Midnight Slate matched to Logo) */
.rail {
  width: 252px;
  background: linear-gradient(180deg, rgba(16, 21, 34, 0.94) 0%, rgba(13, 17, 28, 0.98) 100%);
  backdrop-filter: blur(22px) saturate(160%);
  -webkit-backdrop-filter: blur(22px) saturate(160%);
  border-right: 1px solid rgba(148, 163, 184, 0.12);
  box-shadow: 8px 0 36px rgba(0, 0, 0, 0.42);
  z-index: 20;
  transition: transform 0.35s cubic-bezier(0.16, 1, 0.3, 1);
}

.logo .mark {
  position: relative;
  overflow: hidden;
  box-shadow: 0 6px 22px rgba(168, 85, 247, 0.42), 0 0 14px rgba(56, 189, 248, 0.28);
  transition: transform 0.3s cubic-bezier(0.34, 1.56, 0.64, 1);
}
.logo:hover .mark {
  transform: scale(1.08) rotate(-3deg);
}

.navbtn {
  position: relative;
  overflow: hidden;
  transition: all 0.22s cubic-bezier(0.16, 1, 0.3, 1);
  border: 1px solid transparent;
}
.navbtn:hover {
  background: rgba(255, 255, 255, 0.065);
  border-color: rgba(56, 189, 248, 0.16);
  transform: translateX(3px);
  opacity: 1;
}
.navbtn.active {
  background: linear-gradient(90deg, rgba(56, 189, 248, 0.18) 0%, rgba(168, 85, 247, 0.26) 55%, rgba(255, 126, 95, 0.12) 100%);
  border-color: rgba(56, 189, 248, 0.34);
  box-shadow: 0 6px 20px rgba(168, 85, 247, 0.22), inset 0 1px 0 rgba(255, 255, 255, 0.15);
  opacity: 1;
}
.navbtn.active::before {
  content: "";
  position: absolute;
  left: 0;
  top: 16%;
  bottom: 16%;
  width: 3.5px;
  border-radius: 0 4px 4px 0;
  background: linear-gradient(180deg, #38BDF8, #A855F7, #FF7E5F);
  box-shadow: 0 0 10px var(--accent);
}

/* Upgraded Sticky Glass Topbar */
.topbar {
  background: rgba(21, 27, 40, 0.80);
  backdrop-filter: blur(18px) saturate(160%);
  -webkit-backdrop-filter: blur(18px) saturate(160%);
  border-bottom: 1px solid rgba(148, 163, 184, 0.12);
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.25);
  z-index: 15;
}

#viewTitle:focus {
  outline: none;
}

/* Specular Cursor-Tracking Spotlight Cards */
.card {
  position: relative;
  background: linear-gradient(165deg, rgba(29, 37, 54, 0.88) 0%, rgba(21, 27, 40, 0.94) 100%);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border: 1px solid rgba(148, 163, 184, 0.14);
  box-shadow: 0 10px 32px -6px rgba(0, 0, 0, 0.45), inset 0 1px 0 rgba(255, 255, 255, 0.08);
  transition: border-color 0.28s ease, box-shadow 0.28s ease, transform 0.28s cubic-bezier(0.16, 1, 0.3, 1);
  overflow: hidden;
}

.card::before {
  content: "";
  position: absolute;
  inset: 0;
  background: radial-gradient(
    460px circle at var(--mx, -200px) var(--my, -200px),
    rgba(56, 189, 248, 0.10),
    rgba(236, 72, 153, 0.06) 45%,
    transparent 72%
  );
  pointer-events: none;
  z-index: 0;
  opacity: 0;
  transition: opacity 0.3s ease;
}
.card:hover::before {
  opacity: 1;
}
.card:hover {
  border-color: rgba(56, 189, 248, 0.32);
  box-shadow: 0 16px 42px -8px rgba(0, 0, 0, 0.58), 0 0 24px rgba(168, 85, 247, 0.14), inset 0 1px 0 rgba(255, 255, 255, 0.12);
}
.card > * {
  position: relative;
  z-index: 1;
}

/* KPI Cards with SVG Ring Accents */
.kpi {
  transform-style: preserve-3d;
  will-change: transform;
}
.kpi .val {
  font-size: 28px;
  font-weight: 800;
  background: linear-gradient(135deg, #F8FAFC 25%, #7DD3FC 65%, #F472B6 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}

/* Tactile Spring Buttons (Matched to Infinity-F Logo Gradient) */
button.btn {
  position: relative;
  overflow: hidden;
  background: linear-gradient(135deg, #38BDF8 0%, #A855F7 52%, #FF7E5F 100%);
  transition: transform 0.2s cubic-bezier(0.34, 1.56, 0.64, 1), box-shadow 0.25s ease, filter 0.2s ease;
  box-shadow: 0 6px 20px rgba(168, 85, 247, 0.35), inset 0 1px 0 rgba(255, 255, 255, 0.28);
}
button.btn:hover {
  transform: translateY(-1.5px) scale(1.015);
  box-shadow: 0 10px 26px rgba(56, 189, 248, 0.34), 0 4px 16px rgba(236, 72, 153, 0.40);
  filter: brightness(1.07);
}
button.btn:active {
  transform: translateY(0.5px) scale(0.975);
}
button.btn.ghost {
  background: rgba(255, 255, 255, 0.035);
  border: 1px solid rgba(148, 163, 184, 0.22);
  box-shadow: none;
}
button.btn.ghost:hover {
  background: rgba(56, 189, 248, 0.09);
  border-color: rgba(56, 189, 248, 0.48);
  box-shadow: 0 4px 16px rgba(56, 189, 248, 0.16);
}

/* 3D Command Hero & Interactive Value Pipeline */
.hero-3d-wrap {
  display: grid;
  grid-template-columns: 1.35fr 0.65fr;
  gap: 20px;
  align-items: stretch;
  background: linear-gradient(135deg, rgba(21, 27, 40, 0.96) 0%, rgba(29, 37, 54, 0.94) 55%, rgba(36, 24, 52, 0.94) 100%);
  border: 1px solid rgba(56, 189, 248, 0.32);
  border-radius: 18px;
  padding: 22px 24px;
  position: relative;
  overflow: hidden;
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.58), inset 0 1px 0 rgba(255, 255, 255, 0.12);
}
@media (max-width: 980px) {
  .hero-3d-wrap {
    grid-template-columns: 1fr;
  }
}

.globe-stage {
  position: relative;
  min-height: 230px;
  border-radius: 14px;
  background: radial-gradient(circle at 50% 50%, rgba(124, 58, 237, 0.22), rgba(7, 6, 14, 0.75) 75%);
  border: 1px solid rgba(255, 255, 255, 0.08);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  cursor: grab;
}
.globe-stage:active {
  cursor: grabbing;
}
#threeGlobeCanvas {
  width: 100%;
  height: 230px;
  display: block;
}
.globe-overlay-pills {
  position: absolute;
  bottom: 10px;
  left: 10px;
  right: 10px;
  display: flex;
  justify-content: center;
  gap: 6px;
  flex-wrap: wrap;
  pointer-events: auto;
}
.globe-node-pill {
  font-size: 10px;
  font-weight: 700;
  padding: 3px 8px;
  border-radius: 99px;
  background: rgba(15, 13, 24, 0.82);
  border: 1px solid rgba(255, 255, 255, 0.15);
  color: var(--text);
  cursor: pointer;
  transition: all 0.2s ease;
}
.globe-node-pill:hover, .globe-node-pill.active {
  border-color: var(--accent);
  color: var(--accent);
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(34, 211, 238, 0.25);
}

/* Interactive 4-Stage Value Flow Blueprint (SVG + Anime.js) */
.pipeline-blueprint {
  position: relative;
  padding: 18px 20px;
  border-radius: 16px;
  background: linear-gradient(180deg, rgba(22, 19, 38, 0.88), rgba(15, 13, 24, 0.94));
  border: 1px solid rgba(255, 255, 255, 0.09);
}
.pipe-steps-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 14px;
  position: relative;
  z-index: 2;
}
@media (max-width: 900px) {
  .pipe-steps-grid {
    grid-template-columns: 1fr 1fr;
  }
}
@media (max-width: 540px) {
  .pipe-steps-grid {
    grid-template-columns: 1fr;
  }
}
.pipe-node {
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 13px;
  padding: 14px;
  cursor: pointer;
  transition: all 0.25s cubic-bezier(0.16, 1, 0.3, 1);
  position: relative;
}
.pipe-node:hover, .pipe-node.active {
  background: linear-gradient(145deg, rgba(124, 58, 237, 0.16), rgba(34, 211, 238, 0.08));
  border-color: var(--accent);
  transform: translateY(-4px);
  box-shadow: 0 12px 28px rgba(0, 0, 0, 0.45), 0 0 18px rgba(34, 211, 238, 0.15);
}
.pipe-step-num {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--primary), var(--accent));
  color: #fff;
  font-size: 11px;
  font-weight: 800;
  margin-right: 7px;
}

/* Command Palette (⌘K) */
.cmd-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 11px 14px;
  border-radius: 10px;
  cursor: pointer;
  transition: background 0.15s ease, transform 0.15s ease;
  border: 1px solid transparent;
}
.cmd-item:hover, .cmd-item.selected {
  background: linear-gradient(90deg, rgba(124, 58, 237, 0.25), rgba(34, 211, 238, 0.1));
  border-color: rgba(34, 211, 238, 0.3);
  transform: translateX(4px);
}
.kbd-tag {
  font-family: 'JetBrains Mono', monospace;
  font-size: 10.5px;
  padding: 2px 6px;
  border-radius: 5px;
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(255, 255, 255, 0.16);
  color: var(--muted);
}

/* Interactive Guided Tour Spotlight */
#tourOverlay {
  position: fixed;
  inset: 0;
  z-index: 200;
  pointer-events: none;
  display: none;
}
#tourOverlay.open {
  display: block;
}
#tourRing {
  position: fixed;
  border: 2px solid var(--accent);
  border-radius: 14px;
  box-shadow: 0 0 0 9999px rgba(7, 5, 14, 0.72), 0 0 28px var(--accent);
  transition: all 0.42s cubic-bezier(0.16, 1, 0.3, 1);
  pointer-events: none;
}
#tourCard {
  position: fixed;
  width: min(370px, 90vw);
  background: var(--surface);
  border: 1px solid var(--accent);
  border-radius: 16px;
  padding: 18px;
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.75);
  pointer-events: auto;
  z-index: 201;
  transition: top 0.38s cubic-bezier(0.16, 1, 0.3, 1), left 0.38s cubic-bezier(0.16, 1, 0.3, 1);
}

/* OCR Laser Scan Animation */
.ocr-laser-wrap {
  position: relative;
  overflow: hidden;
}
.ocr-laser-line {
  position: absolute;
  left: 0;
  right: 0;
  top: 0;
  height: 2px;
  background: linear-gradient(90deg, transparent, #22d3ee, #7c3aed, transparent);
  box-shadow: 0 0 12px #22d3ee;
  opacity: 0;
  pointer-events: none;
}

/* Mobile Responsive Drawer */
#mobileMenuBtn {
  display: none;
}
@media (max-width: 860px) {
  #mobileMenuBtn {
    display: inline-flex;
  }
  .rail {
    position: fixed;
    left: 0;
    top: 0;
    bottom: 0;
    display: flex !important;
    transform: translateX(-105%);
  }
  .rail.mobile-open {
    transform: translateX(0);
  }
  .topbar {
    padding: 12px 16px;
  }
  .content {
    padding: 16px;
  }
}

/* View Transitions API (same-document-transitions guide) */
::view-transition-old(root) {
  animation: 180ms cubic-bezier(0.4, 0, 1, 1) both fadeOutView;
}
::view-transition-new(root) {
  animation: 260ms cubic-bezier(0.16, 1, 0.3, 1) both fadeInView;
}
@keyframes fadeOutView {
  from { opacity: 1; transform: translateY(0); }
  to { opacity: 0; transform: translateY(-6px); }
}
@keyframes fadeInView {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}

@media (forced-colors: active) {
  .card, .hero-3d-wrap, .pipeline-blueprint, .pipe-node {
    border: 1px solid CanvasText;
  }
  .navbtn.active, button.btn {
    outline: 2px solid Highlight;
  }
  .kpi .val, .brand-ads-grad {
    -webkit-text-fill-color: CanvasText;
  }
}

@media (prefers-reduced-motion: reduce) {
  ::view-transition-group(*),
  ::view-transition-old(*),
  ::view-transition-new(*) {
    animation: none !important;
  }
  #bgWebGL {
    display: none !important;
  }
}
`

const jsInteractiveUX = `
/* ============================================================================
   💎 MILLION-DOLLAR SAAS INTERACTIVE ENGINE
   Three.js (3D WebGL) + Motion.dev (Spring Physics & Scroll) + Anime.js (SVG & Timelines)
   ============================================================================ */

let THREE_FX_ENABLED = localStorage.getItem("fad_3d_fx") !== "0";
let BG_SCENE = null, GLOBE_SCENE = null;
let ACTIVE_PIPE_STAGE = 0;
let TOUR_INDEX = -1;

/* ---------- 1. Motion.dev Universal Bridge (ESM + UMD + Spring Fallback) ---------- */
function getMotion() {
  if (window.Motion && typeof window.Motion.animate === "function") return window.Motion;
  // Fallback bridge using Web Animations API + Anime.js spring physics
  return {
    animate: (target, keyframes, opts = {}) => {
      if (hasAnime()) {
        const aOpts = {
          targets: target,
          duration: (opts.duration || 0.55) * 1000,
          easing: opts.type === "spring" ? "spring(1, 82, 13, 0)" : "easeOutExpo"
        };
        if (opts.delay && typeof opts.delay === "function") {
          aOpts.delay = (el, i) => opts.delay(i) * 1000;
        } else if (typeof opts.delay === "number") {
          aOpts.delay = opts.delay * 1000;
        }
        Object.assign(aOpts, keyframes);
        return window.anime(aOpts);
      }
    },
    stagger: (sec = 0.05) => (i) => i * sec,
    inView: (selector, callback) => {
      if (typeof IntersectionObserver === "undefined") return;
      const els = typeof selector === "string" ? document.querySelectorAll(selector) : [selector];
      const io = new IntersectionObserver((entries) => {
        entries.forEach((en) => {
          if (en.isIntersecting) {
            callback(en.target);
            io.unobserve(en.target);
          }
        });
      }, { threshold: 0.15 });
      els.forEach((el) => el && io.observe(el));
    }
  };
}

/* ---------- 2. Same-Document View Transitions + Accessibility Focus Routing ---------- */
function smoothNavigateView(targetView) {
  if (!targetView) return;
  const performDOMUpdate = () => {
    VIEW = targetView;
    if (targetView === "ops" || targetView === "branding") {
      const drw = $("agencyAdminDrawer");
      if (drw) drw.open = true;
    }
    document.querySelectorAll(".navbtn").forEach((x) => {
      x.classList.toggle("active", x.dataset.view === targetView);
    });
    const rail = document.querySelector(".rail");
    if (rail) rail.classList.remove("mobile-open");
    render();
  };

  // MANDATORY progressive enhancement check per same-document-transitions guide
  if (!document.startViewTransition || window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
    performDOMUpdate();
    const heading = $("viewTitle");
    if (heading) heading.focus({ preventScroll: true });
    return;
  }

  const transition = document.startViewTransition(() => {
    performDOMUpdate();
  });
  transition.finished.finally(() => {
    const heading = $("viewTitle");
    if (heading) heading.focus({ preventScroll: true });
  });
}

// Upgrade switchView and sidebar nav buttons to use smoothNavigateView
window.switchView = smoothNavigateView;
document.querySelectorAll(".navbtn").forEach((b) => {
  b.onclick = () => smoothNavigateView(b.dataset.view);
});

function toggleMobileRail() {
  const rail = document.querySelector(".rail");
  if (rail) rail.classList.toggle("mobile-open");
}
window.toggleMobileRail = toggleMobileRail;

/* ---------- 3. Three.js Engine #1: Ambient GPU Constellation & Nebula (#bgWebGL) ---------- */
function hexToThreeColor(hex, fallback) {
  if (typeof window.THREE === "undefined") return null;
  try {
    return new window.THREE.Color(hex || fallback || "#7C3AED");
  } catch (_) {
    return new window.THREE.Color(fallback || "#7C3AED");
  }
}

function initAmbientThreeBG() {
  const canvas = $("bgWebGL");
  if (!canvas || typeof window.THREE === "undefined") return;
  if (!THREE_FX_ENABLED) {
    document.body.classList.add("webgl-off");
  }

  const THREE = window.THREE;
  let renderer;
  try {
    renderer = new THREE.WebGLRenderer({ canvas, alpha: true, antialias: true, powerPreference: "high-performance" });
  } catch (e) {
    return;
  }
  renderer.setSize(window.innerWidth, window.innerHeight);
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));

  const scene = new THREE.Scene();
  const camera = new THREE.PerspectiveCamera(60, window.innerWidth / window.innerHeight, 0.1, 100);
  camera.position.z = 18;

  // Particle Constellation
  const count = 650;
  const geo = new THREE.BufferGeometry();
  const pos = new Float32Array(count * 3);
  const cols = new Float32Array(count * 3);

  const cPrimary = hexToThreeColor(BRAND.primaryColor, "#A855F7");
  const cAccent = hexToThreeColor(BRAND.accentColor, "#38BDF8");
  const cCoral = hexToThreeColor("#FF7E5F", "#FF7E5F");

  for (let i = 0; i < count; i++) {
    pos[i * 3] = (Math.random() - 0.5) * 48;
    pos[i * 3 + 1] = (Math.random() - 0.5) * 32;
    pos[i * 3 + 2] = (Math.random() - 0.5) * 24;

    const mix = Math.random();
    const col = mix < 0.5
      ? cAccent.clone().lerp(cPrimary, mix * 2)
      : cPrimary.clone().lerp(cCoral, (mix - 0.5) * 2);
    cols[i * 3] = col.r;
    cols[i * 3 + 1] = col.g;
    cols[i * 3 + 2] = col.b;
  }

  geo.setAttribute("position", new THREE.BufferAttribute(pos, 3));
  geo.setAttribute("color", new THREE.BufferAttribute(cols, 3));

  const mat = new THREE.PointsMaterial({
    size: 0.14,
    vertexColors: true,
    transparent: true,
    opacity: 0.65,
    blending: THREE.AdditiveBlending
  });

  const points = new THREE.Points(geo, mat);
  scene.add(points);

  // Subtle Wireframe Sacred Geometry Torus in deep background
  const torusGeo = new THREE.IcosahedronGeometry(7.5, 1);
  const torusMat = new THREE.MeshBasicMaterial({
    color: cPrimary,
    wireframe: true,
    transparent: true,
    opacity: 0.055
  });
  const wireMesh = new THREE.Mesh(torusGeo, torusMat);
  wireMesh.position.set(8, -2, -6);
  scene.add(wireMesh);

  let mouseX = 0, mouseY = 0;
  window.addEventListener("pointermove", (e) => {
    mouseX = (e.clientX / window.innerWidth - 0.5) * 2;
    mouseY = (e.clientY / window.innerHeight - 0.5) * 2;
  }, { passive: true });

  window.addEventListener("resize", () => {
    camera.aspect = window.innerWidth / window.innerHeight;
    camera.updateProjectionMatrix();
    renderer.setSize(window.innerWidth, window.innerHeight);
  });

  BG_SCENE = { scene, points, wireMesh, torusMat, geo };

  let frame = 0;
  function tick() {
    requestAnimationFrame(tick);
    if (!THREE_FX_ENABLED || document.hidden) return;
    frame += 0.0035;
    points.rotation.y = frame * 0.45 + mouseX * 0.12;
    points.rotation.x = Math.sin(frame * 0.5) * 0.08 - mouseY * 0.08;
    wireMesh.rotation.x = frame * 0.7;
    wireMesh.rotation.y = frame * 0.9;
    renderer.render(scene, camera);
  }
  tick();
}

/* ---------- 4. Three.js Engine #2: Interactive 3D Ad Attribution Globe (#threeGlobeCanvas) ---------- */
function initDashboardGlobe() {
  const canvas = $("threeGlobeCanvas");
  if (!canvas || typeof window.THREE === "undefined" || !THREE_FX_ENABLED) return;
  if (canvas.dataset.initialized === "1") return;
  canvas.dataset.initialized = "1";

  const THREE = window.THREE;
  let renderer;
  try {
    renderer = new THREE.WebGLRenderer({ canvas, alpha: true, antialias: true });
  } catch (e) {
    return;
  }
  const W = canvas.clientWidth || 320;
  const H = canvas.clientHeight || 230;
  renderer.setSize(W, H);
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));

  const scene = new THREE.Scene();
  const camera = new THREE.PerspectiveCamera(50, W / H, 0.1, 100);
  camera.position.z = 3.35;

  const group = new THREE.Group();
  scene.add(group);

  const cPrimary = hexToThreeColor(BRAND.primaryColor, "#A855F7");
  const cAccent = hexToThreeColor(BRAND.accentColor, "#38BDF8");
  const cCoral = hexToThreeColor("#FF7E5F", "#FF7E5F");

  // Fibonacci Particle Globe (1,600 nodes)
  const N = 1600;
  const gGeo = new THREE.BufferGeometry();
  const gPos = new Float32Array(N * 3);
  const gCol = new Float32Array(N * 3);
  const radius = 1.18;

  for (let i = 0; i < N; i++) {
    const phi = Math.acos(-1 + (2 * i) / N);
    const theta = Math.sqrt(N * Math.PI) * phi;
    gPos[i * 3] = radius * Math.cos(theta) * Math.sin(phi);
    gPos[i * 3 + 1] = radius * Math.sin(theta) * Math.sin(phi);
    gPos[i * 3 + 2] = radius * Math.cos(phi);

    const tNorm = (Math.sin(phi * 2.5) + 1) * 0.5;
    const c = tNorm < 0.5
      ? cAccent.clone().lerp(cPrimary, tNorm * 2)
      : cPrimary.clone().lerp(cCoral, (tNorm - 0.5) * 2);
    gCol[i * 3] = c.r;
    gCol[i * 3 + 1] = c.g;
    gCol[i * 3 + 2] = c.b;
  }
  gGeo.setAttribute("position", new THREE.BufferAttribute(gPos, 3));
  gGeo.setAttribute("color", new THREE.BufferAttribute(gCol, 3));

  const gMat = new THREE.PointsMaterial({
    size: 0.032,
    vertexColors: true,
    transparent: true,
    opacity: 0.92,
    blending: THREE.AdditiveBlending
  });
  const globePoints = new THREE.Points(gGeo, gMat);
  group.add(globePoints);

  // Inner Dark Core Sphere
  const coreGeo = new THREE.SphereGeometry(1.12, 24, 24);
  const coreMat = new THREE.MeshBasicMaterial({
    color: 0x101522,
    transparent: true,
    opacity: 0.88
  });
  group.add(new THREE.Mesh(coreGeo, coreMat));

  // Orbital Ad Network Rings (Sky Cyan, Orchid Violet, Magenta Rose, Sunset Coral)
  const ringColors = [0x38bdf8, 0xa855f7, 0xec4899, 0xff7e5f];
  const rings = [];
  ringColors.forEach((hex, idx) => {
    const rGeo = new THREE.RingGeometry(1.34 + idx * 0.08, 1.355 + idx * 0.08, 64);
    const rMat = new THREE.MeshBasicMaterial({
      color: hex,
      side: THREE.DoubleSide,
      transparent: true,
      opacity: 0.35
    });
    const ring = new THREE.Mesh(rGeo, rMat);
    ring.rotation.x = Math.PI / (2.2 + idx * 0.4);
    ring.rotation.y = idx * 0.6;
    group.add(ring);
    rings.push({ mesh: ring, mat: rMat });
  });

  // Interactive Drag Rotation
  let isDragging = false, prevX = 0, prevY = 0, velX = 0.005, velY = 0.001;
  canvas.addEventListener("pointerdown", (e) => {
    isDragging = true;
    prevX = e.clientX;
    prevY = e.clientY;
  });
  window.addEventListener("pointerup", () => { isDragging = false; });
  canvas.addEventListener("pointermove", (e) => {
    if (!isDragging) return;
    const dx = e.clientX - prevX;
    const dy = e.clientY - prevY;
    prevX = e.clientX;
    prevY = e.clientY;
    velX = dx * 0.008;
    velY = dy * 0.008;
    group.rotation.y += velX;
    group.rotation.x = Math.max(-0.8, Math.min(0.8, group.rotation.x + velY));
  });

  GLOBE_SCENE = { group, rings, renderer, scene, camera };

  function renderGlobe() {
    if (!document.body.contains(canvas)) return;
    requestAnimationFrame(renderGlobe);
    if (!THREE_FX_ENABLED || document.hidden) return;
    if (!isDragging) {
      group.rotation.y += velX;
      velX += (0.0045 - velX) * 0.05;
    }
    rings.forEach((r, i) => {
      r.mesh.rotation.z += 0.006 * (i % 2 === 0 ? 1 : -1);
    });
    renderer.render(scene, camera);
  }
  renderGlobe();
}

function focusGlobeNetwork(idx, el) {
  document.querySelectorAll(".globe-node-pill").forEach((p) => p.classList.remove("active"));
  if (el) el.classList.add("active");
  if (!GLOBE_SCENE) return;
  GLOBE_SCENE.rings.forEach((r, i) => {
    r.mat.opacity = (idx === -1 || idx === i) ? 0.85 : 0.15;
  });
  if (hasAnime() && GLOBE_SCENE.group) {
    window.anime({
      targets: GLOBE_SCENE.group.rotation,
      y: GLOBE_SCENE.group.rotation.y + 1.4,
      x: (idx - 1.5) * 0.25,
      duration: 750,
      easing: "easeOutExpo"
    });
  }
}
window.focusGlobeNetwork = focusGlobeNetwork;

function toggleThreeFX() {
  THREE_FX_ENABLED = !THREE_FX_ENABLED;
  localStorage.setItem("fad_3d_fx", THREE_FX_ENABLED ? "1" : "0");
  document.body.classList.toggle("webgl-off", !THREE_FX_ENABLED);
  const btn = $("fxToggleBtn");
  if (btn) btn.textContent = THREE_FX_ENABLED ? "🌐 3D FX: ON" : "🌐 3D FX: OFF";
  if (THREE_FX_ENABLED && VIEW === "dashboard") {
    setTimeout(initDashboardGlobe, 60);
  }
  toast(THREE_FX_ENABLED ? "Three.js 3D WebGL Engine enabled ✨" : "3D WebGL paused (Battery Saver Mode)");
}
window.toggleThreeFX = toggleThreeFX;

/* ---------- 5. Specular Spotlight + Motion.dev 3D Card Tilt & Scroll Progress ---------- */
function bindCardSpotlightsAndTilt(scope) {
  const root = scope || document;
  const M = getMotion();

  root.querySelectorAll(".card").forEach((card) => {
    if (card.dataset.spotBound === "1") return;
    card.dataset.spotBound = "1";

    card.addEventListener("pointermove", (e) => {
      const rect = card.getBoundingClientRect();
      const x = e.clientX - rect.left;
      const y = e.clientY - rect.top;
      card.style.setProperty("--mx", x + "px");
      card.style.setProperty("--my", y + "px");

      // Subtle 3D perspective tilt on KPI and platform cards
      if (card.classList.contains("kpi") || card.classList.contains("plat-card")) {
        const rx = ((y / rect.height) - 0.5) * -7;
        const ry = ((x / rect.width) - 0.5) * 7;
        card.style.transform = "perspective(700px) rotateX(" + rx.toFixed(2) + "deg) rotateY(" + ry.toFixed(2) + "deg) translateY(-2px)";
      }
    }, { passive: true });

    card.addEventListener("pointerleave", () => {
      if (card.classList.contains("kpi") || card.classList.contains("plat-card")) {
        card.style.transform = "perspective(700px) rotateX(0deg) rotateY(0deg) translateY(0px)";
        if (M && M.animate) {
          M.animate(card, { scale: [1.01, 1] }, { type: "spring", stiffness: 300, damping: 20 });
        }
      }
    });
  });
}

function initScrollProgress() {
  const bar = $("scrollProgressBar");
  if (!bar) return;
  const updateBar = () => {
    const doc = document.documentElement;
    const max = Math.max(1, doc.scrollHeight - doc.clientHeight);
    const pct = Math.min(1, Math.max(0, window.scrollY / max));
    bar.style.transform = "scaleX(" + pct.toFixed(4) + ")";
  };
  window.addEventListener("scroll", updateBar, { passive: true });
  updateBar();
}

/* ---------- 6. Interactive 4-Stage Value-Flow Pipeline (Anime.js SVG Choreography) ---------- */
const PIPE_STAGE_DETAILS = [
  {
    step: 1,
    icon: "✨",
    title: "1. Zero-Login AI Ad Studio",
    tag: "Hamoodi SyntheTech Intelligence · 1,020+ Models",
    blurb: "Visitors ideate Google Search RSAs, Meta FB/IG hooks, TikTok UGC scripts, 1080p Ad Banners, Voiceovers, and live Offer Landing Pages with zero login popups.",
    ctaLabel: "Open AI Ad Studio →",
    action: "switchView('aistudio')"
  },
  {
    step: 2,
    icon: "🛒",
    title: "2. Order Desk & Bangla QR OCR",
    tag: "Pathao Pay · bKash · Nagad",
    blurb: "Clients pick a service from your catalog, polish their brief with AI, scan the Bangla QR, and drop their payment screenshot for instant AI TrxID extraction.",
    ctaLabel: "Explore Order Desk →",
    action: "switchView('orders')"
  },
  {
    step: 3,
    icon: "⚡",
    title: "3. Specialist Production & AI QA",
    tag: "24–72h SLA · Pixel & CAPI QA",
    blurb: "Every request enters our dedicated media-buying pod where AI Co-Pilots and ad specialists configure audiences, UTMs, conversion pixels, and A/B creative splits.",
    ctaLabel: "Track Live SLA Status →",
    action: "switchView('orders')"
  },
  {
    step: 4,
    icon: "📈",
    title: "4. Live GHL Attribution & ROAS",
    tag: "Real-Time Pipeline Sync",
    blurb: "Delivered campaigns link directly to GoHighLevel sub-accounts so clients see live Spend, Leads, Appointments, and verified Pipeline ROAS inside their portal.",
    ctaLabel: "View Campaigns & ROAS →",
    action: "switchView('campaigns')"
  }
];

function renderExecutiveHeroAndBlueprint(t, roi, ctr, cpl) {
  const s = PIPE_STAGE_DETAILS[ACTIVE_PIPE_STAGE] || PIPE_STAGE_DETAILS[0];
  const nodesHTML = PIPE_STAGE_DETAILS.map((st, idx) => ` + "`" + `
    <div class="pipe-node ${idx === ACTIVE_PIPE_STAGE ? 'active' : ''}" onclick="selectPipeStage(${idx})" onmouseenter="selectPipeStage(${idx}, true)">
      <div style="display:flex;align-items:center;margin-bottom:6px">
        <span class="pipe-step-num">${st.step}</span>
        <b style="font-size:13px">${esc(st.icon)} ${esc(st.title.slice(3))}</b>
      </div>
      <div class="hint" style="font-size:11.5px;margin-bottom:8px">${esc(st.blurb.slice(0, 92))}…</div>
      <span class="tag" style="color:var(--accent);border-color:rgba(34,211,238,.25)">${esc(st.tag)}</span>
    </div>` + "`" + `).join("");

  return ` + "`" + `
  <!-- 3D WebGL Command Center Hero -->
  <div class="hero-3d-wrap">
    <div style="display:flex;flex-direction:column;justify-content:space-between;gap:14px">
      <div>
        <div class="flexrow" style="gap:8px;margin-bottom:12px">
          <span class="pill live" style="font-size:10.5px">🏢 ${esc((BRAND.owner || "Hoooplaaa Incorporated").toUpperCase())}</span>
          <span class="pill" style="font-size:10.5px;color:#e9d5ff;border-color:rgba(168,85,247,.45);background:rgba(168,85,247,.16)">🧠 AI BY ${esc((BRAND.aiProvider || "Hamoodi SyntheTech Intelligence").toUpperCase())}</span>
          <span class="pill" style="font-size:10.5px;color:#7dd3fc;border-color:rgba(56,189,248,.4);background:rgba(56,189,248,.12)">🇧🇩 BANGLA QR + OCR</span>
        </div>
        <div style="display:flex;align-items:center;gap:14px;margin-bottom:10px;flex-wrap:wrap">
          <div style="width:64px;height:64px;border-radius:16px;padding:2px;background:linear-gradient(135deg,#38BDF8,#A855F7,#FF7E5F);box-shadow:0 10px 28px rgba(168,85,247,.42);flex-shrink:0">
            <img src="/api/brand-logo" alt="FreakinADs — Universal Ads Manager" width="60" height="60" style="width:100%;height:100%;object-fit:cover;border-radius:14px;display:block">
          </div>
          <div>
            <h2 style="font-size:clamp(22px,2.5vw,30px);font-weight:800;line-height:1.15">
              ${formatBrandWordmark(BRAND.name || "FreakinADs")}
            </h2>
            <div style="font-size:11.5px;font-weight:800;letter-spacing:.22em;text-transform:uppercase;color:#7DD3FC;margin-top:3px">
              ${esc((BRAND.tagline || "UNIVERSAL ADS MANAGER").toUpperCase())} · <span style="color:#f472b6;letter-spacing:.08em">${esc(BRAND.owner || "Hoooplaaa Incorporated")}</span>
            </div>
          </div>
        </div>
        <p class="hint" style="font-size:13.5px;color:#cbd5e1;max-width:650px">
          Official Digital Sales &amp; Marketing command center by <b>${esc(BRAND.owner || "Hoooplaaa Incorporated")}</b>, powered by <b>${esc(BRAND.aiProvider || "Hamoodi SyntheTech Intelligence")}</b>. Launch Google, Meta, TikTok &amp; LinkedIn campaigns, 1080p creatives, live offer funnels, and Bangla QR Receipt OCR with zero login friction.
        </p>
      </div>

      <div class="flexrow" style="gap:10px">
        <button class="btn" onclick="switchView('aistudio')">✨ Launch AI Ad Studio</button>
        <button class="btn ghost" onclick="openOrderModal('')">🛒 Request Custom Campaign</button>
        <button class="btn ghost small" onclick="runDashboardAIAudit()">🧠 AI Portfolio Audit</button>
        <button class="btn ghost small" onclick="startGuidedTour()">🎯 60s Interactive Tour</button>
        <button class="btn ghost small" onclick="copyAdPromoLink()">📣 Copy Ad Link</button>
      </div>
      <div id="dash_ai_audit"></div>
    </div>

    <!-- Interactive Three.js 3D Globe Stage -->
    <div class="globe-stage" title="Drag to rotate 3D Ad Network Globe">
      <canvas id="threeGlobeCanvas"></canvas>
      <div class="globe-overlay-pills">
        <span class="globe-node-pill active" onclick="focusGlobeNetwork(-1, this)">🌐 All Networks</span>
        <span class="globe-node-pill" onclick="focusGlobeNetwork(0, this)">🟦 Google</span>
        <span class="globe-node-pill" onclick="focusGlobeNetwork(1, this)">🟣 Meta</span>
        <span class="globe-node-pill" onclick="focusGlobeNetwork(2, this)">🎵 TikTok</span>
        <span class="globe-node-pill" onclick="focusGlobeNetwork(3, this)">🇧🇩 Bangla QR</span>
      </div>
    </div>
  </div>

  <!-- Interactive 4-Stage Value Architecture Blueprint (Anime.js SVG Circuit) -->
  <div class="pipeline-blueprint">
    <div class="flexrow" style="margin-bottom:10px">
      <div>
        <span class="sec" style="font-size:11px;font-weight:800;color:var(--accent);text-transform:uppercase;letter-spacing:1px">⚡ Interactive Platform Workflow · How ${esc(BRAND.name || "FreakinADs")} Works</span>
        <div class="hint" style="font-size:12px">Hover or click any stage below to inspect the end-to-end client &amp; agency revenue loop:</div>
      </div>
      <div class="spacer"></div>
      <button class="btn small" id="pipeCtaBtn" onclick="${s.action}">${esc(s.ctaLabel)}</button>
    </div>

    <!-- Animated SVG Energy Circuit (Anime.js strokeDashoffset) -->
    <svg viewBox="0 0 800 22" style="width:100%;height:22px;display:block;margin-bottom:8px;overflow:visible">
      <defs>
        <linearGradient id="pipeGrad" x1="0%" y1="0%" x2="100%" y2="0%">
          <stop offset="0%" stop-color="#38BDF8"/>
          <stop offset="50%" stop-color="#A855F7"/>
          <stop offset="100%" stop-color="#FF7E5F"/>
        </linearGradient>
      </defs>
      <line x1="40" y1="11" x2="760" y2="11" stroke="rgba(255,255,255,0.09)" stroke-width="2" stroke-dasharray="6 6"/>
      <path class="svg-flow-pulse" d="M 40 11 L 760 11" fill="none" stroke="url(#pipeGrad)" stroke-width="3" stroke-linecap="round"/>
      <circle cx="110" cy="11" r="5" fill="#38BDF8"/>
      <circle cx="310" cy="11" r="5" fill="#A855F7"/>
      <circle cx="500" cy="11" r="5" fill="#EC4899"/>
      <circle cx="690" cy="11" r="5" fill="#FF7E5F"/>
    </svg>

    <div class="pipe-steps-grid">${nodesHTML}</div>

    <div id="pipeStageDetail" style="margin-top:12px;padding:10px 14px;border-radius:10px;background:rgba(124,58,237,.09);border:1px solid rgba(34,211,238,.22);display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap">
      <div style="font-size:12.5px"><b>${esc(s.icon)} ${esc(s.title)}:</b> <span style="color:var(--muted)">${esc(s.blurb)}</span></div>
      <button class="btn ghost small" onclick="${s.action}">${esc(s.ctaLabel)}</button>
    </div>
  </div>` + "`" + `;
}
window.renderExecutiveHeroAndBlueprint = renderExecutiveHeroAndBlueprint;

function copyAdPromoLink() {
  const dom = (BRAND && BRAND.domain) ? ("https://" + BRAND.domain) : location.origin;
  const promoUrl = dom.replace(/\/$/, "") + "/?utm_source=social_ad&utm_medium=cpc&utm_campaign=freakinads_launch";
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(promoUrl).catch(() => {});
  }
  toast("📣 Copied Advertising Campaign URL (with OpenGraph Logo Card): " + promoUrl);
}
window.copyAdPromoLink = copyAdPromoLink;

function selectPipeStage(idx, hoverOnly) {
  ACTIVE_PIPE_STAGE = idx;
  const s = PIPE_STAGE_DETAILS[idx] || PIPE_STAGE_DETAILS[0];
  document.querySelectorAll(".pipe-node").forEach((el, i) => {
    el.classList.toggle("active", i === idx);
  });
  const box = $("pipeStageDetail");
  if (box) {
    box.innerHTML = '<div style="font-size:12.5px"><b>' + esc(s.icon) + ' ' + esc(s.title) + ':</b> <span style="color:var(--muted)">' + esc(s.blurb) + '</span></div>' +
      '<button class="btn ghost small" onclick="' + s.action + '">' + esc(s.ctaLabel) + '</button>';
  }
  const topBtn = $("pipeCtaBtn");
  if (topBtn) {
    topBtn.textContent = s.ctaLabel;
    topBtn.setAttribute("onclick", s.action);
  }
  if (!hoverOnly && hasAnime() && box) {
    window.anime({ targets: box, scale: [0.985, 1], opacity: [0.7, 1], duration: 320, easing: "easeOutExpo" });
  }
}
window.selectPipeStage = selectPipeStage;

function animateValuePipelineSVG() {
  if (!hasAnime()) return;
  const path = document.querySelector(".svg-flow-pulse");
  if (!path || path.dataset.animating === "1") return;
  path.dataset.animating = "1";
  const len = path.getTotalLength ? path.getTotalLength() : 720;
  path.style.strokeDasharray = "140 " + len;
  window.anime({
    targets: path,
    strokeDashoffset: [len, -140],
    duration: 2800,
    easing: "linear",
    loop: true
  });
}

/* ---------- 7. Global ⌘K / Ctrl+K Command Palette ---------- */
const CMD_ACTIONS = [
  { icon: "✨", title: "Open AI Ad Studio (Zero-Login)", sub: "Generate Ad Copy, 1080p Banners, Voiceover & Funnels", kbd: "G S", run: () => smoothNavigateView("aistudio") },
  { icon: "✍️", title: "AI Generate Multi-Channel Ad Copy Pack", sub: "Google RSA + Meta FB/IG + TikTok UGC + LinkedIn", kbd: "A C", run: () => { smoothNavigateView("aistudio"); setTimeout(() => setStudioTab("copy"), 60); } },
  { icon: "🖼", title: "1080p Ad Banner & Neural Voiceover Studio", sub: "HTML5 Canvas + puter.ai.txt2img + txt2speech", kbd: "A B", run: () => { smoothNavigateView("aistudio"); setTimeout(() => setStudioTab("creative"), 60); } },
  { icon: "📐", title: "Interactive ROAS & Media Planner (USD + BDT ৳)", sub: "Simulate budget splits, CPL, Leads & ROAS", kbd: "A P", run: () => { smoothNavigateView("aistudio"); setTimeout(() => setStudioTab("planner"), 60); } },
  { icon: "🚀", title: "1-Click Offer Landing Page Builder", sub: "Generate & host live funnel at /lp/{slug}", kbd: "A L", run: () => { smoothNavigateView("aistudio"); setTimeout(() => setStudioTab("landing"), 60); } },
  { icon: "🧠", title: "Explore 1,020+ Live Puter.js AI Models", sub: "Switch between GPT-5.6, Claude 3.7, Gemini 2.5, DeepSeek V4", kbd: "A M", run: () => { smoothNavigateView("aistudio"); setTimeout(() => setStudioTab("models"), 60); } },
  { icon: "🛒", title: "Place New Custom Ad Request (Order Desk)", sub: "Includes AI Brief Polisher + Bangla QR Receipt OCR", kbd: "N O", run: () => openOrderModal("") },
  { icon: "📊", title: "Run AI Portfolio ROAS Audit", sub: "Instant diagnostic on Dashboard campaigns", kbd: "R A", run: () => { smoothNavigateView("dashboard"); setTimeout(runDashboardAIAudit, 120); } },
  { icon: "🛰", title: "Platform Health Board (Google · Meta · TikTok · LinkedIn)", sub: "Verify live GoHighLevel OAuth & API probes", kbd: "G P", run: () => smoothNavigateView("platforms") },
  { icon: "📈", title: "View & Manage Live Campaigns", sub: "Create, pause, activate or inspect GHL campaigns", kbd: "G C", run: () => smoothNavigateView("campaigns") },
  { icon: "💳", title: "FreakinWallet — BDT Ad Budget Hub", sub: "Pathao Pay, bKash, Nagad & Rocket ad funding", kbd: "G W", run: () => smoothNavigateView("wallet") },
  { icon: "🛠", title: "Agency Ops Console (Fulfillment & SLA Queue)", sub: "Advance stages, verify Bangla QR payments & use Ops AI Co-Pilot", kbd: "G O", run: () => smoothNavigateView("ops") },
  { icon: "🎨", title: "White-Label Branding Studio", sub: "Customize agency name, colors, domain & AI brand identities", kbd: "G B", run: () => smoothNavigateView("branding") },
  { icon: "🎯", title: "Start 60-Second Interactive Product Tour", sub: "Guided spotlight walkthrough of all platform superpowers", kbd: "T", run: () => startGuidedTour() },
  { icon: "🌐", title: "Toggle Three.js 3D WebGL Visuals On/Off", sub: "Switch between 3D GPU mode and Battery Saver mode", kbd: "3 D", run: () => toggleThreeFX() }
];

let CMD_FILTERED = CMD_ACTIONS;
let CMD_IDX = 0;

function openCmdPalette() {
  const m = $("cmdPaletteModal");
  if (!m) return;
  m.classList.add("open");
  popModal("cmdPaletteModal");
  const inp = $("cmdSearchInput");
  if (inp) {
    inp.value = "";
    filterCmdPalette("");
    setTimeout(() => inp.focus(), 40);
  }
}
window.openCmdPalette = openCmdPalette;

function filterCmdPalette(q) {
  const query = (q || "").toLowerCase().trim();
  CMD_FILTERED = CMD_ACTIONS.filter((a) =>
    !query || (a.title + " " + a.sub).toLowerCase().includes(query)
  );
  CMD_IDX = 0;
  renderCmdList();
}
window.filterCmdPalette = filterCmdPalette;

function renderCmdList() {
  const box = $("cmdListBox");
  if (!box) return;
  if (!CMD_FILTERED.length) {
    box.innerHTML = '<div class="empty" style="padding:24px">No matching commands found.</div>';
    return;
  }
  box.innerHTML = CMD_FILTERED.map((a, i) => ` + "`" + `
    <div class="cmd-item ${i === CMD_IDX ? 'selected' : ''}" onclick="execCmdItem(${i})" onmouseenter="CMD_IDX=${i};renderCmdList()">
      <span style="font-size:20px">${a.icon}</span>
      <div style="flex:1;min-width:0">
        <div style="font-weight:700;font-size:13.5px">${esc(a.title)}</div>
        <div class="hint" style="font-size:11.5px">${esc(a.sub)}</div>
      </div>
      <span class="kbd-tag">${esc(a.kbd)}</span>
    </div>` + "`" + `).join("");
}

function execCmdItem(idx) {
  const item = CMD_FILTERED[idx];
  closeModal("cmdPaletteModal");
  if (item && item.run) item.run();
}
window.execCmdItem = execCmdItem;

window.addEventListener("keydown", (e) => {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
    e.preventDefault();
    const m = $("cmdPaletteModal");
    if (m && m.classList.contains("open")) closeModal("cmdPaletteModal");
    else openCmdPalette();
    return;
  }
  const m = $("cmdPaletteModal");
  if (m && m.classList.contains("open")) {
    if (e.key === "Escape") { closeModal("cmdPaletteModal"); }
    else if (e.key === "ArrowDown") { e.preventDefault(); CMD_IDX = (CMD_IDX + 1) % Math.max(1, CMD_FILTERED.length); renderCmdList(); }
    else if (e.key === "ArrowUp") { e.preventDefault(); CMD_IDX = (CMD_IDX - 1 + Math.max(1, CMD_FILTERED.length)) % Math.max(1, CMD_FILTERED.length); renderCmdList(); }
    else if (e.key === "Enter") { e.preventDefault(); execCmdItem(CMD_IDX); }
  }
});

/* ---------- 8. Interactive 60-Second Guided Product Tour ---------- */
const TOUR_STEPS = [
  {
    view: "dashboard",
    selector: ".hero-3d-wrap",
    title: "1/5 · 3D Command Hero & Portfolio AI",
    body: "Welcome to your Million-Dollar SaaS Agency Hub! Interact with the live Three.js 3D Ad Network Globe, run a 1-click AI ROAS Audit, or inspect real-time GoHighLevel attribution KPIs."
  },
  {
    view: "dashboard",
    selector: ".pipeline-blueprint",
    title: "2/5 · Interactive 4-Stage Revenue Architecture",
    body: "This Anime.js-powered blueprint shows visitors exactly how your platform turns AI ideation into fulfilled GHL campaigns and verified ROAS."
  },
  {
    view: "aistudio",
    selector: ".card",
    title: "3/5 · Zero-Login Puter.js v2 AI Ad Studio",
    body: "Every visitor gets full access to 1,020+ AI models, multi-channel Ad Copy generation, a 1080p Canvas Banner + Voiceover Studio, ROAS Media Planner, and 1-Click Offer Landing Page hosting—with ZERO login popups!"
  },
  {
    view: "orders",
    selector: ".card",
    title: "4/5 · Automated Order Desk + Bangla QR OCR",
    body: "Clients order custom campaigns from your service menu, polish briefs with AI, pay via Bangla QR (Pathao Pay / bKash / Nagad), and auto-extract TrxIDs via AI Receipt OCR."
  },
  {
    view: "branding",
    selector: ".card",
    title: "5/5 · 100% White-Label Branding Studio",
    body: "Rebrand every color, logo, domain, and three.js shader in real time—or let the AI Brand Generator invent ready-to-sell agency identities in 1 click!"
  }
];

function startGuidedTour() {
  TOUR_INDEX = 0;
  const ov = $("tourOverlay");
  if (ov) ov.classList.add("open");
  renderTourStep();
}
window.startGuidedTour = startGuidedTour;

function nextTourStep() {
  TOUR_INDEX++;
  if (TOUR_INDEX >= TOUR_STEPS.length) {
    stopGuidedTour();
    celebrate();
    toast("🎉 Tour complete! Press ⌘K anytime to jump to any tool.");
    return;
  }
  renderTourStep();
}
window.nextTourStep = nextTourStep;

function stopGuidedTour() {
  TOUR_INDEX = -1;
  const ov = $("tourOverlay");
  if (ov) ov.classList.remove("open");
}
window.stopGuidedTour = stopGuidedTour;

function renderTourStep() {
  const step = TOUR_STEPS[TOUR_INDEX];
  if (!step) return stopGuidedTour();
  if (VIEW !== step.view) {
    smoothNavigateView(step.view);
    setTimeout(positionTourElements, 220);
  } else {
    positionTourElements();
  }
}

function positionTourElements() {
  const step = TOUR_STEPS[TOUR_INDEX];
  if (!step) return;
  const target = document.querySelector(step.selector) || $("content");
  const ring = $("tourRing");
  const card = $("tourCard");
  if (!target || !ring || !card) return;

  const r = target.getBoundingClientRect();
  const pad = 8;
  ring.style.top = Math.max(8, r.top - pad) + "px";
  ring.style.left = Math.max(8, r.left - pad) + "px";
  ring.style.width = Math.min(window.innerWidth - 16, r.width + pad * 2) + "px";
  ring.style.height = Math.min(window.innerHeight - 16, r.height + pad * 2) + "px";

  const cardTop = (r.bottom + 210 < window.innerHeight) ? (r.bottom + 18) : Math.max(20, r.top + 16);
  const cardLeft = Math.min(window.innerWidth - 390, Math.max(16, r.left + 16));
  card.style.top = cardTop + "px";
  card.style.left = cardLeft + "px";

  card.innerHTML = ` + "`" + `
    <div style="font-size:11px;font-weight:800;color:var(--accent);text-transform:uppercase;letter-spacing:.8px;margin-bottom:4px">${esc(step.title)}</div>
    <div class="hint" style="color:var(--text);font-size:13px;margin-bottom:14px">${esc(step.body)}</div>
    <div class="flexrow">
      <button class="btn small" onclick="nextTourStep()">${TOUR_INDEX === TOUR_STEPS.length - 1 ? "Finish Tour 🎉" : "Next Step →"}</button>
      <button class="btn ghost small" onclick="stopGuidedTour()">Skip</button>
      <div class="spacer"></div>
      <span class="hint" style="font-size:11px">Step ${TOUR_INDEX + 1} of ${TOUR_STEPS.length}</span>
    </div>` + "`" + `;
}

/* ---------- 9. Glassmorphic Dialogs (Replaces Raw Browser confirm/prompt) & OCR Laser Sweep ---------- */
let GLASS_DIALOG_RESOLVER = null;
let GLASS_DIALOG_IS_PROMPT = false;

function askGlassConfirm(title, message, okLabel, isDanger) {
  return new Promise((resolve) => {
    GLASS_DIALOG_RESOLVER = resolve;
    GLASS_DIALOG_IS_PROMPT = false;
    if ($("gd_title")) $("gd_title").textContent = title || "Confirm Action";
    if ($("gd_msg")) $("gd_msg").textContent = message || "";
    if ($("gd_input_wrap")) $("gd_input_wrap").style.display = "none";
    const okBtn = $("gd_ok_btn");
    if (okBtn) {
      okBtn.textContent = okLabel || "Confirm";
      okBtn.style.background = isDanger ? "#ef4444" : "";
    }
    openModal("glassDialogModal");
  });
}
window.askGlassConfirm = askGlassConfirm;

function askGlassPrompt(title, message, placeholder) {
  return new Promise((resolve) => {
    GLASS_DIALOG_RESOLVER = resolve;
    GLASS_DIALOG_IS_PROMPT = true;
    if ($("gd_title")) $("gd_title").textContent = title || "Enter Details";
    if ($("gd_msg")) $("gd_msg").textContent = message || "";
    if ($("gd_input_wrap")) $("gd_input_wrap").style.display = "block";
    const inp = $("gd_input");
    if (inp) {
      inp.value = "";
      inp.placeholder = placeholder || "";
      setTimeout(() => inp.focus(), 50);
    }
    const okBtn = $("gd_ok_btn");
    if (okBtn) {
      okBtn.textContent = "Submit →";
      okBtn.style.background = "";
    }
    openModal("glassDialogModal");
  });
}
window.askGlassPrompt = askGlassPrompt;

function resolveGlassDialog(confirmed) {
  closeModal("glassDialogModal");
  if (!GLASS_DIALOG_RESOLVER) return;
  const fn = GLASS_DIALOG_RESOLVER;
  GLASS_DIALOG_RESOLVER = null;
  if (!confirmed) {
    fn(GLASS_DIALOG_IS_PROMPT ? null : false);
    return;
  }
  if (GLASS_DIALOG_IS_PROMPT) {
    const val = ($("gd_input") ? $("gd_input").value : "").trim();
    fn(val || null);
  } else {
    fn(true);
  }
}
window.resolveGlassDialog = resolveGlassDialog;

function triggerOCRLaser(mode) {
  const id = mode === "pay" ? "p_laser" : "o_laser";
  const line = $(id);
  if (!line || !hasAnime()) return;
  line.style.opacity = "1";
  window.anime({
    targets: line,
    top: ["0%", "96%", "0%"],
    opacity: [1, 1, 0],
    duration: 1350,
    easing: "easeInOutSine"
  });
}
window.triggerOCRLaser = triggerOCRLaser;

/* ---------- 10. Hook into render() for Three.js Globe, Anime.js SVG & Motion.dev Tilts ---------- */
function enhanceRenderedView() {
  const c = $("content");
  bindCardSpotlightsAndTilt(c);
  if (VIEW === "dashboard") {
    initDashboardGlobe();
    animateValuePipelineSVG();
  }
  fxKpis();
}

// Observe #content mutations so every async view update (Orders, Ops, AI Studio, Platforms) gets full 3D tilt & spotlight polish
(function bootMillionDollarUX() {
  setTimeout(() => {
    initAmbientThreeBG();
    initScrollProgress();
    enhanceRenderedView();
    const c = $("content");
    if (c && typeof MutationObserver !== "undefined") {
      const mo = new MutationObserver(() => {
        enhanceRenderedView();
      });
      mo.observe(c, { childList: true });
    }
    let resizeTimer = null;
    window.addEventListener("resize", () => {
      clearTimeout(resizeTimer);
      resizeTimer = setTimeout(() => {
        if (VIEW === "dashboard" && SUMMARY) {
          barChart("chSpend", SUMMARY.byPlatform || {});
          pieChart("chLeads", SUMMARY.byPlatform || {});
        }
      }, 150);
    }, { passive: true });
  }, 60);
})();
`
