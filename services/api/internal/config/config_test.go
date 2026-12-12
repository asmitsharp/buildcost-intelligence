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
	t.Setenv("S3_ENDPOINT", "")
	t.Setenv("STORAGE_SIGNING_SECRET", "a-long-random-production-value-123456")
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

func TestValidateProductionStorage(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	for _, k := range RequiredInProduction {
		t.Setenv(k, "a-long-random-production-value-123456")
	}
	t.Setenv("ALLOWED_ORIGINS", "https://buildcost.in")
	t.Setenv("STORAGE_SIGNING_SECRET", "")

	// Bucket storage: the signing secret is not needed, the bucket keys are.
	t.Setenv("S3_ENDPOINT", "https://example.r2.cloudflarestorage.com")
	t.Setenv("S3_BUCKET", "buildcost-prod")
	t.Setenv("S3_ACCESS_KEY_ID", "")
	t.Setenv("S3_SECRET_ACCESS_KEY", "secret")
	err := ValidateProduction()
	if err == nil || !strings.Contains(err.Error(), "S3_ACCESS_KEY_ID is empty") {
		t.Fatalf("expected missing bucket key problem, got %v", err)
	}
	t.Setenv("S3_ACCESS_KEY_ID", "key")
	if err := ValidateProduction(); err != nil {
		t.Fatalf("bucket config should pass, got %v", err)
	}

	// Local disk storage needs the signing secret.
	t.Setenv("S3_ENDPOINT", "")
	err = ValidateProduction()
	if err == nil || !strings.Contains(err.Error(), "STORAGE_SIGNING_SECRET is empty") {
		t.Fatalf("expected signing secret problem, got %v", err)
	}
}
