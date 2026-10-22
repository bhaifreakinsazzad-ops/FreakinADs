package app

// =============================================================================
// FreakinADs — pkg/app/supabase.go : Cloud persistence layer via Supabase REST
// Enables serverless deployment on Vercel where local disk is read-only/ephemeral.
// Persists:
//   1. public.brand         — Live-editable White-Label Studio identity
//   2. public.orders        — Client Request Engine, Bangla QR OCR & Ops Console
//   3. public.landing_pages — 1-Click AI Offer Funnels (/lp/{slug})
//   4. public.vault         — Zero-Login Visitor Cloud Vault
// =============================================================================

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type SupabaseClient struct {
	mu   sync.RWMutex
	url  string
	key  string
	http *http.Client
}

func NewSupabaseClient(url, key string) *SupabaseClient {
	url = strings.TrimRight(strings.TrimSpace(url), "/")
	if url == "" {
		url = DefaultSupabaseURL
	}
	key = strings.TrimSpace(key)
	return &SupabaseClient{
		url:  url,
		key:  key,
		http: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *SupabaseClient) UpdateCredentials(url, key string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u := strings.TrimRight(strings.TrimSpace(url), "/")
	if u != "" {
		s.url = u
	} else if s.url == "" {
		s.url = DefaultSupabaseURL
	}
	if strings.TrimSpace(key) != "" {
		s.key = strings.TrimSpace(key)
	}
}

func (s *SupabaseClient) URL() string {
	if s == nil {
		return DefaultSupabaseURL
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.url == "" {
		return DefaultSupabaseURL
	}
	return s.url
}

func (s *SupabaseClient) IsConfigured() bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.url != "" && s.key != ""
}

// req builds an authenticated request to Supabase PostgREST endpoint
func (s *SupabaseClient) req(method, endpoint string, body any, prefer string) (*http.Response, error) {
	if !s.IsConfigured() {
		return nil, fmt.Errorf("supabase is not configured")
	}
	s.mu.RLock()
	baseURL := s.url
	apiKey := s.key
	s.mu.RUnlock()

	u := baseURL + "/rest/v1/" + endpoint
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rdr = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, u, rdr)
	if err != nil {
		return nil, err
	}

	req.Header.Set("apikey", apiKey)
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	if prefer != "" {
		req.Header.Set("Prefer", prefer)
	}

	return s.http.Do(req)
}

// ---------------------------------------------------------------------------
// 1. Brand Persistence (public.brand)
// ---------------------------------------------------------------------------

type supabaseBrandRow struct {
	ID              string      `json:"id"`
	Name            string      `json:"name"`
	Tagline         string      `json:"tagline"`
	Owner           string      `json:"owner"`
	LogoText        string      `json:"logo_text"`
	FaviconEmoji    string      `json:"favicon_emoji"`
	PrimaryColor    string      `json:"primary_color"`
	AccentColor     string      `json:"accent_color"`
	SidebarBg       string      `json:"sidebar_bg"`
	BackgroundColor string      `json:"background_color"`
	SurfaceColor    string      `json:"surface_color"`
	TextColor       string      `json:"text_color"`
	MutedColor      string      `json:"muted_color"`
	Domain          string      `json:"domain"`
	SupportEmail    string      `json:"support_email"`
	WebsiteURL      string      `json:"website_url"`
	ResaleNote      string      `json:"resale_note"`
	Version         string      `json:"version"`
	Data            BrandConfig `json:"data"`
}

func (s *SupabaseClient) SaveBrand(b BrandConfig) error {
	row := supabaseBrandRow{
		ID:              "default",
		Name:            b.Name,
		Tagline:         b.Tagline,
		Owner:           b.Owner,
		LogoText:        b.LogoText,
		FaviconEmoji:    b.FaviconEmoji,
		PrimaryColor:    b.PrimaryColor,
		AccentColor:     b.AccentColor,
		SidebarBg:       b.SidebarBg,
		BackgroundColor: b.BackgroundColor,
		SurfaceColor:    b.SurfaceColor,
		TextColor:       b.TextColor,
		MutedColor:      b.MutedColor,
		Domain:          b.Domain,
		SupportEmail:    b.SupportEmail,
		WebsiteURL:      b.WebsiteURL,
		ResaleNote:      b.ResaleNote,
		Version:         b.Version,
		Data:            b,
	}

	resp, err := s.req(http.MethodPost, "brand?on_conflict=id", []supabaseBrandRow{row}, "resolution=merge-duplicates")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("supabase save brand failed (%d): %s", resp.StatusCode, string(b))
	}
	return nil
}

