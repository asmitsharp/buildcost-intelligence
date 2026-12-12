package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/buildcost/api/internal/auth"
	"github.com/buildcost/api/internal/calc/decimalx"
	"github.com/buildcost/api/internal/httpapi"
	"github.com/buildcost/api/internal/storage"
	"github.com/buildcost/api/internal/store"
	"github.com/buildcost/api/internal/store/memory"
)

type stubGoogleVerifier struct {
	tokens map[string]auth.GoogleIdentity
}

func (s *stubGoogleVerifier) VerifyIDToken(_ context.Context, idToken string) (auth.GoogleIdentity, error) {
	id, ok := s.tokens[idToken]
	if !ok {
		return auth.GoogleIdentity{}, errors.New("invalid google token")
	}
	return id, nil
}

func TestHTTPAPIGoogleAuthAndOwnershipIsolation(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	repo := memory.NewSeeded()
	blobs, _ := storage.NewLocalBlobStore(t.TempDir(), "http://localhost:8080", "test-secret")
	srv := httpapi.New(repo, blobs, logger)
	srv.SetGoogleVerifier(&stubGoogleVerifier{
		tokens: map[string]auth.GoogleIdentity{
			"tok-alice": {Sub: "g-alice", Email: "alice@example.com", EmailVerified: true, FullName: "Alice Verma"},
			"tok-bob":   {Sub: "g-bob", Email: "bob@example.com", EmailVerified: true, FullName: "Bob Tiwari"},
		},
	})

	login := func(idToken string) string {
		b, _ := json.Marshal(map[string]string{"id_token": idToken})
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/google", bytes.NewReader(b)))
		if rec.Code != http.StatusOK {
			t.Fatalf("google login failed: %d %s", rec.Code, rec.Body.String())
		}
		var out struct {
			Token string `json:"token"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out.Token
	}

	aliceToken := login("tok-alice")
	bobToken := login("tok-bob")

	// Alice creates an owned project
	pBody, _ := json.Marshal(store.CreateProjectInput{
		CityName: "Lucknow", StateName: "Uttar Pradesh", StateCode: "09", PinCode: "226001",
		Title: "Alice Gomti Nagar Villa", Service: "SERVICE_1_AUDIT",
		BuildingType: "Independent House", FloorsLabel: "G+1", BuiltUpAreaSqFt: decimalx.D("2100"),
	})
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(pBody))
	reqCreate.Header.Set("Authorization", "Bearer "+aliceToken)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, reqCreate)
	if rec.Code != http.StatusCreated {
		t.Fatalf("alice create project failed: %d %s", rec.Code, rec.Body.String())
	}
	var aliceProj store.ProjectRecord
	_ = json.Unmarshal(rec.Body.Bytes(), &aliceProj)
	if aliceProj.OwnerUserID == "" {
		t.Fatal("expected owner_user_id to be attached to Alice's project")
	}

	// Alice sees her project in GET /projects
	reqListAlice := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	reqListAlice.Header.Set("Authorization", "Bearer "+aliceToken)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, reqListAlice)
	var listAlice struct {
		Projects []store.ProjectRecord `json:"projects"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &listAlice)
	if len(listAlice.Projects) != 1 || listAlice.Projects[0].ID != aliceProj.ID {
		t.Fatalf("expected Alice to see 1 project, got %d", len(listAlice.Projects))
	}

	// Bob sees 0 projects and gets 403 Forbidden trying to fetch Alice's project directly
	reqListBob := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	reqListBob.Header.Set("Authorization", "Bearer "+bobToken)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, reqListBob)
	var listBob struct {
		Projects []store.ProjectRecord `json:"projects"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &listBob)
	if len(listBob.Projects) != 0 {
		t.Fatalf("expected Bob to see 0 projects, got %d", len(listBob.Projects))
	}

	reqGetBob := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+aliceProj.ID, nil)
	reqGetBob.Header.Set("Authorization", "Bearer "+bobToken)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, reqGetBob)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when Bob accesses Alice's project, got %d", rec.Code)
	}

	// Bob is also blocked from every other route on Alice's project (not only GET /projects/{id}).
	for _, rt := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/projects/" + aliceProj.ID + "/quote"},
		{http.MethodPost, "/api/v1/projects/" + aliceProj.ID + "/checkout"},
		{http.MethodPost, "/api/v1/projects/" + aliceProj.ID + "/orders/razorpay"},
		{http.MethodPost, "/api/v1/projects/" + aliceProj.ID + "/documents/presign"},
		{http.MethodGet, "/api/v1/projects/" + aliceProj.ID + "/documents"},
		{http.MethodPost, "/api/v1/projects/" + aliceProj.ID + "/extract"},
		{http.MethodGet, "/api/v1/projects/" + aliceProj.ID + "/confirmation-tasks"},
		{http.MethodPost, "/api/v1/projects/" + aliceProj.ID + "/confirm"},
		{http.MethodGet, "/api/v1/projects/" + aliceProj.ID + "/reports"},
		{http.MethodGet, "/api/v1/projects/" + aliceProj.ID + "/invoice/download"},
		{http.MethodGet, "/api/v1/projects/" + aliceProj.ID + "/tickets"},
	} {
		req := httptest.NewRequest(rt.method, rt.path, bytes.NewReader([]byte(`{}`)))
		req.Header.Set("Authorization", "Bearer "+bobToken)
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for Bob on %s %s, got %d", rt.method, rt.path, rec.Code)
		}
		anon := httptest.NewRequest(rt.method, rt.path, bytes.NewReader([]byte(`{}`)))
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, anon)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for anonymous caller on %s %s, got %d", rt.method, rt.path, rec.Code)
		}
	}

	// Alice logs out -> token is revoked and /auth/me returns 401
	reqLogout := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	reqLogout.Header.Set("Authorization", "Bearer "+aliceToken)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, reqLogout)
	if rec.Code != http.StatusOK {
		t.Fatalf("logout failed: %d", rec.Code)
	}

	reqMe := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+aliceToken)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, reqMe)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", rec.Code)
	}
}

func TestWorkerRoutesRequireKeyWhenConfigured(t *testing.T) {
	t.Setenv("WORKER_API_KEY", "worker-key-for-tests-123456789")
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	blobs, _ := storage.NewLocalBlobStore(t.TempDir(), "http://localhost:8080", "test-secret")
	srv := httpapi.New(memory.NewSeeded(), blobs, logger)

	body := []byte(`{"worker_id":"w1","lease_seconds":60}`)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/internal/worker/jobs/claim", bytes.NewReader(body)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without worker key, got %d", rec.Code)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/internal/worker/jobs/claim", bytes.NewReader(body))
	req.Header.Set("X-Worker-Key", "worker-key-for-tests-123456789")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code == http.StatusUnauthorized {
		t.Fatalf("expected worker key to be accepted, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestDevShortcutsOffInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	blobs, _ := storage.NewLocalBlobStore(t.TempDir(), "http://localhost:8080", "test-secret")
	srv := httpapi.New(memory.NewSeeded(), blobs, logger)

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/dev-google", bytes.NewReader([]byte(`{"email":"x@example.com"}`))))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected dev sign-in to be refused in production, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader([]byte(`{}`))))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected anonymous project creation to be refused in production, got %d", rec.Code)
	}
}
