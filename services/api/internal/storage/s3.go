package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// S3BlobStore keeps files in an S3-compatible bucket (Cloudflare R2 in production, MinIO locally).
//
// Decision: browsers upload and download straight from the bucket with short-lived presigned URLs,
// and the API reads and writes with the same presigned requests. No SDK dependency is needed.
type S3BlobStore struct {
	presigner S3SigV4Presigner
	client    *http.Client
}

// S3Config holds the bucket settings read from the environment.
type S3Config struct {
	Endpoint  string // e.g. https://<account>.r2.cloudflarestorage.com
	Bucket    string
	Region    string // "auto" for R2
	AccessKey string
	SecretKey string
}

// NewS3BlobStore validates the config and returns a store.
func NewS3BlobStore(cfg S3Config) (*S3BlobStore, error) {
	if cfg.Endpoint == "" || cfg.Bucket == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, errors.New("s3 blob store needs endpoint, bucket, access key and secret key")
	}
	if cfg.Region == "" {
		cfg.Region = "auto"
	}
	return &S3BlobStore{
		presigner: S3SigV4Presigner{
			Endpoint:  strings.TrimRight(cfg.Endpoint, "/"),
			Bucket:    cfg.Bucket,
			Region:    cfg.Region,
			AccessKey: cfg.AccessKey,
			SecretKey: cfg.SecretKey,
		},
		client: &http.Client{Timeout: 60 * time.Second},
	}, nil
}

// PresignPut returns a URL the browser PUTs the file to.
func (s *S3BlobStore) PresignPut(_ context.Context, objectKey, contentType string, ttl time.Duration) (PresignedURL, error) {
	u, err := s.presigner.PresignURL(http.MethodPut, objectKey, ttl, time.Now())
	if err != nil {
		return PresignedURL{}, err
	}
	if contentType != "" {
		u.Headers = map[string]string{"Content-Type": contentType}
	}
	return u, nil
}

// PresignGet returns a short-lived download URL.
func (s *S3BlobStore) PresignGet(_ context.Context, objectKey string, ttl time.Duration) (PresignedURL, error) {
	return s.presigner.PresignURL(http.MethodGet, objectKey, ttl, time.Now())
}

// PutObject uploads data and returns its SHA-256.
func (s *S3BlobStore) PutObject(ctx context.Context, objectKey string, data []byte) (string, error) {
	u, err := s.presigner.PresignURL(http.MethodPut, objectKey, 5*time.Minute, time.Now())
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, u.URL, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.ContentLength = int64(len(data))
	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("s3 put %s: HTTP %d: %s", objectKey, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return SHA256Hex(data), nil
}

// GetObject downloads an object.
func (s *S3BlobStore) GetObject(ctx context.Context, objectKey string) ([]byte, error) {
	u, err := s.presigner.PresignURL(http.MethodGet, objectKey, 5*time.Minute, time.Now())
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.URL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrObjectNotFound
	}
	if resp.StatusCode/100 != 2 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("s3 get %s: HTTP %d: %s", objectKey, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return io.ReadAll(resp.Body)
}

// VerifyToken is only used by the local store's upload and download routes.
// With a bucket, browsers talk to the bucket directly, so those routes refuse every token.
func (s *S3BlobStore) VerifyToken(_, _ string) (string, error) {
	return "", ErrInvalidToken
}
