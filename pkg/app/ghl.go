package app

// =============================================================================
// FreakinADs — ghl.go : Go High Level API client (private integration token)
// =============================================================================

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// GHLClient talks to services.leadconnectorhq.com using the Version 2021-04-15+
// headers required by private integrations / personal auth tokens.
type GHLClient struct {
	cfg    GHLConfig
	http   *http.Client
	cached []SubAccount // cached agency locations
	cacheT time.Time
}

func NewGHLClient(cfg GHLConfig) *GHLClient {
	return &GHLClient{
		cfg:  cfg,
		http: &http.Client{Timeout: 25 * time.Second},
	}
}

// Connected reports whether a token is configured. When false the app boots in
// DEMO MODE with realistic sample data so branding can be previewed. The
// location ID may be supplied per-request via ?location= (agency mode), so it
// is not required for live mode.
func (c *GHLClient) Connected() bool {
	return c.cfg.Token != ""
}

// ---------------------------------------------------------------------------
// Data models mirroring GHL's Ads Manager payloads
// ---------------------------------------------------------------------------

type AdAccount struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Type          string  `json:"type"` // google | facebook | tiktok | linkedin
	Status        string  `json:"status"`
	Balance       float64 `json:"balance"`
	Currency      string  `json:"currency"`
	DailyBudget   float64 `json:"dailyBudget"`
	LifetimeSpent float64 `json:"lifetimeSpend"`
	OwnerLocation string  `json:"ownerLocation"`
}

type Campaign struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	AdAccountID    string   `json:"adAccountId"`
	AdAccountName  string   `json:"adAccountName"`
	Platform       string   `json:"platform"`
	Status         string   `json:"status"` // ACTIVE | PAUSED | COMPLETED | DRAFT
	Objective      string   `json:"objective"`
	DailyBudget    float64  `json:"dailyBudget"`
	LifetimeBudget float64  `json:"lifetimeBudget"`
	Spend          float64  `json:"spend"`
	Impressions    int64    `json:"impressions"`
	Clicks         int64    `json:"clicks"`
	Leads          int64    `json:"leads"`
	Appointments   int64    `json:"appointments"`
	PipelineValue  float64  `json:"pipelineValue"`
	Roi            float64  `json:"roi"`
	StartDate      string   `json:"startDate"`
	EndDate        string   `json:"endDate"`
	Tags           []string `json:"tags"`
	LocationID     string   `json:"locationId"`
	LocationName   string   `json:"locationName"`
}

type AdGroup struct {
	ID          string  `json:"id"`
	CampaignID  string  `json:"campaignId"`
	Name        string  `json:"name"`
	Status      string  `json:"status"`
	Targeting   string  `json:"targeting"`
	BudgetShare float64 `json:"budgetShare"`
	Spend       float64 `json:"spend"`
	Results     int64   `json:"results"`
}

type SubAccount struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// PlatformInfo describes one of the ad networks GoHighLevel's Ads Manager
// supports and whether the agency has a working connection for it.
type PlatformInfo struct {
	Key          string `json:"key"` // google | facebook | tiktok | linkedin
	Label        string `json:"label"`
	Blurb        string `json:"blurb"`
	Connected    int    `json:"connected"`    // # of healthy linked accounts
	NeedsReauth  int    `json:"needsReauth"`  // # broken/expired links
	Broken       bool   `json:"broken"`       // endpoint-level failure (live probe)
	Status       string `json:"status"`       // OPERATIONAL | DEGRADED | NOT_CONNECTED | PROBE_FAILED
	LastSync     string `json:"lastSync"`
	SupportedByGHL bool `json:"supportedByGhl"`
	Probe        *probeResult `json:"probe,omitempty"` // live API probe result
}

// probeSet attaches a probe result (helper kept for clarity at call sites).
func (p *PlatformInfo) probeSet(pr *probeResult) { p.Probe = pr }

type AnalyticsSummary struct {
	Spend         float64 `json:"spend"`
	Impressions   int64   `json:"impressions"`
	Clicks        int64   `json:"clicks"`
	Leads         int64   `json:"leads"`
	PipelineValue float64 `json:"pipelineValue"`
	Roi           float64 `json:"roi"`
	Ctr           float64 `json:"ctr"`
	Cpc           float64 `json:"cpc"`
	Cpl           float64 `json:"cpl"`
}

// ---------------------------------------------------------------------------
// Core request helper
// ---------------------------------------------------------------------------

