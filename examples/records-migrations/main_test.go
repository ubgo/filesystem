package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/sqlb"
)

func TestRun(t *testing.T) {
	var out strings.Builder
	if err := run(t.Context(), &out, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`first start applied: [acme/notes: table "app_file_notes" ubgo/filesystem/records: table "fs_attachments" ubgo/filesystem/records: table "fs_files"] <nil>`,
		"second start applied: [] <nil>",
		`plugin release 2 applied: [acme/notes: table "app_file_notes" column "author"] <nil>`,
		"plugin release 1 on the newer database: acme/notes generation 1, the database has 2; changed nothing (<nil>)",
		`the app's one Auto applied: [acme/app: table "app_posts"] <nil>`,
		"mysql    Key=VARCHAR(191)",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestScriptPerEngine(t *testing.T) {
	var out strings.Builder
	if err := printScript(&out); err != nil {
		t.Fatal(err)
	}
	// The script makes every declared table; a later Migrate adopts them.
	if !strings.Contains(out.String(), `CREATE TABLE IF NOT EXISTS "app_file_notes"`) || !strings.Contains(out.String(), `CREATE TABLE IF NOT EXISTS "fs_files"`) {
		t.Fatalf("script:\n%s", out.String())
	}
	db, err := openSQLite(filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, d := range []sqlb.Dialect{sqlb.PostgresDialect{}, sqlb.MySQLDialect{}} {
		s, err := newStore(db, d, Notes{Release: 2})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := script(s); err != nil {
			t.Fatal(err)
		}
	}
}

// TestContributions lists the core's contribution first, then the
// plugin's, and refuses a negative lock wait.
func TestContributions(t *testing.T) {
	db, err := openSQLite(filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	s, err := newStore(db, sqlb.SQLiteDialect{}, Notes{Release: 1})
	if err != nil {
		t.Fatal(err)
	}
	cs, err := s.Contributions()
	if err != nil || len(cs) != 2 || cs[0].Owner != records.MigrationOwner || cs[1].Owner != NotesOwner {
		t.Fatalf("Contributions = %v, %v", cs, err)
	}
	if _, err := records.New(db, sqlb.SQLiteDialect{}, s.Disks(), records.WithMigrationLockWait(-1)); filesystem.CodeOf(err) != filesystem.CodeInvalidArgument {
		t.Fatalf("negative lock wait = %v", err)
	}
}
