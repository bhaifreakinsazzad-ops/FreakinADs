# ⚡ FreakinADs — White-Label Ads Manager for GoHighLevel

**Agency Ad Command Center · by BhaiSazzaD**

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
- **Backups**: archive `brand.json` alongside the binary.

## 6. Important realities about "free reselling"

- FreakinADs itself costs nothing to run (open code, stdlib-only), but the
  **Ads Manager feature inside GHL requires ad platforms accounts in good
  standing**; every client still pays their own Google/Meta/TikTok **ad spend**.
- To resell legally you need a GHL plan that permits SaaS mode / sub-account
  reselling (e.g. Agency Pro with SaaS configuration). Review HighLevel's
  Terms of Service before charging clients.
- Your private-integration token has agency-wide power — treat it like a
  password. Rotate it if exposed.

## 7. Development

```bash
go vet ./... && go build -o freakinads .
```

Files: `config.go` (brand + env) · `ghl.go` (API client) · `server.go` (routes)
· `ui.go` (embedded SPA) · `demo.go` (sample data) · `main.go` (entrypoint).
