package app

// =============================================================================
// FreakinADs — pkg/app/supabase.go : Cloud persistence layer via Supabase REST
// Enables serverless deployment on Vercel where local disk is read-only/ephemeral.
// =============================================================================

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type SupabaseClient struct {
	url  string
	key  string
	http *http.Client
}

func NewSupabaseClient(url, key string) *SupabaseClient {
	// Normalize URL: remove trailing slash
	url = strings.TrimRight(strings.TrimSpace(url), "/")
	key = strings.TrimSpace(key)
	return &SupabaseClient{
		url:  url,
		key:  key,
		http: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *SupabaseClient) IsConfigured() bool {
	return s != nil && s.url != "" && s.key != ""
}

// req builds an authenticated request to Supabase PostgREST endpoint
func (s *SupabaseClient) req(method, endpoint string, body any, prefer string) (*http.Response, error) {
	if !s.IsConfigured() {
		return nil, fmt.Errorf("supabase is not configured")
	}

	u := s.url + "/rest/v1/" + endpoint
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

	req.Header.Set("apikey", s.key)
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", "application/json")
	if prefer != "" {
		req.Header.Set("Prefer", prefer)
	}

	return s.http.Do(req)
}

// ---------------------------------------------------------------------------
// Brand Persistence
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
	// Fallback to row fields if JSONB data was empty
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
// Orders Persistence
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
