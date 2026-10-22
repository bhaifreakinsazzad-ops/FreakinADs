package app

// =============================================================================
// FreakinADs — Universal Ads Manager by Hoooplaaa Incorporated
// Developed & Powered by NotRealEngine, LLC & BhaiSazzaD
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
	SupportPhone    string `json:"supportPhone"`
	WebsiteURL      string `json:"websiteUrl"`
	ResaleNote      string `json:"resaleNote"` // agency descriptor / subtitle
	AIProvider      string `json:"aiProvider"`
	DeveloperCredit string `json:"developerCredit"`
	Version         string `json:"version"`
}

// DefaultBrand is the FreakinADs / Hoooplaaa Incorporated identity baked into the build.
var DefaultBrand = BrandConfig{
	Name:            "FreakinADs",
	Tagline:         "Universal Ads Manager",
	Owner:           "Hoooplaaa Incorporated",
	LogoText:        "∞↗",
	FaviconEmoji:    "🚀",
	PrimaryColor:    "#A855F7", // electric orchid-violet (logo center/right loop)
	AccentColor:     "#38BDF8", // luminous sky-cyan (logo left 'F' circuit loop & subtitle)
	SidebarBg:       "#101522", // deep midnight navy-slate rail
	BackgroundColor: "#151B28", // exact midnight slate canvas from the official logo
	SurfaceColor:    "#1D2536", // elevated midnight slate card surface
	TextColor:       "#F8FAFC", // metallic silver-white ("Freakin" wordmark)
	MutedColor:      "#94A3B8", // cool ice-slate muted text
	Domain:          "freakinads.hoooplaaa.space",
	SupportEmail:    "hoooplaaaincorporated@gmail.com",
	SupportPhone:    "+8801778307704",
	WebsiteURL:      "https://hoooplaaa.space",
	ResaleNote:      "Digital Sales & Marketing Agency",
	AIProvider:      "Hamoodi SyntheTech Intelligence",
	DeveloperCredit: "Copyright & Powered By NotRealEngine, LLC & BhaiSazzaD",
	Version:         "2.2.0",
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
