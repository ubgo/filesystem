package folders_test

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/memory"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/filesystem/records/folders"
	"github.com/ubgo/filesystem/records/internal/testdb"
	"github.com/ubgo/filesystem/records/quota"
)

// tree renders the live tree of the scope: one entry per folder, by path,
// with the live files whose home it is, and the root's files first.
func (e *env) tree(t *testing.T) string {
	t.Helper()
	var out []string
	var walk func(parent, path string)
	walk = func(parent, path string) {
		files := e.filesIn(t, parent)
		if path == "" {
			out = append(out, "/:"+files)
		} else {
			out = append(out, path+":"+files)
		}
		kids, err := e.p.Children(t.Context(), e.store, scope, parent)
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range kids {
			walk(k.ID, path+"/"+k.Name)
		}
	}
	walk(folders.RootID, "")
	return strings.Join(out, " ")
}

// trash renders the trash as an app's trash page shows it: the trashed
// folders, then the files trashed on their own.
func (e *env) trash(t *testing.T) string {
	t.Helper()
	fs, err := e.p.TrashedFolders(t.Context(), e.store, scope)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range fs {
		out = append(out, "dir:"+f.Name)
	}
	sort.Strings(out) // a fixed clock trashes everything at one instant
	page, err := e.p.TrashedFiles(t.Context(), e.store, records.FileQuery{Scope: scope})
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, f := range page.Files {
		files = append(files, f.Filename)
	}
	sort.Strings(files)
	return strings.Join(append(out, files...), ",")
}

func (e *env) put(t *testing.T, name, folder string) records.File {
	t.Helper()
	f := e.file(t, name)
	if err := e.p.Put(t.Context(), e.store, scope, f.ID, folder); err != nil {
		t.Fatal(err)
	}
	return f
}

func wantTree(t *testing.T, e *env, want string) {
	t.Helper()
	if got := e.tree(t); got != want {
		t.Fatalf("tree\n got  %s\n want %s", got, want)
	}
}

func wantTrash(t *testing.T, e *env, want string) {
	t.Helper()
	if got := e.trash(t); got != want {
		t.Fatalf("trash\n got  %q\n want %q", got, want)
	}
}

// TestTrashAndRestoreFolder trashes a folder with a subtree, files in it
// and a file already trashed on its own, then restores it.
func TestTrashAndRestoreFolder(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t)
	docs := e.mkdir(t, folders.RootID, "Docs")
	tax := e.mkdir(t, docs.ID, "Tax")
	notes := e.mkdir(t, docs.ID, "Notes")
	e.put(t, "c.txt", docs.ID)
	a := e.put(t, "a.txt", tax.ID)
	b := e.put(t, "b.txt", tax.ID)
	e.put(t, "n.txt", notes.ID)
	e.put(t, "top.txt", folders.RootID)
	must(t, e.store.Trash(ctx, scope, b.ID)) // on its own, before the folder
	wantTree(t, e, "/:top.txt /Docs:c.txt /Docs/Notes:n.txt /Docs/Tax:a.txt")

	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))
	wantTree(t, e, "/:top.txt")
	wantTrash(t, e, "dir:Docs,b.txt")
	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID)) // again: nothing
	must(t, e.p.TrashFolder(ctx, e.store, scope, tax.ID))  // inside a trashed folder: nothing
	wantTrash(t, e, "dir:Docs,b.txt")

	got, err := e.store.File(ctx, scope, a.ID)
	if err != nil || got.DeletedAt == nil {
		t.Fatalf("a file of a trashed folder is not trashed: %+v, %v", got, err)
	}
	f, _ := e.p.Folder(ctx, e.store, scope, docs.ID)
	if !f.InTrash() || f.TrashedFrom == nil || *f.TrashedFrom != folders.RootID || f.ParentID == folders.RootID {
		t.Fatalf("trashed folder = %+v", f)
	}
	if sub, _ := e.p.Folder(ctx, e.store, scope, tax.ID); !sub.InTrash() || sub.TrashedFrom != nil || sub.ParentID != docs.ID {
		t.Fatalf("a folder inside a trashed folder = %+v", sub)
	}
	// Breadcrumbs inside the trash start at the trashed folder; its
	// trashed files can be listed there.
	if path, err := e.p.Path(ctx, e.store, scope, tax.ID); err != nil || names(path) != "Docs/Tax" {
		t.Fatalf("Path in the trash = %q, %v", names(path), err)
	}
	if page, err := e.p.Files(ctx, e.store, tax.ID, records.FileQuery{Scope: scope, Trashed: true}); err != nil || len(page.Files) != 2 {
		t.Fatalf("trashed files of a trashed folder = %d, %v", len(page.Files), err)
	}

	// Nothing changes in the trash.
	_, err = e.p.Create(ctx, e.store, scope, tax.ID, "New")
	wantCode(t, err, filesystem.CodeInvalidArgument)
	wantCode(t, e.p.Rename(ctx, e.store, scope, docs.ID, "Docs2"), filesystem.CodeInvalidArgument)
	wantCode(t, e.p.Move(ctx, e.store, scope, tax.ID, folders.RootID), filesystem.CodeInvalidArgument)
	other := e.mkdir(t, folders.RootID, "Other")
	wantCode(t, e.p.Move(ctx, e.store, scope, other.ID, tax.ID), filesystem.CodeInvalidArgument)
	wantCode(t, e.p.Delete(ctx, e.store, scope, notes.ID), filesystem.CodeInvalidArgument)
	wantCode(t, e.p.Put(ctx, e.store, scope, e.file(t, "late.txt").ID, tax.ID), filesystem.CodeInvalidArgument)
	_, err = e.p.RestoreFolder(ctx, e.store, scope, tax.ID)
	wantCode(t, err, filesystem.CodeInvalidArgument)
	wantCode(t, e.p.PurgeFolder(ctx, e.store, scope, tax.ID), filesystem.CodeInvalidArgument)
	wantCode(t, e.p.PurgeFolder(ctx, e.store, scope, other.ID), filesystem.CodeInvalidArgument)

	// Its name is free while it is in the trash.
	e.mkdir(t, folders.RootID, "Docs")
	r, err := e.p.RestoreFolder(ctx, e.store, scope, docs.ID)
	if err != nil {
		t.Fatal(err)
	}
	if r.Name != "Docs (restored)" || r.ParentID != folders.RootID || r.InTrash() || r.TrashedFrom != nil {
		t.Fatalf("restored folder = %+v", r)
	}
	wantTree(t, e, "/:late.txt,top.txt /Docs: /Docs (restored):c.txt /Docs (restored)/Notes:n.txt /Docs (restored)/Tax:a.txt /Other:")
	wantTrash(t, e, "b.txt") // trashed on its own: still in the trash
	if in, _ := e.p.FolderOf(ctx, e.store, scope, b.ID); in != tax.ID {
		t.Fatalf("b.txt is in %q, want Tax", in)
	}
	// Restoring a live folder returns it unchanged.
	if again, err := e.p.RestoreFolder(ctx, e.store, scope, docs.ID); err != nil || again.Name != "Docs (restored)" {
		t.Fatalf("restore of a live folder = %+v, %v", again, err)
	}
}

