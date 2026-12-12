package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/buildcost/api/internal/config"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/buildcost/api/internal/auth"
	"github.com/buildcost/api/internal/store"
)

const (
	defaultSessionSecret = "buildcost-dev-session-secret-change-me"
	sessionDuration      = 7 * 24 * time.Hour
)

func sessionSecret() string {
	if v := os.Getenv("AUTH_SESSION_SECRET"); v != "" {
		return v
	}
	return defaultSessionSecret
}

func googleClientID() string {
	return strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
}

// SetGoogleVerifier injects a custom Google ID token verifier (used in offline tests).
func (s *Server) SetGoogleVerifier(v auth.TokenVerifier) {
	s.googleVerifier = v
}

func (s *Server) handleAuthConfig(w http.ResponseWriter, _ *http.Request) {
	cid := googleClientID()
	devEnabled := cid == "" && config.DevShortcutsAllowed("ALLOW_DEV_AUTH")
	writeJSON(w, http.StatusOK, map[string]any{
		"provider":          "GOOGLE",
		"google_client_id":  cid,
		"dev_login_enabled": devEnabled,
	})
}

type googleLoginRequest struct {
	IDToken string `json:"id_token"`
}

func (s *Server) handleGoogleLogin(w http.ResponseWriter, r *http.Request) {
	var req googleLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Auth Payload", err.Error())
		return
	}
	verifier := s.googleVerifier
	if verifier == nil {
		verifier = auth.NewGoogleVerifier(googleClientID())
	}
	identity, err := verifier.VerifyIDToken(r.Context(), req.IDToken)
	if err != nil {
		writeProblem(w, http.StatusUnauthorized, "Google Sign-In Failed", err.Error())
		return
	}
	s.issueUserSessionResponse(w, r, identity)
}

type devGoogleLoginRequest struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

// handleDevGoogleLogin allows local development sign-in ONLY when GOOGLE_CLIENT_ID is unset.
func (s *Server) handleDevGoogleLogin(w http.ResponseWriter, r *http.Request) {
	if googleClientID() != "" || !config.DevShortcutsAllowed("ALLOW_DEV_AUTH") {
		writeProblem(w, http.StatusForbidden, "Dev Sign-In Disabled", "use Google Sign-In with a verified Google ID token")
		return
	}
	var req devGoogleLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "Invalid Payload", err.Error())
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || !strings.Contains(email, "@") {
		writeProblem(w, http.StatusUnprocessableEntity, "Invalid Email", "a valid email address is required")
		return
	}
	name := strings.TrimSpace(req.FullName)
	if name == "" {
		name = strings.Split(email, "@")[0]
	}
	s.issueUserSessionResponse(w, r, auth.GoogleIdentity{
		Sub:           "dev-google-" + email,
		Email:         email,
		EmailVerified: true,
		FullName:      name,
	})
}

func (s *Server) issueUserSessionResponse(w http.ResponseWriter, r *http.Request, id auth.GoogleIdentity) {
	user, err := s.repo.UpsertGoogleUser(r.Context(), id.Sub, id.Email, id.FullName, id.AvatarURL)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Account Provisioning Failed", err.Error())
		return
	}
	exp := time.Now().UTC().Add(sessionDuration)
	tok, err := auth.IssueSessionToken(auth.SessionClaims{
		UserID:    user.ID,
		Email:     user.Email,
		FullName:  user.FullName,
		Role:      user.Role,
		ExpiresAt: exp.Unix(),
	}, sessionSecret())
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Session Error", err.Error())
		return
	}
	if err := s.repo.CreateSession(r.Context(), user.ID, auth.TokenHash(tok), exp); err != nil {
		writeProblem(w, http.StatusInternalServerError, "Session Persist Failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token":      tok,
		"expires_at": exp.Format(time.RFC3339),
		"user":       user,
	})
}

func (s *Server) handleAuthMe(w http.ResponseWriter, r *http.Request) {
	claims, err := s.authenticateBearer(r)
	if err != nil {
		writeProblem(w, http.StatusUnauthorized, "Authentication Required", err.Error())
		return
	}
	user, err := s.repo.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeProblem(w, http.StatusUnauthorized, "Account Not Found", "session user no longer exists")
			return
		}
		writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (s *Server) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	rawTok := extractBearerToken(r)
	if rawTok != "" {
		_ = s.repo.RevokeSession(r.Context(), auth.TokenHash(rawTok))
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

func extractBearerToken(r *http.Request) string {
	hdr := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(strings.ToLower(hdr), "bearer ") {
		return ""
	}
	return strings.TrimSpace(hdr[7:])
}

func (s *Server) authenticateBearer(r *http.Request) (auth.SessionClaims, error) {
	rawTok := extractBearerToken(r)
	if rawTok == "" {
		return auth.SessionClaims{}, errors.New("missing Authorization Bearer token")
	}
	claims, err := auth.VerifySessionToken(rawTok, sessionSecret(), time.Now().UTC())
	if err != nil {
		return auth.SessionClaims{}, err
	}
	active, err := s.repo.IsSessionActive(r.Context(), auth.TokenHash(rawTok))
	if err != nil || !active {
		return auth.SessionClaims{}, errors.New("session revoked or expired")
	}
	return claims, nil
}

// authenticateOptional returns SessionClaims if a valid Bearer token is present, or nil otherwise.
func (s *Server) authenticateOptional(r *http.Request) *auth.SessionClaims {
	if extractBearerToken(r) == "" {
		return nil
	}
	claims, err := s.authenticateBearer(r)
	if err != nil {
		return nil
	}
	return &claims
}

// enforceProjectOwnership ensures owned projects cannot be viewed or modified by another customer.
func (s *Server) enforceProjectOwnership(w http.ResponseWriter, r *http.Request, proj store.ProjectRecord) bool {
	if proj.OwnerUserID == "" {
		return true
	}
	claims, err := s.authenticateBearer(r)
	if err != nil {
		writeProblem(w, http.StatusUnauthorized, "Sign-In Required", "please sign in with Google to access this assessment")
		return false
	}
	if claims.UserID != proj.OwnerUserID && claims.Role != "ADMIN" {
		writeProblem(w, http.StatusForbidden, "Access Denied", "you do not have permission to access another customer's assessment")
		return false
	}
	return true
}
