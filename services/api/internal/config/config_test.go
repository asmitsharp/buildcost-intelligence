package config

import (
	"strings"
	"testing"
)

func TestValidateProductionRejectsDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	for _, k := range RequiredInProduction {
		t.Setenv(k, "")
	}
	t.Setenv("AUTH_SESSION_SECRET", "buildcost-dev-session-secret-change-me")
	err := ValidateProduction()
	if err == nil {
		t.Fatal("expected production validation to fail")
	}
	if !strings.Contains(err.Error(), "AUTH_SESSION_SECRET uses the public development default") {
		t.Fatalf("missing default-secret problem: %v", err)
	}
	if !strings.Contains(err.Error(), "WORKER_API_KEY is empty") {
		t.Fatalf("missing empty-key problem: %v", err)
	}
}

func TestValidateProductionPassesWithRealValues(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	for _, k := range RequiredInProduction {
		t.Setenv(k, "a-long-random-production-value-123456")
	}
	t.Setenv("ALLOWED_ORIGINS", "https://buildcost.in")
	if err := ValidateProduction(); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}
	if DevShortcutsAllowed("ALLOW_DEV_AUTH") {
		t.Fatal("dev shortcuts must be off in production")
	}
}

func TestDevShortcutsOutsideProduction(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("ALLOW_DEV_CHECKOUT", "")
	if !DevShortcutsAllowed("ALLOW_DEV_CHECKOUT") {
		t.Fatal("dev checkout should be on by default in development")
	}
	t.Setenv("ALLOW_DEV_CHECKOUT", "false")
	if DevShortcutsAllowed("ALLOW_DEV_CHECKOUT") {
		t.Fatal("dev checkout should be off when explicitly disabled")
	}
}
