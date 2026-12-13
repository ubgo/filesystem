package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/filesystem/records/folders"
)

// trashView lists the trash as a file manager's trash page shows it: each
// trashed folder as one item, then the files trashed on their own (not
// the ones inside a trashed folder, which come back with it).
// ds:def id=trashview-r7c2n5je
func trashView(ctx context.Context, s *records.Store, fp *folders.Plugin) (string, error) {
	dirs, err := fp.TrashedFolders(ctx, s, tenant)
	if err != nil {
		return "", err
	}
	files, err := fp.TrashedFiles(ctx, s, records.FileQuery{Scope: tenant})
	if err != nil {
		return "", err
	}
	var items []string
	for _, d := range dirs {
		items = append(items, d.Name+"/")
	}
	for _, f := range files.Files {
		items = append(items, f.Filename)
	}
	if len(items) == 0 {
		return "empty", nil
	}
	return strings.Join(items, ", "), nil
}

// trashAndRestore takes a folder to the trash with everything in it, lets
// a new folder take its name, and restores it: it comes back with its
// subfolders and files, renamed "Clients (restored)" beside the new one.
// ds:def id=trashandrestore-p3k8w2vd
func trashAndRestore(ctx context.Context, s *records.Store, fp *folders.Plugin, clients folders.Folder) (folders.Folder, error) {
	if err := fp.TrashFolder(ctx, s, tenant, clients.ID); err != nil {
		return folders.Folder{}, err
	}
	if _, err := fp.Create(ctx, s, tenant, clients.ParentID, clients.Name); err != nil {
		return folders.Folder{}, err
	}
	return fp.RestoreFolder(ctx, s, tenant, clients.ID)
}

// restoreIntoDeleted trashes a file, deletes its now-empty folder and
// restores the file: with folders.WithRestorePaths it goes back to the
// same path, the folder recreated; without it, to the root.
// ds:def id=restoreintodeleted-m6t4q9xa
func restoreIntoDeleted(ctx context.Context, s *records.Store, fp *folders.Plugin, folder string, f records.File) ([]folders.Folder, error) {
	if err := s.Trash(ctx, tenant, f.ID); err != nil {
		return nil, err
	}
	if err := fp.Delete(ctx, s, tenant, folder); err != nil {
		return nil, err
	}
	if err := s.Restore(ctx, tenant, f.ID); err != nil {
		return nil, err
	}
	home, err := fp.FolderOf(ctx, s, tenant, f.ID)
	if err != nil {
		return nil, err
	}
	return fp.Path(ctx, s, tenant, home)
}

// folderTrash builds Clients/Acme with two files, trashes and restores
// the folder, purges it, and restores a file whose folder was deleted.
func folderTrash(ctx context.Context, w io.Writer, dir string) error {
	db, err := openSQLite(filepath.Join(dir, "trash.db"))
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	disks, err := newDisks()
	if err != nil {
		return err
	}
	fp := folders.New(folders.WithRestorePaths())
	s, err := newStore(ctx, db, disks, fp)
	if err != nil {
		return err
	}
	clients, err := fp.Create(ctx, s, tenant, folders.RootID, "Clients")
	if err != nil {
		return err
	}
	acme, err := fp.Create(ctx, s, tenant, clients.ID, "Acme")
	if err != nil {
		return err
	}
	for _, name := range []string{"contract.txt", "invoice.txt"} {
		if _, err := uploadInto(ctx, s, fp, acme.ID, name); err != nil {
			return err
		}
	}
	if err := fp.TrashFolder(ctx, s, tenant, clients.ID); err != nil {
		return err
	}
	view, err := trashView(ctx, s, fp)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "trash after trashing Clients:", view)
	if _, err := fp.RestoreFolder(ctx, s, tenant, clients.ID); err != nil {
		return err
	}
	restored, err := trashAndRestore(ctx, s, fp, clients)
	if err != nil {
		return err
	}
	names, _, err := listFolder(ctx, s, fp, acme.ID)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "restored as %q, Acme holds %v\n", restored.Name, names)
	if err := fp.TrashFolder(ctx, s, tenant, restored.ID); err != nil {
		return err
	}
	if err := fp.PurgeFolder(ctx, s, tenant, restored.ID); err != nil {
		return err
	}
	if view, err = trashView(ctx, s, fp); err != nil {
		return err
	}
	fmt.Fprintln(w, "trash after the purge:", view)
	notes, err := fp.Create(ctx, s, tenant, folders.RootID, "Notes")
	if err != nil {
		return err
	}
	f, err := uploadInto(ctx, s, fp, notes.ID, "todo.txt")
	if err != nil {
		return err
	}
	path, err := restoreIntoDeleted(ctx, s, fp, notes.ID, f)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "todo.txt restored into %q, a new folder: %v\n", path[0].Name, path[0].ID != notes.ID)
	return nil
}
