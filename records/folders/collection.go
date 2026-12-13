package folders

import (
	"context"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/records"
)

// KindFolder is the collection kind of a folder, for links that share a
// folder: install it with share.WithCollections(plugin.Collection()). Its
// Ref is the folder's ID.
const KindFolder = "folder"

// Collection returns the folders as a collection links can share, and
// receive files into (share.Collection and share.Receiver, satisfied
// without importing share).
func (p *Plugin) Collection() *Collection { return &Collection{p: p} }

// Collection is the folder collection of a Plugin (see Plugin.Collection).
type Collection struct{ p *Plugin }

// Kind names the folder collection.
func (c *Collection) Kind() string { return KindFolder }

// Files returns up to limit live files directly in folder ref of scope,
// newest first. A shared folder covers its own files, not its
// subfolders'; share each subfolder that should be reachable. The root
// cannot be shared (CodeInvalidArgument): it would expose the scope. A
// folder in the trash is CodeNotFound while it is there, so its links
// stop working until it is restored.
func (c *Collection) Files(ctx context.Context, s *records.Store, scope, ref string, limit int) ([]records.File, error) {
	if ref == RootID {
		return nil, errRootShared()
	}
	if err := c.shown(ctx, s, scope, ref); err != nil {
		return nil, err
	}
	page, err := c.p.Files(ctx, s, ref, records.FileQuery{Scope: scope, Limit: limit})
	return page.Files, err
}

// Contains reports whether the file fileID of scope is directly in folder
// ref; a folder in the trash is CodeNotFound, as in Files.
func (c *Collection) Contains(ctx context.Context, s *records.Store, scope, ref, fileID string) (bool, error) {
	if ref == RootID {
		return false, errRootShared()
	}
	if err := c.shown(ctx, s, scope, ref); err != nil {
		return false, err
	}
	in, err := c.p.FolderOf(ctx, s, scope, fileID)
	return err == nil && in == ref, err
}

// Accept puts a file uploaded through a request link into folder ref.
func (c *Collection) Accept(ctx context.Context, s *records.Store, scope, ref string, f records.File) error {
	if ref == RootID {
		return errRootShared()
	}
	return c.p.Put(ctx, s, scope, f.ID, ref)
}

// shown refuses, as an unknown folder, a folder that is in the trash.
func (c *Collection) shown(ctx context.Context, s *records.Store, scope, ref string) error {
	f, err := c.p.Folder(ctx, s, scope, ref)
	if err == nil && f.TrashedAt != nil {
		return noFolder(ref)
	}
	return err
}

func errRootShared() error {
	return filesystem.Errorf(filesystem.CodeInvalidArgument, "folders: the root cannot be shared")
}

// Ancestors returns folder id of scope and every folder above it, nearest
// first ([] for the root): the chain a permission on a folder is
// inherited through (acl.Hierarchy, with FolderOf). A folder in the trash
// keeps the chain of the place it was trashed from, so whoever could
// reach it there can still see and restore it; the chain ends where that
// place has since been deleted.
func (p *Plugin) Ancestors(ctx context.Context, s *records.Store, scope, id string) ([]string, error) {
	var out []string
	fromTrash := false
	for id != RootID {
		if len(out) == maxWalk {
			return nil, filesystem.Errorf(filesystem.CodeUnknown, "folders: %q is deeper than %d, or in a cycle", id, maxWalk)
		}
		f, err := p.Folder(ctx, s, scope, id)
		if fromTrash && filesystem.CodeOf(err) == filesystem.CodeNotFound {
			break // the place a trashed folder came from, deleted since
		}
		if err != nil {
			return nil, err
		}
		out = append(out, f.ID)
		id, fromTrash = f.ParentID, f.TrashedFrom != nil
		if fromTrash {
			id = *f.TrashedFrom
		}
	}
	return out, nil
}
