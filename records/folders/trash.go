package folders

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/sqlb"
)

// Folder trash. TrashFolder takes a folder to the trash with everything in
// it, as one item; RestoreFolder puts the same tree back; PurgeFolder
// deletes it for good, with its files and their stored bytes.
//
// The state, all in the plugin's tables:
//
//   - Every folder of a trashed subtree has trashed_at set. The folder that
//     was trashed (the top, the item the trash lists) also has
//     trashed_from (its parent then) and trashed_path (that parent's path
//     by name), and its parent_id becomes a marker of its own (trashParent),
//     so it leaves its parent's children and a new folder may take its
//     name there. Its subfolders keep their parent_id: the tree inside is
//     untouched.
//   - Every file that was live in the subtree is trashed with
//     records.Store.Trash, so quota, events and the trash clock treat it as
//     any trashed file, and its place records trashed_with (the top), so
//     RestoreFolder brings back exactly those files. Files trashed on their
//     own before stay separate items in the trash.
//
// The restore rule, for a folder (RestoreFolder) and for a file
// (records.Store.Restore, see OnEvent) alike: it goes back to the folder it
// came from when that folder is live, wherever it has moved since. When
// that folder is in the trash or was deleted, it goes to the same path by
// name: each folder of the path is the live folder of that name under the
// one before (by WithNameKey's key when set), created when there is none.
// A restored folder whose name is taken in its parent is renamed
// "name (restored)", then "name (restored 2)" and so on.

// Event kinds of folder trash.
const (
	// EventTrashed is a folder taken to the trash (TrashFolder): Subject is
	// the folder; Detail has DetailParent (where it was), DetailName and
	// DetailFiles (the files trashed with it).
	EventTrashed records.EventKind = PluginName + ".trashed"
	// EventRestored is a folder brought back (RestoreFolder): Subject is the
	// folder; Detail has DetailParent (where it is now), DetailName (its
	// name now), DetailFiles (the files restored with it) and, when it was
	// restored under another name, DetailFrom (its name in the trash).
	EventRestored records.EventKind = PluginName + ".restored"
	// EventPurged is a trashed folder deleted for good (PurgeFolder):
	// Subject is the folder; Detail has DetailName and DetailFiles (the
	// files purged with it).
	EventPurged records.EventKind = PluginName + ".purged"
)

// RestoredSuffix is added to the name of a folder restored where its name
// is taken: "Reports (restored)", then "Reports (restored 2)".
const RestoredSuffix = " (restored)"

// trashParentPrefix starts the parent_id of a trashed top: no folder has
// such an ID (they start with IDPrefix), so the folder is nobody's child,
// and the marker is the folder's own, so two trashed folders of one name
// never clash in the sibling index.
const trashParentPrefix = "trash:"

func trashParent(id string) string { return trashParentPrefix + id }

// maxWalk caps a walk that may cross trashed folders to the places they
// came from (names, Ancestors): each crossing can add up to MaxDepth
// levels.
const maxWalk = 4 * MaxDepth

// inChunk caps the values of one IN list, well below every engine's limit
// on parameters.
const inChunk = 500

func chunks(ids []string) [][]string {
	var out [][]string
	for len(ids) > inChunk {
		out = append(out, ids[:inChunk])
		ids = ids[inChunk:]
	}
	if len(ids) > 0 {
		out = append(out, ids)
	}
	return out
}

// pathString joins folder names into a remembered path; names cannot
// contain "/" (CheckName), so it splits back unambiguously.
func pathString(names []string) string { return strings.Join(names, "/") }

func splitPath(path string) []string {
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}