func (c *GHLClient) do(method, path string, query url.Values, body any, out any) error {
	u := c.cfg.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, u, rdr)
	if err != nil {
		return err
	}
	// Private-integration auth: Bearer token from Agency > Settings > Private Integrations
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	req.Header.Set("Version", "2021-04-15")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("network error calling GHL: %w", err)
	}
	defer res.Body.Close()

	data, _ := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("ghl %s %s -> HTTP %d: %s", method, path, res.StatusCode, truncate(string(data), 400))
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// ---------------------------------------------------------------------------
// Agency sub-accounts (locations) — powers the client/location switcher
// GET /v2/agency/locations  (agency-level scopes on the private integration)
// Falls back to treating GHL_LOCATION_ID as a single location.
// ---------------------------------------------------------------------------

func (c *GHLClient) ListLocations() ([]SubAccount, error) {
	if !c.Connected() {
		return demoLocations(), nil
	}
	if c.cached != nil && time.Since(c.cacheT) < 5*time.Minute {
		return c.cached, nil
	}
	var out struct {
		Locations []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"locations"`
	}
	err := c.do(http.MethodGet, "/v2/agency/locations", url.Values{"fud": {"true"}}, nil, &out)
	if err != nil {
		// Agency endpoint unavailable for this token → single configured location.
		return []SubAccount{{ID: c.cfg.LocationID, Name: "Primary Location"}}, nil
	}
	list := make([]SubAccount, 0, len(out.Locations))
	for _, l := range out.Locations {
		list = append(list, SubAccount{ID: l.ID, Name: l.Name})
	}
	c.cached, c.cacheT = list, time.Now()
	return list, nil
}

// ---------------------------------------------------------------------------
// Ads accounts — GET /v2/ads/accounts/{locationId}
// ---------------------------------------------------------------------------

func (c *GHLClient) ListAdAccounts(locationID string) ([]AdAccount, error) {
	loc := pick(locationID, c.cfg.LocationID)
	if !c.Connected() {
		return demoAdAccounts(loc), nil
	}
	var out struct {
		Accounts []AdAccount `json:"accounts"`
	}
	if err := c.do(http.MethodGet, "/v2/ads/accounts/"+loc, nil, nil, &out); err != nil {
		if strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "403") {
			return []AdAccount{}, nil
		}
		return nil, err
	}
	return out.Accounts, nil
}

// ---------------------------------------------------------------------------
// Campaigns — GET/POST /v2/ads/campaigns , PUT/DELETE /v2/ads/campaigns/{id}
// ---------------------------------------------------------------------------

func (c *GHLClient) ListCampaigns(locationID string) ([]Campaign, error) {
	if !c.Connected() {
		return demoCampaigns(pick(locationID, c.cfg.LocationID)), nil
	}
	q := url.Values{"locationId": {pick(locationID, c.cfg.LocationID)}, "limit": {"100"}}
	var out struct {
		Campaigns []Campaign `json:"campaigns"`
	}
	if err := c.do(http.MethodGet, "/v2/ads/campaigns", q, nil, &out); err != nil {
		if strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "403") {
			return []Campaign{}, nil
		}
		return nil, err
	}
	return out.Campaigns, nil
}

func (c *GHLClient) CreateCampaign(loc string, camp Campaign) (map[string]any, error) {
	if !c.Connected() {
		return map[string]any{"success": true, "demo": true, "id": fmt.Sprintf("demo-camp-%d", time.Now().UnixNano())}, nil
	}
	camp.LocationID = pick(loc, c.cfg.LocationID)
	var out map[string]any
	if err := c.do(http.MethodPost, "/v2/ads/campaigns", nil, camp, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *GHLClient) UpdateCampaign(id string, patch map[string]any) (map[string]any, error) {
	if !c.Connected() {
		return map[string]any{"success": true, "demo": true}, nil
	}
	var out map[string]any
	if err := c.do(http.MethodPut, "/v2/ads/campaigns/"+id, nil, patch, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *GHLClient) DeleteCampaign(id string) (map[string]any, error) {
	if !c.Connected() {
		return map[string]any{"success": true, "demo": true}, nil
	}
	var out map[string]any
	if err := c.do(http.MethodDelete, "/v2/ads/campaigns/"+id, nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ToggleStatus flips ACTIVE <-> PAUSED via the campaign update endpoint.
func (c *GHLClient) ToggleCampaignStatus(id, status string) (map[string]any, error) {
	return c.UpdateCampaign(id, map[string]any{"status": status})
}

// ---------------------------------------------------------------------------
// Ad groups — GET /v2/ads/group?campaignId=
// ---------------------------------------------------------------------------

func (c *GHLClient) ListAdGroups(campaignID string) ([]AdGroup, error) {
	if !c.Connected() {
		return demoAdGroups(campaignID), nil
	}
	q := url.Values{"campaignId": {campaignID}}
	var out struct {
		Groups []AdGroup `json:"groups"`
	}
	if err := c.do(http.MethodGet, "/v2/ads/group", q, nil, &out); err != nil {
		return nil, err
	}
	return out.Groups, nil
}

// ---------------------------------------------------------------------------
// Attribution snapshots — POST /v2/ads/snapshot/list
// ---------------------------------------------------------------------------

func (c *GHLClient) ListSnapshots(locationID string) ([]map[string]any, error) {
	if !c.Connected() {
		return demoSnapshots(pick(locationID, c.cfg.LocationID)), nil
	}
	body := map[string]any{
		"locationId": pick(locationID, c.cfg.LocationID),
		"limit":      50,
	}
	var out struct {
		Snapshots []map[string]any `json:"snapshots"`
	}
	if err := c.do(http.MethodPost, "/v2/ads/snapshot/list", nil, body, &out); err != nil {
		if strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "403") {
			return []map[string]any{}, nil
		}
		return nil, err
	}
	return out.Snapshots, nil
}

// ---------------------------------------------------------------------------
// Dashboard extras: pipeline value + contacts (all-scope sandbox lets us pull
// these to compute true ROAS inside the white-label dashboard).
// ---------------------------------------------------------------------------

func (c *GHLClient) PipelineValue(locationID string) (float64, error) {
	if !c.Connected() {
		return 184350, nil
	}
	q := url.Values{
		"location_id": {pick(locationID, c.cfg.LocationID)},
		"status":      {"won"},
		"limit":       {"1000"},
	}
	var out struct {
		Items []struct {
			Value float64 `json:"value"`
		} `json:"items"`
	}
	if err := c.do(http.MethodGet, "/v1/pipelines/opportunities", q, nil, &out); err != nil {
		return 0, nil // non-fatal for the dashboard
	}
	var sum float64
	for _, it := range out.Items {
		sum += it.Value
	}
	return sum, nil
}

// ---------------------------------------------------------------------------
// PLATFORM VERIFICATION — "are Google / Meta / TikTok / LinkedIn actually
// working inside GHL Ads Manager for this agency?"
//
// GoHighLevel's native Ads Manager supports: Google Ads, Meta (FB/IG),
// TikTok and LinkedIn. We verify each one two ways:
//   1. ACCOUNT HEALTH — linked ad accounts from GET /v2/ads/accounts/{loc}:
//      CONNECTED = working, NEEDS_REAUTH/BROKEN = OAuth token expired.
//   2. LIVE PROBE (real API calls) — we hit the platform-specific endpoints
//      GHL exposes and record HTTP status + latency so you can prove to
//      yourself (and clients) the integration is alive, not just configured.
// ---------------------------------------------------------------------------

var ghlPlatforms = []struct{ Key, Label, Blurb string }{
	{"google", "Google Ads", "Search, Display, YouTube & PMax via GHL native sync"},
	{"facebook", "Meta (Facebook / Instagram)", "Lead, conversion & retargeting campaigns incl. CTWA"},
	{"tiktok", "TikTok Ads", "Short-form video ads & Spark Ads"},
	{"linkedin", "LinkedIn Ads", "B2B lead-gen via Sponsored Content (GHL supported)"},
}

type probeResult struct {
	OK     bool           `json:"ok"`
	Code   int            `json:"code"`
	Ms     int64          `json:"ms"`
	Detail string         `json:"detail"`
	Sample map[string]any `json:"sample,omitempty"`
}

// ProbePlatform makes a REAL authenticated call against GHL's per-platform
// endpoints and reports exactly what came back. In demo mode it simulates a
// healthy probe so the UI can be previewed.
func (c *GHLClient) ProbePlatform(platform, locationID string) probeResult {
	loc := pick(locationID, c.cfg.LocationID)
	if !c.Connected() {
		return probeResult{OK: true, Code: 200, Ms: 42, Detail: "simulated probe (demo mode — set GHL_TOKEN to run real probes)"}
	}
	// Candidate endpoints GHL exposes per platform; first non-404 wins.
	candidates := [][2]string{
		{"/v2/ads/" + platform + "/accounts", url.Values{"locationId": {loc}}.Encode()},
		{"/v2/ads/accounts/" + loc, url.Values{"type": {platform}}.Encode()},
	}
	var last probeResult
	for _, cand := range candidates {
		start := time.Now()
		res, err := c.rawGet(cand[0] + "?" + cand[1])
		ms := time.Since(start).Milliseconds()
		if err != nil {
			last = probeResult{Code: 0, Ms: ms, Detail: err.Error()}
			continue
		}
		ok := res.StatusCode >= 200 && res.StatusCode < 300
		last = probeResult{OK: ok, Code: res.StatusCode, Ms: ms, Detail: truncate(string(res.Body), 240)}
		if ok {
			var anyJSON map[string]any
			_ = json.Unmarshal(res.Body, &anyJSON)
			last.Sample = anyJSON
			return last
		}
		if res.StatusCode == 401 || res.StatusCode == 403 {
			last.Detail = "token rejected (check private-integration scopes): " + last.Detail
			return last
		}
	}
	return last
}

type rawResp struct {
	StatusCode int
	Body       []byte
}

func (c *GHLClient) rawGet(pathWithQuery string) (*rawResp, error) {
	req, err := http.NewRequest(http.MethodGet, c.cfg.BaseURL+pathWithQuery, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	req.Header.Set("Version", "2021-04-15")
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	return &rawResp{StatusCode: res.StatusCode, Body: body}, nil
}

// VerifyPlatforms aggregates account health + live probes per platform.
func (c *GHLClient) VerifyPlatforms(locationID string) []PlatformInfo {
	accts, err := c.ListAdAccounts(locationID)
	now := time.Now().UTC().Format(time.RFC3339)
	out := make([]PlatformInfo, 0, len(ghlPlatforms))
	for _, p := range ghlPlatforms {
		pi := PlatformInfo{Key: p.Key, Label: p.Label, Blurb: p.Blurb, SupportedByGHL: true, LastSync: now}
		for _, a := range accts {
			if strings.EqualFold(a.Type, p.Key) {
				switch strings.ToUpper(a.Status) {
				case "CONNECTED", "ACTIVE":
					pi.Connected++
				default:
					pi.NeedsReauth++
				}
			}
		}
		pr := c.ProbePlatform(p.Key, locationID)
		pi.Broken = !pr.OK
		pi.probeSet(&pr)
		switch {
		case pr.Code == 404 && pi.Connected == 0:
			pi.Status = "NOT_CONNECTED"
		case !pr.OK:
			pi.Status = "PROBE_FAILED"
		case pi.Connected == 0:
			pi.Status = "NOT_CONNECTED" // endpoint alive but no accounts linked yet
		case pi.NeedsReauth > 0:
			pi.Status = "DEGRADED"
		default:
			pi.Status = "OPERATIONAL"
		}
		out = append(out, pi)
	}
	if err != nil {
		for i := range out {
			out[i].Status = "PROBE_FAILED"
			out[i].Blurb = "account list failed: " + err.Error()
		}
	}
	return out
}

// VerifyPlatformsNoProbe is the cheap board: account health only (no outbound
// per-platform probes). Status reflects linked accounts; probe field stays nil
// until an operator runs the live check.
func (c *GHLClient) VerifyPlatformsNoProbe(locationID string) []PlatformInfo {
	accts, err := c.ListAdAccounts(locationID)
	now := time.Now().UTC().Format(time.RFC3339)
	out := make([]PlatformInfo, 0, len(ghlPlatforms))
	for _, p := range ghlPlatforms {
		pi := PlatformInfo{Key: p.Key, Label: p.Label, Blurb: p.Blurb, SupportedByGHL: true, LastSync: now}
		for _, a := range accts {
			if strings.EqualFold(a.Type, p.Key) {
				switch strings.ToUpper(a.Status) {
				case "CONNECTED", "ACTIVE":
					pi.Connected++
				default:
					pi.NeedsReauth++
				}
			}
		}
		switch {
		case err != nil:
			pi.Status = "PROBE_FAILED"
		case pi.Connected == 0 && pi.NeedsReauth == 0:
			pi.Status = "NOT_CONNECTED"
		case pi.NeedsReauth > 0:
			pi.Status = "DEGRADED"
		default:
			pi.Status = "OPERATIONAL"
		}
		out = append(out, pi)
	}
	return out
}

func pick(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