// TestRestoreFileOutOfTrashedFolder restores single files while their
// folder is in the trash: each goes back to the same path, recreated.
func TestRestoreFileOutOfTrashedFolder(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t)
	docs := e.mkdir(t, folders.RootID, "Docs")
	tax := e.mkdir(t, docs.ID, "Tax")
	a := e.put(t, "a.txt", tax.ID)
	b := e.put(t, "b.txt", tax.ID)
	must(t, e.store.Trash(ctx, scope, b.ID))
	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))

	must(t, e.store.Restore(ctx, scope, b.ID)) // trashed on its own
	wantTree(t, e, "/: /Docs: /Docs/Tax:b.txt")
	must(t, e.store.Restore(ctx, scope, a.ID)) // trashed with the folder
	wantTree(t, e, "/: /Docs: /Docs/Tax:b.txt,a.txt")
	wantTrash(t, e, "dir:Docs")

	// The folder comes back beside the recreated one, without a.txt.
	r, err := e.p.RestoreFolder(ctx, e.store, scope, docs.ID)
	if err != nil || r.Name != "Docs (restored)" {
		t.Fatalf("restore = %+v, %v", r, err)
	}
	wantTree(t, e, "/: /Docs: /Docs/Tax:b.txt,a.txt /Docs (restored): /Docs (restored)/Tax:")
}

