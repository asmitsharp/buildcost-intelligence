package storage

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// MaxDownloadPresignTTL limits customer/report GetObject signed URLs to 15 minutes (NFR-004).
const MaxDownloadPresignTTL = 15 * time.Minute

var (
	// ErrObjectNotFound is returned when a storage key does not exist.
	ErrObjectNotFound = errors.New("storage object not found")
	// ErrInvalidToken is returned when an HMAC-signed local upload/download token fails verification or expires.
	ErrInvalidToken = errors.New("invalid or expired storage token")
)

// PresignedURL encapsulates a direct upload or download URL.
type PresignedURL struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	ObjectKey string            `json:"object_key"`
	Headers   map[string]string `json:"headers,omitempty"`
	ExpiresAt time.Time         `json:"expires_at"`
}

// BlobStore abstracts S3/MinIO object storage and local dev storage behind presigned URLs.
type BlobStore interface {
	PresignPut(ctx context.Context, objectKey, contentType string, ttl time.Duration) (PresignedURL, error)
	PresignGet(ctx context.Context, objectKey string, ttl time.Duration) (PresignedURL, error)
	PutObject(ctx context.Context, objectKey string, data []byte) (sha256Hex string, err error)
	GetObject(ctx context.Context, objectKey string) ([]byte, error)
	VerifyToken(action, token string) (objectKey string, err error)
}

// SHA256Hex returns lowercase hex SHA-256 checksum of data.
func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// LocalBlobStore implements a private filesystem-backed BlobStore with HMAC-SHA256 tokens for local/test usage.
type LocalBlobStore struct {
	mu      sync.RWMutex
	rootDir string
	baseURL string
	secret  []byte
}

// NewLocalBlobStore creates a local private blob store anchored at rootDir.
func NewLocalBlobStore(rootDir, baseURL, secret string) (*LocalBlobStore, error) {
	if rootDir == "" {
		var err error
		rootDir, err = os.MkdirTemp("", "buildcost-blobs-*")
		if err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(rootDir, 0o750); err != nil {
		return nil, err
	}
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	if secret == "" {
		secret = "buildcost-local-dev-storage-secret"
	}
	return &LocalBlobStore{
		rootDir: rootDir,
		baseURL: strings.TrimRight(baseURL, "/"),
		secret:  []byte(secret),
	}, nil
}

func (l *LocalBlobStore) signToken(action, objectKey string, expUnix int64) string {
	payload := fmt.Sprintf("%s|%s|%d", action, objectKey, expUnix)
	mac := hmac.New(sha256.New, l.secret)
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	raw := fmt.Sprintf("%s|%d|%s", objectKey, expUnix, sig)
	return hex.EncodeToString([]byte(raw))
}

func (l *LocalBlobStore) VerifyToken(action, token string) (string, error) {
	rawBytes, err := hex.DecodeString(token)
	if err != nil {
		return "", ErrInvalidToken
	}
	parts := strings.SplitN(string(rawBytes), "|", 3)
	if len(parts) != 3 {
		return "", ErrInvalidToken
	}
	objectKey, expStr, gotSig := parts[0], parts[1], parts[2]
	expUnix, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().UTC().Unix() > expUnix {
		return "", ErrInvalidToken
	}
	payload := fmt.Sprintf("%s|%s|%d", action, objectKey, expUnix)
	mac := hmac.New(sha256.New, l.secret)
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(gotSig)) {
		return "", ErrInvalidToken
	}
	return objectKey, nil
}

func (l *LocalBlobStore) PresignPut(_ context.Context, objectKey, contentType string, ttl time.Duration) (PresignedURL, error) {
	if ttl <= 0 || ttl > MaxDownloadPresignTTL {
		ttl = MaxDownloadPresignTTL
	}
	exp := time.Now().UTC().Add(ttl)
	tok := l.signToken("PUT", objectKey, exp.Unix())
	return PresignedURL{
		URL:       fmt.Sprintf("%s/api/v1/storage/upload/%s", l.baseURL, tok),
		Method:    "PUT",
		ObjectKey: objectKey,
		Headers:   map[string]string{"Content-Type": contentType},
		ExpiresAt: exp,
	}, nil
}

func (l *LocalBlobStore) PresignGet(_ context.Context, objectKey string, ttl time.Duration) (PresignedURL, error) {
	if ttl <= 0 || ttl > MaxDownloadPresignTTL {
		ttl = MaxDownloadPresignTTL
	}
	exp := time.Now().UTC().Add(ttl)
	tok := l.signToken("GET", objectKey, exp.Unix())
	return PresignedURL{
		URL:       fmt.Sprintf("%s/api/v1/storage/download/%s", l.baseURL, tok),
		Method:    "GET",
		ObjectKey: objectKey,
		ExpiresAt: exp,
	}, nil
}

