package quota_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/records/quota"
	"github.com/ubgo/filesystem/records/recordstest"
)

// Fits answers from the usage, the open reservations and the limit, and
// changes nothing.
func TestFits(t *testing.T) {
	e := newEnvWith(t, fixed(quota.Limit{Bytes: 100, Files: 2}), nil)
	ctx := t.Context()
	fits := func(scope string, size int64) error { return e.plugin.Fits(ctx, e.store, scope, size) }
	refused := func(err error, limit string) {
		t.Helper()
		if filesystem.CodeOf(err) != filesystem.CodeQuotaExceeded || !strings.Contains(err.Error(), limit) {
			t.Fatalf("err = %v, want quota_exceeded naming %q", err, limit)
		}
	}

	// A scope that never uploaded: the limit alone. Asking creates no row.
	if err := fits("a", 100); err != nil {
		t.Fatalf("100 of 100 on an empty scope = %v", err)
	}
	refused(fits("a", 101), "100 bytes")
	if n := recordstest.CountRows(t, e.db.(*sql.DB), quota.TableNameUsage); n != 0 {
		t.Fatalf("Fits wrote %d usage rows", n)
	}

	if _, err := e.add(t, "a", "one", 60); err != nil {
		t.Fatal(err)
	}
	if err := fits("a", 40); err != nil {
		t.Fatalf("40 next to 60 = %v", err)
	}
	refused(fits("a", 41), "100 bytes")

	// Open reservations count, as they do for the charge.
	r, err := e.plugin.Reserve(ctx, e.store, "a", 30, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := fits("a", 10); err != nil {
		t.Fatalf("10 next to 60 stored and 30 reserved = %v", err)
	}
	refused(fits("a", 11), "100 bytes")
	if _, err := e.plugin.Release(ctx, e.store, "a", r.ID); err != nil {
		t.Fatal(err)
	}

	// The file limit: a second file fits, a third does not, whatever its size.
	if _, err := e.add(t, "a", "two", 1); err != nil {
		t.Fatal(err)
	}
	refused(fits("a", 0), "2 files")
	if got := usage(t, e, "a"); got != (quota.Usage{Bytes: 61, Files: 2}) {
		t.Fatalf("usage = %+v after Fits", got)
	}
	// Other scopes are unaffected.
	if err := fits("b", 100); err != nil {
		t.Fatalf("another scope = %v", err)
	}
	if err := fits("a", -1); filesystem.CodeOf(err) != filesystem.CodeInvalidArgument {
		t.Fatalf("negative size = %v", err)
	}
}

// No limit fits anything; the LimitFunc's error is returned as is.
func TestFitsLimitFunc(t *testing.T) {
	boom := filesystem.Errorf(filesystem.CodePermission, "no plan")
	e := newEnvWith(t, func(_ context.Context, scope string) (quota.Limit, error) {
		if scope == "unknown" {
			return quota.Limit{}, boom
		}
		return quota.Limit{}, nil
	}, nil)
	ctx := t.Context()
	if _, err := e.add(t, "free", "x", 10); err != nil {
		t.Fatal(err)
	}
	if err := e.plugin.Fits(ctx, e.store, "free", 1<<40); err != nil {
		t.Fatalf("unlimited = %v", err)
	}
	if err := e.plugin.Fits(ctx, e.store, "unknown", 1); !errors.Is(err, boom) {
		t.Fatalf("LimitFunc error = %v", err)
	}
	// Bytes limited only: any number of files fits.
	bytesOnly := newEnvWith(t, fixed(quota.Limit{Bytes: 10}), nil)
	for _, k := range []string{"a", "b", "c"} {
		if _, err := bytesOnly.add(t, "s", k, 1); err != nil {
			t.Fatal(err)
		}
	}
	if err := bytesOnly.plugin.Fits(ctx, bytesOnly.store, "s", 7); err != nil {
		t.Fatalf("bytes-only limit = %v", err)
	}
}
