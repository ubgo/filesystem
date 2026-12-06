package sqlblob_test

import (
	"database/sql"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/adapters/sqlblob"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/filesystem/records/recordstest"
	"github.com/ubgo/sqlb"
	"github.com/ubgo/sqlb/contrib/migrate"
	"github.com/ubgo/sqlb/contrib/migrate/migratetest"
)

// releasedTable is the CREATE TABLE IF NOT EXISTS every release before
// auto mode ran in Migrate (and returned from Schema), per engine, for the
// default table: what an existing install holds. Frozen from v0.1.1.
var releasedTable = map[string]string{
	sqlb.DialectSQLite:   `CREATE TABLE IF NOT EXISTS "filesystem_blobs" ("key" TEXT NOT NULL, "data" BLOB NOT NULL, "size" INTEGER NOT NULL, "sha256" TEXT NOT NULL, "content_type" TEXT NOT NULL, "visibility" TEXT NOT NULL, "metadata" TEXT NOT NULL, "cache_control" TEXT NOT NULL, "content_disposition" TEXT NOT NULL, "content_encoding" TEXT NOT NULL, "modified_ns" INTEGER NOT NULL, PRIMARY KEY ("key"))`,
	sqlb.DialectPostgres: `CREATE TABLE IF NOT EXISTS "filesystem_blobs" ("key" TEXT COLLATE "C" NOT NULL, "data" BYTEA NOT NULL, "size" BIGINT NOT NULL, "sha256" TEXT NOT NULL, "content_type" TEXT NOT NULL, "visibility" TEXT NOT NULL, "metadata" TEXT NOT NULL, "cache_control" TEXT NOT NULL, "content_disposition" TEXT NOT NULL, "content_encoding" TEXT NOT NULL, "modified_ns" BIGINT NOT NULL, PRIMARY KEY ("key"))`,
	sqlb.DialectMySQL:    "CREATE TABLE IF NOT EXISTS `filesystem_blobs` (`key` VARBINARY(1024) NOT NULL, `data` LONGBLOB NOT NULL, `size` BIGINT NOT NULL, `sha256` TEXT NOT NULL, `content_type` TEXT NOT NULL, `visibility` TEXT NOT NULL, `metadata` TEXT NOT NULL, `cache_control` TEXT NOT NULL, `content_disposition` TEXT NOT NULL, `content_encoding` TEXT NOT NULL, `modified_ns` BIGINT NOT NULL, PRIMARY KEY (`key`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
}

// released creates the table as a release before auto mode did, named
// table (the default's name replaced), and stores one object in it.
func released(t *testing.T, db *sql.DB, d sqlb.Dialect, table string) {
	t.Helper()
	q := releasedTable[sqlb.DialectName(d)]
	q = strings.Replace(q, sqlblob.DefaultTable, table, 1)
	recordstest.Exec(t, db, q)
	recordstest.Exec(t, db, strings.NewReplacer("{t}", d.QuoteIdent(table), "{k}", d.QuoteIdent("key")).Replace(
		"INSERT INTO {t} ({k}, data, size, sha256, content_type, visibility, metadata, cache_control, content_disposition, content_encoding, modified_ns) VALUES ('old', 'x', 1, '', '', 'private', '{}', '', '', '', 1)"))
}

