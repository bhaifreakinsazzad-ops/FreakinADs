# ⚡ FreakinADs — White-Label Ads Manager for GoHighLevel

**Agency Ad Command Center · by BhaiSazzaD**

A single-binary Go web app that sits on top of your GoHighLevel agency account
(private integration token) and gives you a fully branded, resellable Ads
Manager UI: dashboards, campaigns CRUD, ad accounts, attribution snapshots and
a live **Branding Studio** to personalize everything.

Pure Go standard library — no external dependencies.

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
