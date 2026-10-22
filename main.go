package main

// =============================================================================
// FreakinADs — main.go : entrypoint
//   GHL_TOKEN=pat-... GHL_LOCATION_ID=... go run .   (live mode)
//   go run .                                           (demo/branding mode)
// =============================================================================

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"freakinads/pkg/app"
)

// init sets up logging to both stdout and a persistent server.log file.
// The log file is placed next to the binary (not the working directory),
// so it works correctly even when the binary is launched from a different dir.
func init() {
	// Resolve the directory containing the binary.
	exe, err := os.Executable()
	if err != nil {
		exe = os.Args[0]
	}
	exeDir := filepath.Dir(exe)

	// Change working directory to the binary's directory so all relative
	// paths (data/, brand.json, etc.) resolve correctly regardless of
	// where the process was launched from.
	if err := os.Chdir(exeDir); err != nil {
		log.Printf("warning: could not chdir to %s: %v", exeDir, err)
	}

	// Open (or create) server.log next to the binary.
	logPath := filepath.Join(exeDir, "server.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("failed to open server.log: %v", err)
	}
	// MultiWriter writes to both the console and the log file.
	mw := io.MultiWriter(os.Stdout, f)
	log.SetOutput(mw)
}

func main() {
	cfg := app.GHLConfig{
		Token:       os.Getenv(app.EnvToken),
		LocationID:  os.Getenv(app.EnvLocation),
		BaseURL:     os.Getenv(app.EnvBaseURL),
		OpsToken:    os.Getenv(app.EnvOpsToken),
		DataDir:     os.Getenv(app.EnvDataDir),
		SupabaseURL: os.Getenv(app.EnvSupabaseURL),
		SupabaseKey: os.Getenv(app.EnvSupabaseKey),
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = app.DefaultBase
	}
	if cfg.DataDir == "" {
		cfg.DataDir = "data"
	}

	// PORT accepts "8080" or ":8080"; normalize so ListenAndServe never sees a bare number.
	port := os.Getenv(app.EnvPort)
	if port == "" {
		port = app.DefaultPort
	}
	if port[0] != ':' {
		port = ":" + port
	}

	ghl := app.NewGHLClient(cfg)
	var sb *app.SupabaseClient
	if cfg.SupabaseURL != "" && cfg.SupabaseKey != "" {
		sb = app.NewSupabaseClient(cfg.SupabaseURL, cfg.SupabaseKey)
	}

	orders, err := app.NewOrderStore(cfg.DataDir, sb)
	if err != nil {
		log.Fatalf("orders store: %v", err)
	}
	srv := app.NewServer(ghl, app.DefaultBrand, orders, sb)

	log.Printf("======================================================")
	log.Printf(" %s v%s — %s", app.DefaultBrand.Name, app.DefaultBrand.Version, app.DefaultBrand.Tagline)
	log.Printf(" by %s · %s", app.DefaultBrand.Owner, app.DefaultBrand.Domain)
	if sb != nil && sb.IsConfigured() {
		log.Printf(" Supabase: Connected (%s)", cfg.SupabaseURL)
	}
	log.Printf(" Mode: %s", app.ModeOf(ghl))
	log.Printf(" http://localhost%s", port)
	log.Printf("======================================================")

	const maxAttempts = 12
	const retryDelay = 2 * time.Second
	for i := 0; i < maxAttempts; i++ {
		err := http.ListenAndServe(port, srv.Routes())
		if err == nil {
			break
		}
		log.Printf("Server start failed (attempt %d/%d): %v", i+1, maxAttempts, err)
		if i < maxAttempts-1 {
			time.Sleep(retryDelay)
			log.Printf("Retrying to bind on port %s...", port)
		} else {
			log.Fatalf("All attempts to start server failed: %v", err)
		}
	}
}
