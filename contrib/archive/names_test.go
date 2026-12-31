package archive_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/ubgo/filesystem/contrib/archive"
)

// TestKeepDuplicates: a name equal to an earlier one (by bytes or letter
// case) refuses the archive by default; with KeepDuplicates List and Walk
// hand both entries on in order, while Extract still refuses them, since
// it stores entries by their names.
func TestKeepDuplicates(t *testing.T) {
	cases := map[string][]byte{
		"zip case":    zipOf(t, fixture{name: "pic.png", body: []byte("one")}, fixture{name: "PIC.png", body: []byte("two")}, fixture{name: "other.txt", body: []byte("x")}),
		"zip same":    zipOf(t, fixture{name: "a.txt", body: []byte("one")}, fixture{name: "a.txt", body: []byte("two")}),
		"tar case":    tarOf(t, false, fixture{name: "dir/A", body: []byte("one")}, fixture{name: "DIR/a", body: []byte("two")}),
		"tar.gz":      tarOf(t, true, fixture{name: "x.txt", body: []byte("one")}, fixture{name: "./X.TXT", body: []byte("two")}),
		"zip folders": zipOf(t, fixture{name: "docs/a.txt", body: []byte("one")}, fixture{name: "DOCS/A.txt", body: []byte("two")}),
	}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := list(t, b, archive.Limits{})
			wantRejected(t, err, archive.ErrUnsafeEntry)

			var bodies []string
			err = archive.Walk(t.Context(), bytes.NewReader(b), int64(len(b)), archive.Limits{KeepDuplicates: true}, func(_ context.Context, e archive.Entry, content io.Reader) error {
				if e.IsDir {
					return nil
				}
				got, err := io.ReadAll(content)
				bodies = append(bodies, string(got))
				return err
			})
			if err != nil {
				t.Fatalf("KeepDuplicates: %v", err)
			}
			if len(bodies) < 2 || bodies[0] != "one" || bodies[1] != "two" {
				t.Fatalf("KeepDuplicates handed %q, want both entries in order", bodies)
			}

			d := newDisk(t)
			_, err = archive.Extract(t.Context(), d, "up", bytes.NewReader(b), int64(len(b)), archive.ExtractOptions{Limits: archive.Limits{KeepDuplicates: true}})
			wantRejected(t, err, archive.ErrUnsafeEntry)
			if keys := keysOn(t, d); len(keys) != 0 {
				t.Fatalf("extract left %v behind", keys)
			}
		})
	}
}

// encryptedZip is a zip whose second entry carries the encrypted flag
// (general purpose bit 0) over bytes that are not its content.
func encryptedZip(t *testing.T, method uint16) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("plain.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("plain")); err != nil {
		t.Fatal(err)
	}
	fh := &zip.FileHeader{Name: "secret.txt", Method: method, Flags: 0x1}
	w, err = zw.CreateRaw(fh)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("\x8a\x13\xf0\x02cipher text, not the file")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestEncrypted: a password protected entry is ErrEncrypted, whatever its
// method, from List, Walk and Extract; its bytes never reach the walk's
// function as if they were the file, and Extract leaves nothing behind.
func TestEncrypted(t *testing.T) {
	for name, method := range map[string]uint16{"deflate": zip.Deflate, "store": zip.Store} {
		t.Run(name, func(t *testing.T) {
			b := encryptedZip(t, method)
			_, err := list(t, b, archive.Limits{})
			wantRejected(t, err, archive.ErrEncrypted)
			if errors.Is(err, archive.ErrFormat) {
				t.Fatalf("an encrypted entry reads as a broken file: %v", err)
			}
			if !strings.Contains(err.Error(), "password protected") || !strings.Contains(err.Error(), "secret.txt") {
				t.Fatalf("the refusal does not say which entry is password protected: %v", err)
			}
			err = archive.Walk(t.Context(), bytes.NewReader(b), int64(len(b)), archive.Limits{}, func(_ context.Context, e archive.Entry, content io.Reader) error {
				if e.Name == "secret.txt" {
					t.Fatalf("the encrypted entry was handed on")
				}
				return nil
			})
			wantRejected(t, err, archive.ErrEncrypted)
			d := newDisk(t)
			_, err = archive.Extract(t.Context(), d, "up", bytes.NewReader(b), int64(len(b)), archive.ExtractOptions{})
			wantRejected(t, err, archive.ErrEncrypted)
			if keys := keysOn(t, d); len(keys) != 0 {
				t.Fatalf("extract left %v behind", keys)
			}
		})
	}
}
