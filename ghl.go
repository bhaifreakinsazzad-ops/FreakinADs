package main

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

func pick(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
