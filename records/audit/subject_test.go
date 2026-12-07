package audit_test

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"testing"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/filesystem/records/audit"
	"github.com/ubgo/filesystem/records/internal/testdb"
	"github.com/ubgo/sqlb/contrib/migrate"
)

// notes is a plugin that reports its own changes with Store.Emit, the
// way folders, tags and share do.
type notes struct{}

func (notes) Name() string { return "notes" }

const notePinned records.EventKind = "notes.pinned"

func (n notes) pin(ctx context.Context, s *records.Store, scope, fileID, subject string, detail map[string]string) error {
	return s.Tx(ctx, func(ctx context.Context, _ *sql.Tx) error {
		return s.Emit(ctx, n, records.Event{Kind: notePinned, Scope: scope, FileID: fileID, Subject: subject, Detail: detail})
	})
}

// TestPluginEvents: a plugin's event is logged with its Subject and
// Detail, which read back as written; the Store's own events have
// neither.
func TestPluginEvents(t *testing.T) {
	ctx := audit.WithActor(t.Context(), "user:alice")
	e := newEnvWith(t, 0, []records.Plugin{notes{}})
	f := e.file(ctx, t, scope, "a.png")
	detail := map[string]string{"board": "brd_1", "note": `quotes " and, commas`}
	if err := (notes{}).pin(ctx, e.store, scope, f.ID, "pin_1", detail); err != nil {
		t.Fatal(err)
	}
	if err := (notes{}).pin(ctx, e.store, scope, "", "pin_2", nil); err != nil {
		t.Fatal(err)
	}
	page := e.entries(t, audit.Query{Scope: scope})
	if got := render(page); got != "user:alice notes.pinned; user:alice notes.pinned; user:alice file.created" {
		t.Fatalf("log = %s", got)
	}
	bare, pinned, created := page.Entries[0], page.Entries[1], page.Entries[2]
	if pinned.Subject != "pin_1" || pinned.FileID != f.ID || !maps.Equal(pinned.Detail, detail) {
		t.Fatalf("plugin entry = %+v", pinned)
	}
	if bare.Subject != "pin_2" || bare.FileID != "" || bare.Detail != nil {
		t.Fatalf("plugin entry without detail = %+v", bare)
	}
	if created.Subject != "" || created.Detail != nil {
		t.Fatalf("a Store event gained a subject or detail: %+v", created)
	}
	if got := render(e.entries(t, audit.Query{Scope: scope, FileID: f.ID})); got != "user:alice notes.pinned; user:alice file.created" {
		t.Fatalf("history of the file = %s", got)
	}
}

// TestUpgradeAddsSubjectDetail migrates a log that lacks the subject and
// detail columns and holds entries: auto mode adds both from the
// declaration, the entries read back with neither, and new entries keep
// both. On MySQL detail is NOT NULL with no default (a TEXT column takes no
// literal default), which auto mode refuses to add to a table with rows:
// the start is refused with nothing changed. No release left such a table
// (every release ran migration 0002 with 0001), so this is drift, not an
// upgrade path.
func TestUpgradeAddsSubjectDetail(t *testing.T) {
	ctx := t.Context()
	e := newEnvWith(t, 0, []records.Plugin{notes{}})
	f := e.file(ctx, t, scope, "a.png")
	for _, col := range []string{audit.ColSubject, audit.ColDetail} {
		testdb.Exec(t, e.db, "ALTER TABLE "+audit.TableNameAudit+" DROP COLUMN "+col)
	}
	res, err := e.store.Migrate(ctx)
	if testdb.Engine() == records.EngineMySQL {
		if filesystem.CodeOf(err) != filesystem.CodeInvalidArgument || !errors.Is(err, migrate.ErrRefused) || len(res.Applied) != 0 {
			t.Fatalf("MySQL: upgrade = %v, %v; want the NOT NULL detail column refused with nothing changed", res.Applied.Text(), err)
		}
		return
	}
	if err != nil || len(res.Applied) != 2 {
		t.Fatalf("upgrade = %v, %v", res.Applied.Text(), err)
	}
	if err := (notes{}).pin(ctx, e.store, scope, f.ID, "pin_1", map[string]string{"k": "v"}); err != nil {
		t.Fatal(err)
	}
	page := e.entries(t, audit.Query{Scope: scope})
	if len(page.Entries) != 2 || page.Entries[0].Detail["k"] != "v" || page.Entries[0].Subject != "pin_1" ||
		page.Entries[1].Subject != "" || page.Entries[1].Detail != nil {
		t.Fatalf("after the upgrade: %+v", page.Entries)
	}
}

// TestMalformedDetail: a detail that is not a JSON object (a hand-edited
// row) reads back as nil instead of failing the page.
func TestMalformedDetail(t *testing.T) {
	ctx := t.Context()
	e := newEnvWith(t, 0, []records.Plugin{notes{}})
	if err := (notes{}).pin(ctx, e.store, scope, "", "pin_1", map[string]string{"k": "v"}); err != nil {
		t.Fatal(err)
	}
	testdb.Exec(t, e.db, "UPDATE "+audit.TableNameAudit+" SET "+audit.ColDetail+" = 'not json'")
	page := e.entries(t, audit.Query{Scope: scope})
	if len(page.Entries) != 1 || page.Entries[0].Detail != nil || page.Entries[0].Subject != "pin_1" {
		t.Fatalf("an entry with a malformed detail = %+v", page.Entries)
	}
}