// TestFolderTrashLifecycle is the lifecycle of the owner's report: a
// tree, a file trashed, its folder deleted, the file restored; a folder
// trashed, a new folder of the same name, the folder restored; a purge.
// With WithRestorePaths the file goes back to its path; without, to the
// root, as Delete always did.
func TestFolderTrashLifecycle(t *testing.T) {
	for _, keep := range []bool{true, false} {
		t.Run(fmt.Sprintf("restore paths %v", keep), func(t *testing.T) {
			ctx := t.Context()
			var opts []folders.Option
			if keep {
				opts = append(opts, folders.WithRestorePaths())
			}
			e := newEnv(t, opts...)
			projects := e.mkdir(t, folders.RootID, "Projects")
			alpha := e.mkdir(t, projects.ID, "Alpha")
			specs := e.mkdir(t, alpha.ID, "Specs")
			spec := e.put(t, "spec.md", specs.ID)
			e.put(t, "plan.md", alpha.ID)
			wantTree(t, e, "/: /Projects: /Projects/Alpha:plan.md /Projects/Alpha/Specs:spec.md")

			// Trash a file, delete its folder, restore the file.
			must(t, e.store.Trash(ctx, scope, spec.ID))
			must(t, e.p.Delete(ctx, e.store, scope, specs.ID))
			wantTree(t, e, "/: /Projects: /Projects/Alpha:plan.md")
			must(t, e.store.Restore(ctx, scope, spec.ID))
			if keep {
				wantTree(t, e, "/: /Projects: /Projects/Alpha:plan.md /Projects/Alpha/Specs:spec.md")
			} else {
				wantTree(t, e, "/:spec.md /Projects: /Projects/Alpha:plan.md")
			}

			// The same with every parent deleted: the whole path comes back.
			must(t, e.store.Trash(ctx, scope, spec.ID))
			if keep {
				specs2, _ := e.p.Children(ctx, e.store, scope, alpha.ID)
				must(t, e.p.Delete(ctx, e.store, scope, specs2[0].ID))
			}
			plan, _ := e.p.Files(ctx, e.store, alpha.ID, records.FileQuery{Scope: scope})
			must(t, e.store.Purge(ctx, scope, plan.Files[0].ID))
			must(t, e.p.Delete(ctx, e.store, scope, alpha.ID))
			must(t, e.p.Delete(ctx, e.store, scope, projects.ID))
			wantTree(t, e, "/:")
			must(t, e.store.Restore(ctx, scope, spec.ID))
			if keep {
				wantTree(t, e, "/: /Projects: /Projects/Alpha: /Projects/Alpha/Specs:spec.md")
			} else {
				wantTree(t, e, "/:spec.md")
			}

			// Trash a folder, make a new one of its name, restore.
			reports := e.mkdir(t, folders.RootID, "Reports")
			q1 := e.put(t, "q1.pdf", reports.ID)
			must(t, e.p.TrashFolder(ctx, e.store, scope, reports.ID))
			fresh := e.mkdir(t, folders.RootID, "Reports")
			e.put(t, "q2.pdf", fresh.ID)
			r, err := e.p.RestoreFolder(ctx, e.store, scope, reports.ID)
			if err != nil || r.Name != "Reports (restored)" {
				t.Fatalf("restore = %+v, %v", r, err)
			}
			if got := e.filesIn(t, r.ID); got != "q1.pdf" {
				t.Fatalf("restored folder lists %q", got)
			}

			// Purge: rows and stored bytes go.
			must(t, e.p.TrashFolder(ctx, e.store, scope, r.ID))
			must(t, e.p.PurgeFolder(ctx, e.store, scope, r.ID))
			wantTrash(t, e, "")
			if _, err := e.p.Folder(ctx, e.store, scope, r.ID); filesystem.CodeOf(err) != filesystem.CodeNotFound {
				t.Fatalf("purged folder: %v", err)
			}
			if _, err := e.store.File(ctx, scope, q1.ID); filesystem.CodeOf(err) != filesystem.CodeNotFound {
				t.Fatalf("purged file: %v", err)
			}
			if ok, err := e.disk.Exists(ctx, q1.Key); err != nil || ok {
				t.Fatalf("purged object still stored: %v, %v", ok, err)
			}
		})
	}
}

// TestRestoreWhereParentIsGone restores folders whose parent was moved,
// renamed, trashed or deleted meanwhile.
func TestRestoreWhereParentIsGone(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t)
	work := e.mkdir(t, folders.RootID, "Work")
	docs := e.mkdir(t, work.ID, "Docs")
	tax := e.mkdir(t, docs.ID, "Tax")
	e.put(t, "a.txt", tax.ID)

	// The parent moved: the folder follows it.
	must(t, e.p.TrashFolder(ctx, e.store, scope, tax.ID))
	archive := e.mkdir(t, folders.RootID, "Archive")
	must(t, e.p.Move(ctx, e.store, scope, docs.ID, archive.ID))
	_, err := e.p.RestoreFolder(ctx, e.store, scope, tax.ID)
	must(t, err)
	wantTree(t, e, "/: /Archive: /Archive/Docs: /Archive/Docs/Tax:a.txt /Work:")

	// The parent renamed, then deleted: its path when it was deleted.
	must(t, e.p.TrashFolder(ctx, e.store, scope, tax.ID))
	must(t, e.p.Rename(ctx, e.store, scope, docs.ID, "Papers"))
	must(t, e.p.Delete(ctx, e.store, scope, docs.ID))
	must(t, e.p.Delete(ctx, e.store, scope, archive.ID))
	wantTree(t, e, "/: /Work:")
	_, err = e.p.RestoreFolder(ctx, e.store, scope, tax.ID)
	must(t, err)
	wantTree(t, e, "/: /Archive: /Archive/Papers: /Archive/Papers/Tax:a.txt /Work:")

	// The parent in the trash: the same path, recreated.
	papers, _ := e.p.Path(ctx, e.store, scope, tax.ID)
	must(t, e.p.TrashFolder(ctx, e.store, scope, tax.ID))
	must(t, e.p.TrashFolder(ctx, e.store, scope, papers[0].ID)) // Archive
	_, err = e.p.RestoreFolder(ctx, e.store, scope, tax.ID)
	must(t, err)
	wantTree(t, e, "/: /Archive: /Archive/Papers: /Archive/Papers/Tax:a.txt /Work:")
	// The parent's own restore then lands beside the recreated one.
	_, err = e.p.RestoreFolder(ctx, e.store, scope, papers[0].ID)
	must(t, err)
	wantTree(t, e, "/: /Archive: /Archive/Papers: /Archive/Papers/Tax:a.txt /Archive (restored): /Archive (restored)/Papers: /Work:")
}

