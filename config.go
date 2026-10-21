package main

// =============================================================================
// FreakinADs — White-Label Ads Manager by BhaiSazzaD
// config.go — Branding + Go High Level private integration settings
// =============================================================================

// -----------------------------------------------------------------------------
// YOUR BRAND — edit these values to personalize the app for your agency.
// Everything here drives the UI: name, colors, tagline, footer, support links.
// -----------------------------------------------------------------------------
type BrandConfig struct {
	Name            string `json:"name"`
	Tagline         string `json:"tagline"`
	Owner           string `json:"owner"`
	LogoText        string `json:"logoText"` // short mark shown in sidebar/topbar
	FaviconEmoji    string `json:"faviconEmoji"`
	PrimaryColor    string `json:"primaryColor"` // hex — buttons, active states
	AccentColor     string `json:"accentColor"`  // hex — highlights, gradients
	SidebarBg       string `json:"sidebarBg"`    // hex — dark rail color
	BackgroundColor string `json:"backgroundColor"`
	SurfaceColor    string `json:"surfaceColor"` // cards / panels
	TextColor       string `json:"textColor"`
	MutedColor      string `json:"mutedColor"`
	Domain          string `json:"domain"` // e.g. ads.youragency.com
	SupportEmail    string `json:"supportEmail"`
	WebsiteURL      string `json:"websiteUrl"`
	ResaleNote      string `json:"resaleNote"` // shown on login + footer
	Version         string `json:"version"`
}

// DefaultBrand is the FreakinADs / BhaiSazzaD identity baked into the build.
var DefaultBrand = BrandConfig{
	Name:            "FreakinADs",
	Tagline:         "Agency Ad Command Center",
	Owner:           "BhaiSazzaD",
	LogoText:        "F!ADs",
	FaviconEmoji:    "⚡",
	PrimaryColor:    "#7C3AED", // electric violet
	AccentColor:     "#22D3EE", // neon cyan
	SidebarBg:       "#0F0B1E",
	BackgroundColor: "#141021",
	SurfaceColor:    "#1D1730",
	TextColor:       "#EDE9FE",
	MutedColor:      "#9A8FB8",
	Domain:          "freakinads.bhaisazzad.io",
	SupportEmail:    "support@bhaisazzad.io",
	WebsiteURL:      "https://bhaisazzad.io",
	ResaleNote:      "White-label ad management powered by GoHighLevel — built for agencies to manage & resell.",
	Version:         "1.0.0",
}

// -----------------------------------------------------------------------------
// Go High Level API configuration (private integration token).
// Values load from environment variables so secrets never live in source:
//
//	GHL_TOKEN          Private integration / personal auth token
//	GHL_LOCATION_ID    Agency location ID (parent) or a specific sub-account
//	GHL_BASE_URL       Defaults to https://services.leadconnectorhq.com
//	PORT               HTTP listen port (defaults to 8080)
//
// A sandbox sub-account created under your agency with ALL scopes enabled
// (marketing, calendars, contacts, opportunities, conversations, courses,
// custom objects, surveys, funnels, website, voice, analytics…) gives the
// manager full read/write access to every GHL Ads endpoint below.
// -----------------------------------------------------------------------------
type GHLConfig struct {
	Token      string
	LocationID string
	BaseURL    string
	OpsToken   string // OPS_TOKEN — bearer secret required for /api/ops/* (agency-only console)
	DataDir    string // DATA_DIR — where orders.json lives (default ./data)
}

// Endpoints we proxy against the GHL REST API. The Ads endpoints are the core;
// the rest feed dashboards (opportunities/pipeline value, contacts, snapshots).
const (
	envToken    = "GHL_TOKEN"
	envLocation = "GHL_LOCATION_ID"
	envBaseURL  = "GHL_BASE_URL"
	envOpsToken = "OPS_TOKEN"
	envDataDir  = "DATA_DIR"
	defaultBase = "https://services.leadconnectorhq.com"
	defaultPort = ":8080"
	envPort     = "PORT"
)