// TrashFolder takes folder id of scope to the trash with everything in it:
// its subfolders, and its live files and theirs, trashed with
// records.Store.Trash (each has its file.trashed event, still counts
// against a quota and keeps its object until purged). The folder leaves
// its parent, so a new folder may take its name there. Files of the
// subtree that were already in the trash stay separate items. The trash
// lists the folder as one item (TrashedFolders); RestoreFolder puts it
// back, PurgeFolder deletes it. A folder already in the trash, trashed
// itself or inside a trashed folder, is left alone. Shortcuts to the
// folder or into it (WithShortcuts, WithFolderShortcuts) are kept and
// hidden while it is in the trash.
func (p *Plugin) TrashFolder(ctx context.Context, s *records.Store, scope, id string) error {
	return s.Tx(ctx, func(ctx context.Context, _ *sql.Tx) error {
		if err := lockScope(ctx, s, scope); err != nil {
			return err
		}
		f, err := p.Folder(ctx, s, scope, id)
		if err != nil || f.TrashedAt != nil {
			return err
		}
		from, err := p.names(ctx, s, scope, f.ParentID)
		if err != nil {
			return err
		}
		ids, err := p.subtree(ctx, s, scope, id)
		if err != nil {
			return err
		}
		now := p.clock(s)
		trashed := 0
		for _, c := range chunks(ids) {
			files, err := p.homed(ctx, s, scope, c)
			if err != nil {
				return err
			}
			var live []string
			for _, h := range files {
				if !h.trashed {
					live = append(live, h.file)
				}
			}
			for _, fc := range chunks(live) {
				for _, file := range fc {
					if err := s.Trash(ctx, scope, file); err != nil {
						return err
					}
				}
				upd := sqlb.NewUpdate(s.Dialect()).Table(Places).Set(sqlb.Set(PlaceTrashedWith, id)).
					Where(sqlb.Eq(PlaceScope, scope), sqlb.In(PlaceFileID, fc...))
				if _, err := s.Exec(ctx, upd); err != nil {
					return err
				}
			}
			trashed += len(live)
			upd := sqlb.NewUpdate(s.Dialect()).Table(Folders).Set(sqlb.Set(TrashedAt, &now)).Where(sqlb.Eq(Scope, scope), sqlb.In(ID, c...))
			if _, err := s.Exec(ctx, upd); err != nil {
				return err
			}
		}
		parent, path := f.ParentID, pathString(from)
		upd := sqlb.NewUpdate(s.Dialect()).Table(Folders).
			Set(sqlb.Set(ParentID, trashParent(id)), sqlb.Set(TrashedFrom, &parent), sqlb.Set(TrashedPath, &path)).
			Where(sqlb.Eq(Scope, scope), sqlb.Eq(ID, id))
		if _, err := s.Exec(ctx, upd); err != nil {
			return err
		}
		return s.Emit(ctx, p, records.Event{Kind: EventTrashed, Scope: scope, Subject: id,
			Detail: map[string]string{DetailParent: parent, DetailName: f.Name, DetailFiles: strconv.Itoa(trashed)}})
	})
}

