package storage_test

import (
	"bytes"
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/buildcost/api/internal/storage"
)

func TestMagicBytesValidation(t *testing.T) {
	if _, err := storage.ValidateMagicBytes("empty.pdf", []byte{}); err != storage.ErrEmptyFile {
		t.Fatalf("expected ErrEmptyFile, got %v", err)
	}
	if _, err := storage.ValidateMagicBytes("spoof.pdf", []byte("<html>not a pdf</html>")); err == nil {
		t.Fatalf("expected spoofed pdf rejected")
	}
	mime, err := storage.ValidateMagicBytes("quote.pdf", []byte("%PDF-1.7\n1 0 obj"))
	if err != nil || mime != "application/pdf" {
		t.Fatalf("valid pdf failed: %v %s", err, mime)
	}
	mimeX, err := storage.ValidateMagicBytes("boq.xlsx", []byte{'P', 'K', 0x03, 0x04, 0x14, 0x00})
	if err != nil || !strings.Contains(mimeX, "spreadsheetml") {
		t.Fatalf("valid xlsx failed: %v %s", err, mimeX)
	}
	mimeD, err := storage.ValidateMagicBytes("plan.dxf", []byte("0\nSECTION\n2\nENTITIES\n0\nENDSEC\n0\nEOF\n"))
	if err != nil || mimeD != "application/dxf" {
		t.Fatalf("valid dxf failed: %v %s", err, mimeD)
	}
	mimeC, err := storage.ValidateMagicBytes("items.csv", []byte("item,desc,qty,unit,rate\n1,Brick,10,m3,5000\n"))
	if err != nil || mimeC != "text/csv" {
		t.Fatalf("valid csv failed: %v %s", err, mimeC)
	}
	if _, err := storage.ValidateMagicBytes("script.exe", []byte("MZ")); err == nil {
		t.Fatalf("expected .exe rejected")
	}
}

func TestLocalBlobStoreRoundTripAndS3SigV4Presigner(t *testing.T) {
	ctx := context.Background()
	blobs, err := storage.NewLocalBlobStore(t.TempDir(), "http://localhost:8080", "test-secret")
	if err != nil {
		t.Fatal(err)
	}

	putSigned, err := blobs.PresignPut(ctx, "projects/p1/test.csv", "text/csv", 10*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(putSigned.URL, "/")
	tok := parts[len(parts)-1]
	objKey, err := blobs.VerifyToken("PUT", tok)
	if err != nil || objKey != "projects/p1/test.csv" {
		t.Fatalf("token verify failed: %v %s", err, objKey)
	}

	payload := []byte("Item,Description,Qty,Unit,Rate\n1,PCC,2.0,m3,4850\n")
	sum, err := blobs.PutObject(ctx, objKey, payload)
	if err != nil || sum != storage.SHA256Hex(payload) {
		t.Fatalf("PutObject failed: %v", err)
	}
	got, err := blobs.GetObject(ctx, objKey)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("GetObject mismatch: %v", err)
	}

	// Test AWS SigV4 Presigner URL construction & TTL cap <= 900s
	s3 := &storage.S3SigV4Presigner{
		Endpoint:  "http://minio:9000",
		Bucket:    "buildcost-uploads",
		Region:    "ap-south-1",
		AccessKey: "minioadmin",
		SecretKey: "miniosecret",
	}
	s3Signed, err := s3.PresignURL("GET", "projects/p1/report.pdf", 2*time.Hour, time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(s3Signed.URL)
	if err != nil {
		t.Fatal(err)
	}
	q := parsed.Query()
	if q.Get("X-Amz-Algorithm") != "AWS4-HMAC-SHA256" || q.Get("X-Amz-Expires") != "900" || q.Get("X-Amz-Signature") == "" {
		t.Fatalf("unexpected SigV4 presigned query: %s", s3Signed.URL)
	}
}
