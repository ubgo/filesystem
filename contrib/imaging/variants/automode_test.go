package variants_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/contrib/imaging"
	"github.com/ubgo/filesystem/contrib/imaging/variants"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/filesystem/records/recordstest"
	"github.com/ubgo/sqlb"
	"github.com/ubgo/sqlb/contrib/migrate/migratetest"
)

// pluginStore is a Store over db with the plugin installed, in dialect d.
func pluginStore(t *testing.T, db *sql.DB, d sqlb.Dialect, opts ...records.Option) *records.Store {
	t.Helper()
	p, err := variants.New(transforms, imaging.Options{})
	if err != nil {
		t.Fatal(err)
	}
	mgr, _ := filesystem.NewManager()
	s, err := records.New(db, d, mgr, append([]records.Option{records.WithPlugins(p)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestAutoMode_TheReleaseIsAdoptedWithNoChange: a database the last
// numbered release migrated (the core's and the plugin's migrations in
// fs_sqlb_migrations) adopts with no change, every numbered row a baseline
// row, and a second start writes nothing; the same under a table prefix,
// and a fresh database gets the plugin's table.
func TestAutoMode_TheReleaseIsAdoptedWithNoChange(t *testing.T) {
	for _, opts := range [][]records.Option{nil, {records.WithTablePrefix("app_")}} {
		db, d := recordstest.Open(t)
		s := pluginStore(t, db, d, opts...)
		recordstest.NumberedRelease(t, db, s, map[string]string{
			s.OwnerName(records.MigrationOwner):  records.CoreOwner,
			s.OwnerName(variants.MigrationOwner): variants.PluginName,
		})
		res, err := s.Migrate(t.Context())
		if err != nil || len(res.Applied) != 0 || len(res.Adopted) != 9 {
			t.Fatalf("Migrate = %v, %d adopted, %v; want 7 core and 2 plugin rows adopted and nothing changed", res.Applied.Text(), len(res.Adopted), err)
		}
		again, err := s.Migrate(t.Context())
		if err != nil || len(again.Applied) != 0 || len(again.Adopted) != 0 {
			t.Fatalf("second Migrate = %v, %v", again.Applied.Text(), err)
		}
	}
	db, d := recordstest.Open(t)
	res, err := pluginStore(t, db, d).Migrate(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	created := false
	for _, c := range res.Applied {
		created = created || c.Owner == variants.MigrationOwner
	}
	if !created {
		t.Fatalf("a fresh database did not get the plugin's table: %s", res.Applied.Text())
	}
}

// TestGenerations: the plugin's generation and state checksum on every
// engine, in testdata/generations.txt; a declaration that changes without
// a raised generation fails here.
func TestGenerations(t *testing.T) {
	for _, d := range []sqlb.Dialect{sqlb.SQLiteDialect{}, sqlb.PostgresDialect{}, sqlb.MySQLDialect{}} {
		db, err := sql.Open("sqlite", ":memory:") // never queried: the contributions render only
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		cs, err := pluginStore(t, db, d).Contributions()
		if err != nil {
			t.Fatal(err)
		}
		migratetest.Generations(t, filepath.Join("testdata", "generations.txt"), d, cs[1:]...)
	}
}
