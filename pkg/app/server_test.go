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
