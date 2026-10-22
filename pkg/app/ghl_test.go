package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDemoDataGenerators(t *testing.T) {
	locs := demoLocations()
	if len(locs) != 5 {
		t.Fatalf("expected 5 demo locations, got %d", len(locs))
	}

	accounts := demoAdAccounts("")
	if len(accounts) == 0 {
		t.Fatal("expected demo ad accounts")
	}

	allCamps := demoCampaigns("")
	if len(allCamps) != 9 {
		t.Fatalf("expected 9 demo campaigns, got %d", len(allCamps))
	}

	filtered := demoCampaigns("loc-demo-1")
	if len(filtered) != 2 {
		t.Fatalf("expected 2 campaigns for loc-demo-1, got %d", len(filtered))
	}

	groups := demoAdGroups("cmp-1001")
	if len(groups) != 3 {
		t.Fatalf("expected 3 ad groups, got %d", len(groups))
	}

	snaps := demoSnapshots("")
	if len(snaps) != 3 {
		t.Fatalf("expected 3 demo snapshots, got %d", len(snaps))
	}
}

func TestGHLClientDemoMode(t *testing.T) {
	// Without token, client runs in Demo Mode
	client := NewGHLClient(GHLConfig{BaseURL: DefaultBase})
	if client.Connected() {
		t.Fatal("client should not report connected without token")
	}

	locs, err := client.ListLocations()
	if err != nil {
		t.Fatalf("ListLocations: %v", err)
	}
	if len(locs) != 5 {
		t.Fatalf("expected 5 locations in demo mode, got %d", len(locs))
	}

	accounts, err := client.ListAdAccounts("")
	if err != nil {
		t.Fatalf("ListAdAccounts: %v", err)
	}
	if len(accounts) == 0 {
		t.Fatal("expected accounts in demo mode")
	}

	camps, err := client.ListCampaigns("")
	if err != nil {
		t.Fatalf("ListCampaigns: %v", err)
	}
	if len(camps) != 9 {
		t.Fatalf("expected 9 campaigns in demo mode, got %d", len(camps))
	}

	adgroups, err := client.ListAdGroups("cmp-1001")
	if err != nil {
		t.Fatalf("ListAdGroups: %v", err)
	}
	if len(adgroups) != 3 {
		t.Fatalf("expected 3 adgroups, got %d", len(adgroups))
	}

	snaps, err := client.ListSnapshots("")
	if err != nil {
		t.Fatalf("ListSnapshots: %v", err)
	}
	if len(snaps) != 3 {
		t.Fatalf("expected 3 snapshots, got %d", len(snaps))
	}

	pipe, err := client.PipelineValue("")
	if err != nil {
		t.Fatalf("PipelineValue: %v", err)
	}
	if pipe <= 0 {
		t.Fatalf("expected positive pipeline value, got %f", pipe)
	}

	// Verify platforms
	plats := client.VerifyPlatformsNoProbe("")
	if len(plats) != 4 {
		t.Fatalf("expected 4 platforms, got %d", len(plats))
	}
}

func TestGHLClientLiveMock(t *testing.T) {
	// Mock GHL server for live mode
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer pat-secret-123" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		if r.Header.Get("Version") != "2021-04-15" {
			http.Error(w, `{"error":"missing version header"}`, http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v2/agency/locations":
			w.Write([]byte(`{"locations":[{"id":"loc-live-1","name":"Live Dental Client"}]}`))
		case "/v2/ads/campaigns":
			if r.Method == http.MethodGet {
				w.Write([]byte(`{"campaigns":[{"id":"camp-live-1","name":"Live Search Ad","status":"ACTIVE","spend":1500,"platform":"google"}]}`))
			} else if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				w.Write([]byte(`{"campaign":{"id":"camp-created-1","name":"New Ad","status":"DRAFT"}}`))
			}
		default:
			w.Write([]byte(`{"status":"ok"}`))
		}
	}))
	defer ts.Close()

	cfg := GHLConfig{
		Token:   "pat-secret-123",
		BaseURL: ts.URL,
	}
	client := NewGHLClient(cfg)
	if !client.Connected() {
		t.Fatal("expected client to report connected")
	}

	locs, err := client.ListLocations()
	if err != nil {
		t.Fatalf("ListLocations: %v", err)
	}
	if len(locs) != 1 || locs[0].ID != "loc-live-1" {
		t.Fatalf("unexpected locations: %+v", locs)
	}

	camps, err := client.ListCampaigns("")
	if err != nil {
		t.Fatalf("ListCampaigns: %v", err)
	}
	if len(camps) != 1 || camps[0].ID != "camp-live-1" {
		t.Fatalf("unexpected campaigns: %+v", camps)
	}

	created, err := client.CreateCampaign("", Campaign{Name: "New Ad"})
	if err != nil {
		t.Fatalf("CreateCampaign: %v", err)
	}
	if created == nil {
		t.Fatal("expected non-nil response for created campaign")
	}
}
