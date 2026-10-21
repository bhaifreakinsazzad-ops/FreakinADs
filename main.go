package main

// =============================================================================
// FreakinADs — main.go : entrypoint
//   GHL_TOKEN=pat-... GHL_LOCATION_ID=...  go run .    (live mode)
//   go run .                                            (demo/branding mode)
// =============================================================================

import (
	"log"
	"net/http"
	"os"
)

func main() {
	cfg := GHLConfig{
		Token:      os.Getenv(envToken),
		LocationID: os.Getenv(envLocation),
		BaseURL:    os.Getenv(envBaseURL),
		OpsToken:   os.Getenv(envOpsToken),
		DataDir:    os.Getenv(envDataDir),
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBase
	}
	if cfg.DataDir == "" {
		cfg.DataDir = "data"
	}

	// PORT accepts "8080" or ":8080"; normalize so ListenAndServe never sees a bare number.
	port := os.Getenv(envPort)
	if port == "" {
		port = defaultPort
	}
	if port[0] != ':' {
		port = ":" + port
	}

	ghl := NewGHLClient(cfg)
	orders, err := NewOrderStore(cfg.DataDir)
	if err != nil {
		log.Fatalf("orders store: %v", err)
	}
	srv := NewServer(ghl, DefaultBrand, orders)

	log.Printf("======================================================")
	log.Printf(" %s v%s — %s", DefaultBrand.Name, DefaultBrand.Version, DefaultBrand.Tagline)
	log.Printf(" by %s · %s", DefaultBrand.Owner, DefaultBrand.Domain)
	log.Printf(" Mode: %s", modeOf(ghl))
	log.Printf(" http://localhost%s", port)
	log.Printf("======================================================")

	if err := http.ListenAndServe(port, srv.Routes()); err != nil {
		log.Fatal(err)
	}
}
