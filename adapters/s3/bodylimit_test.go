package s3_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"

	"github.com/ubgo/filesystem"
	fss3 "github.com/ubgo/filesystem/adapters/s3"
)

// cloudflare413 is the page Cloudflare answers a request body over its
// limit with (100 MB on most plans): HTML, not an S3 error document, so the
// SDK fails to parse it ("XML syntax error on line 6: element <hr> closed
// by </body>").
const cloudflare413 = "<html>\r\n<head><title>413 Request Entity Too Large</title></head>\r\n<body>\r\n<center><h1>413 Request Entity Too Large</h1></center>\r\n<hr><center>cloudflare</center>\r\n</body>\r\n</html>\r\n"

// bodyLimit stands in for a proxy in front of the store that refuses any
// request body over limit bytes with cloudflare413, as Cloudflare does in
// front of a self-hosted RustFS. It records the size of every body it let
// through.
type bodyLimit struct {
	next  http.Handler
	limit int64

	mu      sync.Mutex
	largest int64 // the largest body passed on
	parts   int   // UploadPart requests passed on
	refused int   // bodies answered with 413
}

func (b *bodyLimit) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	size := r.ContentLength
	if dec := r.Header.Get("X-Amz-Decoded-Content-Length"); dec != "" {
		if n, err := strconv.ParseInt(dec, 10, 64); err == nil && n > size {
			size = n
		}
	}
	if size < 0 { // chunked: count the bytes themselves
		body, err := io.ReadAll(io.LimitReader(r.Body, b.limit+1))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		size = int64(len(body))
		r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), r.Body))
	}
	if size > b.limit {
		b.mu.Lock()
		b.refused++
		b.mu.Unlock()
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		_, _ = io.WriteString(w, cloudflare413)
		return
	}
	b.mu.Lock()
	b.largest = max(b.largest, size)
	if r.Method == http.MethodPut && r.URL.Query().Has("partNumber") {
		b.parts++
	}
	b.mu.Unlock()
	b.next.ServeHTTP(w, r)
}

// limitedS3 starts the fake S3 behind a proxy refusing bodies over limit
// and returns a client for its one bucket.
func limitedS3(t *testing.T, limit int64) (*s3.Client, string, *bodyLimit) {
	t.Helper()
	lim := &bodyLimit{next: newProxy(gofakes3.New(s3mem.New()).Server()), limit: limit}
	srv := httptest.NewServer(lim)
	t.Cleanup(srv.Close)
	client := s3.New(s3.Options{
		RetryMaxAttempts: 1,
		BaseEndpoint:     aws.String(srv.URL),
		UsePathStyle:     true,
		Region:           "us-east-1",
		Credentials:      credentials.NewStaticCredentialsProvider("test", "test", ""),
	})
	const bucket = "limited"
	if _, err := client.CreateBucket(t.Context(), &s3.CreateBucketInput{Bucket: aws.String(bucket)}); err != nil {
		t.Fatal(err)
	}
	return client, bucket, lim
}

// TestWriteOverAProxyBodyLimit reproduces a backup that could not reach a
// bucket behind Cloudflare: a write of a known size with its SHA-256 (how
// an app stores a database snapshot) was one PutObject however large, so
// any body over the proxy's limit came back as an HTML 413. With
// MaxSinglePut under the limit the body goes up in parts that all fit, and
// the stored object is the body, byte for byte; for a body of unknown size
// and a plain write too.
func TestWriteOverAProxyBodyLimit(t *testing.T) {
	const limit = 6 << 20 // the proxy's cap, scaled down from 100 MB
	body := make([]byte, 13<<20+12345)
	if _, err := rand.Read(body); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	sha := hex.EncodeToString(sum[:])
	cases := []struct {
		name string
		opts filesystem.WriteOptions
	}{
		{"verified, known size", filesystem.WriteOptions{SizeHint: int64(len(body)), SHA256: sha, IfNotExists: true}},
		{"known size", filesystem.WriteOptions{SizeHint: int64(len(body))}},
		{"unknown size", filesystem.WriteOptions{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, bucket, lim := limitedS3(t, limit)
			drv, err := fss3.New(fss3.Config{Client: client, Bucket: bucket, MaxSinglePut: 5 << 20, ConditionalWrites: true})
			if err != nil {
				t.Fatal(err)
			}
			d, err := filesystem.NewDisk("limited", drv)
			if err != nil {
				t.Fatal(err)
			}
			// Not a bytes.Reader: a stream, as a file being uploaded is.
			e, err := d.Write(t.Context(), "backups/big.db", io.MultiReader(bytes.NewReader(body)), tc.opts)
			if err != nil {
				t.Fatalf("write %d bytes behind a %d-byte body limit: %v", len(body), limit, err)
			}
			if e.Size != int64(len(body)) || e.SHA256 != sha {
				t.Fatalf("entry = %d bytes %s, want %d bytes %s", e.Size, e.SHA256, len(body), sha)
			}
			got, err := d.ReadAll(t.Context(), "backups/big.db")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, body) {
				t.Fatalf("stored %d bytes differ from the %d written", len(got), len(body))
			}
			lim.mu.Lock()
			defer lim.mu.Unlock()
			if lim.refused != 0 || lim.parts < 3 || lim.largest > limit {
				t.Fatalf("proxy saw %d refused bodies, %d parts, largest %d bytes; want 0 refused, at least 3 parts, none over %d", lim.refused, lim.parts, lim.largest, limit)
			}
		})
	}
}