// RestoreFolder takes a folder TrashFolder trashed out of the trash, with
// its subfolders and the files trashed with it, and returns it as it is
// now. It goes back to the parent it was trashed from when that is live,
// wherever it has moved since; otherwise to the same path by name,
// recreating the folders that are gone (the rule in the package's trash
// notes). Where its name is taken it is renamed with RestoredSuffix. A
// live folder is returned unchanged; a folder inside a trashed folder is
// CodeInvalidArgument (restore that one), and so is a restore that would
// nest deeper than MaxDepth. Files the folder held that were trashed on
// their own stay in the trash.
func (p *Plugin) RestoreFolder(ctx context.Context, s *records.Store, scope, id string) (Folder, error) {
	var out Folder
	err := s.Tx(ctx, func(ctx context.Context, _ *sql.Tx) error {
		if err := lockScope(ctx, s, scope); err != nil {
			return err
		}
		f, err := p.Folder(ctx, s, scope, id)
		if err != nil {
			return err
		}
		switch {
		case f.TrashedAt == nil:
			out = f
			return nil
		case f.TrashedFrom == nil:
			return filesystem.Errorf(filesystem.CodeInvalidArgument, "folders: %q is inside a trashed folder; restore that one", f.Name)
		}
		parent, err := p.resolve(ctx, s, scope, *f.TrashedFrom, f.trashedPath)
		if err != nil {
			return err
		}
		path, err := p.Path(ctx, s, scope, parent)
		if err != nil {
			return err
		}
		height, err := p.height(ctx, s, scope, id)
		if err != nil {
			return err
		}
		if len(path)+height > MaxDepth {
			return filesystem.Errorf(filesystem.CodeInvalidArgument, "folders: restoring %q would nest folders deeper than %d", f.Name, MaxDepth)
		}
		name, err := p.freeName(ctx, s, scope, parent, f.Name)
		if err != nil {
			return err
		}
		ids, err := p.subtree(ctx, s, scope, id)
		if err != nil {
			return err
		}
		for _, c := range chunks(ids) {
			upd := sqlb.NewUpdate(s.Dialect()).Table(Folders).Set(sqlb.Set(TrashedAt, nil)).Where(sqlb.Eq(Scope, scope), sqlb.In(ID, c...))
			if _, err := s.Exec(ctx, upd); err != nil {
				return err
			}
		}
		upd := sqlb.NewUpdate(s.Dialect()).Table(Folders).
			Set(sqlb.Set(ParentID, parent), sqlb.Set(Name, name), sqlb.Set(TrashedFrom, nil), sqlb.Set(TrashedPath, nil)).
			Where(sqlb.Eq(Scope, scope), sqlb.Eq(ID, id))
		if _, err := s.Exec(ctx, upd); err != nil {
			return nameTaken(err, name)
		}
		files, err := p.trashedWith(ctx, s, scope, id)
		if err != nil {
			return err
		}
		for _, file := range files {
			if err := s.Restore(ctx, scope, file); err != nil {
				return err
			}
		}
		done := sqlb.NewUpdate(s.Dialect()).Table(Places).Set(sqlb.Set(PlaceTrashedWith, "")).
			Where(sqlb.Eq(PlaceScope, scope), sqlb.Eq(PlaceTrashedWith, id))
		if _, err := s.Exec(ctx, done); err != nil {
			return err
		}
		detail := map[string]string{DetailParent: parent, DetailName: name, DetailFiles: strconv.Itoa(len(files))}
		if name != f.Name {
			detail[DetailFrom] = f.Name
		}
		out = f
		out.ParentID, out.Name, out.TrashedAt, out.TrashedFrom, out.trashedPath = parent, name, nil, nil, nil
		return s.Emit(ctx, p, records.Event{Kind: EventRestored, Scope: scope, Subject: id, Detail: detail})
	})
	if err != nil {
		return Folder{}, err
	}
	return out, nil
}

// PurgeFolder deletes a folder TrashFolder trashed for good: every folder
// of its subtree, and every file trashed with it, purged with
// records.Store.Purge (its object is deleted once the transaction commits;
// a failure there goes to records.WithObjectErrorHandler). Files of the
// subtree trashed on their own stay in the trash, as when Delete deletes
// their folder: they move to the root, or remember the path with
// WithRestorePaths. Shortcuts in the subtree, and folder shortcuts in it
// or to it, go. A folder not in the trash, or inside a trashed folder, is
// CodeInvalidArgument.
func (p *Plugin) PurgeFolder(ctx context.Context, s *records.Store, scope, id string) error {
	_, err := p.purgeFolder(ctx, s, scope, id, nil)
	return err
}

// SweepTrash purges, with PurgeFolder, every folder in any scope that
// TrashFolder trashed before cutoff, and returns how many it purged: the
// folder counterpart of records.Store.SweepTrash, to run on the same
// schedule with the same cutoff. Run it first: each folder then goes with
// its files in one transaction. Run after the Store's sweep it still ends
// the same, the files purged one by one and the folders here. Each folder
// is purged in its own transaction, so call it outside one; one that was
// restored in the meantime is skipped. A folder that cannot be purged
// (a database failure, a plugin refusing a file's purge) does not stop the
// sweep: the returned error joins one error per failed folder, naming it.
// A cancelled ctx stops the sweep.
func (p *Plugin) SweepTrash(ctx context.Context, s *records.Store, cutoff time.Time) (int, error) {
	cutoff = cutoff.UTC()
	type due struct{ scope, id string }
	var d due
	var all []due
	q := sqlb.NewSelect(s.Dialect()).Columns(sqlb.Bind(Scope, &d.scope), sqlb.Bind(ID, &d.id)).From(Folders).
		Where(sqlb.IsNotNull(TrashedFrom), sqlb.Less(TrashedAt, &cutoff)).Order(sqlb.OrderBy(records.ByteOrder(s.Dialect(), ID), sqlb.SortAsc))
	if err := s.Each(ctx, q, func() error { all = append(all, d); return nil }); err != nil {
		return 0, err
	}
	purged := 0
	var errs []error
	for _, f := range all {
		if err := ctx.Err(); err != nil {
			return purged, errors.Join(append(errs, err)...)
		}
		done, err := p.purgeFolder(ctx, s, f.scope, f.id, &cutoff)
		if err != nil {
			errs = append(errs, fmt.Errorf("folders: sweeping folder %q of scope %q: %w", f.id, f.scope, err))
		}
		if done {
			purged++
		}
	}
	return purged, errors.Join(errs...)
}

