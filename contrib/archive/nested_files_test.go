package archive_test

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/ubgo/filesystem/contrib/archive"
)

// asFiles are the limits of an application that stores an archive's
// files: nested archives stay the plain files they are.
var asFiles = archive.Limits{NestedAsFiles: true}

// onlyTop fails unless every entry is of the walked archive itself and
// none was entered.
func onlyTop(t *testing.T, what string, entries []archive.Entry, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	for _, e := range entries {
		if e.Depth != 1 || e.In != "" || e.Archive {
			t.Fatalf("%s: entry %+v was opened", what, e)
		}
	}
}

// TestNestedAsFiles: with NestedAsFiles a nested archive is one file of
// its parent, with its own bytes: a small nested zip, a document that is
// a zip larger than MaxNested (the case that refused a whole upload), at
// MaxDepth 1, and in every format the package reads.
func TestNestedAsFiles(t *testing.T) {
	inner := zipOf(t, fixture{name: "a.txt", body: []byte("inner")}, fixture{name: "b.txt", body: []byte("more")})
	outer := zipOf(t, fixture{name: "docs/inner.zip", body: inner}, fixture{name: "readme.txt", body: []byte("hi")})
	entries, err := list(t, outer, asFiles)
	onlyTop(t, "a small nested zip", entries, err)
	if len(entries) != 2 || entries[0].Name != "docs/inner.zip" || entries[0].Size != int64(len(inner)) {
		t.Fatalf("entries %+v", entries)
	}
	var got []byte
	err = archive.Walk(context.Background(), bytes.NewReader(outer), int64(len(outer)), asFiles, func(_ context.Context, e archive.Entry, content io.Reader) error {
		if e.Name == "docs/inner.zip" {
			b, err := io.ReadAll(content)
			got = b
			return err
		}
		return nil
	})
	if err != nil || !bytes.Equal(got, inner) {
		t.Fatalf("the nested zip's bytes: %d of %d, %v", len(got), len(inner), err)
	}

	deck := zipOf(t, fixture{name: "ppt/slide1.xml", body: bytes.Repeat([]byte("<a/>"), 1024), stored: true}) // a .pptx is a zip
	withDeck := zipOf(t, fixture{name: "photos/deck.pptx", body: deck, stored: true}, fixture{name: "photos/a.txt", body: []byte("hi")})
	for _, depth := range []int{1, 2} {
		l := archive.Limits{MaxDepth: depth, MaxNested: 1024}
		if _, err := list(t, withDeck, l); err == nil {
			t.Fatalf("MaxDepth %d without NestedAsFiles took a nested archive over MaxNested", depth)
		}
		l.NestedAsFiles = true
		entries, err := list(t, withDeck, l)
		onlyTop(t, "a document over MaxNested", entries, err)
	}

	tarWithZip := tarOf(t, false, fixture{name: "x.zip", body: inner}, fixture{name: "y.tar.gz", body: tarOf(t, true, fixture{name: "z.txt", body: []byte("z")})})
	for what, b := range map[string][]byte{
		"tar":    tarWithZip,
		"tar.gz": tarOf(t, true, fixture{name: "x.zip", body: inner}, fixture{name: "n.txt.gz", body: gzipOf(t, []byte("text"))}),
		"zip":    zipOf(t, fixture{name: "x.tar", body: tarWithZip}, fixture{name: "x.gz", body: gzipOf(t, inner)}),
	} {
		entries, err := list(t, b, asFiles)
		onlyTop(t, what, entries, err)
	}
	entries, err = list(t, gzipOf(t, inner), asFiles)
	if err != nil || len(entries) != 1 || entries[0].Format != archive.FormatGzip || entries[0].Archive || entries[0].Size != int64(len(inner)) {
		t.Fatalf("a gzip of a zip: %+v %v", entries, err)
	}
}

// TestNestedAsFilesKeepsLimits: a nested archive kept as a file still
// counts against MaxEntries and MaxTotal, a zip hidden behind other
// content is still refused, and Extract stores the nested archive as one
// object with its bytes.
func TestNestedAsFilesKeepsLimits(t *testing.T) {
	inner := zipOf(t, fixture{name: "a.txt", body: []byte("1")}, fixture{name: "b.txt", body: []byte("2")}, fixture{name: "c.txt", body: []byte("3")})
	outer := zipOf(t, fixture{name: "inner.zip", body: inner, stored: true}, fixture{name: "readme.txt", body: []byte("hi")})
	if _, err := list(t, outer, archive.Limits{NestedAsFiles: true, MaxEntries: 2}); err != nil {
		t.Fatalf("the nested archive's own entries were counted: %v", err)
	}
	_, err := list(t, outer, archive.Limits{NestedAsFiles: true, MaxEntries: 1})
	wantRejected(t, err, archive.ErrLimit)
	_, err = list(t, outer, archive.Limits{NestedAsFiles: true, MaxTotal: int64(len(inner)) - 1})
	wantRejected(t, err, archive.ErrLimit)

	polyglot := append([]byte("%PDF-1.4\n"), inner...)
	_, err = list(t, zipOf(t, fixture{name: "paper.pdf", body: polyglot}), asFiles)
	wantRejected(t, err, archive.ErrUnsafeEntry)

	disk := newDisk(t)
	got, err := archive.Extract(context.Background(), disk, "up", bytes.NewReader(outer), int64(len(outer)), archive.ExtractOptions{Limits: asFiles})
	if err != nil || len(got) != 2 {
		t.Fatalf("extract: %+v %v", got, err)
	}
	keys := keysOn(t, disk)
	if len(keys) != 2 {
		t.Fatalf("keys %v", keys)
	}
	if b, err := disk.ReadAll(context.Background(), "up/inner.zip"); err != nil || !bytes.Equal(b, inner) {
		t.Fatalf("the stored nested zip: %d bytes, %v", len(b), err)
	}
}
