package records_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/records"
)

// TestRename: a rename changes the display name and nothing else, reports
// the old and new name, and persists.
func TestRename(t *testing.T) {
	ctx := t.Context()
	r := &recorder{}
	e := newEnv(t, nil, records.WithPlugins(r))
	f := e.put(t, "t", "a.png")
	obj, err := e.disk.Stat(ctx, f.Key)
	if err != nil {
		t.Fatal(err)
	}

	// A name whose extension says another type: the recorded type and the
	// object stay those of the content.
	got, err := e.store.Rename(ctx, "t", f.ID, "Quarterly report.html")
	if err != nil {
		t.Fatal(err)
	}
	if got.Filename != "Quarterly report.html" {
		t.Fatalf("returned name %q", got.Filename)
	}
	read, err := e.store.File(ctx, "t", f.ID)
	if err != nil {
		t.Fatal(err)
	}
	if read.Filename != "Quarterly report.html" {
		t.Fatalf("stored name %q", read.Filename)
	}
	same := read
	same.Filename = f.Filename
	if same.Key != f.Key || same.ContentType != f.ContentType || same.Size != f.Size || same.Disk != f.Disk ||
		same.SHA256 != f.SHA256 || same.Visibility != f.Visibility || same.Status != f.Status {
		t.Fatalf("rename changed more than the name:\n before %+v\n after  %+v", f, read)
	}
	if got.ContentType != f.ContentType || got.Key != f.Key {
		t.Fatalf("returned file %+v", got)
	}
	after, err := e.disk.Stat(ctx, f.Key)
	if err != nil || after.ContentType != obj.ContentType || after.Size != obj.Size {
		t.Fatalf("object %+v, %v; was %+v", after, err, obj)
	}

	if len(r.events) != 2 {
		t.Fatalf("events %+v", r.events)
	}
	ev := r.events[1]
	if ev.Kind != records.EventFileRenamed || ev.Scope != "t" || ev.FileID != f.ID || ev.File == nil ||
		ev.File.Filename != "Quarterly report.html" || ev.File.ContentType != f.ContentType ||
		ev.Detail[records.DetailName] != "Quarterly report.html" || ev.Detail[records.DetailFrom] != "a.png" || len(ev.Detail) != 2 {
		t.Fatalf("event %+v (file %+v)", ev, ev.File)
	}

	// A second rename reports the name the first one gave.
	if _, err := e.store.Rename(ctx, "t", f.ID, "résumé.pdf"); err != nil {
		t.Fatal(err)
	}
	if ev := r.events[2]; ev.Detail[records.DetailFrom] != "Quarterly report.html" || ev.Detail[records.DetailName] != "résumé.pdf" {
		t.Fatalf("second event %+v", ev.Detail)
	}
}

// TestRenameToTheSameName: renaming a file to its name changes nothing
// and emits nothing.
func TestRenameToTheSameName(t *testing.T) {
	r := &recorder{}
	e := newEnv(t, nil, records.WithPlugins(r))
	f := e.put(t, "t", "a.png")
	got, err := e.store.Rename(t.Context(), "t", f.ID, "a.png")
	if err != nil || got.Filename != "a.png" || got.ID != f.ID {
		t.Fatalf("Rename = %+v, %v", got, err)
	}
	if len(r.events) != 1 {
		t.Fatalf("a no-op rename emitted %+v", r.events[1:])
	}
}