// purgeFolder is PurgeFolder; with cutoff set (SweepTrash) a folder no
// longer in the trash, or trashed again since cutoff, is skipped, and
// the result says whether it was purged.
func (p *Plugin) purgeFolder(ctx context.Context, s *records.Store, scope, id string, cutoff *time.Time) (bool, error) {
	purgedIt := false
	err := s.Tx(ctx, func(ctx context.Context, _ *sql.Tx) error {
		if err := lockScope(ctx, s, scope); err != nil {
			return err
		}
		f, err := p.Folder(ctx, s, scope, id)
		if cutoff != nil && (filesystem.CodeOf(err) == filesystem.CodeNotFound ||
			err == nil && (f.TrashedFrom == nil || !f.TrashedAt.Before(*cutoff))) {
			return nil // restored, purged or trashed again since the sweep read it
		}
		if err != nil {
			return err
		}
		purgedIt = true
		switch {
		case f.TrashedAt == nil:
			return filesystem.Errorf(filesystem.CodeInvalidArgument, "folders: %q is not in the trash; TrashFolder it first", f.Name)
		case f.TrashedFrom == nil:
			return filesystem.Errorf(filesystem.CodeInvalidArgument, "folders: %q is inside a trashed folder; purge that one", f.Name)
		}
		ids, err := p.subtree(ctx, s, scope, id)
		if err != nil {
			return err
		}
		purged := 0
		for _, c := range chunks(ids) {
			files, err := p.homed(ctx, s, scope, c)
			if err != nil {
				return err
			}
			for _, h := range files {
				if h.trashed && h.with != id {
					continue // trashed on its own: forget below
				}
				if err := s.Purge(ctx, scope, h.file); err != nil {
					return err
				}
				purged++
			}
		}
		if err := p.forget(ctx, s, scope, ids); err != nil {
			return err
		}
		for _, c := range chunks(ids) {
			if err := p.removeShortcuts(ctx, s, scope, sqlb.In(ShortcutFolderID, c...)); err != nil {
				return err
			}
			if err := p.removeFolderShortcuts(ctx, s, scope, sqlb.Or(sqlb.In(FolderShortcutFolderID, c...), sqlb.In(FolderShortcutTargetID, c...))); err != nil {
				return err
			}
			if _, err := s.Exec(ctx, sqlb.NewDelete(s.Dialect()).From(Folders).Where(sqlb.Eq(Scope, scope), sqlb.In(ID, c...))); err != nil {
				return err
			}
		}
		return s.Emit(ctx, p, records.Event{Kind: EventPurged, Scope: scope, Subject: id,
			Detail: map[string]string{DetailName: f.Name, DetailFiles: strconv.Itoa(purged)}})
	})
	return purgedIt && err == nil, err
}

// TrashedFolders returns the folders of scope TrashFolder trashed, the
// items of the trash (not the folders inside them), most recently trashed
// first, then by ID. TrashedFrom is where each goes back.
func (p *Plugin) TrashedFolders(ctx context.Context, s *records.Store, scope string) ([]Folder, error) {
	var f Folder
	var out []Folder
	q := sqlb.NewSelect(s.Dialect()).Columns(bindings(&f)...).From(Folders).
		Where(sqlb.Eq(Scope, scope), sqlb.IsNotNull(TrashedFrom)).
		Order(sqlb.OrderBy(TrashedAt, sqlb.SortDesc), sqlb.OrderBy(records.ByteOrder(s.Dialect(), ID), sqlb.SortAsc))
	if err := s.Each(ctx, q, func() error { out = append(out, f); return nil }); err != nil {
		return nil, err
	}
	return out, nil
}