// TestProxy413IsReadable: a body a proxy refuses comes back as CodeTooLarge
// naming the HTTP status and the cause, never the SDK's XML parse error of
// the proxy's HTML page.
func TestProxy413IsReadable(t *testing.T) {
	client, bucket, _ := limitedS3(t, 5<<20)
	drv, err := fss3.New(fss3.Config{Client: client, Bucket: bucket, MaxSinglePut: 6 << 20})
	if err != nil {
		t.Fatal(err)
	}
	d, err := filesystem.NewDisk("limited", drv)
	if err != nil {
		t.Fatal(err)
	}
	body := bytes.Repeat([]byte("x"), 5<<20+1)
	sum := sha256.Sum256(body)
	_, err = d.Write(t.Context(), "too-big", bytes.NewReader(body), filesystem.WriteOptions{SizeHint: int64(len(body)), SHA256: hex.EncodeToString(sum[:])})
	if !errors.Is(err, filesystem.ErrTooLarge) {
		t.Fatalf("err = %v, want CodeTooLarge", err)
	}
	msg := err.Error()
	for _, want := range []string{"HTTP 413", "refused as too large", "PutObject"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q does not say %q", msg, want)
		}
	}
	if strings.Contains(msg, "XML syntax") {
		t.Errorf("error %q still shows the XML parse error of the proxy's page", msg)
	}
}

// TestRequestBodyLimitsValidated: MaxSinglePut and PartSize must allow
// multipart (at least S3's 5 MiB part) and no part may exceed MaxSinglePut.
func TestRequestBodyLimitsValidated(t *testing.T) {
	client, bucket := fakeS3(t)
	for _, cfg := range []fss3.Config{
		{MaxSinglePut: 1 << 20},
		{MaxSinglePut: 6 << 30},
		{MaxSinglePut: -1},
		{PartSize: 1 << 20},
		{MaxSinglePut: 8 << 20, PartSize: 16 << 20},
	} {
		cfg.Client, cfg.Bucket = client, bucket
		if _, err := fss3.New(cfg); !errors.Is(err, filesystem.ErrInvalidArgument) {
			t.Errorf("New(MaxSinglePut %d, PartSize %d) = %v, want CodeInvalidArgument", cfg.MaxSinglePut, cfg.PartSize, err)
		}
	}
	if _, err := fss3.New(fss3.Config{Client: client, Bucket: bucket, MaxSinglePut: 5 << 20}); err != nil {
		t.Errorf("MaxSinglePut 5 MiB with the default part size: %v", err)
	}
}

// TestBodyLimitAgainstARealStore runs the backup case against a real
// store (RustFS under `task test:rustfs`) behind the same 413 proxy: the
// store sees the multipart upload, the conditional completion and SigV4
// on every part. The proxy keeps the Host the client signed.
func TestBodyLimitAgainstARealStore(t *testing.T) {
	dsn := os.Getenv(EnvTestDSN)
	if dsn == "" {
		t.Skipf("set %s to run against a real S3-compatible store", EnvTestDSN)
	}
	mux := filesystem.NewMux()
	if err := mux.Register(fss3.Scheme, fss3.Opener); err != nil {
		t.Fatal(err)
	}
	ensureBucket(t, mux, dsn)
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	target, err := url.Parse(q.Get(fss3.ParamEndpoint))
	if err != nil || target.Host == "" {
		t.Fatalf("the DSN names no endpoint: %v", err)
	}
	const limit = 6 << 20
	lim := &bodyLimit{next: &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(target)
		r.Out.Host = r.In.Host // the Host the client signed
	}}, limit: limit}
	srv := httptest.NewServer(lim)
	t.Cleanup(srv.Close)
	prefix := "bodylimit-" + strings.ToLower(rand.Text())
	q.Set(fss3.ParamEndpoint, srv.URL)
	q.Set(fss3.ParamMaxSinglePut, strconv.Itoa(5<<20))
	q.Set(fss3.ParamConditionalWrite, "true")
	q.Set(filesystem.ParamPrefix, prefix)
	u.RawQuery = q.Encode()
	d, err := mux.Open(t.Context(), "limited", u.String())
	if err != nil {
		t.Fatal(err)
	}
	root, err := mux.Open(t.Context(), "root", dsn)
	if err != nil {
		t.Fatal(err)
	}
	// t.Context is already cancelled when cleanups run.
	t.Cleanup(func() { _ = root.DeletePrefix(context.Background(), prefix) })
	body := make([]byte, 13<<20+12345)
	if _, err := rand.Read(body); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	sha := hex.EncodeToString(sum[:])
	opts := filesystem.WriteOptions{SizeHint: int64(len(body)), SHA256: sha, IfNotExists: true}
	if _, err := d.Write(t.Context(), "big.db", io.MultiReader(bytes.NewReader(body)), opts); err != nil {
		t.Fatalf("write %d bytes behind a %d-byte body limit: %v", len(body), limit, err)
	}
	got, err := d.ReadAll(t.Context(), "big.db")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, body) {
		t.Fatalf("stored %d bytes differ from the %d written", len(got), len(body))
	}
	if _, err := d.Write(t.Context(), "big.db", bytes.NewReader(body), opts); !errors.Is(err, filesystem.ErrExists) {
		t.Fatalf("second conditional write = %v, want CodeExists", err)
	}
	lim.mu.Lock()
	defer lim.mu.Unlock()
	if lim.refused != 0 || lim.parts < 3 || lim.largest > limit {
		t.Fatalf("proxy saw %d refused bodies, %d parts, largest %d bytes", lim.refused, lim.parts, lim.largest)
	}
}
