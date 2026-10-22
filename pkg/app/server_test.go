package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func setupTestServer(t *testing.T, opsToken string) (*Server, *OrderStore, string) {
	tmpDir, err := os.MkdirTemp("", "server_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	orders, err := NewOrderStore(tmpDir)
	if err != nil {
		t.Fatalf("NewOrderStore: %v", err)
	}

	ghl := NewGHLClient(GHLConfig{
		BaseURL:  DefaultBase,
		OpsToken: opsToken,
		DataDir:  tmpDir,
	})

	srv := NewServer(ghl, DefaultBrand, orders)
	return srv, orders, tmpDir
}

func TestServerStatusAndUI(t *testing.T) {
	srv, _, tmpDir := setupTestServer(t, "")
	defer os.RemoveAll(tmpDir)

	handler := srv.Routes()

	// 1. GET / (SPA index)
	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("GET / returned code %d, want 200", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "FreakinADs") {
		t.Fatalf("GET / response does not contain brand name FreakinADs")
	}

	// 2. GET /api/status
	req = httptest.NewRequest("GET", "/api/status", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/status returned code %d, want 200", rr.Code)
	}
	var st map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &st); err != nil {
		t.Fatalf("unmarshal status: %v", err)
	}
	if st["brandName"] != "FreakinADs" {
		t.Fatalf("expected brandName FreakinADs, got %v", st["brandName"])
	}
	if st["connected"] != false {
		t.Fatalf("expected connected=false in demo mode, got %v", st["connected"])
	}
}

func TestServerBrandEndpoints(t *testing.T) {
	srv, _, tmpDir := setupTestServer(t, "")
	defer os.RemoveAll(tmpDir)

	handler := srv.Routes()

	// 1. GET /api/brand
	req := httptest.NewRequest("GET", "/api/brand", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET /api/brand failed: %d", rr.Code)
	}

	// 2. POST /api/brand (update name)
	updatePayload := `{"name":"CustomAds Pro","primaryColor":"#10B981"}`
	req = httptest.NewRequest("POST", "/api/brand", strings.NewReader(updatePayload))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("POST /api/brand failed: %d", rr.Code)
	}

	var updated BrandConfig
	if err := json.Unmarshal(rr.Body.Bytes(), &updated); err != nil {
		t.Fatalf("unmarshal updated brand: %v", err)
	}
	if updated.Name != "CustomAds Pro" || updated.PrimaryColor != "#10B981" {
		t.Fatalf("unexpected brand update: %+v", updated)
	}

	// 3. POST /api/brand/reset
	req = httptest.NewRequest("POST", "/api/brand/reset", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("POST /api/brand/reset failed: %d", rr.Code)
	}
	var reset BrandConfig
	if err := json.Unmarshal(rr.Body.Bytes(), &reset); err != nil {
		t.Fatalf("unmarshal reset brand: %v", err)
	}
	if reset.Name != "FreakinADs" {
		t.Fatalf("expected name to be reset to FreakinADs, got %s", reset.Name)
	}
}

func TestServerDataEndpoints(t *testing.T) {
	srv, _, tmpDir := setupTestServer(t, "")
	defer os.RemoveAll(tmpDir)

	handler := srv.Routes()

	// Locations
	req := httptest.NewRequest("GET", "/api/locations", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET /api/locations failed: %d", rr.Code)
	}

	// Ad Accounts
	req = httptest.NewRequest("GET", "/api/adaccounts", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET /api/adaccounts failed: %d", rr.Code)
	}

	// Campaigns List
	req = httptest.NewRequest("GET", "/api/campaigns", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET /api/campaigns failed: %d", rr.Code)
	}

	// Ad Groups
	req = httptest.NewRequest("GET", "/api/adgroups?campaignId=cmp-1001", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET /api/adgroups failed: %d", rr.Code)
	}

	// Snapshots
	req = httptest.NewRequest("GET", "/api/snapshots", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET /api/snapshots failed: %d", rr.Code)
	}

	// Summary
	req = httptest.NewRequest("GET", "/api/summary", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET /api/summary failed: %d", rr.Code)
	}

	// Platforms
	req = httptest.NewRequest("GET", "/api/platforms", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET /api/platforms failed: %d", rr.Code)
	}

	// Catalog
	req = httptest.NewRequest("GET", "/api/catalog", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET /api/catalog failed: %d", rr.Code)
	}
}