func (s *SupabaseClient) LoadBrand() (*BrandConfig, error) {
	resp, err := s.req(http.MethodGet, "brand?id=eq.default&select=*", nil, "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("supabase load brand failed (%d): %s", resp.StatusCode, string(b))
	}

	var rows []supabaseBrandRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil // not found, fallback to default
	}

	r := rows[0]
	if r.Data.Name != "" {
		return &r.Data, nil
	}
	cfg := BrandConfig{
		Name:            r.Name,
		Tagline:         r.Tagline,
		Owner:           r.Owner,
		LogoText:        r.LogoText,
		FaviconEmoji:    r.FaviconEmoji,
		PrimaryColor:    r.PrimaryColor,
		AccentColor:     r.AccentColor,
		SidebarBg:       r.SidebarBg,
		BackgroundColor: r.BackgroundColor,
		SurfaceColor:    r.SurfaceColor,
		TextColor:       r.TextColor,
		MutedColor:      r.MutedColor,
		Domain:          r.Domain,
		SupportEmail:    r.SupportEmail,
		WebsiteURL:      r.WebsiteURL,
		ResaleNote:      r.ResaleNote,
		Version:         r.Version,
	}
	return &cfg, nil
}

// ---------------------------------------------------------------------------
// 2. Orders Persistence (public.orders)
// ---------------------------------------------------------------------------

type supabaseOrderRow struct {
	ID                    string  `json:"id"`
	Ref                   string  `json:"ref"`
	ClientName            string  `json:"client_name"`
	ClientEmail           string  `json:"client_email"`
	ClientCompany         string  `json:"client_company"`
	LocationID            string  `json:"location_id"`
	ServiceType           string  `json:"service_type"`
	Priority              string  `json:"priority"`
	Status                string  `json:"status"`
	Budget                float64 `json:"budget"`
	Currency              string  `json:"currency"`
	Assignee              string  `json:"assignee,omitempty"`
	DeliverableCampaignID string  `json:"deliverable_campaign_id,omitempty"`
	DeliveryNote          string  `json:"delivery_note,omitempty"`
	Rating                int     `json:"rating,omitempty"`
	Feedback              string  `json:"feedback,omitempty"`
	RawOrder              *Order  `json:"raw_order"`
}

func (s *SupabaseClient) SaveOrder(o *Order) error {
	row := supabaseOrderRow{
		ID:                    o.ID,
		Ref:                   o.Ref,
		ClientName:            o.ClientName,
		ClientEmail:           o.ClientEmail,
		ClientCompany:         o.ClientCompany,
		LocationID:            o.LocationID,
		ServiceType:           o.ServiceType,
		Priority:              o.Priority,
		Status:                o.Status,
		Budget:                o.Budget,
		Currency:              o.Currency,
		Assignee:              o.Assignee,
		DeliverableCampaignID: o.DeliverableCampaignID,
		DeliveryNote:          o.DeliveryNote,
		Rating:                o.Rating,
		Feedback:              o.Feedback,
		RawOrder:              o,
	}

	resp, err := s.req(http.MethodPost, "orders?on_conflict=id", []supabaseOrderRow{row}, "resolution=merge-duplicates")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("supabase save order failed (%d): %s", resp.StatusCode, string(b))
	}
	return nil
}