// stateRows is the number of state rows of owner in the central ledger.
func stateRows(t *testing.T, db *sql.DB, owner string) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM "+migrate.DefaultLedgerTable+" WHERE owner = '"+owner+"' AND kind = 'state'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestAutoMode_TheReleasedTableIsAdopted: a table every release before
// auto mode created with its CREATE TABLE IF NOT EXISTS, holding objects,
// is adopted with no change and one state row, under the default name and
// a configured one; a second start writes nothing and the objects are
// still read.
func TestAutoMode_TheReleasedTableIsAdopted(t *testing.T) {
	for _, table := range []string{sqlblob.DefaultTable, "acme_blobs"} {
		t.Run(table, func(t *testing.T) {
			db, d := recordstest.Open(t)
			released(t, db, d, table)
			drv, err := sqlblob.New(sqlblob.Config{DB: db, Dialect: d, Table: table})
			if err != nil {
				t.Fatal(err)
			}
			res, err := migrate.Auto(t.Context(), db, drv.MigrateConfig(), drv.Contribution())
			if err != nil || len(res.Applied) != 0 {
				t.Fatalf("Auto = %v, %v; want the released table adopted with no change", res.Applied.Text(), err)
			}
			owner := drv.Contribution().Owner
			if want := sqlblob.MigrationOwner + map[bool]string{true: "", false: "@" + table}[table == sqlblob.DefaultTable]; owner != want {
				t.Fatalf("owner = %q, want %q", owner, want)
			}
			if n := stateRows(t, db, owner); n != 1 {
				t.Fatalf("%d state rows, want 1", n)
			}
			if err := drv.Migrate(t.Context()); err != nil {
				t.Fatal(err)
			}
			if n := stateRows(t, db, owner); n != 1 {
				t.Fatalf("a second start wrote a state row (%d)", n)
			}
			if _, err := drv.Stat(t.Context(), "old"); err != nil {
				t.Fatalf("the released table's object: %v", err)
			}
		})
	}
}

// TestAutoMode_Fresh: an empty database gets the table, a second start
// writes nothing, and Schema's statements applied by hand to another empty
// database are adopted with no change.
func TestAutoMode_Fresh(t *testing.T) {
	db, d := recordstest.Open(t)
	drv, err := sqlblob.New(sqlblob.Config{DB: db, Dialect: d})
	if err != nil {
		t.Fatal(err)
	}
	res, err := migrate.Auto(t.Context(), db, drv.MigrateConfig(), drv.Contribution())
	if err != nil || len(res.Applied) != 1 {
		t.Fatalf("first Auto = %v, %v", res.Applied.Text(), err)
	}
	again, err := migrate.Auto(t.Context(), db, drv.MigrateConfig(), drv.Contribution())
	if err != nil || len(again.Applied) != 0 {
		t.Fatalf("second Auto = %v, %v", again.Applied.Text(), err)
	}
	if recordstest.Engine() == sqlb.DialectPostgres {
		// List's order is the key's byte order, which only the "C"
		// collation gives whatever the database's default; auto mode does
		// not judge a collation the definition leaves out, so the table
		// must be made with it.
		var coll sql.NullString
		if err := db.QueryRowContext(t.Context(), "SELECT collation_name FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = $1 AND column_name = 'key'", sqlblob.DefaultTable).Scan(&coll); err != nil || coll.String != "C" {
			t.Fatalf("the key's collation = %q, %v; want C", coll.String, err)
		}
	}
	stmts, err := drv.Schema()
	if err != nil {
		t.Fatal(err)
	}
	byHand, _ := recordstest.Open(t)
	for _, s := range stmts {
		recordstest.Exec(t, byHand, s)
	}
	other, _ := sqlblob.New(sqlblob.Config{DB: byHand, Dialect: d})
	after, err := migrate.Auto(t.Context(), byHand, other.MigrateConfig(), other.Contribution())
	if err != nil || len(after.Applied) != 0 {
		t.Fatalf("Auto after Schema's statements = %v, %v", after.Applied.Text(), err)
	}
}

// TestAutoMode_UpperCaseTableOnPostgres: Postgres keeps a quoted name's
// case, and the contribution is written for the driver's engine alone, so
// a table named "Blobs" is created and, made by a release, adopted.
func TestAutoMode_UpperCaseTableOnPostgres(t *testing.T) {
	if recordstest.Engine() != sqlb.DialectPostgres {
		t.Skip("upper-case names are accepted on Postgres only")
	}
	for _, made := range []bool{false, true} {
		db, d := recordstest.Open(t)
		if made {
			released(t, db, d, "Blobs")
		}
		drv, err := sqlblob.New(sqlblob.Config{DB: db, Dialect: d, Table: "Blobs"})
		if err != nil {
			t.Fatal(err)
		}
		res, err := migrate.Auto(t.Context(), db, drv.MigrateConfig(), drv.Contribution())
		if err != nil || len(res.Applied) != map[bool]int{false: 1, true: 0}[made] {
			t.Fatalf("made by a release %v: Auto = %v, %v", made, res.Applied.Text(), err)
		}
		if _, err := drv.Write(t.Context(), "k", strings.NewReader("x"), filesystem.WriteOptions{}); err != nil {
			t.Fatal(err)
		}
	}
}