// TestNestedTrash trashes a subfolder, then its parent: each is its own
// item and comes back on its own.
func TestNestedTrash(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t)
	docs := e.mkdir(t, folders.RootID, "Docs")
	tax := e.mkdir(t, docs.ID, "Tax")
	e.put(t, "a.txt", tax.ID)
	e.put(t, "d.txt", docs.ID)
	must(t, e.p.TrashFolder(ctx, e.store, scope, tax.ID))
	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))
	wantTrash(t, e, "dir:Docs,dir:Tax")
	_, err := e.p.RestoreFolder(ctx, e.store, scope, docs.ID)
	must(t, err)
	wantTree(t, e, "/: /Docs:d.txt")
	_, err = e.p.RestoreFolder(ctx, e.store, scope, tax.ID)
	must(t, err)
	wantTree(t, e, "/: /Docs:d.txt /Docs/Tax:a.txt")

	// Purging the parent while the child waits in the trash: the child
	// remembers where it was and comes back there.
	must(t, e.p.TrashFolder(ctx, e.store, scope, tax.ID))
	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))
	must(t, e.p.PurgeFolder(ctx, e.store, scope, docs.ID))
	wantTrash(t, e, "dir:Tax")
	_, err = e.p.RestoreFolder(ctx, e.store, scope, tax.ID)
	must(t, err)
	wantTree(t, e, "/: /Docs: /Docs/Tax:a.txt")
}

// TestPurgeFolderKeepsFilesTrashedAlone: a purge takes the files trashed
// with the folder; a file trashed on its own stays in the trash and goes
// to the root, or back to its path with WithRestorePaths.
func TestPurgeFolderKeepsFilesTrashedAlone(t *testing.T) {
	for _, keep := range []bool{false, true} {
		t.Run(fmt.Sprintf("restore paths %v", keep), func(t *testing.T) {
			ctx := t.Context()
			var opts []folders.Option
			if keep {
				opts = append(opts, folders.WithRestorePaths())
			}
			e := newEnv(t, opts...)
			docs := e.mkdir(t, folders.RootID, "Docs")
			tax := e.mkdir(t, docs.ID, "Tax")
			alone := e.put(t, "alone.txt", tax.ID)
			with := e.put(t, "with.txt", tax.ID)
			must(t, e.store.Trash(ctx, scope, alone.ID))
			must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))
			must(t, e.p.PurgeFolder(ctx, e.store, scope, docs.ID))
			wantTrash(t, e, "alone.txt")
			if _, err := e.store.File(ctx, scope, with.ID); filesystem.CodeOf(err) != filesystem.CodeNotFound {
				t.Fatalf("with.txt: %v", err)
			}
			must(t, e.store.Restore(ctx, scope, alone.ID))
			if keep {
				wantTree(t, e, "/: /Docs: /Docs/Tax:alone.txt")
			} else {
				wantTree(t, e, "/:alone.txt")
			}
		})
	}
}

// TestRestoreDepth refuses a restore whose parent has moved so deep that
// the subtree would pass MaxDepth.
func TestRestoreDepth(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t)
	a := e.mkdir(t, folders.RootID, "a")
	b := e.mkdir(t, a.ID, "b")
	e.mkdir(t, b.ID, "c")
	must(t, e.p.TrashFolder(ctx, e.store, scope, b.ID))
	parent := folders.RootID
	for i := 0; i < folders.MaxDepth-1; i++ {
		parent = e.mkdir(t, parent, fmt.Sprintf("x%d", i)).ID
	}
	must(t, e.p.Move(ctx, e.store, scope, a.ID, parent)) // a is at MaxDepth
	_, err := e.p.RestoreFolder(ctx, e.store, scope, b.ID)
	wantCode(t, err, filesystem.CodeInvalidArgument)
}

// TestRestoreNameKey: with FoldCase, a restored folder whose name clashes
// by case is renamed, and a recreated path reuses the folder of the same
// key.
func TestRestoreNameKey(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t, folders.WithNameKey(folders.FoldCase))
	docs := e.mkdir(t, folders.RootID, "Docs")
	tax := e.mkdir(t, docs.ID, "Tax")
	a := e.put(t, "a.txt", tax.ID)
	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))
	e.mkdir(t, folders.RootID, "DOCS")
	must(t, e.store.Restore(ctx, scope, a.ID)) // into DOCS, a Tax made there
	wantTree(t, e, "/: /DOCS: /DOCS/Tax:a.txt")
	r, err := e.p.RestoreFolder(ctx, e.store, scope, docs.ID)
	if err != nil || r.Name != "Docs (restored)" {
		t.Fatalf("restore = %+v, %v", r, err)
	}
}