func (s *SupabaseClient) LoadOrders() (map[string]*Order, error) {
	resp, err := s.req(http.MethodGet, "orders?select=*", nil, "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("supabase load orders failed (%d): %s", resp.StatusCode, string(b))
	}

	var rows []supabaseOrderRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return nil, err
	}

	out := make(map[string]*Order, len(rows))
	for _, r := range rows {
		if r.RawOrder != nil && r.RawOrder.ID != "" {
			out[r.RawOrder.ID] = r.RawOrder
		}
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// 3. Landing Pages Persistence (public.landing_pages)
// ---------------------------------------------------------------------------

type supabaseLandingPageRow struct {
	Slug        string          `json:"slug"`
	Title       string          `json:"title"`
	Offer       string          `json:"offer"`
	Niche       string          `json:"niche"`
	Headline    string          `json:"headline"`
	Subheadline string          `json:"subheadline"`
	CTA         string          `json:"cta"`
	PreviewURL  string          `json:"preview_url"`
	HTML        string          `json:"html"`
	RawDoc      *LandingPageDoc `json:"raw_doc"`
}

func (s *SupabaseClient) SaveLandingPage(doc *LandingPageDoc) error {
	if doc == nil || !s.IsConfigured() {
		return nil
	}
	row := supabaseLandingPageRow{
		Slug:        doc.Slug,
		Title:       doc.Title,
		Offer:       doc.Offer,
		Niche:       doc.Niche,
		Headline:    doc.Headline,
		Subheadline: doc.Subheadline,
		CTA:         doc.CTA,
		PreviewURL:  doc.PreviewURL,
		HTML:        doc.HTML,
		RawDoc:      doc,
	}
	resp, err := s.req(http.MethodPost, "landing_pages?on_conflict=slug", []supabaseLandingPageRow{row}, "resolution=merge-duplicates")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("supabase save landing_page failed (%d): %s", resp.StatusCode, string(b))
	}
	return nil
}

func (s *SupabaseClient) LoadLandingPages() (map[string]*LandingPageDoc, error) {
	resp, err := s.req(http.MethodGet, "landing_pages?select=*", nil, "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("supabase load landing_pages failed (%d): %s", resp.StatusCode, string(b))
	}
	var rows []supabaseLandingPageRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return nil, err
	}
	out := make(map[string]*LandingPageDoc, len(rows))
	for _, r := range rows {
		if r.RawDoc != nil && r.RawDoc.Slug != "" {
			out[r.RawDoc.Slug] = r.RawDoc
		} else if r.Slug != "" {
			out[r.Slug] = &LandingPageDoc{
				Slug:        r.Slug,
				Title:       r.Title,
				Offer:       r.Offer,
				Niche:       r.Niche,
				Headline:    r.Headline,
				Subheadline: r.Subheadline,
				CTA:         r.CTA,
				PreviewURL:  r.PreviewURL,
				HTML:        r.HTML,
			}
		}
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// 4. Zero-Login Vault Persistence (public.vault)
// ---------------------------------------------------------------------------

type supabaseVaultRow struct {
	Key      string         `json:"key"`
	Category string         `json:"category"`
	Title    string         `json:"title"`
	Data     map[string]any `json:"data"`
}

func (s *SupabaseClient) SaveVaultEntry(v *VaultEntry) error {
	if v == nil || !s.IsConfigured() {
		return nil
	}
	row := supabaseVaultRow{
		Key:      v.Key,
		Category: v.Category,
		Title:    v.Title,
		Data:     v.Data,
	}
	resp, err := s.req(http.MethodPost, "vault?on_conflict=key", []supabaseVaultRow{row}, "resolution=merge-duplicates")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("supabase save vault failed (%d): %s", resp.StatusCode, string(b))
	}
	return nil
}

func (s *SupabaseClient) LoadVaultEntries() (map[string]*VaultEntry, error) {
	resp, err := s.req(http.MethodGet, "vault?select=*", nil, "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("supabase load vault failed (%d): %s", resp.StatusCode, string(b))
	}
	var rows []supabaseVaultRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return nil, err
	}
	out := make(map[string]*VaultEntry, len(rows))
	for _, r := range rows {
		if r.Key != "" {
			out[r.Key] = &VaultEntry{
				Key:       r.Key,
				Category:  r.Category,
				Title:     r.Title,
				Data:      r.Data,
				UpdatedAt: time.Now().UTC(),
			}
		}
	}
	return out, nil
}

// Health checks connectivity and key validity
func (s *SupabaseClient) Health() bool {
	if !s.IsConfigured() {
		return false
	}
	resp, err := s.req(http.MethodGet, "brand?limit=1", nil, "")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode < 400 || resp.StatusCode == 404
}