func TestServerOrderAndOpsWorkflow(t *testing.T) {
	const secretToken = "secret-ops-token-xyz"
	srv, _, tmpDir := setupTestServer(t, secretToken)
	defer os.RemoveAll(tmpDir)

	handler := srv.Routes()

	// 1. Create order
	orderBody := `{"clientName":"Bob Smith","clientEmail":"bob@acme.com","serviceType":"google_campaign","priority":"MEDIUM","requirements":"Search ads"}`
	req := httptest.NewRequest("POST", "/api/orders", strings.NewReader(orderBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("POST /api/orders failed: %d, body: %s", rr.Code, rr.Body.String())
	}

	var createResp map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("unmarshal create order response: %v", err)
	}
	orderObj := createResp["order"].(map[string]any)
	orderID := orderObj["id"].(string)

	// 2. Client lookups (GET /api/orders?email=bob@acme.com)
	req = httptest.NewRequest("GET", "/api/orders?email=bob@acme.com", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("GET /api/orders?email failed: %d", rr.Code)
	}

	// 3. Ops authentication test (Unauthorized without token)
	req = httptest.NewRequest("GET", "/api/ops/orders", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/ops/orders without token should return 401, got %d", rr.Code)
	}

	// 4. Ops access with valid token
	req = httptest.NewRequest("GET", "/api/ops/orders", nil)
	req.Header.Set("X-Ops-Token", secretToken)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/ops/orders with valid token failed: %d", rr.Code)
	}

	// 5. Ops advance order to IN_PROGRESS
	advanceBody := `{"status":"IN_PROGRESS","message":"Started setup"}`
	req = httptest.NewRequest("POST", "/api/ops/orders/"+orderID+"/advance", strings.NewReader(advanceBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Ops-Token", secretToken)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("advance order to IN_PROGRESS failed: %d, body: %s", rr.Code, rr.Body.String())
	}

	// 6. Ops advance order to DELIVERED
	deliverBody := `{"status":"DELIVERED","message":"Campaign built","campaignId":"camp-123","deliveryNote":"Ready"}`
	req = httptest.NewRequest("POST", "/api/ops/orders/"+orderID+"/advance", strings.NewReader(deliverBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Ops-Token", secretToken)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("advance order to DELIVERED failed: %d, body: %s", rr.Code, rr.Body.String())
	}

	// 7. Client confirm and rate
	confirmBody := `{"rating":5,"feedback":"Looks amazing!"}`
	req = httptest.NewRequest("POST", "/api/orders/"+orderID+"/confirm", strings.NewReader(confirmBody))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("confirm order failed: %d, body: %s", rr.Code, rr.Body.String())
	}

	// 8. Ops stats
	req = httptest.NewRequest("GET", "/api/ops/stats", nil)
	req.Header.Set("X-Ops-Token", secretToken)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/ops/stats failed: %d", rr.Code)
	}
}

func TestCORS(t *testing.T) {
	srv, _, tmpDir := setupTestServer(t, "")
	defer os.RemoveAll(tmpDir)

	handler := srv.Routes()

	req := httptest.NewRequest("OPTIONS", "/api/status", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS /api/status returned code %d, want 204", rr.Code)
	}
	if rr.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("expected CORS allow origin *, got %s", rr.Header().Get("Access-Control-Allow-Origin"))
	}
}


