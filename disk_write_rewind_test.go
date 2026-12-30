package filesystem_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"testing"

	"github.com/ubgo/filesystem"
)

// resendDriver is a basicDriver whose Write behaves like an SDK that
// resends a request after a SlowDown: it measures the body (to the end and
// back), reads part of it, rewinds and reads it again, resends times, and
// stores what the last read gave. It records whether the body reached it
// seekable.
type resendDriver struct {
	*basicDriver
	resends  int
	seekable bool
}

func (r *resendDriver) Write(ctx context.Context, key string, body io.Reader, o filesystem.WriteOptions) (filesystem.Entry, error) {
	sk, ok := body.(io.Seeker)
	r.seekable = ok
	if ok {
		if _, err := sk.Seek(0, io.SeekCurrent); err != nil {
			return filesystem.Entry{}, err
		}
		if _, err := sk.Seek(0, io.SeekEnd); err != nil {
			return filesystem.Entry{}, err
		}
		if _, err := sk.Seek(0, io.SeekStart); err != nil {
			return filesystem.Entry{}, err
		}
		for range r.resends {
			// A SlowDown can come after part of the body went out.
			if _, err := io.ReadFull(body, make([]byte, 3)); err != nil {
				return filesystem.Entry{}, err
			}
			if _, err := sk.Seek(0, io.SeekStart); err != nil {
				return filesystem.Entry{}, err
			}
		}
	}
	return r.basicDriver.Write(ctx, key, body, o)
}

// TestWriteRewindableByDriver holds that a seekable body reaches the driver
// seekable, and that a driver's own resend (once or twice, after part of
// the body was read) stores the body whole with the count and the digest
// of one copy, the declared size and SHA-256 accepted.
func TestWriteRewindableByDriver(t *testing.T) {
	body := []byte("a body the store asked to send again")
	sum := sha256.Sum256(body)
	want := hex.EncodeToString(sum[:])
	for _, resends := range []int{0, 1, 2} {
		drv := &resendDriver{basicDriver: newBasic(), resends: resends}
		d := mustDisk(t, "d", drv)
		e, err := d.Write(t.Context(), "k", bytes.NewReader(body), filesystem.WriteOptions{SizeHint: int64(len(body)), SHA256: want})
		if err != nil {
			t.Fatalf("resends %d: %v", resends, err)
		}
		if !drv.seekable {
			t.Fatalf("resends %d: the driver got a body without Seek", resends)
		}
		if e.Size != int64(len(body)) || e.SHA256 != want {
			t.Fatalf("resends %d: entry size %d sha %s, want %d %s", resends, e.Size, e.SHA256, len(body), want)
		}
		got, err := d.ReadAll(t.Context(), "k")
		if err != nil || !bytes.Equal(got, body) {
			t.Fatalf("resends %d: stored %q, %v", resends, got, err)
		}
	}
}

// TestWriteStreamNotSeekable holds that a body that cannot seek reaches the
// driver without Seek, so a client cannot try to rewind it.
func TestWriteStreamNotSeekable(t *testing.T) {
	drv := &resendDriver{basicDriver: newBasic(), resends: 1}
	d := mustDisk(t, "d", drv)
	if _, err := d.Write(t.Context(), "k", struct{ io.Reader }{bytes.NewReader([]byte("stream"))}, filesystem.WriteOptions{}); err != nil {
		t.Fatal(err)
	}
	if drv.seekable {
		t.Fatal("a stream reached the driver with Seek")
	}
}

// seekMidDriver seeks into the middle of the body and reads from there.
type seekMidDriver struct{ *basicDriver }

func (s seekMidDriver) Write(ctx context.Context, key string, body io.Reader, o filesystem.WriteOptions) (filesystem.Entry, error) {
	if _, err := body.(io.Seeker).Seek(2, io.SeekStart); err != nil {
		return filesystem.Entry{}, err
	}
	return s.basicDriver.Write(ctx, key, body, o)
}

// TestWriteReadAfterSeekRefused holds that a read from a place the count
// does not describe is refused, so a body with a missing head is never
// stored as if it were whole.
func TestWriteReadAfterSeekRefused(t *testing.T) {
	d := mustDisk(t, "d", seekMidDriver{newBasic()})
	_, err := d.Write(t.Context(), "k", bytes.NewReader([]byte("whole body")), filesystem.WriteOptions{})
	if !errors.Is(err, filesystem.ErrInvalidArgument) {
		t.Fatalf("got %v, want invalid argument", err)
	}
	if _, err := d.Stat(t.Context(), "k"); !errors.Is(err, filesystem.ErrNotFound) {
		t.Fatalf("stat after a refused write: %v", err)
	}
}
