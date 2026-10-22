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
	"strings"
	"time"

	"freakinads/pkg/app"
)

// init sets up logging. In cloud/serverless environments (like Vercel Lambda),
// the executable directory is read-only, so writing to server.log gracefully
// falls back to os.Stdout rather than crashing.
func init() {
	exe, err := os.Executable()
	if err != nil {
		exe = os.Args[0]
	}
	exeDir := filepath.Dir(exe)
	_ = os.Chdir(exeDir)

	logPath := filepath.Join(exeDir, "server.log")
	if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666); err == nil {
		mw := io.MultiWriter(os.Stdout, f)
		log.SetOutput(mw)
	} else {
		log.SetOutput(os.Stdout)
	}
}

func cleanEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	val = strings.TrimSpace(val)
	val = strings.Trim(val, `"'`)
	if val == "" {
		return defaultVal
	}
	return val
}

func main() {
	dataDir := cleanEnv(app.EnvDataDir, "")
	if dataDir == "" {
		if err := os.MkdirAll("data", 0755); err == nil {
			dataDir = "data"
		} else {
			dataDir = filepath.Join(os.TempDir(), "freakinads-data")
		}
	}

	sbURL := cleanEnv(app.EnvSupabaseURL, "")
	for _, k := range []string{"NEXT_PUBLIC_SUPABASE_URL", "SUPABASE_PROJECT_URL"} {
		if sbURL == "" {
			sbURL = cleanEnv(k, "")
		}
	}
	if sbURL == "" {
		sbURL = app.DefaultSupabaseURL
	}
	sbKey := cleanEnv(app.EnvSupabaseKey, "")
	for _, k := range []string{
		"SUPABASE_ANON_KEY",
		"SUPABASE_SERVICE_ROLE_KEY",
		"SUPABASE_SERVICE_KEY",
		"NEXT_PUBLIC_SUPABASE_ANON_KEY",
		"NEXT_PUBLIC_SUPABASE_PUBLISHABLE_DEFAULT_KEY",
		"NEXT_PUBLIC_SUPABASE_KEY",
		"SUPABASE_PUBLISHABLE_KEY",
		"SUPABASE_SECRET_KEY",
		"SUPABASE_API_KEY",
	} {
		if sbKey == "" {
			sbKey = cleanEnv(k, "")
		}
	}

	cfg := app.GHLConfig{
		Token:       cleanEnv(app.EnvToken, ""),
		LocationID:  cleanEnv(app.EnvLocation, ""),
		BaseURL:     cleanEnv(app.EnvBaseURL, app.DefaultBase),
		OpsToken:    cleanEnv(app.EnvOpsToken, ""),
		DataDir:     dataDir,
		SupabaseURL: strings.TrimRight(sbURL, "/"),
		SupabaseKey: sbKey,
		PuterToken:  cleanEnv(app.EnvPuterToken, ""),
	}

	// PORT accepts "8080" or ":8080"; normalize so ListenAndServe never sees a bare number.
	port := os.Getenv(app.EnvPort)
	if port == "" {
		port = app.DefaultPort
	}
	if !strings.HasPrefix(port, ":") {
		port = ":" + port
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
