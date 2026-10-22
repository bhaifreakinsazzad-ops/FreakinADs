package handler

// =============================================================================
// FreakinADs — api/index.go : Vercel Serverless Function Entry Point
// Routes all incoming HTTP traffic to the FreakinADs application handler.
// =============================================================================

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"runtime/debug"
	"strings"
	"sync"

	"freakinads/pkg/app"
)

var (
	once sync.Once
	srv  *app.Server
)

func cleanEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	val = strings.TrimSpace(val)
	val = strings.Trim(val, `"'`)
	if val == "" {
		return defaultVal
	}
	return val
}

func initServer() {
	cfg := app.GHLConfig{
		Token:       cleanEnv(app.EnvToken, ""),
		LocationID:  cleanEnv(app.EnvLocation, ""),
		BaseURL:     cleanEnv(app.EnvBaseURL, app.DefaultBase),
		OpsToken:    cleanEnv(app.EnvOpsToken, ""),
		DataDir:     cleanEnv(app.EnvDataDir, "/tmp"),
		SupabaseURL: strings.TrimRight(cleanEnv(app.EnvSupabaseURL, ""), "/"),
		SupabaseKey: cleanEnv(app.EnvSupabaseKey, ""),
	}

	ghl := app.NewGHLClient(cfg)
	var sb *app.SupabaseClient
	if cfg.SupabaseURL != "" && cfg.SupabaseKey != "" {
		sb = app.NewSupabaseClient(cfg.SupabaseURL, cfg.SupabaseKey)
		log.Printf("serverless: initialized with Supabase URL=%s", cfg.SupabaseURL)
	}

	orders, err := app.NewOrderStore(cfg.DataDir, sb)
	if err != nil {
		orders, _ = app.NewOrderStore(os.TempDir(), sb)
	}

	srv = app.NewServer(ghl, app.DefaultBrand, orders, sb)
}

func resolvePath(r *http.Request) string {
	clean := func(p string) string {
		if idx := strings.Index(p, "?"); idx != -1 {
			return p[:idx]
		}
		return p
	}

	// 1. Check Vercel edge rewrite headers
	for _, h := range []string{"x-matched-path", "x-vercel-matched-path", "x-forwarded-uri"} {
		if val := r.Header.Get(h); val != "" {
			return clean(val)
		}
	}

	// 2. Check RequestURI if it was not rewritten to destination "/api"
	if r.RequestURI != "" && r.RequestURI != "/api" && r.RequestURI != "/api/" {
		if u, err := url.Parse(r.RequestURI); err == nil && u.Path != "" {
			return clean(u.Path)
		}
	}

	// 3. Fallback to existing r.URL.Path
	return r.URL.Path
}

// Handler is the exported HTTP handler for Vercel Go runtime.
func Handler(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("ERROR: panic recovered in Vercel Handler: %v\nStack: %s", rec, debug.Stack())
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error":   "Internal Server Error",
				"message": fmt.Sprintf("%v", rec),
			})
		}
	}()

	once.Do(initServer)

	// Route resolution for Vercel rewrites
	origPath := resolvePath(r)
	if origPath != "" && origPath != "/api" {
		r.URL.Path = origPath
	}

	srv.Routes().ServeHTTP(w, r)
}