// DefaultSupabaseSchemaSQL is the ready-to-run SQL DDL for provisioning https://zggbcdhpfyrsuiqmfhzh.supabase.co
const DefaultSupabaseSchemaSQL = `-- =============================================================================
-- FreakinADs v2.0.0 — Complete Supabase Cloud Database Schema
-- Run in Supabase SQL Editor: https://supabase.com/dashboard/project/zggbcdhpfyrsuiqmfhzh/sql/new
-- Project URL: https://zggbcdhpfyrsuiqmfhzh.supabase.co
-- =============================================================================

CREATE TABLE IF NOT EXISTS public.brand (
    id TEXT PRIMARY KEY DEFAULT 'default',
    name TEXT NOT NULL,
    tagline TEXT,
    owner TEXT,
    logo_text TEXT,
    favicon_emoji TEXT,
    primary_color TEXT,
    accent_color TEXT,
    sidebar_bg TEXT,
    background_color TEXT,
    surface_color TEXT,
    text_color TEXT,
    muted_color TEXT,
    domain TEXT,
    support_email TEXT,
    website_url TEXT,
    resale_note TEXT,
    version TEXT,
    data JSONB,
    updated_at TIMESTAMPTZ DEFAULT TIMEZONE('utc'::text, NOW())
);

CREATE TABLE IF NOT EXISTS public.orders (
    id TEXT PRIMARY KEY,
    ref TEXT NOT NULL,
    client_name TEXT NOT NULL,
    client_email TEXT NOT NULL,
    client_company TEXT,
    location_id TEXT,
    service_type TEXT NOT NULL,
    priority TEXT NOT NULL,
    status TEXT NOT NULL,
    budget NUMERIC DEFAULT 0,
    currency TEXT DEFAULT 'USD',
    assignee TEXT,
    deliverable_campaign_id TEXT,
    delivery_note TEXT,
    rating INT,
    feedback TEXT,
    raw_order JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT TIMEZONE('utc'::text, NOW()),
    updated_at TIMESTAMPTZ DEFAULT TIMEZONE('utc'::text, NOW())
);

CREATE INDEX IF NOT EXISTS idx_orders_client_email ON public.orders (lower(client_email));
CREATE INDEX IF NOT EXISTS idx_orders_ref ON public.orders (lower(ref));

CREATE TABLE IF NOT EXISTS public.landing_pages (
    slug TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    offer TEXT,
    niche TEXT,
    headline TEXT,
    subheadline TEXT,
    cta TEXT,
    preview_url TEXT,
    html TEXT NOT NULL,
    raw_doc JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT TIMEZONE('utc'::text, NOW())
);

CREATE TABLE IF NOT EXISTS public.vault (
    key TEXT PRIMARY KEY,
    category TEXT NOT NULL DEFAULT 'brief',
    title TEXT,
    data JSONB NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT TIMEZONE('utc'::text, NOW())
);

ALTER TABLE public.brand ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.landing_pages ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.vault ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS "Allow read brand" ON public.brand;
CREATE POLICY "Allow read brand" ON public.brand FOR SELECT USING (true);
DROP POLICY IF EXISTS "Allow write brand" ON public.brand;
CREATE POLICY "Allow write brand" ON public.brand FOR ALL USING (true) WITH CHECK (true);

DROP POLICY IF EXISTS "Allow read orders" ON public.orders;
CREATE POLICY "Allow read orders" ON public.orders FOR SELECT USING (true);
DROP POLICY IF EXISTS "Allow write orders" ON public.orders;
CREATE POLICY "Allow write orders" ON public.orders FOR ALL USING (true) WITH CHECK (true);

DROP POLICY IF EXISTS "Allow read landing_pages" ON public.landing_pages;
CREATE POLICY "Allow read landing_pages" ON public.landing_pages FOR SELECT USING (true);
DROP POLICY IF EXISTS "Allow write landing_pages" ON public.landing_pages;
CREATE POLICY "Allow write landing_pages" ON public.landing_pages FOR ALL USING (true) WITH CHECK (true);

DROP POLICY IF EXISTS "Allow read vault" ON public.vault;
CREATE POLICY "Allow read vault" ON public.vault FOR SELECT USING (true);
DROP POLICY IF EXISTS "Allow write vault" ON public.vault;
CREATE POLICY "Allow write vault" ON public.vault FOR ALL USING (true) WITH CHECK (true);
`