func (l *LocalBlobStore) resolveSafePath(objectKey string) (string, error) {
	clean := filepath.Clean(strings.TrimLeft(objectKey, "/"))
	if clean == "." || strings.HasPrefix(clean, "..") {
		return "", errors.New("illegal object key path traversal")
	}
	return filepath.Join(l.rootDir, clean), nil
}

func (l *LocalBlobStore) PutObject(_ context.Context, objectKey string, data []byte) (string, error) {
	target, err := l.resolveSafePath(objectKey)
	if err != nil {
		return "", err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return "", err
	}
	if err := os.WriteFile(target, data, 0o640); err != nil {
		return "", err
	}
	return SHA256Hex(data), nil
}

func (l *LocalBlobStore) GetObject(_ context.Context, objectKey string) ([]byte, error) {
	target, err := l.resolveSafePath(objectKey)
	if err != nil {
		return nil, err
	}
	l.mu.RLock()
	defer l.mu.RUnlock()
	data, err := os.ReadFile(target)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrObjectNotFound
		}
		return nil, err
	}
	return data, nil
}

// S3SigV4Presigner implements pure-Go AWS Signature V4 presigned URL generation for S3 and MinIO.
type S3SigV4Presigner struct {
	Endpoint  string
	Bucket    string
	Region    string
	AccessKey string
	SecretKey string
}

// PresignURL computes an AWS SigV4 query-authenticated URL (UNSIGNED-PAYLOAD) for PUT or GET.
func (s *S3SigV4Presigner) PresignURL(method, objectKey string, ttl time.Duration, now time.Time) (PresignedURL, error) {
	if ttl <= 0 || ttl > MaxDownloadPresignTTL {
		ttl = MaxDownloadPresignTTL
	}
	u, err := url.Parse(strings.TrimRight(s.Endpoint, "/"))
	if err != nil {
		return PresignedURL{}, err
	}
	region := s.Region
	if region == "" {
		region = "ap-south-1"
	}

	key := strings.TrimLeft(objectKey, "/")
	canonicalURI := "/" + awsURIEncodePath(s.Bucket) + "/" + awsURIEncodePath(key)
	amzDate := now.UTC().Format("20060102T150405Z")
	dateStamp := now.UTC().Format("20060102")
	scope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, region)

	q := url.Values{}
	q.Set("X-Amz-Algorithm", "AWS4-HMAC-SHA256")
	q.Set("X-Amz-Credential", s.AccessKey+"/"+scope)
	q.Set("X-Amz-Date", amzDate)
	q.Set("X-Amz-Expires", strconv.FormatInt(int64(ttl.Seconds()), 10))
	q.Set("X-Amz-SignedHeaders", "host")

	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var qp []string
	for _, k := range keys {
		qp = append(qp, url.QueryEscape(k)+"="+url.QueryEscape(q.Get(k)))
	}
	canonicalQuery := strings.Join(qp, "&")
	canonicalHeaders := "host:" + u.Host + "\n"
	canonicalRequest := strings.Join([]string{
		strings.ToUpper(method),
		canonicalURI,
		canonicalQuery,
		canonicalHeaders,
		"host",
		"UNSIGNED-PAYLOAD",
	}, "\n")

	crHash := sha256.Sum256([]byte(canonicalRequest))
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		hex.EncodeToString(crHash[:]),
	}, "\n")

	kDate := hmacSHA256([]byte("AWS4"+s.SecretKey), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, "s3")
	kSigning := hmacSHA256(kService, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))

	finalURL := fmt.Sprintf("%s%s?%s&X-Amz-Signature=%s", strings.TrimRight(s.Endpoint, "/"), canonicalURI, canonicalQuery, signature)
	return PresignedURL{
		URL:       finalURL,
		Method:    strings.ToUpper(method),
		ObjectKey: objectKey,
		ExpiresAt: now.UTC().Add(ttl),
	}, nil
}

// awsURIEncodePath encodes each path segment the way SigV4 expects: every byte except
// A-Z a-z 0-9 - _ . ~ is percent-encoded, and "/" is kept as the separator.
func awsURIEncodePath(p string) string {
	const hexUpper = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '-', c == '_', c == '.', c == '~', c == '/':
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte(hexUpper[c>>4])
			b.WriteByte(hexUpper[c&15])
		}
	}
	return b.String()
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}
