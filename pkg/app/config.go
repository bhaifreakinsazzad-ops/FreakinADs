package app

// =============================================================================
// FreakinADs — White-Label Ads Manager by BhaiSazzaD
// pkg/app/config.go — Branding + Go High Level & Supabase private integration settings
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
	Domain:          "freakinads.hoooplaaa.space",
	SupportEmail:    "support@bhaisazzad.io",
	WebsiteURL:      "https://bhaisazzad.io",
	ResaleNote:      "Autonomous AI Ad Management, Creative Studio & Multi-Channel Revenue Attribution.",
	Version:         "2.0.0",
}

// -----------------------------------------------------------------------------
// Go High Level, Supabase & Puter.js configuration.
// -----------------------------------------------------------------------------
type GHLConfig struct {
	Token       string
	LocationID  string
	BaseURL     string
	OpsToken    string // OPS_TOKEN — bearer secret required for /api/ops/* (agency-only console)
	DataDir     string // DATA_DIR — where orders.json lives (default ./data)
	SupabaseURL string // SUPABASE_URL — https://<project>.supabase.co
	SupabaseKey string // SUPABASE_KEY — anon or service role key
	PuterToken  string // PUTER_AUTH_TOKEN — optional agency-sponsored Puter token for zero-login driver execution
}

const (
	EnvToken       = "GHL_TOKEN"
	EnvLocation    = "GHL_LOCATION_ID"
	EnvBaseURL     = "GHL_BASE_URL"
	EnvOpsToken    = "OPS_TOKEN"
	EnvDataDir     = "DATA_DIR"
	EnvSupabaseURL = "SUPABASE_URL"
	EnvSupabaseKey = "SUPABASE_KEY"
	EnvPuterToken  = "PUTER_AUTH_TOKEN"
	DefaultBase        = "https://services.leadconnectorhq.com"
	DefaultSupabaseURL = "https://zggbcdhpfyrsuiqmfhzh.supabase.co"
	DefaultPort        = ":8080"
	EnvPort            = "PORT"
)
