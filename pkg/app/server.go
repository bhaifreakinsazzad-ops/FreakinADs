package app

// =============================================================================
// FreakinADs — pkg/app/server.go : HTTP API + branding endpoints (white-label layer)
// Supports standalone binary and Vercel serverless functions with Supabase sync.
// =============================================================================

import (
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

//go:embed payment-qr.jpg
var paymentQRBytes []byte

//go:embed brand-logo.jpg
var brandLogoBytes []byte

type Server struct {
	ghl    *GHLClient
	orders *OrderStore
	sb     *SupabaseClient
	mu     sync.RWMutex
	brand  BrandConfig // live-editable brand (persisted to brand.json + Supabase)
}

func NewServer(ghl *GHLClient, brand BrandConfig, orders *OrderStore, sb ...*SupabaseClient) *Server {
	s := &Server{ghl: ghl, brand: brand, orders: orders}
	if len(sb) > 0 && sb[0] != nil && sb[0].IsConfigured() {
		s.sb = sb[0]
	}
	s.loadBrand()
	s.initLPAndVault()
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
	mux.HandleFunc("/api/brand/reset", methodGuard(map[string]http.HandlerFunc{"POST": s.handleResetBrand}))

	// --- Root /api status shortcut ---
	mux.HandleFunc("/api", methodGuard(map[string]http.HandlerFunc{"GET": s.handleStatus}))

	// --- Connection status ---
	mux.HandleFunc("/api/status", methodGuard(map[string]http.HandlerFunc{"GET": s.handleStatus}))

	// --- Payment QR code endpoint (Bangla QR / Pathao Pay) ---
	mux.HandleFunc("/api/payment-qr", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(paymentQRBytes)
	})

	// --- Official Branded Logo & Advertising OpenGraph Image ---
	serveBrandLogo := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(brandLogoBytes)
	}
	mux.HandleFunc("/api/brand-logo", serveBrandLogo)
	mux.HandleFunc("/logo.jpg", serveBrandLogo)
	mux.HandleFunc("/og-image.jpg", serveBrandLogo)

	// --- Zero-Login Puter.js v2 Hybrid AI, OCR, Landing Pages & Vault ---
	mux.HandleFunc("/api/ai/status", methodGuard(map[string]http.HandlerFunc{"GET": s.handleAIStatus}))
	mux.HandleFunc("/api/ai/models", methodGuard(map[string]http.HandlerFunc{"GET": s.handleAIModels}))
	mux.HandleFunc("/api/ai/chat", methodGuard(map[string]http.HandlerFunc{"POST": s.handleAIChat}))
	mux.HandleFunc("/api/ai/ocr", methodGuard(map[string]http.HandlerFunc{"POST": s.handleAIOCR}))
	mux.HandleFunc("/api/lp", s.handleLandingPages)
	mux.HandleFunc("/lp/", s.handleServeLandingPage)
	mux.HandleFunc("/api/vault", s.handleVault)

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

	// --- Client-facing Order Desk (looks fully automated) ---
	mux.HandleFunc("/api/catalog", methodGuard(map[string]http.HandlerFunc{"GET": s.handleCatalog}))
	mux.HandleFunc("/api/orders", s.ordersRouter)     // GET list (?email= for client), POST create
	mux.HandleFunc("/api/orders/", s.orderItemRouter) // /api/orders/{id} , /{id}/comment , /{id}/confirm

	// --- Agency Ops Console (manual fulfillment; protected by OPS_TOKEN) ---
	mux.HandleFunc("/api/ops/stats", methodGuard(map[string]http.HandlerFunc{"GET": s.opsGuard(s.handleOpsStats)}))
	mux.HandleFunc("/api/ops/orders", methodGuard(map[string]http.HandlerFunc{"GET": s.opsGuard(s.handleOpsList)}))
	mux.HandleFunc("/api/ops/orders/", s.opsGuard(s.opsOrderRouter))
	mux.HandleFunc("/api/ops/puter-token", methodGuard(map[string]http.HandlerFunc{"POST": s.opsGuard(s.handleSetPuterToken)}))
	mux.HandleFunc("/api/ops/supabase", methodGuard(map[string]http.HandlerFunc{"POST": s.opsGuard(s.handleOpsSupabase)}))
	mux.HandleFunc("/api/supabase/schema.sql", methodGuard(map[string]http.HandlerFunc{"GET": s.handleSupabaseSchema}))

	// --- Platform verification (Google / Meta / TikTok / LinkedIn) ---
	// Public read = cached health board; ops POST = run REAL live probes now.
	mux.HandleFunc("/api/platforms", methodGuard(map[string]http.HandlerFunc{"GET": s.handlePlatforms}))
	mux.HandleFunc("/api/ops/platforms/check", methodGuard(map[string]http.HandlerFunc{"POST": s.opsGuard(s.handlePlatformsCheck), "GET": s.opsGuard(s.handlePlatformsCheck)}))

	return cors(mux)
}

