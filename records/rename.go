package records

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/upload"
	"github.com/ubgo/sqlb"
)

// Rename changes the display name of a live file (File.Filename), the
// name a file manager lists and a download offers, and nothing else: the
// key, content type, size, disk and visibility stay, so renaming "a.txt"
// to "a.html" changes neither the type the content is recorded as nor
// how it is served. It is how an application renames a file without
// writing fs_files behind the Store's back, which would skip the event
// and so the audit log, webhooks and search indexes.
//
// filename must be a name an upload would keep as it is (checkFilename):
// 1 to 255 bytes of valid UTF-8, no "/" or "\", no control characters, no
// leading or trailing space, not "." or "..". Any other is
// CodeInvalidArgument, so a name is never cleaned silently into one the
// caller did not ask for. A file of another scope, an unknown one and a
// trashed one are CodeNotFound, as for Replace. IfUnchanged renames only
// while the file's content is the one the caller read.
//
// The row is locked for the change, so two racing renames serialize and
// each event's DetailFrom is the name that rename actually replaced.
// Emits EventFileRenamed inside the transaction, with DetailName (the new
// name) and DetailFrom (the old one); a hook's error rolls the rename
// back. Renaming a file to its current name changes nothing and emits
// nothing. It returns the file as the rename left it.
func (s *Store) Rename(ctx context.Context, scope, id, filename string, opts ...ChangeOption) (File, error) {
	o := changeOptionsOf(opts)
	if err := errors.Join(o.notForPurgeOnly("Rename"), o.notForReplaceOnly("Rename")); err != nil {
		return File{}, err
	}
	if err := checkFilename(filename); err != nil {
		return File{}, err
	}
	var after File
	err := s.Tx(ctx, func(ctx context.Context, _ *sql.Tx) error {
		cur, err := s.lockedFile(ctx, scope, id, lockUpdate)
		if err != nil {
			return err
		}
		if cur.DeletedAt != nil {
			return filesystem.Errorf(filesystem.CodeNotFound, "records: file %q is in the trash", id)
		}
		if err := o.check(cur); err != nil {
			return err
		}
		after = cur
		if cur.Filename == filename {
			return nil
		}
		upd := sqlb.NewUpdate(s.dialect).Table(TableFiles).Set(sqlb.Set(FileFilename, filename)).
			Where(sqlb.Eq(FileScope, scope), sqlb.Eq(FileID, id))
		if _, err := s.Exec(ctx, upd); err != nil {
			return err
		}
		after.Filename = filename
		return s.emit(ctx, Event{Kind: EventFileRenamed, Scope: scope, FileID: id, File: fileRef(after),
			Detail: map[string]string{DetailName: filename, DetailFrom: cur.Filename}})
	})
	if err != nil {
		return File{}, err
	}
	return after, nil
}

// checkFilename refuses a display name that upload.SafeFilename would
// change: one rule for every name a file gets, so a renamed file's name
// is always one an upload could have given it (at most 255 bytes, the
// base name only, no control characters, no surrounding space, not "."
// or ".."). "" is refused too: SafeFilename makes it "file".
func checkFilename(name string) error {
	if upload.SafeFilename(name) != name {
		return filesystem.Errorf(filesystem.CodeInvalidArgument,
			`records: a file name is 1 to 255 bytes of valid UTF-8 with no "/", "\" or control characters, no leading or trailing space, and is not "." or ".."`)
	}
	return nil
}
