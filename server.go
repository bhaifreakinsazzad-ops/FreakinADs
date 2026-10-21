package main

// =============================================================================
// FreakinADs — server.go : HTTP API + branding endpoints (white-label layer)
// =============================================================================

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
)

type Server struct {
	ghl   *GHLClient
	mu    sync.RWMutex
	brand BrandConfig // live-editable brand (persisted to brand.json)
}

func NewServer(ghl *GHLClient, brand BrandConfig) *Server {
	s := &Server{ghl: ghl, brand: brand}
	s.loadBrand()
	return s
}

// ---- helpers -------------------------------------------------------------

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (s *Server) location(r *http.Request) string {
	return r.URL.Query().Get("location")
}

// ---- routes --------------------------------------------------------------

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		ServeIndex(w, s.brandSnapshot())
	})

	// --- Branding / white-label control ---
	mux.HandleFunc("/api/brand", methodGuard(map[string]http.HandlerFunc{"GET": s.handleGetBrand, "POST": s.handleSetBrand}))
	mux.HandleFunc("POST /api/brand", s.handleSetBrand)
	mux.HandleFunc("/api/brand/reset", methodGuard(map[string]http.HandlerFunc{"POST": s.handleResetBrand}))

	// --- Connection status ---
	mux.HandleFunc("/api/status", methodGuard(map[string]http.HandlerFunc{"GET": s.handleStatus}))

	// --- Agency locations (sub-accounts / clients) ---
	mux.HandleFunc("/api/locations", methodGuard(map[string]http.HandlerFunc{"GET": s.handleLocations}))

	// --- Ad accounts connected in GHL Ads Manager ---
	mux.HandleFunc("/api/adaccounts", methodGuard(map[string]http.HandlerFunc{"GET": s.handleAdAccounts}))

	// --- Campaigns CRUD ---
	mux.HandleFunc("/api/campaigns", s.campaignsRouter)
	mux.HandleFunc("/api/campaigns/", s.campaignItemRouter)

	// --- Ad groups under a campaign ---
	mux.HandleFunc("/api/adgroups", methodGuard(map[string]http.HandlerFunc{"GET": s.handleAdGroups}))

	// --- Attribution snapshots ---
	mux.HandleFunc("/api/snapshots", methodGuard(map[string]http.HandlerFunc{"GET": s.handleSnapshots}))

	// --- Aggregated dashboard summary ---
	mux.HandleFunc("/api/summary", methodGuard(map[string]http.HandlerFunc{"GET": s.handleSummary}))

	return cors(mux)
}

func cors(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// methodGuard dispatches by HTTP verb (Go 1.19-compatible routing).
func methodGuard(m map[string]http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h, ok := m[r.Method]
		if !ok {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		h(w, r)
	}
}

func (s *Server) campaignsRouter(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleCampaigns(w, r)
	case http.MethodPost:
		s.handleCreateCampaign(w, r)
	default:
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// /api/campaigns/{id} and /api/campaigns/{id}/toggle
func (s *Server) campaignItemRouter(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/campaigns/")
	if id == "" {
		writeErr(w, 400, "campaign id required")
		return
	}
	if strings.HasSuffix(id, "/toggle") {
		id = strings.TrimSuffix(id, "/toggle")
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "use POST")
			return
		}
		r2 := *r
		r2.URL.Path = "/api/campaigns/" + id
		s.toggleCampaign(w, id, &r2)
		return
	}
	switch r.Method {
	case http.MethodPut, http.MethodPatch:
		s.updateCampaign(w, id, r)
	case http.MethodDelete:
		s.deleteCampaign(w, id, r)
	default:
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// ---- branding handlers ---------------------------------------------------

func (s *Server) brandSnapshot() BrandConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.brand
}

func (s *Server) handleGetBrand(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.brandSnapshot())
}

func (s *Server) handleSetBrand(w http.ResponseWriter, r *http.Request) {
	var incoming BrandConfig
	if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
		writeErr(w, 400, "invalid brand payload: "+err.Error())
		return
	}
	merged := s.brandSnapshot()
	// Overlay only non-empty fields so partial updates work from the UI.
	if incoming.Name != "" {
		merged.Name = incoming.Name
	}
	if incoming.Tagline != "" {
		merged.Tagline = incoming.Tagline
	}
	if incoming.Owner != "" {
		merged.Owner = incoming.Owner
	}
	if incoming.LogoText != "" {
		merged.LogoText = incoming.LogoText
	}
	if incoming.FaviconEmoji != "" {
		merged.FaviconEmoji = incoming.FaviconEmoji
	}
	pairs := [][2]*string{
		{&merged.PrimaryColor, &incoming.PrimaryColor},
		{&merged.AccentColor, &incoming.AccentColor},
		{&merged.SidebarBg, &incoming.SidebarBg},
		{&merged.BackgroundColor, &incoming.BackgroundColor},
		{&merged.SurfaceColor, &incoming.SurfaceColor},
		{&merged.TextColor, &incoming.TextColor},
		{&merged.MutedColor, &incoming.MutedColor},
		{&merged.Domain, &incoming.Domain},
		{&merged.SupportEmail, &incoming.SupportEmail},
		{&merged.WebsiteURL, &incoming.WebsiteURL},
		{&merged.ResaleNote, &incoming.ResaleNote},
	}
	for _, p := range pairs {
		if *p[1] != "" {
			*p[0] = *p[1]
		}
	}
	s.mu.Lock()
	s.brand = merged
	s.mu.Unlock()
	s.saveBrand(merged)
	writeJSON(w, http.StatusOK, merged)
}