// ---- platform verification --------------------------------------------------

type platformBoard struct {
	Mode           string         `json:"mode"`
	CheckedAt      string         `json:"checkedAt"`
	AllOperational bool           `json:"allOperational"`
	Platforms      []PlatformInfo `json:"platforms"`
}

var (
	boardMu     sync.Mutex
	cachedBoard *platformBoard
)

func (s *Server) handlePlatforms(w http.ResponseWriter, _ *http.Request) {
	boardMu.Lock()
	b := cachedBoard
	boardMu.Unlock()
	if b == nil {
		// First visitor gets a fresh (cheap, demo-simulated or account-health) board.
		b = s.buildBoard(false)
	}
	writeJSON(w, 200, b)
}

// handlePlatformsCheck runs REAL authenticated API probes against every GHL
// supported ad platform and caches the result as the public health board.
func (s *Server) handlePlatformsCheck(w http.ResponseWriter, r *http.Request) {
	b := s.buildBoard(true)
	writeJSON(w, 200, b)
}

func (s *Server) buildBoard(liveProbes bool) *platformBoard {
	loc := ""
	var plats []PlatformInfo
	if liveProbes {
		plats = s.ghl.VerifyPlatforms(loc)
	} else {
		// Cheap path: account health only, no outbound probes beyond cache fill.
		plats = s.ghl.VerifyPlatformsNoProbe(loc)
	}
	allOK := true
	for _, p := range plats {
		if p.Status != "OPERATIONAL" {
			allOK = false
		}
	}
	b := &platformBoard{Mode: ModeOf(s.ghl), CheckedAt: time.Now().UTC().Format(time.RFC3339), AllOperational: allOK, Platforms: plats}
	boardMu.Lock()
	cachedBoard = b
	boardMu.Unlock()
	log.Printf("platforms: verified %d networks (live=%v)", len(plats), liveProbes)
	return b
}

// ---- ops auth --------------------------------------------------------------

// opsGuard requires header "X-Ops-Token" (or Authorization Bearer) to match
// OPS_TOKEN. If OPS_TOKEN is unset, ops routes are open on localhost builds
// but log a warning — set it in production!
func (s *Server) opsGuard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.ghl.cfg.OpsToken == "" {
			log.Printf("ops: OPS_TOKEN not set — allowing console access (set it in production!)")
		} else {
			tok := r.Header.Get("X-Ops-Token")
			if tok == "" {
				tok = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			}
			if !strings.EqualFold(tok, s.ghl.cfg.OpsToken) {
				writeErr(w, http.StatusUnauthorized, "invalid or missing ops token")
				return
			}
		}
		next(w, r)
	}
}

