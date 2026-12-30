package s3_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/ratelimit"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"

	"github.com/ubgo/filesystem"
	fss3 "github.com/ubgo/filesystem/adapters/s3"
)

// resendDisk is a Disk on the fake whose client retries as a real one does
// (up to four tries, no wait between them), with the proxy for injecting
// SlowDown answers.
func resendDisk(t *testing.T) (*filesystem.Disk, *s3Proxy) {
	t.Helper()
	_, bucket, proxy := fakeS3WithProxy(t)
	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(serverURL(t, proxy)),
		UsePathStyle: true,
		Region:       "us-east-1",
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
		Retryer: retry.NewStandard(func(o *retry.StandardOptions) {
			o.MaxAttempts = 4
			o.RateLimiter = ratelimit.None
			o.Backoff = retry.BackoffDelayerFunc(func(int, error) (time.Duration, error) { return 0, nil })
		}),
	})
	drv, err := fss3.New(fss3.Config{Client: client, Bucket: bucket})
	if err != nil {
		t.Fatal(err)
	}
	d, err := filesystem.NewDisk("s3", drv)
	if err != nil {
		t.Fatal(err)
	}
	return d, proxy
}

// puts counts the PUT requests the proxy saw for key.
func puts(p *s3Proxy, key string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := 0
	for _, r := range p.requests {
		if r.method == http.MethodPut && strings.HasSuffix(r.path, "/"+key) {
			n++
		}
	}
	return n
}

// TestVerifiedWriteResendsAfterSlowDown holds that a verified write (one
// PutObject with the body's SHA-256) of a seekable body is resent by the
// client after one or two SlowDown answers and stored whole: the Disk gives
// the driver a body it can rewind.
func TestVerifiedWriteResendsAfterSlowDown(t *testing.T) {
	body := []byte(strings.Repeat("resent body ", 64))
	sum := sha256.Sum256(body)
	sha := hex.EncodeToString(sum[:])
	for _, slow := range []int{1, 2} {
		d, proxy := resendDisk(t)
		for range slow {
			proxy.fail(http.MethodPut, "/k", http.StatusServiceUnavailable, "SlowDown")
		}
		e, err := d.Write(t.Context(), "k", bytes.NewReader(body), filesystem.WriteOptions{SizeHint: int64(len(body)), SHA256: sha})
		if err != nil {
			t.Fatalf("%d SlowDown: %v", slow, err)
		}
		if e.SHA256 != sha || e.Size != int64(len(body)) {
			t.Fatalf("%d SlowDown: entry %d %s", slow, e.Size, e.SHA256)
		}
		got, err := d.ReadAll(t.Context(), "k")
		if err != nil || !bytes.Equal(got, body) {
			t.Fatalf("%d SlowDown: stored %d bytes, %v", slow, len(got), err)
		}
		if n := puts(proxy, "k"); n != slow+1 {
			t.Fatalf("%d SlowDown: %d PUTs, want %d", slow, n, slow+1)
		}
	}
}

// TestStreamWriteKeepsSlowDown holds that a verified write of a body that
// cannot seek is sent once, and that its failure is the store's SlowDown
// (reachable with errors.As, CodeUnavailable for a retry interceptor),
// never the client's "failed to rewind" that hid it.
func TestStreamWriteKeepsSlowDown(t *testing.T) {
	body := []byte(strings.Repeat("streamed body ", 64))
	sum := sha256.Sum256(body)
	d, proxy := resendDisk(t)
	proxy.fail(http.MethodPut, "/k", http.StatusServiceUnavailable, "SlowDown")
	_, err := d.Write(t.Context(), "k", struct{ io.Reader }{bytes.NewReader(body)}, filesystem.WriteOptions{SizeHint: int64(len(body)), SHA256: hex.EncodeToString(sum[:])})
	var api smithy.APIError
	if !errors.As(err, &api) || api.ErrorCode() != "SlowDown" {
		t.Fatalf("got %v, want the store's SlowDown", err)
	}
	if !errors.Is(err, filesystem.ErrUnavailable) {
		t.Fatalf("got %v, want CodeUnavailable", err)
	}
	if strings.Contains(err.Error(), "rewind") {
		t.Fatalf("the error still names the rewind: %v", err)
	}
	if n := puts(proxy, "k"); n != 1 {
		t.Fatalf("%d PUTs of a stream, want 1", n)
	}
}

// TestPartResendsAfterSlowDown holds the same for a multipart part: a
// seekable part is resent after a SlowDown. (A part that cannot seek is
// sent once too, but only over https: on plain http the client must read
// it twice to sign it, so this fake cannot take one.)
func TestPartResendsAfterSlowDown(t *testing.T) {
	part := bytes.Repeat([]byte("p"), 5<<20)
	d, proxy := resendDisk(t)
	id, err := d.CreateMultipart(t.Context(), "m", filesystem.WriteOptions{})
	if err != nil {
		t.Fatal(err)
	}
	proxy.fail(http.MethodPut, "partNumber=1", http.StatusServiceUnavailable, "SlowDown")
	p, err := d.UploadPart(t.Context(), "m", id, 1, bytes.NewReader(part), int64(len(part)))
	if err != nil {
		t.Fatalf("seekable part: %v", err)
	}
	if p.Size != int64(len(part)) {
		t.Fatalf("part size %d", p.Size)
	}
	if n := puts(proxy, "m"); n != 2 {
		t.Fatalf("%d part PUTs, want 2", n)
	}
}
