// Command records-migrations shows how the records schema is created and
// evolved with github.com/ubgo/sqlb's auto mode: Migrate (brings the
// database to the tables this release declares, once, under a lock), a
// plugin declaring its own table and adding a column in its next release
// (records.Contributor, with a raised generation), an older release on the
// newer database (it starts and changes nothing), the application's one
// migrate.Auto call over every module's contributions, MigrationSQL (the
// tables as one script, for review or an external tool), and the
// per-engine type names (TypesFor).
//
//	go run ./records-migrations        prints the demo
//	go run ./records-migrations sql    prints the SQLite script only
package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/memory"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/sqlb"
	"github.com/ubgo/sqlb/contrib/migrate"
	"github.com/ubgo/sqlb/ddl"
	"github.com/ubgo/sqlb/sqlite"
)

// Decisions of this demo app, not of the library.
const (
	// diskName is the one disk of the demo.
	diskName = "media"
	// lockWait bounds how long Migrate waits for another instance's lock
	// on MySQL and SQLite; Postgres waits without a bound.
	lockWait = 2 * time.Minute
	// TableNameNotes is the demo plugin's own table.
	TableNameNotes = "app_file_notes"
	// ColNoteAuthor is the column the plugin's second release adds.
	ColNoteAuthor = "author"
	// NotesOwner is the plugin's owner in the migration ledger, after its
	// module path.
	NotesOwner = "acme/notes"
)

// The plugin's table and typed columns: the same values its queries use
// declare its table, so a column cannot be created under one name and read
// under another.
var (
	notes      = sqlb.Table{Name: TableNameNotes}
	noteFileID = sqlb.Col[string](notes, "file_id")
	noteBody   = sqlb.Col[string](notes, "body")
	noteAuthor = sqlb.Col[string](notes, ColNoteAuthor)
)

// Notes is a plugin with a table of its own, in two releases: the first
// declares the table, the second adds a column and raises the generation.
type Notes struct {
	// Release is the plugin release the app runs: 1 or 2.
	Release int
}

// Name implements records.Plugin.
func (n Notes) Name() string { return "notes" }

// Contribution implements records.Contributor: the table in the shape this
// release needs, declared from the typed columns and spelled for the
// Store's engine by TypesFor. Release 2 adds author, NOT NULL with a
// default for the rows already there, and raises the generation, so an
// older release that meets the newer database knows it is older.
// ds:def id=notes-contribution-p67p2143
func (n Notes) Contribution(s *records.Store) (records.Contribution, error) {
	t := records.TypesFor(s.Engine())
	cols := []records.ColumnSpec{records.Column(noteFileID, t.Key), records.Column(noteBody, t.Doc)}
	generation := 1
	if n.Release >= 2 {
		cols = append(cols, records.Column(noteAuthor, t.Key).Default(""))
		generation = 2
	}
	return s.Contribute(NotesOwner, generation, nil, records.Table{
		Table:      notes,
		Columns:    cols,
		PrimaryKey: []records.IndexColumn{records.Key(noteFileID)},
	})
}