func (s *Server) opsOrderRouter(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/ops/orders/")
	parts := strings.Split(rest, "/")
	id := parts[0]
	switch {
	case len(parts) == 1 && r.Method == http.MethodGet:
		o, ok := s.orders.Get(id)
		if !ok {
			writeErr(w, 404, "order not found")
			return
		}
		writeJSON(w, 200, o) // full view incl. internal events
	case len(parts) == 2 && parts[1] == "advance" && r.Method == http.MethodPost:
		s.handleOpsAdvance(w, r, id)
	case len(parts) == 2 && parts[1] == "verify-payment" && r.Method == http.MethodPost:
		o, err := s.orders.VerifyPayment(id)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, o)
	case len(parts) == 2 && parts[1] == "cancel" && r.Method == http.MethodPost:
		var body struct {
			Reason string `json:"reason"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		o, err := s.orders.Cancel(id, body.Reason)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, o)
	default:
		writeErr(w, 405, "method not allowed")
	}
}

func (s *Server) handleOpsAdvance(w http.ResponseWriter, r *http.Request, id string) {
	var body struct {
		Status       string         `json:"status"`
		Message      string         `json:"message"`
		CampaignID   string         `json:"campaignId"`
		DeliveryNote string         `json:"deliveryNote"`
		Data         map[string]any `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid payload")
		return
	}
	data := body.Data
	if data == nil {
		data = map[string]any{}
	}
	if body.CampaignID != "" {
		data["campaignId"] = body.CampaignID
	}
	if body.DeliveryNote != "" {
		data["deliveryNote"] = body.DeliveryNote
	}
	o, err := s.orders.Advance(id, body.Status, body.Message, data)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, o)
}

func (s *Server) handleOpsStats(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, s.orders.Stats())
}

func (s *Server) handleOpsList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list := s.orders.List(ListFilter{
		Status:     strings.ToUpper(q.Get("status")),
		LocationID: q.Get("location"),
		Search:     q.Get("q"),
	})
	writeJSON(w, 200, list) // ops sees EVERYTHING including internal notes
}

// ---- client order handlers ---------------------------------------------------

func (s *Server) handleCatalog(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, s.orders.Catalog())
}

func (s *Server) ordersRouter(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Client lookup: /api/orders?email=jane@acme.com (or Order Ref FAD-XXXXX or "sample") returns PUBLIC views only.
		email := strings.TrimSpace(r.URL.Query().Get("email"))
		if email == "" {
			writeErr(w, 400, "email or order reference parameter required for client lookups")
			return
		}
		if strings.EqualFold(email, "sample") || strings.EqualFold(email, "demo") {
			writeJSON(w, 200, SampleShowcaseOrders())
			return
		}
		list := s.orders.List(ListFilter{ClientEmail: email})
		pub := make([]*Order, 0, len(list))
		for _, o := range list {
			pub = append(pub, o.PublicView())
		}
		writeJSON(w, 200, pub)
	case http.MethodPost:
		s.handleCreateOrder(w, r)
	default:
		writeErr(w, 405, "method not allowed")
	}
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var in NewOrderReq
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, 400, "invalid order payload: "+err.Error())
		return
	}
	o, autoReply, err := s.orders.Create(in)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"order":     o.PublicView(),
		"autoReply": autoReply,
		"trackUrl":  "/?track=" + o.ID + "&email=" + url.QueryEscape(o.ClientEmail),
	})
}