// TestRestoredNameFits: a long name that clashes is cut to fit the
// suffix, and numbered names follow.
func TestRestoredNameFits(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t)
	long := strings.Repeat("é", folders.MaxNameChars)
	var ids []string
	for i := 0; i < 3; i++ {
		f := e.mkdir(t, folders.RootID, long)
		must(t, e.p.TrashFolder(ctx, e.store, scope, f.ID))
		ids = append(ids, f.ID)
	}
	e.mkdir(t, folders.RootID, long)
	var got []string
	for _, id := range ids {
		r, err := e.p.RestoreFolder(ctx, e.store, scope, id)
		must(t, err)
		must(t, folders.CheckName(r.Name))
		got = append(got, strings.TrimLeft(r.Name, "é"))
	}
	if strings.Join(got, ",") != " (restored), (restored 2), (restored 3)" {
		t.Fatalf("restored names end %q", got)
	}
}

// TestTrashedFolderHiddenFromShortcutsSharesAndKeepsAccess: folder
// shortcuts to a trashed folder are hidden, its share links stop, a file
// shortcut cannot go into it, and its acl chain is the place it came from.
func TestTrashedFolderHiddenFromShortcutsSharesAndKeepsAccess(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t, folders.WithShortcuts(), folders.WithFolderShortcuts())
	team := e.mkdir(t, folders.RootID, "Team")
	docs := e.mkdir(t, team.ID, "Docs")
	tax := e.mkdir(t, docs.ID, "Tax")
	desk := e.mkdir(t, folders.RootID, "Desk")
	must(t, e.p.AddFolderShortcut(ctx, e.store, scope, docs.ID, desk.ID))
	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))

	if in, err := e.p.FolderShortcutsIn(ctx, e.store, scope, desk.ID); err != nil || len(in) != 0 {
		t.Fatalf("shortcut to a trashed folder listed: %v, %v", in, err)
	}
	_, err := e.p.Collection().Files(ctx, e.store, scope, tax.ID, 10)
	wantCode(t, err, filesystem.CodeNotFound)
	_, err = e.p.Collection().Contains(ctx, e.store, scope, docs.ID, "x")
	wantCode(t, err, filesystem.CodeNotFound)
	wantCode(t, e.p.AddShortcut(ctx, e.store, scope, e.file(t, "f.txt").ID, tax.ID), filesystem.CodeInvalidArgument)
	wantCode(t, e.p.AddFolderShortcut(ctx, e.store, scope, docs.ID, folders.RootID), filesystem.CodeInvalidArgument)
	wantCode(t, e.p.AddFolderShortcut(ctx, e.store, scope, desk.ID, tax.ID), filesystem.CodeInvalidArgument)
	if chain, err := e.p.Ancestors(ctx, e.store, scope, tax.ID); err != nil || strings.Join(chain, ",") != tax.ID+","+docs.ID+","+team.ID {
		t.Fatalf("Ancestors in the trash = %v, %v", chain, err)
	}
	// Its place deleted: the chain ends at the trashed folder.
	must(t, e.p.Delete(ctx, e.store, scope, team.ID))
	if chain, err := e.p.Ancestors(ctx, e.store, scope, tax.ID); err != nil || strings.Join(chain, ",") != tax.ID+","+docs.ID {
		t.Fatalf("Ancestors once the place is gone = %v, %v", chain, err)
	}

	_, err = e.p.RestoreFolder(ctx, e.store, scope, docs.ID)
	must(t, err)
	if in, err := e.p.FolderShortcutsIn(ctx, e.store, scope, desk.ID); err != nil || names(in) != "Docs" {
		t.Fatalf("shortcut after restore: %v, %v", in, err)
	}
	wantTree(t, e, "/:f.txt /Desk: /Team: /Team/Docs: /Team/Docs/Tax:")
}

// TestPurgeFolderRemovesShortcuts: shortcuts in the subtree and folder
// shortcuts to it go with a purge.
func TestPurgeFolderRemovesShortcuts(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t, folders.WithShortcuts(), folders.WithFolderShortcuts())
	docs := e.mkdir(t, folders.RootID, "Docs")
	desk := e.mkdir(t, folders.RootID, "Desk")
	f := e.put(t, "f.txt", desk.ID)
	must(t, e.p.AddShortcut(ctx, e.store, scope, f.ID, docs.ID))
	must(t, e.p.AddFolderShortcut(ctx, e.store, scope, docs.ID, desk.ID))
	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))
	must(t, e.p.PurgeFolder(ctx, e.store, scope, docs.ID))
	if sc, err := e.p.ShortcutsOf(ctx, e.store, scope, f.ID); err != nil || len(sc) != 0 {
		t.Fatalf("file shortcuts left: %v, %v", sc, err)
	}
	if of, err := e.p.FolderShortcutsOf(ctx, e.store, scope, docs.ID); err != nil || len(of) != 0 {
		t.Fatalf("folder shortcuts left: %v, %v", of, err)
	}
	wantTree(t, e, "/: /Desk:f.txt")
}