// TestAutoMode_TheAppsOneAuto: an application that uses records and an
// sqlblob disk passes both modules' contributions, and records' legacy
// ledgers, in its one Auto call; on a database the last numbered release
// of records and a release of sqlblob made, it adopts everything with no
// change, and a second call writes nothing.
func TestAutoMode_TheAppsOneAuto(t *testing.T) {
	db, d := recordstest.Open(t)
	released(t, db, d, sqlblob.DefaultTable)
	drv, err := sqlblob.New(sqlblob.Config{DB: db, Dialect: d})
	if err != nil {
		t.Fatal(err)
	}
	disk, _ := filesystem.NewDisk("blobs", drv)
	mgr, _ := filesystem.NewManager(disk)
	s, err := records.New(db, d, mgr)
	if err != nil {
		t.Fatal(err)
	}
	recordstest.NumberedRelease(t, db, s, map[string]string{records.MigrationOwner: records.CoreOwner})
	cs, err := s.Contributions()
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := s.LegacyLedgers()
	if err != nil {
		t.Fatal(err)
	}
	cfg := migrate.Config{Dialect: d, Legacy: legacy}
	all := append(slices.Clone(cs), drv.Contribution())
	res, err := migrate.Auto(t.Context(), db, cfg, all...)
	if err != nil || len(res.Applied) != 0 || len(res.Adopted) != 7 {
		t.Fatalf("the app's Auto = %v, %d adopted, %v; want 7 adopted and nothing changed", res.Applied.Text(), len(res.Adopted), err)
	}
	if n := stateRows(t, db, sqlblob.MigrationOwner) + stateRows(t, db, records.MigrationOwner); n != 2 {
		t.Fatalf("%d state rows, want one per owner", n)
	}
	again, err := migrate.Auto(t.Context(), db, cfg, all...)
	if err != nil || len(again.Applied) != 0 || len(again.Adopted) != 0 {
		t.Fatalf("second Auto = %v, %v", again.Applied.Text(), err)
	}
	// Each module's own Migrate on the same ledger finds nothing to do.
	if err := drv.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if res, err := s.Migrate(t.Context()); err != nil || len(res.Applied) != 0 {
		t.Fatalf("records' Migrate after the app's Auto = %v, %v", res.Applied.Text(), err)
	}
}

// TestGenerations: the driver's generation and state checksum on every
// engine, in testdata/generations.txt; a table that changes without a
// raised generation fails here.
func TestGenerations(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:") // never queried: the contribution renders only
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, d := range []sqlb.Dialect{sqlb.SQLiteDialect{}, sqlb.PostgresDialect{}, sqlb.MySQLDialect{}} {
		drv, err := sqlblob.New(sqlblob.Config{DB: db, Dialect: d})
		if err != nil {
			t.Fatal(err)
		}
		migratetest.Generations(t, filepath.Join("testdata", "generations.txt"), d, drv.Contribution())
	}
}

// TestAutoMode_DatabaseErrorIsNotInvalid: a database that cannot be
// reached fails Migrate with the database's error, not a refusal of what
// the driver declared.
func TestAutoMode_DatabaseErrorIsNotInvalid(t *testing.T) {
	db, d := recordstest.Open(t)
	drv, err := sqlblob.New(sqlblob.Config{DB: db, Dialect: d})
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	err = drv.Migrate(t.Context())
	if err == nil || filesystem.CodeOf(err) == filesystem.CodeInvalidArgument || !strings.Contains(err.Error(), "sqlblob: migrate:") {
		t.Fatalf("Migrate on a closed database = %v", err)
	}
}