// openSQLite opens a SQLite database file with one connection (SQLite has
// one writer) and a busy timeout.
func openSQLite(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// newStore builds a Store with the Notes plugin; it does not migrate.
// ds:def id=newstore-2dna975c
func newStore(db *sql.DB, dialect sqlb.Dialect, notes Notes) (*records.Store, error) {
	disk, err := filesystem.NewDisk(diskName, memory.New())
	if err != nil {
		return nil, err
	}
	disks, err := filesystem.NewManager(disk)
	if err != nil {
		return nil, err
	}
	return records.New(db, dialect, disks, records.WithPlugins(notes), records.WithMigrationLockWait(lockWait))
}

// migrateOnStart is what an app that uses records alone runs at every
// start: migrate.Auto over the core's and every plugin's tables. It returns
// what it changed, as "owner: object"; an up-to-date database returns none.
// ds:def id=migrateonstart-cjhttfvq
func migrateOnStart(ctx context.Context, s *records.Store) ([]string, error) {
	res, err := s.Migrate(ctx)
	return applied(res), err
}

// applied names every change of res as "owner: object".
func applied(res migrate.Result) []string {
	out := []string{}
	for _, c := range res.Applied {
		out = append(out, c.Owner+": "+c.Object)
	}
	return out
}

// appTable is a table of the application itself, which it declares beside
// the modules it uses.
var appTable = sqlb.Table{Name: "app_posts"}

// appStart is what an app that migrates its own tables with auto mode runs
// at every start instead: one migrate.Auto call over its own contribution
// and every module's, with the Store's legacy ledgers in Config.Legacy, so
// the whole database is on one ledger.
// ds:def id=appstart-rveiwcfo
func appStart(ctx context.Context, db *sql.DB, s *records.Store) ([]string, error) {
	modules, err := s.Contributions()
	if err != nil {
		return nil, err
	}
	legacy, err := s.LegacyLedgers()
	if err != nil {
		return nil, err
	}
	id := sqlb.Col[string](appTable, "id")
	app := migrate.Contribution{Owner: "acme/app", Generation: 1, Tables: []migrate.Table{
		sqlite.CreateTable(appTable).Columns([]ddl.ColumnSpec{ddl.Column(id).As(ddl.RawType[string]("TEXT"))}).Clause(sqlite.PrimaryKey(id)),
	}}
	cfg := migrate.Config{Dialect: s.Dialect(), Legacy: legacy}
	res, err := migrate.Auto(ctx, db, cfg, append(modules, app)...)
	return applied(res), err
}

// script renders every migration of s as one SQL script, for a review or
// for an external migration tool. It runs no statement.
// ds:def id=script-54jkpwk3
func script(s *records.Store) (string, error) {
	return s.MigrationSQL()
}

// keyTypes prints the type names a plugin's migration gets per engine.
// ds:def id=keytypes-rwytdkrm
func keyTypes(w io.Writer) {
	for _, engine := range []string{records.EngineSQLite, records.EnginePostgres, records.EngineMySQL} {
		t := records.TypesFor(engine)
		fmt.Fprintf(w, "%-8s Key=%s Short=%s Timestamp=%s Doc=%s\n", engine, t.Key, t.Short, t.Timestamp, t.Doc)
	}
}

// run performs every step and prints what it got.
func run(ctx context.Context, w io.Writer, dir string) error {
	db, err := openSQLite(filepath.Join(dir, "records.db"))
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	first, err := newStore(db, sqlb.SQLiteDialect{}, Notes{Release: 1})
	if err != nil {
		return err
	}
	done, err := migrateOnStart(ctx, first)
	fmt.Fprintf(w, "first start applied: %v %v\n", done, err)
	done, err = migrateOnStart(ctx, first)
	fmt.Fprintf(w, "second start applied: %v %v\n", done, err)
	second, err := newStore(db, sqlb.SQLiteDialect{}, Notes{Release: 2})
	if err != nil {
		return err
	}
	done, err = migrateOnStart(ctx, second)
	fmt.Fprintf(w, "plugin release 2 applied: %v %v\n", done, err)
	res, err := first.Migrate(ctx)
	for _, o := range res.Older {
		fmt.Fprintf(w, "plugin release 1 on the newer database: %s generation %d, the database has %d; changed nothing (%v)\n", o.Owner, o.Generation, o.Recorded, err)
	}
	done, err = appStart(ctx, db, second)
	fmt.Fprintf(w, "the app's one Auto applied: %v %v\n", done, err)
	keyTypes(w)
	return nil
}

// printScript writes the SQLite script; sql.Open connects lazily, so no
// database is touched.
func printScript(w io.Writer) error {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	s, err := newStore(db, sqlb.SQLiteDialect{}, Notes{})
	if err != nil {
		return err
	}
	out, err := script(s)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, out)
	return err
}

func main() {
	if err := runMain(); err != nil {
		log.Fatal(err)
	}
}

// runMain is main with its clean-up: it returns an error instead of
// exiting, so every deferred clean-up runs before the process ends.
func runMain() error {
	if len(os.Args) > 1 && os.Args[1] == "sql" {
		return printScript(os.Stdout)
	}
	dir, err := os.MkdirTemp("", "records-migrations")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	return run(context.Background(), os.Stdout, dir)
}
