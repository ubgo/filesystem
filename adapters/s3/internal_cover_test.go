package s3

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go/middleware"
)

// TestEmptyLockDateMiddlewareRegistered proves withEmptyLockDateDropped
// installs dropEmptyLockDate in the deserialize step under its own ID, so
// it can be found (and is not added twice) by that name.
func TestEmptyLockDateMiddlewareRegistered(t *testing.T) {
	stack := middleware.NewStack("HeadObject", nil)
	var o s3.Options
	withEmptyLockDateDropped(&o)
	for _, apply := range o.APIOptions {
		if err := apply(stack); err != nil {
			t.Fatal(err)
		}
	}
	m, ok := stack.Deserialize.Get(emptyLockDateMiddlewareID)
	if !ok || m.ID() != emptyLockDateMiddlewareID {
		t.Fatalf("deserialize step = %v, want %s registered", stack.Deserialize.List(), emptyLockDateMiddlewareID)
	}
}

// TestDefaultRequestBodyLimits: with nothing set, no request body exceeds
// 64 MiB, under the 100 MB a Cloudflare proxy accepts, and parts are the
// SDK's 8 MiB.
func TestDefaultRequestBodyLimits(t *testing.T) {
	d, err := New(Config{Client: s3.New(s3.Options{Region: "us-east-1"}), Bucket: "b"})
	if err != nil {
		t.Fatal(err)
	}
	const cloudflareLimit = 100 * 1000 * 1000
	if d.cfg.MaxSinglePut != DefaultMaxSinglePut || DefaultMaxSinglePut >= cloudflareLimit || d.cfg.PartSize != DefaultPartSize {
		t.Fatalf("MaxSinglePut %d, PartSize %d; want %d (under %d) and %d", d.cfg.MaxSinglePut, d.cfg.PartSize, DefaultMaxSinglePut, cloudflareLimit, DefaultPartSize)
	}
}