var pairFix = 0 //nolint:unused // reserved

func (s *Server) handleResetBrand(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	s.brand = DefaultBrand
	s.mu.Unlock()
	s.saveBrand(DefaultBrand)
	writeJSON(w, http.StatusOK, DefaultBrand)
}

// brand persistence --------------------------------------------------------

const brandFile = "brand.json"

func (s *Server) loadBrand() {
	data, err := readFile(brandFile)
	if err != nil || len(data) == 0 {
		return
	}
	var b BrandConfig
	if json.Unmarshal(data, &b) == nil && b.Name != "" {
		s.brand = b
		log.Printf("brand: loaded persisted brand %q", b.Name)
	}
}

func (s *Server) saveBrand(b BrandConfig) {
	data, _ := json.MarshalIndent(b, "", "  ")
	if err := writeFile(brandFile, data); err != nil {
		log.Printf("brand: could not persist: %v", err)
	}
}

// ---- connection / data handlers ------------------------------------------

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	b := s.brandSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"connected":  s.ghl.Connected(),
		"mode":       modeOf(s.ghl),
		"baseUrl":    s.ghl.cfg.BaseURL,
		"locationId": maskIfSet(s.ghl.cfg.LocationID),
		"tokenSet":   s.ghl.cfg.Token != "",
		"brandName":  b.Name,
		"brandOwner": b.Owner,
		"version":    b.Version,
	})
}

func modeOf(c *GHLClient) string {
	if c.Connected() {
		return "LIVE (GoHighLevel private integration)"
	}
	return "DEMO (set GHL_TOKEN + GHL_LOCATION_ID to go live)"
}

func maskIfSet(v string) string {
	if v == "" {
		return ""
	}
	if len(v) <= 6 {
		return strings.Repeat("*", len(v))
	}
	return v[:4] + "…" + v[len(v)-2:]
}

func (s *Server) handleLocations(w http.ResponseWriter, _ *http.Request) {
	list, err := s.ghl.ListLocations()
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleAdAccounts(w http.ResponseWriter, r *http.Request) {
	list, err := s.ghl.ListAdAccounts(s.location(r))
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleCampaigns(w http.ResponseWriter, r *http.Request) {
	list, err := s.ghl.ListCampaigns(s.location(r))
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleCreateCampaign(w http.ResponseWriter, r *http.Request) {
	var camp Campaign
	if err := json.NewDecoder(r.Body).Decode(&camp); err != nil {
		writeErr(w, 400, "invalid campaign payload")
		return
	}
	if strings.TrimSpace(camp.Name) == "" {
		writeErr(w, 400, "campaign name is required")
		return
	}
	res, err := s.ghl.CreateCampaign(s.location(r), camp)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) updateCampaign(w http.ResponseWriter, id string, r *http.Request) {
	var patch map[string]any
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeErr(w, 400, "invalid patch payload")
		return
	}
	res, err := s.ghl.UpdateCampaign(id, patch)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) deleteCampaign(w http.ResponseWriter, id string, _ *http.Request) {
	res, err := s.ghl.DeleteCampaign(id)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) toggleCampaign(w http.ResponseWriter, id string, r *http.Request) {
	var body struct {
		Status string `json:"status"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Status == "" {
		body.Status = "PAUSED"
	}
	res, err := s.ghl.ToggleCampaignStatus(id, strings.ToUpper(body.Status))
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAdGroups(w http.ResponseWriter, r *http.Request) {
	cid := r.URL.Query().Get("campaignId")
	if cid == "" {
		writeErr(w, 400, "campaignId required")
		return
	}
	list, err := s.ghl.ListAdGroups(cid)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleSnapshots(w http.ResponseWriter, r *http.Request) {
	list, err := s.ghl.ListSnapshots(s.location(r))
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	camps, err := s.ghl.ListCampaigns(s.location(r))
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	sum := AnalyticsSummary{}
	active := 0
	for _, c := range camps {
		sum.Spend += c.Spend
		sum.Impressions += c.Impressions
		sum.Clicks += c.Clicks
		sum.Leads += c.Leads
		sum.PipelineValue += c.PipelineValue
		if c.Status == "ACTIVE" {
			active++
		}
	}
	if sum.Spend > 0 {
		sum.Roi = round2(sum.PipelineValue / sum.Spend)
	}
	if sum.Impressions > 0 {
		sum.Ctr = round2(float64(sum.Clicks) / float64(sum.Impressions) * 100)
	}
	if sum.Clicks > 0 {
		sum.Cpc = round2(sum.Spend / float64(sum.Clicks))
	}
	if sum.Leads > 0 {
		sum.Cpl = round2(sum.Spend / float64(sum.Leads))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"summary":     sum,
		"campaigns":   len(camps),
		"active":      active,
		"pipelineWon": mustPipe(s.ghl, s.location(r)),
	})
}

func mustPipe(c *GHLClient, loc string) float64 {
	v, _ := c.PipelineValue(loc)
	return v
}

func round2(f float64) float64 {
	return float64(int64(f*100+0.5)) / 100
}