func TestPuterZeroLoginAISuite(t *testing.T) {
	const secretToken = "ops-secret-puter-test"
	srv, _, tmpDir := setupTestServer(t, secretToken)
	defer os.RemoveAll(tmpDir)

	handler := srv.Routes()

	// Seed a sample order via POST /api/orders for ops_copilot
	orderBody := `{"clientName":"Dr. Sarah Clinic","clientEmail":"sarah@clinic.com","serviceType":"meta_campaign","priority":"HIGH","requirements":"Need dental implant leads in Dhaka with Pathao Pay & Bangla QR checkout"}`
	req := httptest.NewRequest("POST", "/api/orders", strings.NewReader(orderBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("seed order failed: %d", rr.Code)
	}
	var createResp map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &createResp)
	orderID := createResp["order"].(map[string]any)["id"].(string)

	// 1. GET /api/ai/status
	req = httptest.NewRequest("GET", "/api/ai/status", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/ai/status returned %d: %s", rr.Code, rr.Body.String())
	}
	var st map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &st); err != nil {
		t.Fatalf("unmarshal ai status: %v", err)
	}
	if st["zeroLoginReady"] != true {
		t.Fatalf("expected zeroLoginReady=true, got %v", st["zeroLoginReady"])
	}

	// 2. GET /api/ai/models
	req = httptest.NewRequest("GET", "/api/ai/models?q=gpt", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/ai/models returned %d", rr.Code)
	}

	// 3. POST /api/ai/chat for all 8 zero-login tasks
	tasks := []struct {
		name     string
		payload  string
		checkKey string
	}{
		{
			name:     "ad_copy",
			payload:  `{"task":"ad_copy","niche":"Dental Clinic","offer":"$99 Teeth Whitening","location":"Dhaka","platform":"all","budget":1500}`,
			checkKey: "pack",
		},
		{
			name:     "polish_brief",
			payload:  `{"task":"polish_brief","niche":"Plumbing","budget":1200,"prompt":"Need emergency plumbing leads in Austin"}`,
			checkKey: "text",
		},
		{
			name:     "media_plan",
			payload:  `{"task":"media_plan","niche":"MedSpa","location":"Miami","budget":2500,"objective":"Leads"}`,
			checkKey: "plan",
		},
		{
			name:     "landing_page",
			payload:  `{"task":"landing_page","niche":"Roofing & Solar","offer":"Free Drone Roof Inspection","location":"Dallas"}`,
			checkKey: "landingPage",
		},
		{
			name:     "ops_copilot",
			payload:  `{"task":"ops_copilot","orderId":"` + orderID + `"}`,
			checkKey: "copilot",
		},
		{
			name:     "concierge",
			payload:  `{"task":"concierge","prompt":"How do I pay via Bangla QR or Pathao Pay?"}`,
			checkKey: "reply",
		},
		{
			name:     "brand_gen",
			payload:  `{"task":"brand_gen","prompt":"Luxury Real Estate Ads"}`,
			checkKey: "suggestions",
		},
		{
			name:     "dashboard_audit",
			payload:  `{"task":"dashboard_audit"}`,
			checkKey: "audit",
		},
	}

	for _, tc := range tasks {
		req = httptest.NewRequest("POST", "/api/ai/chat", strings.NewReader(tc.payload))
		req.Header.Set("Content-Type", "application/json")
		rr = httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("POST /api/ai/chat (%s) returned %d: %s", tc.name, rr.Code, rr.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
			t.Fatalf("unmarshal chat (%s): %v", tc.name, err)
		}
		if out[tc.checkKey] == nil {
			t.Fatalf("chat (%s) missing expected key %q in %v", tc.name, tc.checkKey, out)
		}
	}

	// 4. POST /api/ai/ocr (Smart Bangla QR / Pathao Pay / bKash Receipt Scanner)
	ocrBody := `{"rawText":"Pathao Pay Payment Successful! Amount: Tk 97,999.00. TrxID: PTH9847261A. Sender Wallet: 01755675963. Merchant: FreakinADs Bangla QR."}`
	req = httptest.NewRequest("POST", "/api/ai/ocr", strings.NewReader(ocrBody))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/ai/ocr returned %d: %s", rr.Code, rr.Body.String())
	}
	var ocrResp OCRReceiptResp
	if err := json.Unmarshal(rr.Body.Bytes(), &ocrResp); err != nil {
		t.Fatalf("unmarshal ocr: %v", err)
	}
	if ocrResp.TransactionID != "PTH9847261A" {
		t.Fatalf("expected TransactionID PTH9847261A, got %q", ocrResp.TransactionID)
	}
	if ocrResp.SenderPhone != "01755675963" {
		t.Fatalf("expected SenderPhone 01755675963, got %q", ocrResp.SenderPhone)
	}
	if ocrResp.AmountBDT != 97999 {
		t.Fatalf("expected AmountBDT 97999, got %v", ocrResp.AmountBDT)
	}

	// 5. POST /api/ops/puter-token (Ops-protected sponsored token config)
	req = httptest.NewRequest("POST", "/api/ops/puter-token", strings.NewReader(`{"token":"sponsored-tok-123"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Ops-Token", secretToken)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/ops/puter-token returned %d: %s", rr.Code, rr.Body.String())
	}
}

func TestLandingPagesAndVault(t *testing.T) {
	srv, _, tmpDir := setupTestServer(t, "")
	defer os.RemoveAll(tmpDir)

	handler := srv.Routes()

	// 1. POST /api/lp (build landing page)
	lpReq := `{"niche":"Cosmetic Dentistry","offer":"Free 3D Smile Preview","location":"Dhaka"}`
	req := httptest.NewRequest("POST", "/api/lp", strings.NewReader(lpReq))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("POST /api/lp returned %d: %s", rr.Code, rr.Body.String())
	}
	var lpDoc LandingPageDoc
	if err := json.Unmarshal(rr.Body.Bytes(), &lpDoc); err != nil {
		t.Fatalf("unmarshal lpDoc: %v", err)
	}
	if lpDoc.Slug == "" || lpDoc.PreviewURL == "" {
		t.Fatalf("expected non-empty slug and previewUrl, got %+v", lpDoc)
	}

	// 2. GET /lp/{slug} (live hosted HTML funnel)
	req = httptest.NewRequest("GET", lpDoc.PreviewURL, nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET %s returned %d", lpDoc.PreviewURL, rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "Free 3D Smile Preview") {
		t.Fatalf("hosted landing page HTML missing offer text")
	}

	// 3. POST /api/vault & GET /api/vault
	vaultBody := `{"key":"test_draft_1","category":"order_draft","title":"My Saved Campaign Draft","data":{"budget":1500}}`
	req = httptest.NewRequest("POST", "/api/vault", strings.NewReader(vaultBody))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/vault returned %d: %s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest("GET", "/api/vault?key=test_draft_1", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/vault?key=test_draft_1 returned %d", rr.Code)
	}
}


func TestMillionDollarMotionAnd3DUI(t *testing.T) {
	srv, _, tmpDir := setupTestServer(t, "")
	defer os.RemoveAll(tmpDir)

	handler := srv.Routes()
	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("GET / returned %d", rr.Code)
	}
	body := rr.Body.String()
	requiredTokens := []string{
		"anime.min.js",
		"three.min.js",
		"motion@11.11.13",
		"js.puter.com/v2",
		"bgWebGL",
		"threeGlobeCanvas",
		"cmdPaletteModal",
		"startGuidedTour",
		"startViewTransition",
		"renderExecutiveHeroAndBlueprint",
		"agencyAdminDrawer",
		"glassDialogModal",
		"o_custom_quote_notice",
		"askGlassConfirm",
		"triggerOCRLaser",
		"/api/brand-logo",
		"brand-ads-grad",
		"Hoooplaaa Incorporated",
		"Hamoodi SyntheTech Intelligence",
		"NotRealEngine, LLC",
	}
	for _, tok := range requiredTokens {
		if !strings.Contains(body, tok) {
			t.Fatalf("SPA HTML missing expected interactive UI token %q", tok)
		}
	}

	// Verify embedded branded logo endpoint (/api/brand-logo & /og-image.jpg)
	req = httptest.NewRequest("GET", "/api/brand-logo", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || rr.Body.Len() < 1000 {
		t.Fatalf("GET /api/brand-logo failed: status=%d len=%d", rr.Code, rr.Body.Len())
	}

	// Verify sample showcase orders for first-time potential clients
	req = httptest.NewRequest("GET", "/api/orders?email=sample", nil)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "FAD-8K92P") {
		t.Fatalf("GET /api/orders?email=sample failed: %d, body: %s", rr.Code, rr.Body.String())
	}
}