// TrashedFiles lists the files of fq.Scope in the trash on their own: not
// the ones a trashed folder holds, which come back with it. A trash view
// shows TrashedFolders and TrashedFiles. It has the order and pagination
// of records.Store.Files; fq.Trashed is implied.
func (p *Plugin) TrashedFiles(ctx context.Context, s *records.Store, fq records.FileQuery) (records.FilePage, error) {
	with := sqlb.NewSelect(s.Dialect()).Exprs(PlaceFileID).From(Places).
		Where(sqlb.Eq(PlaceScope, fq.Scope), sqlb.NotEq(PlaceTrashedWith, ""))
	fq.Trashed = true
	fq.Filters = append(fq.Filters[:len(fq.Filters):len(fq.Filters)], sqlb.NotInSubquery(records.FileID, with))
	return s.Files(ctx, fq)
}

// FolderOrigin returns the folder names, from the top level down, of the
// place a folder of scope in the trash goes back into: its parent's path
// when it was trashed itself, the path of the trashed folder it is in
// otherwise, by the restore rule (the parent's path then when that parent
// was deleted since). [] for the top level. For a live folder it is its
// parent's path. A trash page shows it as "was in".
func (p *Plugin) FolderOrigin(ctx context.Context, s *records.Store, scope, id string) ([]string, error) {
	f, err := p.Folder(ctx, s, scope, id)
	if err != nil {
		return nil, err
	}
	if f.TrashedFrom == nil {
		names, err := p.names(ctx, s, scope, id)
		if err != nil || len(names) == 0 {
			return names, err
		}
		return names[:len(names)-1], nil
	}
	if _, err := p.Folder(ctx, s, scope, *f.TrashedFrom); filesystem.CodeOf(err) == filesystem.CodeNotFound {
		return splitPath(deref(f.trashedPath)), nil
	}
	return p.names(ctx, s, scope, *f.TrashedFrom)
}

// FileOrigin returns the folder names, from the top level down, of the
// folder a file of scope is in or, for a file in the trash, goes back to
// by the restore rule: through a folder in the trash to its path, or the
// path remembered when its folder was deleted (WithRestorePaths). [] for
// the root. A trash page shows it as "was in".
func (p *Plugin) FileOrigin(ctx context.Context, s *records.Store, scope, fileID string) ([]string, error) {
	home, err := p.FolderOf(ctx, s, scope, fileID)
	if err != nil {
		return nil, err
	}
	if home != RootID {
		return p.names(ctx, s, scope, home)
	}
	var path string
	q := sqlb.NewSelect(s.Dialect()).Columns(sqlb.Bind(TrashPathNames, &path)).From(TrashPaths).
		Where(sqlb.Eq(TrashPathScope, scope), sqlb.Eq(TrashPathFileID, fileID))
	if err := s.One(ctx, q); err != nil && !errors.Is(err, sqlb.ErrNoRows) {
		return nil, err
	}
	return splitPath(path), nil
}

// OnEvent implements records.EventHooks: a file restored with
// records.Store.Restore (or RestoreMany) whose folder is in the trash, or
// was deleted with WithRestorePaths, goes back to that folder's path, the
// way RestoreFolder places a folder; it is no longer part of the trashed
// folder it went with. On MySQL the scope's lock is taken here, after
// Restore's own reads, so call Restore first in its transaction (as the
// plugin's methods are called).
func (p *Plugin) OnEvent(ctx context.Context, s *records.Store, e records.Event) error {
	if e.Kind != records.EventFileRestored {
		return nil
	}
	if err := lockScope(ctx, s, e.Scope); err != nil {
		return err
	}
	var home, with string
	q := sqlb.NewSelect(s.Dialect()).Columns(sqlb.Bind(PlaceFolderID, &home), sqlb.Bind(PlaceTrashedWith, &with)).
		From(Places).Where(sqlb.Eq(PlaceScope, e.Scope), sqlb.Eq(PlaceFileID, e.FileID))
	switch err := s.One(ctx, q); {
	case errors.Is(err, sqlb.ErrNoRows):
		return p.restoreRemembered(ctx, s, e.Scope, e.FileID)
	case err != nil:
		return err
	}
	if with != "" {
		upd := sqlb.NewUpdate(s.Dialect()).Table(Places).Set(sqlb.Set(PlaceTrashedWith, "")).
			Where(sqlb.Eq(PlaceScope, e.Scope), sqlb.Eq(PlaceFileID, e.FileID))
		if _, err := s.Exec(ctx, upd); err != nil {
			return err
		}
	}
	target, err := p.resolve(ctx, s, e.Scope, home, nil)
	if err != nil || target == home {
		return err
	}
	return p.place(ctx, s, e.Scope, e.FileID, target, home)
}