// TestFolderTrashQuota: a trashed folder's files still count against a
// quota, as trashed files do; a purge releases them.
func TestFolderTrashQuota(t *testing.T) {
	ctx := t.Context()
	db, _ := testdb.OpenFaulty(t)
	disk, _ := filesystem.NewDisk("media", memory.New())
	mgr, _ := filesystem.NewManager(disk)
	q, err := quota.New(func(context.Context, string) (quota.Limit, error) { return quota.Limit{}, nil })
	must(t, err)
	p := folders.New()
	s, err := records.New(db, testdb.Dialect(), mgr, records.WithPlugins(p, q))
	must(t, err)
	_, err = s.Migrate(ctx)
	must(t, err)
	docs, err := p.Create(ctx, s, scope, folders.RootID, "Docs")
	must(t, err)
	for _, name := range []string{"a.bin", "b.bin"} {
		_, err := disk.WriteBytes(ctx, name, []byte("12345"), filesystem.WriteOptions{})
		must(t, err)
		f, err := s.CreateFile(ctx, records.NewFile{Scope: scope, Disk: "media", Key: name})
		must(t, err)
		must(t, p.Put(ctx, s, scope, f.ID, docs.ID))
	}
	usage := func() quota.Usage {
		u, err := q.Usage(ctx, s, scope)
		must(t, err)
		return u
	}
	must(t, p.TrashFolder(ctx, s, scope, docs.ID))
	if u := usage(); u.Bytes != 10 || u.Files != 2 {
		t.Fatalf("usage with the folder in the trash = %+v", u)
	}
	must(t, p.PurgeFolder(ctx, s, scope, docs.ID))
	if u := usage(); u.Bytes != 0 || u.Files != 0 {
		t.Fatalf("usage after the purge = %+v", u)
	}
}

// TestFolderTrashEvents lists the events of a trash, restore and purge.
func TestFolderTrashEvents(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t)
	docs := e.mkdir(t, folders.RootID, "Docs")
	a := e.put(t, "a.txt", docs.ID)
	e.events.log = nil
	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))
	e.mkdir(t, folders.RootID, "Docs")
	e.events.log = nil
	_, err := e.p.RestoreFolder(ctx, e.store, scope, docs.ID)
	must(t, err)
	restore := strings.Join(e.events.log, "\n")
	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))
	e.events.log = nil
	must(t, e.p.PurgeFolder(ctx, e.store, scope, docs.ID))
	purge := strings.Join(e.events.log, "\n")

	if want := "file.restored " + a.ID + "\nfolders.restored " + docs.ID + " parent= name=Docs (restored) from=Docs"; restore != want {
		t.Fatalf("restore events\n%s\nwant\n%s", restore, want)
	}
	if want := "file.purged " + a.ID + "\nfolders.purged " + docs.ID + " name=Docs (restored)"; purge != want {
		t.Fatalf("purge events\n%s\nwant\n%s", purge, want)
	}
}

// TestFolderTrashEventsRollBack: a hook refusing each new event rolls the
// whole change back.
func TestFolderTrashEventsRollBack(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t)
	docs := e.mkdir(t, folders.RootID, "Docs")
	e.put(t, "a.txt", docs.ID)
	for _, c := range []struct {
		kind records.EventKind
		run  func() error
		prep func()
	}{
		{folders.EventTrashed, func() error { return e.p.TrashFolder(ctx, e.store, scope, docs.ID) }, func() {}},
		{folders.EventRestored, func() error { _, err := e.p.RestoreFolder(ctx, e.store, scope, docs.ID); return err },
			func() { must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID)) }},
		{folders.EventPurged, func() error { return e.p.PurgeFolder(ctx, e.store, scope, docs.ID) }, func() {}},
	} {
		c.prep()
		before := e.trashSnapshot(t)
		e.events.refuse = c.kind
		if err := c.run(); err == nil {
			t.Fatalf("%s: a refused event did not fail the change", c.kind)
		}
		e.events.refuse = ""
		if after := e.trashSnapshot(t); after != before {
			t.Fatalf("%s: the change was kept:\n%s\n%s", c.kind, before, after)
		}
	}
}

// trashSnapshot is snapshot plus the trash state: the folders' trash
// columns, the places' trashed_with, the remembered paths and the files'
// trash.
func (e *env) trashSnapshot(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	b.WriteString(e.snapshot(t))
	for _, q := range []string{
		"SELECT " + folders.ColID + ", COALESCE(" + folders.ColTrashedFrom + ", '-'), COALESCE(" + folders.ColTrashedPath + ", '-'), CASE WHEN " + folders.ColTrashedAt + " IS NULL THEN 'live' ELSE 'trash' END FROM " + folders.TableNameFolders + " ORDER BY 1",
		"SELECT " + folders.ColFileID + ", " + folders.ColTrashedWith + ", '', '' FROM " + folders.TableNamePlaces + " ORDER BY 1",
		"SELECT " + folders.ColFileID + ", " + folders.ColPath + ", '', '' FROM " + folders.TableNameTrashPaths + " ORDER BY 1",
		"SELECT id, CASE WHEN deleted_at IS NULL THEN 'live' ELSE 'trash' END, '', '' FROM " + records.TableNameFiles + " ORDER BY 1",
	} {
		rows, err := e.db.Query(q)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var w, x, y, z string
			_ = rows.Scan(&w, &x, &y, &z)
			fmt.Fprintf(&b, "%s,%s,%s,%s;", w, x, y, z)
		}
		_ = rows.Close()
		b.WriteString("|")
	}
	return b.String()
}

