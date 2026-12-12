package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// GoogleIdentity holds verified user profile claims returned from Google Sign-In.
type GoogleIdentity struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	FullName      string `json:"name"`
	AvatarURL     string `json:"picture"`
}

// SessionClaims represents the signed payload stored inside a BuildCost Bearer session token.
type SessionClaims struct {
	UserID    string `json:"uid"`
	Email     string `json:"email"`
	FullName  string `json:"name"`
	Role      string `json:"role"`
	ExpiresAt int64  `json:"exp"`
}

// TokenVerifier abstracts Google ID token verification so unit tests stay 100% offline.
type TokenVerifier interface {
	VerifyIDToken(ctx context.Context, idToken string) (GoogleIdentity, error)
}

// GoogleTokenInfoVerifier verifies Google ID tokens against Google's tokeninfo endpoint
// and enforces strict `aud == ClientID` and `email_verified == true` checks.
type GoogleTokenInfoVerifier struct {
	ClientID   string
	HTTPClient *http.Client
	Endpoint   string
}

// NewGoogleVerifier constructs a production Google ID token verifier.
func NewGoogleVerifier(clientID string) *GoogleTokenInfoVerifier {
	return &GoogleTokenInfoVerifier{
		ClientID:   strings.TrimSpace(clientID),
		HTTPClient: &http.Client{Timeout: 8 * time.Second},
		Endpoint:   "https://oauth2.googleapis.com/tokeninfo",
	}
}

func (v *GoogleTokenInfoVerifier) VerifyIDToken(ctx context.Context, idToken string) (GoogleIdentity, error) {
	idToken = strings.TrimSpace(idToken)
	if idToken == "" {
		return GoogleIdentity{}, errors.New("missing google id_token")
	}
	if v.ClientID == "" {
		return GoogleIdentity{}, errors.New("GOOGLE_CLIENT_ID is not configured on the server")
	}

	reqURL := fmt.Sprintf("%s?id_token=%s", v.Endpoint, url.QueryEscape(idToken))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return GoogleIdentity{}, err
	}
	client := v.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return GoogleIdentity{}, fmt.Errorf("google tokeninfo request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return GoogleIdentity{}, errors.New("google rejected id_token")
	}

	var payload struct {
		Aud           string `json:"aud"`
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified string `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return GoogleIdentity{}, fmt.Errorf("decode google tokeninfo: %w", err)
	}
	if payload.Aud != v.ClientID {
		return GoogleIdentity{}, errors.New("google token audience mismatch")
	}
	if payload.EmailVerified != "true" || payload.Email == "" || payload.Sub == "" {
		return GoogleIdentity{}, errors.New("google account email is not verified")
	}
	name := strings.TrimSpace(payload.Name)
	if name == "" {
		name = strings.Split(payload.Email, "@")[0]
	}
	return GoogleIdentity{
		Sub:           payload.Sub,
		Email:         strings.ToLower(strings.TrimSpace(payload.Email)),
		EmailVerified: true,
		FullName:      name,
		AvatarURL:     payload.Picture,
	}, nil
}

// IssueSessionToken creates an HMAC-SHA256 signed Bearer token (`base64url(claims).hex(sig)`).
func IssueSessionToken(claims SessionClaims, secret string) (string, error) {
	if secret == "" {
		return "", errors.New("session signing secret is required")
	}
	raw, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	body := base64.RawURLEncoding.EncodeToString(raw)
	sig := signHMAC(body, secret)
	return body + "." + sig, nil
}

// VerifySessionToken validates signature and expiry and returns the decoded SessionClaims.
func VerifySessionToken(token string, secret string, now time.Time) (SessionClaims, error) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return SessionClaims{}, errors.New("malformed session token")
	}
	expected := signHMAC(parts[0], secret)
	if !hmac.Equal([]byte(parts[1]), []byte(expected)) {
		return SessionClaims{}, errors.New("invalid session signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return SessionClaims{}, errors.New("invalid session encoding")
	}
	var claims SessionClaims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return SessionClaims{}, errors.New("invalid session payload")
	}
	if claims.UserID == "" || claims.ExpiresAt <= now.UTC().Unix() {
		return SessionClaims{}, errors.New("session expired")
	}
	return claims, nil
}

// TokenHash returns the lowercase SHA-256 hex digest of a raw session token for DB revocation storage.
func TokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func signHMAC(payload string, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}