// TestRenameRefusesBadNames: every name an upload would not keep as it
// is is refused, and the file keeps its name.
func TestRenameRefusesBadNames(t *testing.T) {
	r := &recorder{}
	e := newEnv(t, nil, records.WithPlugins(r))
	f := e.put(t, "t", "a.png")
	for name, bad := range map[string]string{
		"empty":            "",
		"dot":              ".",
		"dot dot":          "..",
		"slash":            "a/b.png",
		"leading slash":    "/b.png",
		"trailing slash":   "b/",
		"backslash":        `a\b.png`,
		"nul":              "a\x00b.png",
		"newline":          "a\nb.png",
		"tab":              "a\tb.png",
		"delete":           "a\x7fb.png",
		"c1 control":       "a\u0085b.png",
		"leading space":    " a.png",
		"trailing space":   "a.png ",
		"only spaces":      "   ",
		"invalid utf-8":    "a\xffb.png",
		"truncated utf-8":  "caf\xc3",
		"over 255 bytes":   strings.Repeat("x", 256),
		"multibyte over":   strings.Repeat("é", 128), // 256 bytes
		"replacement only": "�\xff",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := e.store.Rename(t.Context(), "t", f.ID, bad)
			wantCode(t, err, filesystem.CodeInvalidArgument)
		})
	}
	read, _ := e.store.File(t.Context(), "t", f.ID)
	if read.Filename != "a.png" || len(r.events) != 1 {
		t.Fatalf("name %q, events %d", read.Filename, len(r.events))
	}
	// The limits themselves are allowed: 255 bytes, inner spaces, dots.
	for _, good := range []string{strings.Repeat("x", 255), strings.Repeat("é", 127) + "x", "a b . c", ".hidden", "..a", "x"} {
		if _, err := e.store.Rename(t.Context(), "t", f.ID, good); err != nil {
			t.Fatalf("Rename(%q) = %v", good, err)
		}
	}
}

// TestRenameNotFound: another scope's file, an unknown ID and a trashed
// file are not found, and none of them changes.
func TestRenameNotFound(t *testing.T) {
	ctx := t.Context()
	r := &recorder{}
	e := newEnv(t, nil, records.WithPlugins(r))
	f := e.put(t, "t", "a.png")
	_, err := e.store.Rename(ctx, "other", f.ID, "b.png")
	wantCode(t, err, filesystem.CodeNotFound)
	_, err = e.store.Rename(ctx, "t", "file_unknown", "b.png")
	wantCode(t, err, filesystem.CodeNotFound)
	if err := e.store.Trash(ctx, "t", f.ID); err != nil {
		t.Fatal(err)
	}
	_, err = e.store.Rename(ctx, "t", f.ID, "b.png")
	wantCode(t, err, filesystem.CodeNotFound)
	read, _ := e.store.File(ctx, "t", f.ID)
	if read.Filename != "a.png" {
		t.Fatalf("name %q", read.Filename)
	}
	for _, ev := range r.events {
		if ev.Kind == records.EventFileRenamed {
			t.Fatalf("event %+v", ev)
		}
	}
	// Restored, it can be renamed again.
	if err := e.store.Restore(ctx, "t", f.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.store.Rename(ctx, "t", f.ID, "b.png"); err != nil {
		t.Fatal(err)
	}
}

// TestRenameOptions: IfUnchanged renames only the content the caller
// read; the options of other changes are refused.
func TestRenameOptions(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t, nil)
	// Uploaded, so the file has a digest to compare.
	f, err := e.store.Upload(ctx, "t", "media", reader(pngData), "a.png", images)
	if err != nil || f.SHA256 == "" {
		t.Fatalf("Upload = %+v, %v", f, err)
	}
	_, err = e.store.Rename(ctx, "t", f.ID, "b.png", records.IfUnchanged(strings.Repeat("0", 64)))
	if !errors.Is(err, records.ErrChanged) {
		t.Fatalf("stale rename = %v, want ErrChanged", err)
	}
	if read, _ := e.store.File(ctx, "t", f.ID); read.Filename != "a.png" {
		t.Fatalf("stale rename changed the name to %q", read.Filename)
	}
	if _, err := e.store.Rename(ctx, "t", f.ID, "b.png", records.IfUnchanged(strings.ToUpper(f.SHA256))); err != nil {
		t.Fatal(err)
	}
	_, err = e.store.Rename(ctx, "t", f.ID, "c.png", records.IfTrashed(false))
	wantCode(t, err, filesystem.CodeInvalidArgument)
	_, err = e.store.Rename(ctx, "t", f.ID, "c.png", records.QuarantineContent())
	wantCode(t, err, filesystem.CodeInvalidArgument)
}
