package auth_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/buildcost/api/internal/auth"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSessionTokenIssueAndVerify(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	claims := auth.SessionClaims{
		UserID:    "user-123",
		Email:     "owner@example.com",
		FullName:  "Asmit Singh",
		Role:      "CUSTOMER",
		ExpiresAt: now.Add(24 * time.Hour).Unix(),
	}
	tok, err := auth.IssueSessionToken(claims, "test-secret")
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	got, err := auth.VerifySessionToken(tok, "test-secret", now.Add(time.Hour))
	if err != nil {
		t.Fatalf("verify token: %v", err)
	}
	if got.UserID != claims.UserID || got.Email != claims.Email {
		t.Fatalf("unexpected claims: %+v", got)
	}
	if _, err := auth.VerifySessionToken(tok, "wrong-secret", now); err == nil {
		t.Fatal("expected signature error for wrong secret")
	}
	if _, err := auth.VerifySessionToken(tok, "test-secret", now.Add(25*time.Hour)); err == nil {
		t.Fatal("expected expiry error")
	}
}

func TestGoogleTokenInfoVerifier(t *testing.T) {
	mockClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Query().Get("id_token") != "valid-google-jwt" {
				return &http.Response{
					StatusCode: http.StatusBadRequest,
					Body:       io.NopCloser(strings.NewReader(`{"error":"invalid_token"}`)),
					Header:     make(http.Header),
				}, nil
			}
			body := `{"aud":"my-client-id","sub":"g-sub-1","email":"HomeOwner@Example.com","email_verified":"true","name":"Ravi Sharma","picture":"https://example.com/a.png"}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     http.Header{"Content-Type": []string{"application/json"}},
			}, nil
		}),
	}

	v := auth.NewGoogleVerifier("my-client-id")
	v.HTTPClient = mockClient

	id, err := v.VerifyIDToken(context.Background(), "valid-google-jwt")
	if err != nil {
		t.Fatalf("verify valid token: %v", err)
	}
	if id.Email != "homeowner@example.com" || id.Sub != "g-sub-1" || !id.EmailVerified {
		t.Fatalf("unexpected identity: %+v", id)
	}

	vBadAud := auth.NewGoogleVerifier("other-client-id")
	vBadAud.HTTPClient = mockClient
	if _, err := vBadAud.VerifyIDToken(context.Background(), "valid-google-jwt"); err == nil {
		t.Fatal("expected audience mismatch error")
	}
}