// TestFolderTrashFaultSweep fails every database step of each trash
// operation in turn: each run reports the injected error and changes
// nothing, and the run after the last step succeeds.
func TestFolderTrashFaultSweep(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t, folders.WithRestorePaths())
	docs := e.mkdir(t, folders.RootID, "Docs")
	tax := e.mkdir(t, docs.ID, "Tax")
	old := e.mkdir(t, folders.RootID, "Old")
	e.put(t, "a.txt", tax.ID)
	e.put(t, "d.txt", docs.ID)
	alone := e.put(t, "alone.txt", tax.ID)
	gone := e.put(t, "gone.txt", old.ID)
	must(t, e.store.Trash(ctx, scope, alone.ID))
	must(t, e.store.Trash(ctx, scope, gone.ID))

	ops := []struct {
		name string
		run  func() error
	}{
		{"trash", func() error { return e.p.TrashFolder(ctx, e.store, scope, docs.ID) }},
		{"restore a file out of the trashed folder", func() error { return e.store.Restore(ctx, scope, alone.ID) }},
		{"restore", func() error {
			_, err := e.p.RestoreFolder(ctx, e.store, scope, docs.ID)
			return err
		}},
		{"delete with a remembered path", func() error { return e.p.Delete(ctx, e.store, scope, old.ID) }},
		{"restore a file to a remembered path", func() error { return e.store.Restore(ctx, scope, gone.ID) }},
		{"trash again", func() error { return e.p.TrashFolder(ctx, e.store, scope, docs.ID) }},
		{"purge", func() error { return e.p.PurgeFolder(ctx, e.store, scope, docs.ID) }},
	}
	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			for n := 1; ; n++ {
				before := e.trashSnapshot(t)
				e.faults.Arm(n)
				err := op.run()
				e.faults.Arm(0)
				if err == nil {
					if n == 1 {
						t.Fatal("the operation took no database step")
					}
					return
				}
				if !errors.Is(err, testdb.ErrInjected) {
					t.Fatalf("step %d: err = %v, want the injected fault", n, err)
				}
				if after := e.trashSnapshot(t); after != before {
					t.Fatalf("step %d failed but changed the tables:\nbefore %s\nafter  %s", n, before, after)
				}
			}
		})
	}
}

// TestTrashManyFiles trashes and restores a folder with more files and
// subfolders than one IN list holds.
func TestTrashManyFiles(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t)
	docs := e.mkdir(t, folders.RootID, "Docs")
	const n = 1100
	for i := 0; i < n; i++ {
		e.put(t, fmt.Sprintf("f%04d.txt", i), docs.ID)
	}
	for i := 0; i < 600; i++ {
		e.mkdir(t, docs.ID, fmt.Sprintf("d%04d", i))
	}
	start := time.Now()
	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))
	if page, err := e.store.Files(ctx, records.FileQuery{Scope: scope, Limit: records.MaxPageSize}); err != nil || len(page.Files) != 0 {
		t.Fatalf("live files after trash: %d, %v", len(page.Files), err)
	}
	_, err := e.p.RestoreFolder(ctx, e.store, scope, docs.ID)
	must(t, err)
	page, err := e.p.Files(ctx, e.store, docs.ID, records.FileQuery{Scope: scope, Limit: records.MaxPageSize})
	must(t, err)
	kids, err := e.p.Children(ctx, e.store, scope, docs.ID)
	must(t, err)
	if len(page.Files) != records.MaxPageSize || page.NextCursor == "" || len(kids) != 600 {
		t.Fatalf("after restore: %d files (next %q), %d folders", len(page.Files), page.NextCursor, len(kids))
	}
	t.Logf("trash and restore of %d files and 600 folders: %s", n, time.Since(start))
}

// TestTrashedFoldersOrder: the trash lists the most recently trashed
// folder first.
func TestTrashedFoldersOrder(t *testing.T) {
	ctx := t.Context()
	now := time.Date(2026, 10, 3, 12, 0, 0, 0, time.UTC)
	e := newEnv(t, folders.WithClock(func() time.Time { now = now.Add(time.Minute); return now }))
	for _, name := range []string{"one", "two", "three"} {
		must(t, e.p.TrashFolder(ctx, e.store, scope, e.mkdir(t, folders.RootID, name).ID))
	}
	fs, err := e.p.TrashedFolders(ctx, e.store, scope)
	if err != nil || names(fs) != "three/two/one" {
		t.Fatalf("TrashedFolders = %q, %v", names(fs), err)
	}
}