func (s *Server) orderItemRouter(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/orders/")
	parts := strings.Split(rest, "/")
	id := parts[0]
	getPublic := func() (*Order, bool) {
		o, ok := s.orders.Get(id)
		if !ok {
			writeErr(w, 404, "order not found")
			return nil, false
		}
		return o, true
	}
	switch {
	case len(parts) == 1 && r.Method == http.MethodGet:
		o, ok := getPublic()
		if !ok {
			return
		}
		writeJSON(w, 200, o.PublicView())
	case len(parts) == 2 && parts[1] == "comment" && r.Method == http.MethodPost:
		var body struct {
			Message string `json:"message"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, 400, "invalid payload")
			return
		}
		o, err := s.orders.ClientComment(id, body.Message)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, o.PublicView())
	case len(parts) == 2 && parts[1] == "confirm" && r.Method == http.MethodPost:
		var body struct {
			Rating   int    `json:"rating"`
			Feedback string `json:"feedback"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, 400, "invalid payload")
			return
		}
		o, err := s.orders.RateAndClose(id, body.Rating, body.Feedback)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, o.PublicView())
	case len(parts) == 2 && parts[1] == "payment" && r.Method == http.MethodPost:
		var body struct {
			TransactionID string  `json:"transactionId"`
			SenderPhone   string  `json:"senderPhone"`
			AmountBDT     float64 `json:"amountBdt"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, 400, "invalid payload")
			return
		}
		o, err := s.orders.SubmitPayment(id, body.TransactionID, body.SenderPhone, body.AmountBDT)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, o.PublicView())
	default:
		writeErr(w, 405, "method not allowed")
	}
}

func cors(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Ops-Token, X-Puter-Token")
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
		{&merged.SupportPhone, &incoming.SupportPhone},
		{&merged.WebsiteURL, &incoming.WebsiteURL},
		{&merged.ResaleNote, &incoming.ResaleNote},
		{&merged.AIProvider, &incoming.AIProvider},
		{&merged.DeveloperCredit, &incoming.DeveloperCredit},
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
	upgradeLegacyDefault := func(b *BrandConfig) {
		if b != nil && b.Name == "FreakinADs" && (b.Version == "1.0.0" || b.Version == "2.0.0" || b.Version == "2.1.0" || b.Owner == "BhaiSazzaD" || b.PrimaryColor == "#7C3AED") {
			*b = DefaultBrand
		}
	}
	// 1. If Supabase is connected, try loading remote brand first
	if s.sb != nil && s.sb.IsConfigured() {
		if remote, err := s.sb.LoadBrand(); err == nil && remote != nil && remote.Name != "" {
			upgradeLegacyDefault(remote)
			s.brand = *remote
			log.Printf("brand: loaded persisted brand %q from Supabase", remote.Name)
			return
		}
	}

	// 2. Fallback to local brand.json
	data, err := readFile(brandFile)
	if err != nil || len(data) == 0 {
		return
	}
	var b BrandConfig
	if json.Unmarshal(data, &b) == nil && b.Name != "" {
		upgradeLegacyDefault(&b)
		s.brand = b
		log.Printf("brand: loaded persisted brand %q", b.Name)
	}
}

func (s *Server) saveBrand(b BrandConfig) {
	// 1. Persist to local disk
	data, _ := json.MarshalIndent(b, "", "  ")
	if err := writeFile(brandFile, data); err != nil {
		log.Printf("brand: could not persist locally: %v", err)
	}

	// 2. Persist to Supabase if connected
	if s.sb != nil && s.sb.IsConfigured() {
		go func(brandCopy BrandConfig) {
			if err := s.sb.SaveBrand(brandCopy); err != nil {
				log.Printf("brand: could not persist to Supabase: %v", err)
			}
		}(b)
	}
}

// ---- connection / data handlers ------------------------------------------

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	b := s.brandSnapshot()
	sbURL := DefaultSupabaseURL
	if s.sb != nil && s.sb.URL() != "" {
		sbURL = s.sb.URL()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"connected":           s.ghl.Connected(),
		"mode":                ModeOf(s.ghl),
		"baseUrl":             s.ghl.cfg.BaseURL,
		"locationId":          maskIfSet(s.ghl.cfg.LocationID),
		"tokenSet":            s.ghl.cfg.Token != "",
		"brandName":           b.Name,
		"brandOwner":          b.Owner,
		"version":             b.Version,
		"supabaseUrl":         sbURL,
		"supabaseConnected":   s.sb != nil && s.sb.Health(),
		"supabaseConfigured":  s.sb != nil && s.sb.IsConfigured(),
		"puterZeroLoginReady": true,
		"puterSponsored":      s.puterToken() != "",
	})
}

func ModeOf(c *GHLClient) string {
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
