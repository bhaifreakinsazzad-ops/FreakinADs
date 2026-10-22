package handler

// =============================================================================
// FreakinADs — api/index.go : Vercel Serverless Function Entry Point
// Routes all incoming HTTP traffic to the FreakinADs application handler.
// =============================================================================

import (
	"net/http"
	"os"
	"sync"

	"freakinads/pkg/app"
)

var (
	once sync.Once
	srv  *app.Server
)

func getEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val
}

func initServer() {
	cfg := app.GHLConfig{
		Token:       os.Getenv(app.EnvToken),
		LocationID:  os.Getenv(app.EnvLocation),
		BaseURL:     getEnv(app.EnvBaseURL, app.DefaultBase),
		OpsToken:    os.Getenv(app.EnvOpsToken),
		DataDir:     getEnv(app.EnvDataDir, "/tmp"),
		SupabaseURL: os.Getenv(app.EnvSupabaseURL),
		SupabaseKey: os.Getenv(app.EnvSupabaseKey),
	}

	ghl := app.NewGHLClient(cfg)
	var sb *app.SupabaseClient
	if cfg.SupabaseURL != "" && cfg.SupabaseKey != "" {
		sb = app.NewSupabaseClient(cfg.SupabaseURL, cfg.SupabaseKey)
	}

	orders, err := app.NewOrderStore(cfg.DataDir, sb)
	if err != nil {
		orders, _ = app.NewOrderStore(os.TempDir(), sb)
	}

	srv = app.NewServer(ghl, app.DefaultBrand, orders, sb)
}

// Handler is the exported HTTP handler for Vercel Go runtime.
func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(initServer)
	srv.Routes().ServeHTTP(w, r)
}