// restoreRemembered puts a restored file in the root back at the path
// remembered when its folder was deleted (WithRestorePaths), if any.
func (p *Plugin) restoreRemembered(ctx context.Context, s *records.Store, scope, fileID string) error {
	var path string
	q := sqlb.NewSelect(s.Dialect()).Columns(sqlb.Bind(TrashPathNames, &path)).From(TrashPaths).
		Where(sqlb.Eq(TrashPathScope, scope), sqlb.Eq(TrashPathFileID, fileID))
	switch err := s.One(ctx, q); {
	case errors.Is(err, sqlb.ErrNoRows):
		return nil
	case err != nil:
		return err
	}
	target, err := p.ensurePath(ctx, s, scope, splitPath(path))
	if err != nil {
		return err
	}
	if target == RootID {
		_, err := s.Exec(ctx, sqlb.NewDelete(s.Dialect()).From(TrashPaths).Where(sqlb.Eq(TrashPathScope, scope), sqlb.Eq(TrashPathFileID, fileID)))
		return err
	}
	return p.place(ctx, s, scope, fileID, target, RootID)
}

// resolve returns the live folder something that was in folder id goes
// back to: id itself when it is live (or the root); the same path by name
// when it is in the trash; path (a remembered one) when it no longer
// exists, the root when there is none. It runs under the scope's lock and
// may create folders (ensurePath).
func (p *Plugin) resolve(ctx context.Context, s *records.Store, scope, id string, path *string) (string, error) {
	if id == RootID {
		return RootID, nil
	}
	f, err := p.Folder(ctx, s, scope, id)
	switch {
	case filesystem.CodeOf(err) == filesystem.CodeNotFound:
		if path == nil {
			return RootID, nil
		}
		return p.ensurePath(ctx, s, scope, splitPath(*path))
	case err != nil:
		return "", err
	case f.TrashedAt == nil:
		return id, nil
	}
	names, err := p.names(ctx, s, scope, id)
	if err != nil {
		return "", err
	}
	return p.ensurePath(ctx, s, scope, names)
}

