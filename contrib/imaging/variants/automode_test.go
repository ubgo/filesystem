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
	"github.com/ubgo/sqlb/contrib/migrate"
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

// TestAutoMode_TheReleaseIsAdoptedWithOnlyRenames: a database the last
// numbered release migrated (the core's and the plugin's migrations in
// fs_sqlb_migrations) adopts with no change but the renames to
// the naming convention.s names, every numbered row a baseline row, ends exactly as
// a fresh install, and a second start writes nothing; the same under a
// table prefix, and a fresh database gets the plugin's table.
func TestAutoMode_TheReleaseIsAdoptedWithOnlyRenames(t *testing.T) {
	for _, opts := range [][]records.Option{nil, {records.WithTablePrefix("app_")}} {
		db, d := recordstest.Open(t)
		s := pluginStore(t, db, d, opts...)
		recordstest.NumberedRelease(t, db, s, map[string]string{
			s.OwnerName(records.MigrationOwner):  records.CoreOwner,
			s.OwnerName(variants.MigrationOwner): variants.PluginName,
		})
		res, err := s.Migrate(t.Context())
		if err != nil || len(res.Adopted) != 9 {
			t.Fatalf("Migrate = %v, %d adopted, %v; want 7 core and 2 plugin rows adopted", res.Applied.Text(), len(res.Adopted), err)
		}
		wantOnlyRenames(t, res.Applied)
		fresh, fd := recordstest.Open(t)
		if _, err := pluginStore(t, fresh, fd, opts...).Migrate(t.Context()); err != nil {
			t.Fatal(err)
		}
		if got, want := recordstest.Schema(t, db), recordstest.Schema(t, fresh); got != want {
			t.Fatalf("the adopted database differs from a fresh install:\n%s\nfresh:\n%s", got, want)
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

// wantOnlyRenames fails t for every change of applied but a rename of a
// table or an index to the name the naming convention gives it, and when there is
// none: the one change this release makes to a database an earlier one made.
func wantOnlyRenames(t *testing.T, applied migrate.Changes) {
	t.Helper()
	renamed := 0
	for _, c := range applied {
		switch c.Kind {
		case migrate.ChangeRenameTable, migrate.ChangeRenameIndex:
			renamed++
		default:
			t.Errorf("changed more than names: %s: %s (%s)", c.Owner, c.Object, c.Detail)
		}
	}
	if renamed == 0 {
		t.Error("renamed nothing; a database an earlier release made has the names before the naming convention")
	}
}

// TestUpgrade_NamingConventionRenamesInPlace is the first start of this release on a
// database the release before the naming convention made (testdata/upgrade/v0.1.11,
// written by records/testdata/upgrade/gen with records v0.1.11 and this
// module's release of that day), plain and under the app_ prefix: it
// renames the plugin's and the core's indexes in place and changes nothing
// else, keeps every row, ends exactly as a fresh install, and a second
// start writes nothing.
func TestUpgrade_NamingConventionRenamesInPlace(t *testing.T) {
	for _, config := range []struct{ tag, prefix string }{{"plain", ""}, {"app", "app_"}} {
		t.Run(config.tag, func(t *testing.T) {
			var opts []records.Option
			if config.prefix != "" {
				opts = append(opts, records.WithTablePrefix(config.prefix))
			}
			db, d := recordstest.Open(t)
			recordstest.LoadScript(t, db, filepath.Join("testdata", "upgrade", "v0.1.11", recordstest.Engine()+"-"+config.tag+".sql.gz"))
			filled := recordstest.SeedRows(t, db)
			if len(filled) != 3 {
				t.Fatalf("seeded %v, want the core's two tables and the plugin's", filled)
			}
			s := pluginStore(t, db, d, opts...)
			res, err := s.Migrate(t.Context())
			if err != nil || len(res.Findings) != 0 {
				t.Fatalf("the upgrade = %v, findings %+v", err, res.Findings)
			}
			wantOnlyRenames(t, res.Applied)
			for _, table := range filled {
				if n := recordstest.CountRows(t, db, table); n != 1 {
					t.Errorf("%s holds %d rows after the upgrade, want its 1", table, n)
				}
			}
			if again, err := s.Migrate(t.Context()); err != nil || len(again.Applied) != 0 {
				t.Fatalf("a second start applied\n%s: %v", again.Applied.Text(), err)
			}
			fresh, fd := recordstest.Open(t)
			if _, err := pluginStore(t, fresh, fd, opts...).Migrate(t.Context()); err != nil {
				t.Fatal(err)
			}
			if got, want := recordstest.Schema(t, db), recordstest.Schema(t, fresh); got != want {
				t.Errorf("the upgraded database differs from a fresh install:\n%s\nfresh:\n%s", got, want)
			}
		})
	}
}
