# ⚡ FreakinADs — Universal Ads Manager

> **Official Live Platform:** [https://freakinads.hoooplaaa.space](https://freakinads.hoooplaaa.space)  
> **Agency Owner:** **Hoooplaaa Incorporated** · *Digital Sales & Marketing Agency* ([https://hoooplaaa.space](https://hoooplaaa.space))  
> **AI Technology Provider:** **Hamoodi SyntheTech Intelligence**  
> **Developed & Powered By:** **NotRealEngine, LLC & BhaiSazzaD**  
> **Support:** [hoooplaaaincorporated@gmail.com](mailto:hoooplaaaincorporated@gmail.com) · `+8801778307704`  
> **GitHub Repository:** [https://github.com/bhaifreakinsazzad-ops/FreakinADs](https://github.com/bhaifreakinsazzad-ops/FreakinADs)  
> **Production Vercel:** [https://vercel.com/notrealengine/freakinads](https://vercel.com/notrealengine/freakinads)  
> **Supabase Cloud Database:** `https://zggbcdhpfyrsuiqmfhzh.supabase.co`

---


## Quick Start (Development)

```bash
cd /workspace
go build -o freakinads .

# Demo mode (sample data, preview your branding):
PORT=8080 ./freakinads
```

## Production Deployment (Windows)

The binary can be run as a background service on Windows. This repository now ships with helper scripts to make that straightforward.

### 1. Create an environment file

Copy the example to a real location and fill in your secrets:

```powershell
Copy-Item .env.example C:\opt\freakinads\freakinads.env
# Edit the file:
notepad C:\opt\freakinads\freakinads.env
```

Required variables:
| Variable | Description |
|----------|-------------|
| `GHL_TOKEN` | Private integration token (required for live mode) |
| `GHL_LOCATION_ID` | Default sandbox sub‑account ID |
| `OPS_TOKEN` *(optional)* | Secret for the Ops console |
| `PORT` *(optional)* | HTTP port (default `8080`) |
| `DATA_DIR` *(optional)* | Directory for `orders.json` (default `./data`) |

### 2. Start and stop the server with helper scripts

**PowerShell:**
```powershell
# Start FreakinADs in the background
powershell -ExecutionPolicy Bypass -File .\run.ps1

# Stop FreakinADs
powershell -ExecutionPolicy Bypass -File .\stop.ps1
```

**Command Prompt / Batch:**
```cmd
REM Start in background
start.bat

REM Stop
stop.bat
```

The launch script will:
1. Ensure `data/` exists.
2. Load environment variables from `freakinads.env` (if present).
3. Stop any conflicting previous instances and ensure port 8080 is clear.
4. Launch `freakinads.exe` as a persistent background process via WMI.
5. Save the PID to `freakinads.pid` and write logs to `server.log`.
6. Run an automated health check against `http://localhost:8080/api/status` to confirm readiness.

### 3. (Optional) Install as a Windows service with **nssm**

If you prefer a true service that survives reboots:
```powershell
# Download nssm (https://nssm.cc/download)
Invoke-WebRequest -Uri "https://nssm.cc/release/nssm-2.24.zip" -OutFile "nssm.zip"
Expand-Archive nssm.zip -DestinationPath "C:\nssm"
$servicePath = "C:\opt\freakinads"
New-Item -ItemType Directory -Force -Path $servicePath
Copy-Item -Force freakinads.exe $servicePath
Copy-Item -Force freakinads.env $servicePath
Copy-Item -Force run.ps1 $servicePath

# Register the service
C:\nssm\win64\nssm.exe install FreakinADs "C:\opt\freakinads\run.ps1"
C:\nssm\win64\nssm.exe start FreakinADs
```

The service will automatically restart on failure and start on boot.

### 4. Verify

```powershell
Invoke-WebRequest -Uri http://localhost:8080/api/status | ConvertFrom-Json
```
You should see a JSON payload with `mode` = `LIVE` (if you set `GHL_TOKEN`) or `DEMO` otherwise.

### 5. Branding

Edit `brand.json` via the UI (**My Branding** tab) or manually replace the file. Changes persist across restarts.

---

## Development notes
* The binary now logs to both the console **and** `server.log` (see `init()` in `main.go`).
* All required directories (`data/`) are created on first run.
* No external dependencies – pure Go stdlib.

Feel free to raise an issue if you need Docker or Linux systemd examples.

**Agency Ad Command Center · by Hoooplaaa Incorporated · Developed & Powered by NotRealEngine, LLC & BhaiSazzaD**

A single-binary Go web app that sits on top of your GoHighLevel agency account
(private integration token) and gives you a fully branded, resellable Ads
Manager UI: dashboards, campaigns CRUD, ad accounts, attribution snapshots and
a live **Branding Studio** to personalize everything.

On top of that it runs your **Client Request Engine**: clients place customized
ad requests through a branded **Order Desk** that looks fully automated — while
everything is actually fulfilled by **you** behind the private **Ops Console**.

Pure Go standard library — no external dependencies.

## The "automated but manual" flow

```
CLIENT (Order Desk)                        YOU (Ops Console · X-Ops-Token protected)
─────────────────────                      ─────────────────────────────────────────
1. Pick service from your price menu       1. Card lands in Active Queue w/ SLA timer
   (Google/Meta/TikTok builds, creative       + hidden 🔒 intake checklist per service
   packs, audits, tracking setup, custom)  2. ▶ Next stage: QUEUED → IN_PROGRESS → REVIEW
2. Submit brief, priority, budget             (client sees polished milestones like
3. Instant branded auto-confirmation         "In Production Queue", "QA & Final Review")
4. Live 6-step tracker + ETA countdown     3. Build it manually in Campaigns / GHL
5. Message team / request a tweak          4. 📦 Deliver + pick the GHL campaign ID +
   (auto-reopens production)                  delivery note → client portal updates
6. Confirm ⭐ → order closed                    instantly; linked campaign shows LIVE
                                                spend/leads/ROAS inside the ticket
```

Nothing is faked with timers — the tracker only moves when **you** act, yet each
action emits smooth, human-sounding milestones on the client side. Internal
events (intake checklists, rework nudges, assignee names) are stripped by
`PublicView()` so clients never see the sausage being made. Orders persist
crash-safe (atomic write + fsync) in `data/orders.json`. Delivery links the real
GHL campaign you built, so the client's ticket shows its live performance.

---

## 1. Quick start

```bash
cd /workspace
go build -o freakinads .

# Demo mode (sample data, preview your branding):
PORT=8080 ./freakinads

# Live mode (real GHL data):
GHL_TOKEN=pat-xxxxxxxxxxxxxxxx \
GHL_LOCATION_ID=<sandbox-subaccount-id> \
PORT=8080 ./freakinads
```

Open `http://localhost:8080` → sidebar → **🎨 My Branding** to rebrand the whole
app (name, logo text, colors, domain, footer note). Brand changes persist to
`brand.json`.

## 2. Environment variables

| Variable          | Required | Description                                                        |
|-------------------|----------|--------------------------------------------------------------------|
| `GHL_TOKEN`       | live     | Private integration/personal access token (`pat-…`). Token alone enables LIVE mode; leave unset for DEMO. |
| `GHL_LOCATION_ID` | optional | Default sub-account (location) ID. Agency tokens can also switch per-request via the location picker (`?location=`). |
| `GHL_BASE_URL`    | optional | Defaults to `https://services.leadconnectorhq.com`                 |
| `PORT`            | optional | Listen port, accepts `8080` or `:8080` (default `:8080`)           |
| `OPS_TOKEN`       | prod     | Bearer secret required (`X-Ops-Token` header) for the `/api/ops/*` agency console. Unset = open console (dev only). |
| `DATA_DIR`        | optional | Where `orders.json` is stored (default `./data`)                    |

## 3. GHL setup checklist (one time)

1. **Agency → Settings → Triggers & Actions → Private Integrations** (or
   *Settings → API* in newer versions): create a Private Integration App,
   enable **all scopes**, copy the generated token (`pat-…`).
2. Create a **sandbox sub-account** under your agency for testing so live
   client data is never touched during development.
3. In that sub-account: **Settings → Business Profile → Ads** — connect Google
   / Meta / TikTok accounts you own or have been granted manager access to.
4. The app proxies these GHL endpoints:
   - `GET /v2/agency/locations` (agency token → all sub-accounts)
   - `GET /v2/ads/accounts/{locationId}`
   - `GET/POST /v2/ads/campaigns`, `PUT/DELETE /v2/ads/campaigns/{id}`, toggle
   - `GET /v2/ads/adgroups`, `POST /v2/ads/snapshot`, opportunities/pipeline
5. Never commit `GHL_TOKEN`; inject it via your host's secret manager.

## 4. API surface

| Method      | Path                              | Purpose                          |
|-------------|-----------------------------------|----------------------------------|
| `GET`       | `/`                               | Branded SPA                      |
| `GET`       | `/api/status`                     | Demo vs Live + masked token info |
| `GET`       | `/api/brand`                      | Current brand config             |
| `POST`      | `/api/brand`                      | Update brand (persisted)         |
| `POST`      | `/api/brand/reset`                | Restore default brand            |
| `GET`       | `/api/locations`                  | Agency sub-accounts              |
| `GET`       | `/api/adaccounts`                 | Connected ad accounts            |
| `GET`       | `/api/campaigns?location=`        | Campaign list + metrics          |
| `POST`      | `/api/campaigns`                  | Create campaign                  |
| `PUT/PATCH` | `/api/campaigns/{id}`             | Update campaign                  |
| `DELETE`    | `/api/campaigns/{id}`             | Delete campaign                  |
| `POST`      | `/api/campaigns/{id}/toggle`      | Pause / activate                 |
| `GET`       | `/api/adgroups?campaignId=`       | Ad groups under a campaign       |
| `GET`       | `/api/snapshots`                  | Attribution snapshots            |
| `GET`       | `/api/summary`                    | Aggregated dashboard KPIs        |
| `GET`       | `/api/platforms`                  | Google/Meta/TikTok/LinkedIn health board (cached) |
| `POST`      | `/api/ops/platforms/check`        | Run real authenticated GHL probes (ops token) |
| `GET`       | `/api/catalog`                    | Orderable service catalog        |
| `POST`      | `/api/orders`                     | Client places a custom request   |
| `GET`       | `/api/orders?email=`              | Client's orders (public timeline)|
| `POST`      | `/api/orders/{id}/comment`        | Client message / tweak request   |
| `POST`      | `/api/orders/{id}/confirm`        | Client confirms + rates (⭐ closes order) |
| `GET`       | `/api/ops/orders`                 | Full queue incl. internal checklists (ops) |
| `POST`      | `/api/ops/orders/{id}/advance`    | Move stage: body `{"status":"QUEUED"|"IN_PROGRESS"|"REVIEW"|"DELIVERED","message":..,"deliveryNote":..}` |
| `POST`      | `/api/ops/orders/{id}/cancel`     | Cancel with reason               |
| `GET`       | `/api/ops/stats`                  | Revenue / SLA / rating stats     |

> **Order lifecycle:** `NEW → QUEUED → IN_PROGRESS → REVIEW → DELIVERED → COMPLETED`.
> Delivery happens via `advance` to `DELIVERED` (there is no separate `/deliver` route).
> A client tweak (`comment` on a delivered order) automatically reopens it to `IN_PROGRESS` and bumps `revisionCount`.
> Ops routes require the `X-Ops-Token` header when `OPS_TOKEN` is set.

## 5. Deploying for production / resale

### Option A: Vercel Serverless (Recommended for public cloud)

FreakinADs includes a zero-config serverless Go entrypoint configured for Vercel in [`api/index.go`](file:///d:/AI%20Factory%20Workspace/Antigravity/FreakinADs/api/index.go) and [`vercel.json`](file:///d:/AI%20Factory%20Workspace/Antigravity/FreakinADs/vercel.json).

1. Push your repository to GitHub.
2. In your [Vercel Dashboard](https://vercel.com) (or via Vercel CLI), import the `FreakinADs` repository.
3. Configure the following **Environment Variables** in Vercel Project Settings:
   - `GHL_TOKEN`: Your GoHighLevel private integration token.
   - `GHL_LOCATION_ID`: Default sandbox/client sub-account ID.
   - `OPS_TOKEN`: Secret key protecting the agency Ops Console.
   - `SUPABASE_URL`: `https://zggbcdhpfyrsuiqmfhzh.supabase.co`
   - `SUPABASE_KEY`: Your Supabase anon or service-role API key.
4. Deploy! Vercel automatically routes all HTTP traffic to the Go serverless handler.

### Option B: Supabase Cloud Database Setup

Because serverless environments have ephemeral local filesystems, FreakinADs automatically syncs white-label branding and client orders to your Supabase PostgreSQL database when `SUPABASE_URL` and `SUPABASE_KEY` are provided.

1. Open your [Supabase Dashboard](https://app.supabase.com) and navigate to the **SQL Editor**.
2. Run the provided SQL migration in [`supabase/schema.sql`](file:///d:/AI%20Factory%20Workspace/Antigravity/FreakinADs/supabase/schema.sql).
3. Copy your project URL (`https://<project-ref>.supabase.co`) and API Key (`anon` or `service_role`) to your `.env` or Vercel environment variables.

### Option C: VPS / Windows / Linux Dedicated Server

```
[Client browser] → HTTPS (Caddy/nginx/Traefik) → freakinads :8080 (localhost only)
```

- **TLS**: put Caddy or nginx in front (auto Let's Encrypt). Point your custom
  domain (e.g. `ads.youragency.com`) at the server.
- **systemd example** (`/etc/systemd/system/freakinads.service`):

  ```ini
  [Unit]
  Description=FreakinADs white-label ads manager
  After=network.target

  [Service]
  WorkingDirectory=/opt/freakinads
  EnvironmentFile=/etc/freakinads.env     # GHL_TOKEN=... (chmod 600 this file!)
  ExecStart=/opt/freakinads/freakinads
  Restart=always

  [Install]
  WantedBy=multi-user.target
  ```

- **Firewall**: expose only 80/443; keep the app port bound to localhost.
- **Backups**: archive `brand.json` and `data/orders.json` alongside the binary (or rely on Supabase).

## 6. Important realities about "free reselling"

- FreakinADs itself costs nothing to run (open code, stdlib-only), but the
  **Ads Manager feature inside GHL requires ad platforms accounts in good
  standing**; every client still pays their own Google/Meta/TikTok **ad spend**.
- To resell legally you need a GHL plan that permits SaaS mode / sub-account
  reselling (e.g. Agency Pro with SaaS configuration). Review HighLevel's
  Terms of Service before charging clients.
- Your private-integration token has agency-wide power — treat it like a
  password. Rotate it if exposed.

## 7. Development & Testing

```bash
# Run unit tests
go test -v ./...

# Vet and build
go vet ./... && go build -o freakinads .
```

Files: `config.go` (brand + env) · `ghl.go` (API client) · `server.go` (routes)
· `ui.go` (embedded SPA) · `demo.go` (sample data) · `orders.go` (order engine) · `main.go` (entrypoint).


---

## 8. ✨ Zero-Login Puter.js v2 AI & Cloud Suite

FreakinADs embeds the official **Puter.js v2 SDK** (`https://js.puter.com/v2/`) paired with a **Zero-Login Hybrid Architecture** ([`pkg/app/ai.go`](file:///d:/AI%20Factory%20Workspace/Antigravity/FreakinADs/pkg/app/ai.go) + [`pkg/app/ui_puter.go`](file:///d:/AI%20Factory%20Workspace/Antigravity/FreakinADs/pkg/app/ui_puter.go)) so that **every visitor enjoys 100% of AI, OCR, Voiceover, Hosting & Vault features without ever hitting a Puter.js sign-in popup**:

- **Zero-Popup Guard (`guardPuterZeroLogin`)**: Intercepts `puter.ui.authenticateWithPuter` during visitor sessions so no uninvited login window ever blocks a client.
- **✨ AI Ad Studio (6 Sub-Tabs)**:
  1. **Ad Copy & Hooks (`puter.ai.chat`)**: Generates ready-to-launch Google RSA headlines/descriptions/keywords, Meta FB/IG hooks & primary text, TikTok/Reels 15s UGC scripts, and LinkedIn B2B sponsored updates.
  2. **1080p Visual Banner & Voiceover (`puter.ai.txt2img` + `puter.ai.txt2speech` + HTML5 Canvas)**: Live 1080p ad banner designer with downloadable PNGs, optional Puter `txt2img` backgrounds, and neural English/Bengali voiceover playback.
  3. **ROAS & Media Planner**: Interactive budget simulator ($300–$25,000/mo) with USD + BDT (`৳`) projections, channel split bars, and 1-click Order Desk pre-fill.
  4. **1-Click Offer Landing Page Builder (`puter.hosting` + `/lp/{slug}`)**: Generates mobile-responsive HTML offer funnels hosted immediately at `/lp/{slug}`, downloadable as standalone `.html`, or publishable to `*.puter.site`.
  5. **1,020+ Live AI Model Explorer (`puter.ai.listModels`)**: Queries Puter's zero-auth catalog (`https://api.puter.com/puterai/chat/models/details`) across OpenAI, Anthropic, Google Gemini, DeepSeek, Meta, and Mistral.
  6. **Zero-Login Client Vault (`IndexedDB` `puter_cache` + `/api/vault`)**: Auto-saves client order briefs, ad copy packs, media plans, and landing pages with zero login prompts.
- **📸 Smart Bangla QR Receipt OCR (`puter.ai.img2txt` + `/api/ai/ocr`)**: Drag-and-drop or paste a **Pathao Pay, bKash, Nagad, Rocket, Upay, or Bank** receipt screenshot inside the Order Desk or Payment Modal to auto-extract the `Transaction ID`, `Sender Wallet Phone`, and `Amount (BDT ৳)`.
- **🤖 Ops AI Co-Pilot & Dashboard ROAS Audit**: Inside the private Ops Console, 1-click AI Co-Pilot drafts executive delivery notes, QA summaries, and auto-builds linked campaigns.

### Zero-Login AI & Cloud API Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| `GET`  | `/api/ai/status` | Zero-login Puter.js v2 engine status & capabilities |
| `GET`  | `/api/ai/models` | Live 1,020+ Puter AI model catalog (`?q=&provider=`) |
| `POST` | `/api/ai/chat` | Unified zero-login AI tasks (`ad_copy`, `polish_brief`, `media_plan`, `landing_page`, `ops_copilot`, `concierge`, `brand_gen`, `dashboard_audit`) |
| `POST` | `/api/ai/ocr` | Smart Bangla QR / Pathao Pay / bKash receipt OCR scanner |
| `GET`  | `/api/lp` | List generated offer landing pages |
| `POST` | `/api/lp` | Generate & host a new offer landing page |
| `GET`  | `/lp/{slug}` | Serve live hosted HTML landing page funnel |
| `GET`  | `/api/vault` | List or fetch saved client vault entries (`?key=`) |
| `POST` | `/api/vault` | Save client brief, ad pack, or media plan to vault |
| `POST` | `/api/ops/puter-token` | Configure optional agency-sponsored `PUTER_AUTH_TOKEN` (ops) |


---

## 9. 💎 Tri-Engine Interactive Motion & 3D UI (`Three.js` · `Anime.js` · `Motion.dev`)

FreakinADs pairs its single-binary Go backend with a GPU-accelerated, spring-physics SaaS interface ([`pkg/app/ui_motion.go`](file:///d:/AI%20Factory%20Workspace/Antigravity/FreakinADs/pkg/app/ui_motion.go)):

- **🌐 Three.js WebGL Engine (`three@0.160.0`)**:
  - **Interactive 3D Ad Attribution Globe (`#threeGlobeCanvas`)**: Drag-to-rotate 1,600-node Fibonacci particle globe with orbital network rings (**Google**, **Meta**, **TikTok**, **Bangla QR**) inside the Dashboard Command Hero.
  - **Ambient GPU Constellation (`#bgWebGL`)**: Mouse-reactive particle nebula & wireframe geometry dynamically tinted by the agency's live white-label `BRAND.primaryColor` and `BRAND.accentColor` (with a 1-click `🌐 3D FX: ON/OFF` toggle in the topbar).
- **⚡ Motion.dev Spring & Scroll Engine (`motion@11.11.13`)**:
  - **Spring Physics & 3D Perspective Tilt**: Cards and KPI tiles track pointer coordinates (`--mx`, `--my`) for radial specular spotlight borders and 3D perspective hover tilt that settles with spring physics.
  - **Scroll-Linked Progress Bar (`#scrollProgressBar`) & `inView` Reveals**: Tracks scroll position smoothly at the top of the viewport.
- **🎯 Anime.js Choreography & SVG Engine (`animejs@3.2.2`)**:
  - **Interactive 4-Stage Value-Flow Blueprint**: Animated SVG energy pulses (`strokeDashoffset`) visually explain the entire platform flow (*1. Zero-Login AI Studio → 2. Order Desk & Bangla QR OCR → 3. Private Ops Co-Pilot → 4. Live GHL Attribution*).
  - **KPI Odometers, Progress Bars & Celebrations**: Smooth tabular-numeral count-ups and physics confetti bursts on order placement and delivery confirmation.
- **⌨️ Global `⌘K` Command Palette & `🎯 60s Tour`**:
  - Press `⌘K` / `Ctrl+K` anywhere to search and trigger 15+ platform actions, or click `🎯 60s Tour` for an interactive spotlight walkthrough.