// names returns the names of the folders from the top level down to id,
// following a trashed folder to the place it was trashed from, and that
// place's remembered path when it was deleted since. The root's is empty.
func (p *Plugin) names(ctx context.Context, s *records.Store, scope, id string) ([]string, error) {
	var rev []string
	for id != RootID {
		if len(rev) >= maxWalk {
			return nil, filesystem.Errorf(filesystem.CodeUnknown, "folders: %q is deeper than %d, or in a cycle", id, maxWalk)
		}
		f, err := p.Folder(ctx, s, scope, id)
		if err != nil {
			return nil, err
		}
		rev = append(rev, f.Name)
		if f.TrashedFrom == nil {
			id = f.ParentID
			continue
		}
		id = *f.TrashedFrom
		if id == RootID {
			break
		}
		_, err = p.Folder(ctx, s, scope, id)
		if filesystem.CodeOf(err) != filesystem.CodeNotFound {
			if err != nil {
				return nil, err
			}
			continue
		}
		// The place it was trashed from is gone: its path then.
		gone := splitPath(deref(f.trashedPath))
		for i := len(gone) - 1; i >= 0; i-- {
			rev = append(rev, gone[i])
		}
		break
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ensurePath returns the live folder at names from the top level down,
// each the live child of that name under the one before (the same name
// first, then one with the same WithNameKey key), creating each one that
// is missing (with its EventCreated). An empty path is the root.
func (p *Plugin) ensurePath(ctx context.Context, s *records.Store, scope string, names []string) (string, error) {
	parent := RootID
	for _, name := range names {
		kids, err := p.Children(ctx, s, scope, parent)
		if err != nil {
			return "", err
		}
		next := ""
		for _, k := range kids {
			if k.Name == name {
				next = k.ID
				break
			}
		}
		if next == "" && p.nameKey != nil {
			key := p.nameKey(name)
			for _, k := range kids {
				if p.nameKey(k.Name) == key {
					next = k.ID
					break
				}
			}
		}
		if next == "" {
			f, err := p.create(ctx, s, scope, parent, name)
			if err != nil {
				return "", err
			}
			next = f.ID
		}
		parent = next
	}
	return parent, nil
}

// freeName returns name when no child of parent has it (or its
// WithNameKey key), else name with RestoredSuffix, then " (restored 2)"
// and so on, cut to fit MaxNameChars.
func (p *Plugin) freeName(ctx context.Context, s *records.Store, scope, parent, name string) (string, error) {
	kids, err := p.Children(ctx, s, scope, parent)
	if err != nil {
		return "", err
	}
	taken := map[string]bool{}
	for _, k := range kids {
		taken[k.Name] = true
		if p.nameKey != nil {
			taken["\x00"+p.nameKey(k.Name)] = true
		}
	}
	free := func(n string) bool { return !taken[n] && (p.nameKey == nil || !taken["\x00"+p.nameKey(n)]) }
	if free(name) {
		return name, nil
	}
	for i := 1; ; i++ {
		suffix := RestoredSuffix
		if i > 1 {
			suffix = fmt.Sprintf(" (restored %d)", i)
		}
		if c := fitName(name, suffix); free(c) {
			return c, nil
		}
	}
}

// fitName is base with suffix, base cut (and its trailing spaces trimmed)
// so the whole is at most MaxNameChars characters.
func fitName(base, suffix string) string {
	room := MaxNameChars - utf8.RuneCountInString(suffix)
	if utf8.RuneCountInString(base) > room {
		base = string([]rune(base)[:room])
	}
	return strings.TrimRight(base, " ") + suffix
}

// subtree returns id and every folder below it, top down, one level per
// query.
func (p *Plugin) subtree(ctx context.Context, s *records.Store, scope, id string) ([]string, error) {
	all := []string{id}
	level := []string{id}
	for depth := 1; len(level) > 0; depth++ {
		if depth > MaxDepth {
			return nil, filesystem.Errorf(filesystem.CodeUnknown, "folders: the subtree of %q is deeper than %d, or a cycle", id, MaxDepth)
		}
		var next []string
		for _, c := range chunks(level) {
			var child string
			q := sqlb.NewSelect(s.Dialect()).Columns(sqlb.Bind(ID, &child)).From(Folders).
				Where(sqlb.Eq(Scope, scope), sqlb.In(ParentID, c...)).Order(sqlb.OrderBy(records.ByteOrder(s.Dialect(), ID), sqlb.SortAsc))
			if err := s.Each(ctx, q, func() error { next = append(next, child); return nil }); err != nil {
				return nil, err
			}
		}
		all = append(all, next...)
		level = next
	}
	return all, nil
}

// homedFile is a file whose home is in a set of folders.
type homedFile struct {
	file, folder, with string
	trashed            bool
}

// homed returns the files whose home is one of folders (at most inChunk),
// with their trash state.
func (p *Plugin) homed(ctx context.Context, s *records.Store, scope string, folders []string) ([]homedFile, error) {
	var h homedFile
	var deleted *time.Time
	var out []homedFile
	q := sqlb.NewSelect(s.Dialect()).
		Columns(sqlb.Bind(PlaceFileID, &h.file), sqlb.Bind(PlaceFolderID, &h.folder), sqlb.Bind(PlaceTrashedWith, &h.with), sqlb.Bind(records.FileDeletedAt, &deleted)).
		From(Places).
		Join(sqlb.Join{Type: sqlb.JoinInner, Table: records.TableFiles, On: []sqlb.Predicate{sqlb.EqExpr(records.FileID, PlaceFileID), sqlb.EqExpr(records.FileScope, PlaceScope)}}).
		Where(sqlb.Eq(PlaceScope, scope), sqlb.In(PlaceFolderID, folders...)).Order(sqlb.OrderBy(PlaceFileID, sqlb.SortAsc))
	err := s.Each(ctx, q, func() error {
		h.trashed = deleted != nil
		out = append(out, h)
		return nil
	})
	return out, err
}

// trashedWith returns the files TrashFolder of folder id trashed that are
// still waiting for it.
func (p *Plugin) trashedWith(ctx context.Context, s *records.Store, scope, id string) ([]string, error) {
	var file string
	var out []string
	q := sqlb.NewSelect(s.Dialect()).Columns(sqlb.Bind(PlaceFileID, &file)).From(Places).
		Where(sqlb.Eq(PlaceScope, scope), sqlb.Eq(PlaceTrashedWith, id)).Order(sqlb.OrderBy(PlaceFileID, sqlb.SortAsc))
	if err := s.Each(ctx, q, func() error { out = append(out, file); return nil }); err != nil {
		return nil, err
	}
	return out, nil
}

// forget prepares folders (ids) for deletion, before their rows go: the
// trashed files they hold leave them, remembering each folder's path with
// WithRestorePaths (else moving to the root); and a folder trashed from
// one of them remembers that folder's current path, to restore to.
func (p *Plugin) forget(ctx context.Context, s *records.Store, scope string, ids []string) error {
	for _, c := range chunks(ids) {
		if p.restorePaths {
			files, err := p.homed(ctx, s, scope, c)
			if err != nil {
				return err
			}
			paths := map[string]string{}
			for _, h := range files {
				path, ok := paths[h.folder]
				if !ok {
					names, err := p.names(ctx, s, scope, h.folder)
					if err != nil {
						return err
					}
					path = pathString(names)
					paths[h.folder] = path
				}
				del := sqlb.NewDelete(s.Dialect()).From(TrashPaths).Where(sqlb.Eq(TrashPathScope, scope), sqlb.Eq(TrashPathFileID, h.file))
				if _, err := s.Exec(ctx, del); err != nil {
					return err
				}
				ins := sqlb.NewInsert(s.Dialect()).Into(TrashPaths).Row(sqlb.Set(TrashPathFileID, h.file), sqlb.Set(TrashPathScope, scope), sqlb.Set(TrashPathNames, path))
				if _, err := s.Exec(ctx, ins); err != nil {
					return err
				}
			}
		}
		if _, err := s.Exec(ctx, sqlb.NewDelete(s.Dialect()).From(Places).Where(sqlb.Eq(PlaceScope, scope), sqlb.In(PlaceFolderID, c...))); err != nil {
			return err
		}
		froms := make([]*string, len(c))
		for i := range c {
			froms[i] = &c[i]
		}
		var top string
		var from *string
		var tops []string
		var their []string
		q := sqlb.NewSelect(s.Dialect()).Columns(sqlb.Bind(ID, &top), sqlb.Bind(TrashedFrom, &from)).From(Folders).
			Where(sqlb.Eq(Scope, scope), sqlb.In(TrashedFrom, froms...)).Order(sqlb.OrderBy(records.ByteOrder(s.Dialect(), ID), sqlb.SortAsc))
		if err := s.Each(ctx, q, func() error { tops, their = append(tops, top), append(their, deref(from)); return nil }); err != nil {
			return err
		}
		for i, t := range tops {
			names, err := p.names(ctx, s, scope, their[i])
			if err != nil {
				return err
			}
			path := pathString(names)
			upd := sqlb.NewUpdate(s.Dialect()).Table(Folders).Set(sqlb.Set(TrashedPath, &path)).Where(sqlb.Eq(Scope, scope), sqlb.Eq(ID, t))
			if _, err := s.Exec(ctx, upd); err != nil {
				return err
			}
		}
	}
	return nil
}
