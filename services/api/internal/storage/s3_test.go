package storage

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeBucket is a tiny path-style S3 stand-in that insists on presigned query auth.
type fakeBucket struct {
	mu      sync.Mutex
	objects map[string][]byte
	paths   []string
}

func (f *fakeBucket) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("X-Amz-Signature") == "" || q.Get("X-Amz-Algorithm") != "AWS4-HMAC-SHA256" {
		http.Error(w, "missing signature", http.StatusForbidden)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.paths = append(f.paths, r.URL.EscapedPath())
	switch r.Method {
	case http.MethodPut:
		b, _ := io.ReadAll(r.Body)
		f.objects[r.URL.Path] = b
		w.WriteHeader(http.StatusOK)
	case http.MethodGet:
		b, ok := f.objects[r.URL.Path]
		if !ok {
			http.Error(w, "NoSuchKey", http.StatusNotFound)
			return
		}
		_, _ = w.Write(b)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func TestS3BlobStoreRoundTrip(t *testing.T) {
	fb := &fakeBucket{objects: map[string][]byte{}}
	srv := httptest.NewServer(fb)
	defer srv.Close()

	store, err := NewS3BlobStore(S3Config{Endpoint: srv.URL, Bucket: "buildcost-staging", AccessKey: "AK", SecretKey: "SK"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	key := "uploads/proj 1/BOQ (final).pdf"
	sum, err := store.PutObject(ctx, key, []byte("%PDF-1.4 hello"))
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	if sum != SHA256Hex([]byte("%PDF-1.4 hello")) {
		t.Fatalf("checksum mismatch")
	}
	got, err := store.GetObject(ctx, key)
	if err != nil || string(got) != "%PDF-1.4 hello" {
		t.Fatalf("get: %q %v", got, err)
	}
	if !strings.Contains(fb.paths[0], "/buildcost-staging/uploads/proj%201/BOQ%20%28final%29.pdf") {
		t.Fatalf("object key not SigV4-encoded in path: %s", fb.paths[0])
	}
	if _, err := store.GetObject(ctx, "uploads/missing.pdf"); !errors.Is(err, ErrObjectNotFound) {
		t.Fatalf("want ErrObjectNotFound, got %v", err)
	}
}

func TestS3BlobStorePresignCapsTTLAndRefusesLocalTokens(t *testing.T) {
	store, err := NewS3BlobStore(S3Config{Endpoint: "https://acct.r2.cloudflarestorage.com", Bucket: "b", AccessKey: "AK", SecretKey: "SK"})
	if err != nil {
		t.Fatal(err)
	}
	u, err := store.PresignGet(context.Background(), "reports/a.pdf", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(u.URL, "X-Amz-Expires=900") {
		t.Fatalf("expected 15 minute cap, got %s", u.URL)
	}
	if !strings.Contains(u.URL, "auto%2Fs3%2Faws4_request") {
		t.Fatalf("expected region auto in credential scope: %s", u.URL)
	}
	if _, err := store.VerifyToken("GET", "anything"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("bucket store must refuse local tokens")
	}
	if _, err := NewS3BlobStore(S3Config{Endpoint: "x"}); err == nil {
		t.Fatalf("missing credentials must be an error")
	}
}
