package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSupabaseClient(t *testing.T) {
	// 1. Unconfigured check (URL defaults to DefaultSupabaseURL, key is empty)
	unconfigured := NewSupabaseClient("", "")
	if unconfigured.IsConfigured() {
		t.Fatal("expected IsConfigured to be false when key is empty")
	}
	if unconfigured.URL() != DefaultSupabaseURL {
		t.Fatalf("expected default URL %s, got %s", DefaultSupabaseURL, unconfigured.URL())
	}
	if unconfigured.Health() {
		t.Fatal("expected Health to be false for unconfigured client")
	}

	// 2. Mock Supabase server
	var savedBrand map[string]any
	ordersDB := make(map[string]map[string]any)
	lpDB := make(map[string]map[string]any)
	vaultDB := make(map[string]map[string]any)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("apikey")
		auth := r.Header.Get("Authorization")
		if apiKey != "test-anon-key" || auth != "Bearer test-anon-key" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.URL.Path == "/rest/v1/brand":
			if r.Method == http.MethodPost {
				var rows []map[string]any
				_ = json.NewDecoder(r.Body).Decode(&rows)
				if len(rows) > 0 {
					savedBrand = rows[0]
				}
				w.WriteHeader(http.StatusCreated)
				w.Write([]byte(`[{"status":"saved"}]`))
			} else if r.Method == http.MethodGet {
				if savedBrand != nil {
					_ = json.NewEncoder(w).Encode([]map[string]any{savedBrand})
				} else {
					w.Write([]byte(`[]`))
				}
			}
		case r.URL.Path == "/rest/v1/orders":
			if r.Method == http.MethodPost {
				var rows []map[string]any
				_ = json.NewDecoder(r.Body).Decode(&rows)
				for _, row := range rows {
					if id, ok := row["id"].(string); ok {
						ordersDB[id] = row
					}
				}
				w.WriteHeader(http.StatusCreated)
				w.Write([]byte(`[{"status":"saved"}]`))
			} else if r.Method == http.MethodGet {
				list := make([]map[string]any, 0, len(ordersDB))
				for _, row := range ordersDB {
					list = append(list, row)
				}
				_ = json.NewEncoder(w).Encode(list)
			}
		case r.URL.Path == "/rest/v1/landing_pages":
			if r.Method == http.MethodPost {
				var rows []map[string]any
				_ = json.NewDecoder(r.Body).Decode(&rows)
				for _, row := range rows {
					if slug, ok := row["slug"].(string); ok {
						lpDB[slug] = row
					}
				}
				w.WriteHeader(http.StatusCreated)
				w.Write([]byte(`[{"status":"saved"}]`))
			} else if r.Method == http.MethodGet {
				list := make([]map[string]any, 0, len(lpDB))
				for _, row := range lpDB {
					list = append(list, row)
				}
				_ = json.NewEncoder(w).Encode(list)
			}
		case r.URL.Path == "/rest/v1/vault":
			if r.Method == http.MethodPost {
				var rows []map[string]any
				_ = json.NewDecoder(r.Body).Decode(&rows)
				for _, row := range rows {
					if k, ok := row["key"].(string); ok {
						vaultDB[k] = row
					}
				}
				w.WriteHeader(http.StatusCreated)
				w.Write([]byte(`[{"status":"saved"}]`))
			} else if r.Method == http.MethodGet {
				list := make([]map[string]any, 0, len(vaultDB))
				for _, row := range vaultDB {
					list = append(list, row)
				}
				_ = json.NewEncoder(w).Encode(list)
			}
		default:
			w.Write([]byte(`[]`))
		}
	}))
	defer ts.Close()

	client := NewSupabaseClient(ts.URL, "test-anon-key")
	if !client.IsConfigured() {
		t.Fatal("expected IsConfigured to be true")
	}
	if !client.Health() {
		t.Fatal("expected Health to be true with mock server")
	}

	// 3. Test Save & Load Brand
	brand := DefaultBrand
	brand.Name = "Supabase Test Ads"
	if err := client.SaveBrand(brand); err != nil {
		t.Fatalf("SaveBrand: %v", err)
	}

	loadedBrand, err := client.LoadBrand()
	if err != nil {
		t.Fatalf("LoadBrand: %v", err)
	}
	if loadedBrand == nil || loadedBrand.Name != "Supabase Test Ads" {
		t.Fatalf("expected loaded brand name 'Supabase Test Ads', got %+v", loadedBrand)
	}

	// 4. Test Save & Load Order
	order := &Order{
		ID:          "ord-sb-1",
		Ref:         "FAD-SB1",
		ClientName:  "Supabase Client",
		ClientEmail: "client@supabase.test",
		ServiceType: "google_campaign",
		Status:      StNew,
	}
	if err := client.SaveOrder(order); err != nil {
		t.Fatalf("SaveOrder: %v", err)
	}

	orders, err := client.LoadOrders()
	if err != nil {
		t.Fatalf("LoadOrders: %v", err)
	}
	if len(orders) != 1 || orders["ord-sb-1"] == nil {
		t.Fatalf("expected 1 loaded order, got %d", len(orders))
	}
	if orders["ord-sb-1"].ClientName != "Supabase Client" {
		t.Fatalf("mismatched client name in loaded order: %s", orders["ord-sb-1"].ClientName)
	}

	// 5. Test Save & Load Landing Page
	lp := &LandingPageDoc{
		Slug:  "lp-dental-1",
		Title: "Dental Offer",
		HTML:  "<html><body>Offer</body></html>",
	}
	if err := client.SaveLandingPage(lp); err != nil {
		t.Fatalf("SaveLandingPage: %v", err)
	}
	lps, err := client.LoadLandingPages()
	if err != nil || lps["lp-dental-1"] == nil {
		t.Fatalf("LoadLandingPages failed: %v", err)
	}

	// 6. Test Save & Load Vault Entry
	ve := &VaultEntry{
		Key:      "draft_sb_1",
		Category: "brief",
		Title:    "Draft Brief",
		Data:     map[string]any{"budget": float64(1500)},
	}
	if err := client.SaveVaultEntry(ve); err != nil {
		t.Fatalf("SaveVaultEntry: %v", err)
	}
	ves, err := client.LoadVaultEntries()
	if err != nil || ves["draft_sb_1"] == nil {
		t.Fatalf("LoadVaultEntries failed: %v", err)
	}
}
