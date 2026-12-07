package folders_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/ubgo/filesystem/records/folders"
)

// byteTraps are folder names a locale-aware collation sorts unlike byte
// order: en_US puts "a2" before "a.x" (it skips punctuation), "ab" before
// "a-c", and "b" before "C" (it folds case first).
var byteTraps = []string{"b", "a2", "C", "a.x", "ab", "a-c", "é"}

// TestChildrenAndShortcutsAreByteOrder: Children and FolderShortcutsIn
// list names in Go's string order on every engine and database locale.
func TestChildrenAndShortcutsAreByteOrder(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t, folders.WithFolderShortcuts())
	parent := e.mkdir(t, folders.RootID, "parent")
	into := e.mkdir(t, folders.RootID, "into")
	for _, name := range byteTraps {
		f := e.mkdir(t, parent.ID, name)
		must(t, e.p.AddFolderShortcut(ctx, e.store, scope, f.ID, into.ID))
	}
	want := slices.Clone(byteTraps)
	slices.Sort(want)
	kids, err := e.p.Children(ctx, e.store, scope, parent.ID)
	if got := names(kids); err != nil || got != strings.Join(want, "/") {
		t.Fatalf("Children = %q, %v, want %q", got, err, strings.Join(want, "/"))
	}
	in, err := e.p.FolderShortcutsIn(ctx, e.store, scope, into.ID)
	if got := folderNames(in); err != nil || got != strings.Join(want, ",") {
		t.Fatalf("FolderShortcutsIn = %q, %v, want %q", got, err, strings.Join(want, ","))
	}
}
