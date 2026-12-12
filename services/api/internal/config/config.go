// Package config holds environment checks that decide whether the API may start.
//
// Decision: in production the API refuses to start with a missing or default secret.
// Reason: the dev fallbacks (session secret, admin key, webhook secret) are in the public
// repository, so a deploy that forgets one is open to anyone who reads the code.
package config

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// Known development fallbacks that must never be used in production.
var knownDevValues = map[string]bool{
	"buildcost-dev-session-secret-change-me": true,
	"buildcost-dev-admin":                    true,
	"rzp_webhook_dev_secret":                 true,
	"rzp_test_buildcost_local":               true,
}

// IsProduction reports whether APP_ENV is set to production.
func IsProduction() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production")
}

// RequiredInProduction lists every variable the API needs before it can take real money.
var RequiredInProduction = []string{
	"DATABASE_URL",
	"AUTH_SESSION_SECRET",
	"ADMIN_API_KEY",
	"WORKER_API_KEY",
	"GOOGLE_CLIENT_ID",
	"RAZORPAY_KEY_ID",
	"RAZORPAY_KEY_SECRET",
	"RAZORPAY_WEBHOOK_SECRET",
	"ALLOWED_ORIGINS",
}

// ValidateProduction returns an error naming every missing, default or too-short secret.
// It returns nil outside production.
func ValidateProduction() error {
	if !IsProduction() {
		return nil
	}
	var problems []string
	for _, key := range RequiredInProduction {
		v := strings.TrimSpace(os.Getenv(key))
		switch {
		case v == "":
			problems = append(problems, key+" is empty")
		case knownDevValues[v]:
			problems = append(problems, key+" uses the public development default")
		case isSecret(key) && len(v) < 24:
			problems = append(problems, key+" is shorter than 24 characters")
		}
	}
	problems = append(problems, storageProblems()...)
	if strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS")) == "*" {
		problems = append(problems, "ALLOWED_ORIGINS must list real origins, not *")
	}
	if strings.EqualFold(os.Getenv("ALLOW_DEV_AUTH"), "true") || strings.EqualFold(os.Getenv("ALLOW_DEV_CHECKOUT"), "true") {
		problems = append(problems, "ALLOW_DEV_AUTH and ALLOW_DEV_CHECKOUT must not be true in production")
	}
	if len(problems) == 0 {
		return nil
	}
	sort.Strings(problems)
	return fmt.Errorf("refusing to start in production: %s", strings.Join(problems, "; "))
}

// storageProblems checks file storage: a bucket (S3_ENDPOINT set) needs its bucket and keys;
// the local disk store needs a real signing secret.
func storageProblems() []string {
	var problems []string
	if strings.TrimSpace(os.Getenv("S3_ENDPOINT")) != "" {
		for _, key := range []string{"S3_BUCKET", "S3_ACCESS_KEY_ID", "S3_SECRET_ACCESS_KEY"} {
			if strings.TrimSpace(os.Getenv(key)) == "" {
				problems = append(problems, key+" is empty")
			}
		}
		return problems
	}
	v := strings.TrimSpace(os.Getenv("STORAGE_SIGNING_SECRET"))
	switch {
	case v == "":
		problems = append(problems, "STORAGE_SIGNING_SECRET is empty (or set S3_ENDPOINT to use a bucket)")
	case len(v) < 24:
		problems = append(problems, "STORAGE_SIGNING_SECRET is shorter than 24 characters")
	}
	return problems
}

func isSecret(key string) bool {
	switch key {
	case "AUTH_SESSION_SECRET", "ADMIN_API_KEY", "WORKER_API_KEY", "STORAGE_SIGNING_SECRET", "RAZORPAY_WEBHOOK_SECRET":
		return true
	}
	return false
}

// DevShortcutsAllowed reports whether a dev-only shortcut (dev sign-in, dev checkout) may run.
// They never run in production; elsewhere they run unless the given env var is "false".
func DevShortcutsAllowed(envKey string) bool {
	if IsProduction() {
		return false
	}
	return !strings.EqualFold(strings.TrimSpace(os.Getenv(envKey)), "false")
}

// AllowedOrigins parses ALLOWED_ORIGINS (comma separated). Empty means any origin (dev only).
func AllowedOrigins() []string {
	raw := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS"))
	if raw == "" || raw == "*" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(raw, ",") {
		if p = strings.TrimRight(strings.TrimSpace(p), "/"); p != "" {
			out = append(out, p)
		}
	}
	return out
}
