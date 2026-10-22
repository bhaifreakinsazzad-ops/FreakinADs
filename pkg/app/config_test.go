package app

import (
	"os"
	"testing"
)

func TestDefaultBrandConfig(t *testing.T) {
	b := DefaultBrand
	if b.Name != "FreakinADs" {
		t.Errorf("expected name FreakinADs, got %s", b.Name)
	}
	if b.Owner != "Hoooplaaa Incorporated" {
		t.Errorf("expected owner Hoooplaaa Incorporated, got %s", b.Owner)
	}
	if b.PrimaryColor != "#A855F7" {
		t.Errorf("expected primary color #A855F7, got %s", b.PrimaryColor)
	}
	if b.Version != "2.2.0" {
		t.Errorf("expected version 2.2.0, got %s", b.Version)
	}
}

func TestGHLConfigDefaults(t *testing.T) {
	// Clear any env
	os.Unsetenv(EnvToken)
	os.Unsetenv(EnvLocation)
	os.Unsetenv(EnvBaseURL)
	os.Unsetenv(EnvOpsToken)
	os.Unsetenv(EnvDataDir)

	cfg := GHLConfig{
		Token:      os.Getenv(EnvToken),
		LocationID: os.Getenv(EnvLocation),
		BaseURL:    os.Getenv(EnvBaseURL),
		OpsToken:   os.Getenv(EnvOpsToken),
		DataDir:    os.Getenv(EnvDataDir),
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBase
	}
	if cfg.DataDir == "" {
		cfg.DataDir = "data"
	}

	if cfg.BaseURL != "https://services.leadconnectorhq.com" {
		t.Errorf("expected defaultBaseURL, got %s", cfg.BaseURL)
	}
	if cfg.DataDir != "data" {
		t.Errorf("expected data dir data, got %s", cfg.DataDir)
	}

	client := NewGHLClient(cfg)
	if client.Connected() {
		t.Error("client should not be connected when token is empty")
	}

	// Now set token
	cfg.Token = "pat-mock-token-12345"
	clientLive := NewGHLClient(cfg)
	if !clientLive.Connected() {
		t.Error("client should be connected when token is set")
	}
}