// TestSweepTrash purges the folders trashed before the cutoff, with their
// files and objects, and leaves the newer ones and live folders.
func TestSweepTrash(t *testing.T) {
	ctx := t.Context()
	now := time.Date(2026, 10, 3, 12, 0, 0, 0, time.UTC)
	tick := func() time.Time { now = now.Add(time.Hour); return now }
	e := newEnv(t, folders.WithClock(tick))
	old := e.mkdir(t, folders.RootID, "Old")
	f := e.put(t, "old.txt", old.ID)
	must(t, e.p.TrashFolder(ctx, e.store, scope, old.ID))
	cutoff := tick()
	recent := e.mkdir(t, folders.RootID, "Recent")
	must(t, e.p.TrashFolder(ctx, e.store, scope, recent.ID))
	restored := e.mkdir(t, folders.RootID, "Back")
	must(t, e.p.TrashFolder(ctx, e.store, scope, restored.ID))
	_, err := e.p.RestoreFolder(ctx, e.store, scope, restored.ID)
	must(t, err)

	n, err := e.p.SweepTrash(ctx, e.store, cutoff)
	if err != nil || n != 1 {
		t.Fatalf("SweepTrash = %d, %v", n, err)
	}
	wantTrash(t, e, "dir:Recent")
	wantTree(t, e, "/: /Back:")
	if _, err := e.store.File(ctx, scope, f.ID); filesystem.CodeOf(err) != filesystem.CodeNotFound {
		t.Fatalf("a swept folder's file: %v", err)
	}
	if n, err := e.p.SweepTrash(ctx, e.store, cutoff); err != nil || n != 0 {
		t.Fatalf("second SweepTrash = %d, %v", n, err)
	}
	// After the Store's own sweep took the files one by one, the folder
	// sweep still removes the folder.
	gone := e.mkdir(t, folders.RootID, "Gone")
	e.put(t, "g.txt", gone.ID)
	must(t, e.p.TrashFolder(ctx, e.store, scope, gone.ID))
	later := tick().Add(time.Hour)
	// The Store runs on the real clock, the plugin on the test's.
	if n, err := e.store.SweepTrash(ctx, time.Now().Add(24*time.Hour)); err != nil || n != 1 {
		t.Fatalf("the Store's SweepTrash = %d, %v", n, err)
	}
	wantTrash(t, e, "dir:Gone,dir:Recent")
	if n, err := e.p.SweepTrash(ctx, e.store, later); err != nil || n != 2 {
		t.Fatalf("SweepTrash after the Store's = %d, %v", n, err)
	}
	wantTrash(t, e, "")
}

// TestOrigins: FolderOrigin and FileOrigin name where an item of the trash
// goes back, through trashed folders and deleted ones.
func TestOrigins(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t, folders.WithRestorePaths())
	work := e.mkdir(t, folders.RootID, "Work")
	docs := e.mkdir(t, work.ID, "Docs")
	tax := e.mkdir(t, docs.ID, "Tax")
	a := e.put(t, "a.txt", tax.ID)
	alone := e.put(t, "alone.txt", tax.ID)
	gone := e.mkdir(t, folders.RootID, "Gone")
	g := e.put(t, "g.txt", gone.ID)
	origin := func(names []string, err error) string {
		t.Helper()
		must(t, err)
		return strings.Join(names, "/")
	}
	if got := origin(e.p.FolderOrigin(ctx, e.store, scope, tax.ID)); got != "Work/Docs" {
		t.Fatalf("live folder origin = %q", got)
	}
	if got := origin(e.p.FileOrigin(ctx, e.store, scope, a.ID)); got != "Work/Docs/Tax" {
		t.Fatalf("live file origin = %q", got)
	}
	must(t, e.store.Trash(ctx, scope, alone.ID))
	must(t, e.p.TrashFolder(ctx, e.store, scope, docs.ID))
	for _, c := range []struct{ name, got, want string }{
		{"trashed folder", origin(e.p.FolderOrigin(ctx, e.store, scope, docs.ID)), "Work"},
		{"folder inside it", origin(e.p.FolderOrigin(ctx, e.store, scope, tax.ID)), "Work/Docs"},
		{"file trashed with it", origin(e.p.FileOrigin(ctx, e.store, scope, a.ID)), "Work/Docs/Tax"},
		{"file trashed alone", origin(e.p.FileOrigin(ctx, e.store, scope, alone.ID)), "Work/Docs/Tax"},
	} {
		if c.got != c.want {
			t.Errorf("%s: origin %q, want %q", c.name, c.got, c.want)
		}
	}
	// The place it came from deleted: its path then.
	must(t, e.p.Rename(ctx, e.store, scope, work.ID, "Job"))
	must(t, e.p.Delete(ctx, e.store, scope, work.ID))
	if got := origin(e.p.FolderOrigin(ctx, e.store, scope, docs.ID)); got != "Job" {
		t.Fatalf("origin once its parent is deleted = %q", got)
	}
	if got := origin(e.p.FileOrigin(ctx, e.store, scope, a.ID)); got != "Job/Docs/Tax" {
		t.Fatalf("file origin once the parent is deleted = %q", got)
	}
	// A file whose folder was deleted remembers the path.
	must(t, e.store.Trash(ctx, scope, g.ID))
	must(t, e.p.Delete(ctx, e.store, scope, gone.ID))
	if got := origin(e.p.FileOrigin(ctx, e.store, scope, g.ID)); got != "Gone" {
		t.Fatalf("file origin of a deleted folder = %q", got)
	}
	if got := origin(e.p.FileOrigin(ctx, e.store, scope, e.put(t, "r.txt", folders.RootID).ID)); got != "" {
		t.Fatalf("root file origin = %q", got)
	}
}
