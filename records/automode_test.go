package records_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/memory"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/filesystem/records/acl"
	"github.com/ubgo/filesystem/records/folders"
	"github.com/ubgo/filesystem/records/recordstest"
	"github.com/ubgo/sqlb"
	"github.com/ubgo/sqlb/contrib/migrate"
	"github.com/ubgo/sqlb/contrib/migrate/migratetest"
	"github.com/ubgo/sqlb/ddl"
	"github.com/ubgo/sqlb/mysql"
	"github.com/ubgo/sqlb/pg"
	"github.com/ubgo/sqlb/sqlite"
)

// The tests in this file prove the move to sqlb's auto mode. The databases
// the numbered releases left are built from their frozen history
// (records.Contribution.Numbered and the core's), exactly as each release
// ran it: releaseMigrate does what v0.1.3 to v0.1.5's Migrate did (sqlb's
// ledger in fs_sqlb_migrations, owners "records" and each plugin's Name),
// v012Migrate what v0.1.2 and earlier did (fs_migrations, their own
// checksum and CURRENT_TIMESTAMP-style times).

// updateGolden rewrites the install-script golden files from the code:
// go test -run 'TestInstallScriptGolden|TestTablePrefixGolden' -update-install.
var updateGolden = flag.Bool("update-install", false, "rewrite the install script golden files")

// numberedRun is one numbered migration as a release ran it: the owner it
// recorded, under the Store's table names.
type numberedRun struct {
	owner string // the owner the numbered release recorded
	m     records.Migration
}

// objectWord is a word WithTableNames maps in SQL.
var objectWord = regexp.MustCompile(`\b` + records.ObjectPrefix + `[A-Za-z0-9_]*`)

// numberedOf is every numbered migration s's owners ran, in the order the
// numbered releases ran them (the core, then each plugin), under s's table
// names.
func numberedOf(t *testing.T, s *records.Store) []numberedRun {
	t.Helper()
	rename := func(m records.Migration) records.Migration {
		out := records.Migration{Name: m.Name}
		for _, st := range m.Statements {
			out.Statements = append(out.Statements, objectWord.ReplaceAllStringFunc(st, func(w string) string {
				if w == records.ObjectPrefix+"ddl" {
					return w // the MySQL guards' prepared statement
				}
				return s.TableName(w)
			}))
		}
		return out
	}
	var out []numberedRun
	for _, m := range records.CoreNumbered(s.Engine()) {
		out = append(out, numberedRun{records.CoreOwner, rename(m)})
	}
	for _, p := range records.StorePlugins(s) {
		cp, ok := p.(records.Contributor)
		if !ok {
			continue
		}
		c, err := cp.Contribution(s)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range c.Numbered {
			out = append(out, numberedRun{p.Name(), rename(m)})
		}
	}
	return out
}

// releaseMigrate is what records v0.1.3 to v0.1.5's Migrate did for the
// migrations pick selects: sqlb's ledger in fs_sqlb_migrations (under the
// Store's names), each statement in the migration's transaction.
func releaseMigrate(t *testing.T, db *sql.DB, s *records.Store, pick func(numberedRun) bool) []numberedRun {
	t.Helper()
	var lms []migrate.Migration
	var ran []numberedRun
	for _, r := range numberedOf(t, s) {
		if pick != nil && !pick(r) {
			continue
		}
		script := make(ddl.Script, len(r.m.Statements))
		for i, st := range r.m.Statements {
			script[i] = ddl.Statement{SQL: st, Transactional: true}
		}
		lms = append(lms, migrate.Migration{Owner: r.owner, Name: r.m.Name, Script: script})
		ran = append(ran, r)
	}
	lock, err := migrate.NewLock(s.Dialect(), migrate.LockConfig{Kind: migrate.LockNone})
	must(t, err)
	l, err := migrate.NewLedger(s.Dialect(), s.TableName(records.TableNameLedger), lock)
	must(t, err)
	l = l.WithClock(func() time.Time { return releaseTime })
	if _, err := l.ApplyDB(t.Context(), db, lms...); err != nil {
		t.Fatal(err)
	}
	return ran
}

// releaseTime is when releaseMigrate records its migrations.
var releaseTime = time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)

// earlierLedgerDDL is the CREATE TABLE of v0.1.2's ledger, per engine, as
// that release rendered it.
var earlierLedgerDDL = map[string]string{
	records.EngineSQLite:   `CREATE TABLE IF NOT EXISTS "fs_migrations" ("owner" TEXT NOT NULL, "name" TEXT NOT NULL, "checksum" TEXT NOT NULL, "applied_at" TIMESTAMP NOT NULL, PRIMARY KEY ("owner", "name"))`,
	records.EnginePostgres: `CREATE TABLE IF NOT EXISTS "fs_migrations" ("owner" TEXT NOT NULL, "name" TEXT NOT NULL, "checksum" TEXT NOT NULL, "applied_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("owner", "name"))`,
	records.EngineMySQL:    "CREATE TABLE IF NOT EXISTS `fs_migrations` (`owner` VARCHAR(64) NOT NULL, `name` VARCHAR(191) NOT NULL, `checksum` VARCHAR(64) NOT NULL, `applied_at` DATETIME(6) NOT NULL, PRIMARY KEY (`owner`, `name`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
}

// v012Migrate does what records v0.1.2's Migrate did for the migrations
// pick selects: fs_migrations (under the Store's names) and, for each
// migration, its statements and its row with v0.1.2's checksum at the time
// at gives it, in one transaction.
func v012Migrate(t *testing.T, db *sql.DB, s *records.Store, pick func(numberedRun) bool, at func(i int) time.Time) []numberedRun {
	t.Helper()
	ctx := t.Context()
	table := s.TableName(records.TableNameMigrations)
	exec(t, db, strings.ReplaceAll(earlierLedgerDDL[engine()], records.TableNameMigrations, table))
	insert := "INSERT INTO " + table + " (owner, name, checksum, applied_at) VALUES (?, ?, ?, ?)"
	if engine() == records.EnginePostgres {
		insert = "INSERT INTO " + table + " (owner, name, checksum, applied_at) VALUES ($1, $2, $3, $4)"
	}
	var ran []numberedRun
	for _, r := range numberedOf(t, s) {
		if pick != nil && !pick(r) {
			continue
		}
		tx, err := db.BeginTx(ctx, nil)
		must(t, err)
		for _, st := range r.m.Statements {
			if _, err := tx.ExecContext(ctx, st); err != nil {
				t.Fatalf("%s/%s: %s: %v", r.owner, r.m.Name, st, err)
			}
		}
		when := at(len(ran))
		var arg any = when
		if engine() == records.EngineSQLite {
			arg = when.Format("2006-01-02 15:04:05") // CURRENT_TIMESTAMP's text
		}
		if _, err := tx.ExecContext(ctx, insert, r.owner, r.m.Name, r.m.Checksum(), arg); err != nil {
			t.Fatal(err)
		}
		must(t, tx.Commit())
		ran = append(ran, r)
	}
	return ran
}

// autoStore is a Store with every plugin installed over db.
func autoStore(t *testing.T, db *sql.DB, opts ...records.Option) *records.Store {
	t.Helper()
	return autoStoreWith(t, db, allPlugins(t), opts...)
}

func autoStoreWith(t *testing.T, db *sql.DB, plugins []records.Plugin, opts ...records.Option) *records.Store {
	t.Helper()
	mgr, _ := filesystem.NewManager()
	s, err := records.New(db, testDialect(), mgr, append([]records.Option{records.WithPlugins(plugins...)}, opts...)...)
	must(t, err)
	return s
}

// ledgerRow is one row of the central ledger.
type ledgerRow struct {
	kind, checksum, detail string
	at                     time.Time
}

// readCentral reads the central ledger (sqlb_migrations), by
// "owner/name"; nil when it does not exist.
func readCentral(t *testing.T, db *sql.DB) map[string]ledgerRow {
	t.Helper()
	rows, err := db.QueryContext(t.Context(), "SELECT owner, name, kind, checksum, detail, applied_at FROM "+migrate.DefaultLedgerTable)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	out := map[string]ledgerRow{}
	for rows.Next() {
		var owner, name, kind, sum, at string
		var detail sql.NullString
		must(t, rows.Scan(&owner, &name, &kind, &sum, &detail, &at))
		when, err := time.Parse(time.RFC3339Nano, at)
		must(t, err)
		out[owner+"/"+name] = ledgerRow{kind: kind, checksum: sum, detail: detail.String, at: when}
	}
	must(t, rows.Err())
	return out
}

// rowsOf is every row of the central ledger whose kind is kind, as
// "owner/name", sorted.
func rowsOf(rows map[string]ledgerRow, kind string) []string {
	var out []string
	for k, r := range rows {
		if r.kind == kind {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// countRows is the number of rows of table.
func countRows(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	must(t, db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM "+table).Scan(&n))
	return n
}

// isNamingRename reports whether c renames a table or an index to the name
// the naming convention gives it (records.IndexName): the one kind of schema change
// this release's first start makes on a database a numbered release, or an
// auto-mode release before the naming convention, made.
func isNamingRename(c migrate.Change) bool {
	return c.Kind == migrate.ChangeRenameTable || c.Kind == migrate.ChangeRenameIndex
}

// laterAdditions are the objects bundled owners declared after the
// numbered releases and the naming convention (generation 3 on), by the
// tail of their object text so prefixed names match too: a database an
// earlier release made gains them on its next start, and only by adding.
var laterAdditions = []string{
	// folders generation 3: folder trash.
	`fs_folders" column "trashed_at"`,
	`fs_folders" column "trashed_from"`,
	`fs_folders" column "trashed_path"`,
	`fs_folder_files" column "trashed_with"`,
	`fsfolderfile_scope_trashed_with"`,
	`fs_folder_trash_paths"`,
}

// isLaterAddition reports whether c adds one of laterAdditions.
func isLaterAddition(c migrate.Change) bool {
	switch c.Kind {
	case migrate.ChangeCreateTable, migrate.ChangeAddColumn, migrate.ChangeAddIndex:
	default:
		return false
	}
	for _, a := range laterAdditions {
		if strings.HasSuffix(c.Object, a) {
			return true
		}
	}
	return false
}

// wantAdoptedWithOnlyRenames runs Migrate on a database ran left and
// requires what the move promises: every numbered row adopted as a
// baseline row of its owner, no change to any table but renames to the convention's
// names (isNamingRename), the additions of later generations (isLaterAddition)
// and acl's one-time drop of its narrower key under its convention name, one state row per owner, the earlier ledger untouched, a
// second run that writes nothing, and the database exactly as a fresh
// install by fresh (the same plugins and options) makes it.
func wantAdoptedWithOnlyRenames(t *testing.T, db *sql.DB, s *records.Store, ran []numberedRun, earlier string, fresh func(db *sql.DB) *records.Store) {
	t.Helper()
	before := countRows(t, db, earlier)
	res, err := s.Migrate(t.Context())
	if err != nil {
		t.Fatalf("Migrate = %v", err)
	}
	if len(res.Findings) != 0 {
		// A live collation, default or index the declarations do not state
		// is a finding: the declarations must say what every release made.
		t.Fatalf("adoption left findings: %+v", res.Findings)
	}
	recorded, renamed, added := 0, 0, 0 // statements recorded as a numbered migration's work, without running; renames; later additions
	for _, c := range res.Applied {
		switch {
		case isNamingRename(c):
			renamed++
		case isLaterAddition(c):
			added++
		case c.Object == `statement "acl_grants_drop_named_resource_key"`:
			recorded++ // it finds nothing: the narrower key had its earlier name
		case len(c.Script) != 0 || !strings.Contains(c.Detail, "recorded without running"):
			t.Fatalf("adoption changed the schema:\n%s", res.Applied.Text())
		default:
			recorded++
		}
	}
	if renamed == 0 {
		t.Fatal("adoption renamed nothing; a numbered release's tables have the names before the naming convention")
	}
	if len(res.Adopted) != len(ran) {
		t.Fatalf("adopted %d rows, want %d: %+v", len(res.Adopted), len(ran), res.Adopted)
	}
	cs, err := s.Contributions()
	must(t, err)
	owners := map[string]string{records.CoreOwner: s.OwnerName(records.MigrationOwner)}
	for _, p := range records.StorePlugins(s) {
		if cp, ok := p.(records.Contributor); ok {
			c, err := cp.Contribution(s)
			must(t, err)
			owners[p.Name()] = s.OwnerName(c.Owner)
		}
	}
	rows := readCentral(t, db)
	var want []string
	for _, r := range ran {
		want = append(want, owners[r.owner]+"/"+r.m.Name)
	}
	slices.Sort(want)
	if got := rowsOf(rows, "baseline"); !slices.Equal(got, want) {
		t.Fatalf("baseline rows = %v\nwant %v", got, want)
	}
	if got := len(rowsOf(rows, "state")); got != len(cs) {
		t.Fatalf("%d state rows, want one per owner (%d)", got, len(cs))
	}
	if got := len(rows); got != len(ran)+len(cs)+recorded+renamed+added {
		t.Fatalf("%d ledger rows, want %d baseline + %d state + %d statements + %d renames + %d later additions", got, len(ran), len(cs), recorded, renamed, added)
	}
	if after := countRows(t, db, earlier); after != before {
		t.Fatalf("the earlier ledger %s went from %d to %d rows", earlier, before, after)
	}
	again, err := s.Migrate(t.Context())
	if err != nil || len(again.Applied) != 0 || len(again.Adopted) != 0 || len(readCentral(t, db)) != len(rows) {
		t.Fatalf("second Migrate = %v, %+v, %v", again.Applied.Text(), again.Adopted, err)
	}
	cfg, err := s.MigrateConfig()
	must(t, err)
	if err := migrate.Check(t.Context(), db, cfg, cs...); err != nil {
		t.Fatalf("Check after the move = %v", err)
	}
	other := openDB(t)
	if _, err := fresh(other).Migrate(t.Context()); err != nil {
		t.Fatalf("fresh install: %v", err)
	}
	if got, want := recordstest.Schema(t, db), recordstest.Schema(t, other); got != want {
		t.Fatalf("the adopted database differs from a fresh install:\n%s", lineDiff(got, want))
	}
}

// TestAutoMode_TheCurrentReleaseIsAdoptedWithNoChange: a database records
// v0.1.5 migrated, with every plugin, adopts with no change to any table
// and one state row per owner, and a second start writes nothing.
func TestAutoMode_TheCurrentReleaseIsAdoptedWithNoChange(t *testing.T) {
	db := openDB(t)
	s := autoStore(t, db)
	ran := releaseMigrate(t, db, s, func(r numberedRun) bool { return r.m.Name != "0004_grants_level_key" })
	wantAdoptedWithOnlyRenames(t, db, s, ran, s.TableName(records.TableNameLedger), func(db *sql.DB) *records.Store { return autoStore(t, db) })
	rows := readCentral(t, db)
	for k, r := range rows {
		if r.kind == "baseline" && !r.at.Equal(releaseTime) {
			t.Errorf("%s adopted at %v, want the time it ran, %v", k, r.at, releaseTime)
		}
	}
}

// TestAutoMode_LevelsPerSubjectRelease: a database a release migrated
// with acl.WithLevelsPerSubject (0004 ran) adopts with no change; one the
// default plugin migrated gets the wider key and loses the narrower one
// when the option is turned on, every grant kept, and the next start
// writes nothing.
func TestAutoMode_LevelsPerSubjectRelease(t *testing.T) {
	t.Run("released with the option", func(t *testing.T) {
		db := openDB(t)
		s := autoStoreWith(t, db, []records.Plugin{acl.New(acl.WithLevelsPerSubject())})
		ran := releaseMigrate(t, db, s, nil)
		wantAdoptedWithOnlyRenames(t, db, s, ran, s.TableName(records.TableNameLedger), func(db *sql.DB) *records.Store {
			return autoStoreWith(t, db, []records.Plugin{acl.New(acl.WithLevelsPerSubject())})
		})
		// The drop recorded as migration 0004's work, and its convention-name twin,
		// which ran and found nothing.
		if got := rowsOf(readCentral(t, db), "statement"); len(got) != 2 || !strings.HasSuffix(got[0], "/statement/acl_grants_drop_named_resource_key") || !strings.HasSuffix(got[1], "/statement/acl_grants_drop_resource_key") {
			t.Fatalf("statement rows = %v, want the drop recorded as migration 0004's work and its convention-name twin", got)
		}
	})
	t.Run("option turned on later", func(t *testing.T) {
		db := openDB(t)
		old := autoStoreWith(t, db, []records.Plugin{acl.New()})
		releaseMigrate(t, db, old, func(r numberedRun) bool { return r.m.Name != "0004_grants_level_key" })
		exec(t, db, "INSERT INTO fs_acl_grants (id, scope, subject, resource_kind, resource_id, level, created_at, effect) VALUES ('g1', 't', 'u', 'file', 'f1', 'read', "+nowLiteral()+", 'allow')")
		s := autoStoreWith(t, db, []records.Plugin{acl.New(acl.WithLevelsPerSubject())})
		res, err := s.Migrate(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		// Besides the renames to the convention's names: the wider key, and the drop of
		// the narrower one under its earlier name (and under its convention name,
		// which finds nothing).
		var objects []string
		for _, c := range res.Applied {
			if !isNamingRename(c) {
				objects = append(objects, c.Object)
			}
		}
		wider := s.IndexName(acl.TableNameGrants, "FsAclGrant", "scope", "resource_kind", "resource_id", "subject", "level")
		if len(objects) != 3 || !strings.Contains(objects[0], `index "`+wider+`"`) || objects[1] != `statement "acl_grants_drop_resource_key"` || objects[2] != `statement "acl_grants_drop_named_resource_key"` {
			t.Fatalf("applied = %v", objects)
		}
		if idx := indexNames(t, db, "fs_acl_grants"); slices.Contains(idx, "fs_acl_grants_resource") || !slices.Contains(idx, wider) {
			t.Fatalf("indexes after = %v", idx)
		}
		if countRows(t, db, "fs_acl_grants") != 1 {
			t.Fatal("a grant was lost")
		}
		again, err := s.Migrate(t.Context())
		if err != nil || len(again.Applied) != 0 {
			t.Fatalf("second Migrate = %v, %v", again.Applied.Text(), err)
		}
	})
}

// nowLiteral is a timestamp literal every engine takes.
func nowLiteral() string { return "'2026-01-02 03:04:05'" }

// indexNames is every index name of table, by the engine's catalogue.
func indexNames(t *testing.T, db *sql.DB, table string) []string {
	t.Helper()
	var q string
	switch engine() {
	case records.EnginePostgres:
		q = "SELECT indexname FROM pg_indexes WHERE schemaname = current_schema() AND tablename = '" + table + "'"
	case records.EngineMySQL:
		q = "SELECT DISTINCT index_name FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = '" + table + "'"
	default:
		q = "SELECT name FROM sqlite_master WHERE type = 'index' AND tbl_name = '" + table + "'"
	}
	rows, err := db.QueryContext(t.Context(), q)
	must(t, err)
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var n string
		must(t, rows.Scan(&n))
		out = append(out, n)
	}
	return out
}

// TestAutoMode_V012IsAdoptedWithNoChange: a database records v0.1.2
// migrated (its ledger fs_migrations, with its own checksum) adopts with
// no change, each row at the time it ran, and a second start writes
// nothing.
func TestAutoMode_V012IsAdoptedWithNoChange(t *testing.T) {
	db := openDB(t)
	s := autoStore(t, db)
	at := func(i int) time.Time { return time.Date(2025, 3, 4, 5, 6, i, 0, time.UTC) }
	ran := v012Migrate(t, db, s, func(r numberedRun) bool { return r.m.Name != "0004_grants_level_key" }, at)
	wantAdoptedWithOnlyRenames(t, db, s, ran, s.TableName(records.TableNameMigrations), func(db *sql.DB) *records.Store { return autoStore(t, db) })
	rows := readCentral(t, db)
	for i, r := range ran {
		row := rows[s.OwnerName(baseOwnerOf(r.owner))+"/"+r.m.Name]
		if !row.at.Equal(at(i)) {
			t.Errorf("%s/%s adopted at %v, want %v", r.owner, r.m.Name, row.at, at(i))
		}
	}
}

// baseOwnerOf is the base owner of the owner a numbered release recorded.
func baseOwnerOf(legacy string) string {
	if legacy == records.CoreOwner {
		return records.MigrationOwner
	}
	return records.PluginOwner(legacy)
}

// TestAutoMode_BothEarlierLedgers: a database v0.1.2 migrated and v0.1.3
// carried over holds every row in both earlier ledgers; each is adopted
// once, with no change.
func TestAutoMode_BothEarlierLedgers(t *testing.T) {
	db := openDB(t)
	s := autoStore(t, db)
	notLevelKey := func(r numberedRun) bool { return r.m.Name != "0004_grants_level_key" }
	ran := v012Migrate(t, db, s, notLevelKey, func(int) time.Time { return releaseTime })
	carryOver(t, db, s, ran)
	wantAdoptedWithOnlyRenames(t, db, s, ran, s.TableName(records.TableNameMigrations), func(db *sql.DB) *records.Store { return autoStore(t, db) })
	if n := countRows(t, db, s.TableName(records.TableNameLedger)); n != len(ran) {
		t.Fatalf("the carried-over ledger holds %d rows, want %d", n, len(ran))
	}
}

// carryOver is what v0.1.3's first Migrate did on a database v0.1.2
// migrated: every row of fs_migrations recorded in fs_sqlb_migrations at
// the time it ran, through sqlb's ledger, without running anything.
func carryOver(t *testing.T, db *sql.DB, s *records.Store, ran []numberedRun) {
	t.Helper()
	var lms []migrate.Migration
	for _, r := range ran {
		script := make(ddl.Script, len(r.m.Statements))
		for i, st := range r.m.Statements {
			script[i] = ddl.Statement{SQL: st, Transactional: true}
		}
		lms = append(lms, migrate.Migration{Owner: r.owner, Name: r.m.Name, Script: script})
	}
	lock, err := migrate.NewLock(s.Dialect(), migrate.LockConfig{Kind: migrate.LockNone})
	must(t, err)
	l, err := migrate.NewLedger(s.Dialect(), s.TableName(records.TableNameLedger), lock)
	must(t, err)
	if _, err := l.AdoptDB(t.Context(), db, func(migrate.Migration) (time.Time, bool) { return releaseTime, true }, lms...); err != nil {
		t.Fatal(err)
	}
}

// TestAutoMode_HalfMigratedRelease: a database whose numbered release
// stopped part-way (the core and some plugins) adopts what ran and
// creates the rest from the declarations.
func TestAutoMode_HalfMigratedRelease(t *testing.T) {
	db := openDB(t)
	s := autoStore(t, db)
	ran := releaseMigrate(t, db, s, func(r numberedRun) bool { return r.owner == records.CoreOwner || r.owner == "tags" })
	res, err := s.Migrate(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Adopted) != len(ran) || len(res.Applied) == 0 {
		t.Fatalf("adopted %d (want %d), applied %d", len(res.Adopted), len(ran), len(res.Applied))
	}
	for _, c := range res.Applied {
		if (strings.HasPrefix(c.Owner, records.MigrationOwner+"/tags") || c.Owner == records.MigrationOwner) && !isNamingRename(c) {
			t.Errorf("changed an owner the release migrated beyond the convention's names: %s %s", c.Owner, c.Object)
		}
	}
	again, err := s.Migrate(t.Context())
	if err != nil || len(again.Applied) != 0 {
		t.Fatalf("second Migrate = %v, %v", again.Applied.Text(), err)
	}
}

// TestAutoMode_Fresh: an empty database gets every table, a second start
// writes nothing, and the install script applied by hand to another empty
// database adopts with no change.
func TestAutoMode_Fresh(t *testing.T) {
	db := openDB(t)
	s := autoStore(t, db)
	res, err := s.Migrate(t.Context())
	if err != nil || len(res.Applied) == 0 || len(res.Adopted) != 0 {
		t.Fatalf("first Migrate = %d applied, %v", len(res.Applied), err)
	}
	again, err := s.Migrate(t.Context())
	if err != nil || len(again.Applied) != 0 {
		t.Fatalf("second Migrate = %v, %v", again.Applied.Text(), err)
	}
	script, err := s.MigrationSQL()
	must(t, err)
	byHand := openDB(t)
	conn, err := byHand.Conn(t.Context())
	must(t, err)
	for _, st := range strings.Split(script, ";\n") {
		if st = strings.TrimSpace(st); st != "" {
			if _, err := conn.ExecContext(t.Context(), st); err != nil {
				t.Fatalf("%s: %v", st, err)
			}
		}
	}
	_ = conn.Close()
	after, err := autoStore(t, byHand).Migrate(t.Context())
	if err != nil || len(after.Applied) != 0 {
		t.Fatalf("Migrate after the install script = %v, %v", after.Applied.Text(), err)
	}
}

// TestAutoMode_Prefixed: under WithTablePrefix the numbered release's
// prefixed tables and ledgers adopt with no change under owners ending in
// "@app_fs_files", beside a default Store in the same database, each
// fresh and adopted.
func TestAutoMode_Prefixed(t *testing.T) {
	db := openDB(t)
	s := autoStore(t, db, records.WithTablePrefix(testPrefix))
	if got := s.OwnerName(records.MigrationOwner); got != "ubgo/filesystem/records@app_fs_files" {
		t.Fatalf("owner = %q", got)
	}
	ran := releaseMigrate(t, db, s, func(r numberedRun) bool { return r.m.Name != "0004_grants_level_key" })
	wantAdoptedWithOnlyRenames(t, db, s, ran, s.TableName(records.TableNameLedger), func(db *sql.DB) *records.Store {
		return autoStore(t, db, records.WithTablePrefix(testPrefix))
	})
	plain := autoStore(t, db)
	res, err := plain.Migrate(t.Context())
	if err != nil || len(res.Applied) == 0 {
		t.Fatalf("a default Store beside it = %d applied, %v", len(res.Applied), err)
	}
	for _, c := range res.Applied {
		if strings.Contains(c.Owner, "@") {
			t.Fatalf("the default Store changed %s", c.Owner)
		}
	}
	if again, err := s.Migrate(t.Context()); err != nil || len(again.Applied) != 0 {
		t.Fatalf("the prefixed Store after the default one = %v, %v", again.Applied.Text(), err)
	}
}

// TestAutoMode_TheAppsOneAuto: an application that migrates its own
// tables with auto mode passes the Store's contributions and legacy
// ledgers in its one Auto call, with its own config; a database a release
// migrated adopts with no change there too.
func TestAutoMode_TheAppsOneAuto(t *testing.T) {
	db := openDB(t)
	s := autoStore(t, db)
	ran := releaseMigrate(t, db, s, func(r numberedRun) bool { return r.m.Name != "0004_grants_level_key" })
	cs, err := s.Contributions()
	must(t, err)
	legacy, err := s.LegacyLedgers()
	must(t, err)
	app := appContribution(t)
	cfg := migrate.Config{Dialect: testDialect(), Legacy: legacy}
	res, err := migrate.Auto(t.Context(), db, cfg, append(cs, app)...)
	if err != nil {
		t.Fatal(err)
	}
	var changed migrate.Changes // besides the renames to the convention's names
	for _, c := range res.Applied {
		if !isNamingRename(c) && !isLaterAddition(c) {
			changed = append(changed, c)
		}
	}
	if len(res.Adopted) != len(ran) || len(changed) != 1 || changed[0].Owner != app.Owner {
		t.Fatalf("adopted %d (want %d), applied %s", len(res.Adopted), len(ran), res.Applied.Text())
	}
	again, err := migrate.Auto(t.Context(), db, cfg, append(cs, app)...)
	if err != nil || len(again.Applied) != 0 {
		t.Fatalf("second Auto = %v, %v", again.Applied.Text(), err)
	}
	// The Store's own Migrate on the same ledger finds nothing to do.
	if mine, err := s.Migrate(t.Context()); err != nil || len(mine.Applied) != 0 {
		t.Fatalf("Store.Migrate after the app's Auto = %v, %v", mine.Applied.Text(), err)
	}
}

// appContribution is an application's own table.
func appContribution(t *testing.T) migrate.Contribution {
	t.Helper()
	tbl := sqlb.Table{Name: "acme_notes"}
	id := sqlb.Col[int64](tbl, "id")
	var ct migrate.Table
	switch engine() {
	case records.EnginePostgres:
		ct = pgTable(tbl, id)
	case records.EngineMySQL:
		ct = mysqlTable(tbl, id)
	default:
		ct = sqliteTable(tbl, id)
	}
	return migrate.Contribution{Owner: "acme/notes", Generation: 1, Tables: []migrate.Table{ct}}
}

// TestAutoMode_ChangedNumberedMigrationRefused: an earlier ledger's row
// whose checksum is not its frozen migration's refuses the start with
// CodeInvalidArgument and nothing adopted or changed.
func TestAutoMode_ChangedNumberedMigrationRefused(t *testing.T) {
	for _, ledger := range []string{records.TableNameLedger, records.TableNameMigrations} {
		t.Run(ledger, func(t *testing.T) {
			db := openDB(t)
			s := autoStore(t, db)
			if ledger == records.TableNameLedger {
				releaseMigrate(t, db, s, nil)
			} else {
				v012Migrate(t, db, s, nil, func(int) time.Time { return releaseTime })
			}
			exec(t, db, "UPDATE "+ledger+" SET checksum = 'edited' WHERE name = '0003_files_status'")
			_, err := s.Migrate(t.Context())
			wantCode(t, err, filesystem.CodeInvalidArgument)
			if rows := readCentral(t, db); len(rowsOf(rows, "baseline")) != 0 {
				t.Fatalf("adopted %v from a refused ledger", rowsOf(rows, "baseline"))
			}
		})
	}
}

// TestAutoMode_UnknownNumberedMigration: a row of an earlier ledger that
// no numbered release of this code wrote (a newer numbered release's) is
// reported as newer: the start refuses with CodeInvalidArgument naming it.
func TestAutoMode_UnknownNumberedMigration(t *testing.T) {
	db := openDB(t)
	s := autoStore(t, db)
	releaseMigrate(t, db, s, nil)
	exec(t, db, "INSERT INTO "+records.TableNameLedger+" (owner, name, checksum, applied_at) VALUES ('records', '0008_from_the_future', 'x', '2026-12-01T00:00:00Z')")
	_, err := s.Migrate(t.Context())
	wantCode(t, err, filesystem.CodeInvalidArgument)
	if err == nil || !strings.Contains(err.Error(), "0008_from_the_future") {
		t.Fatalf("Migrate = %v, want the unknown migration named", err)
	}
}

// TestAutoMode_Concurrent: several instances starting together on one
// database a release migrated all succeed, adopt once and change nothing;
// on a fresh database they create each table once.
func TestAutoMode_Concurrent(t *testing.T) {
	for _, released := range []bool{true, false} {
		t.Run(strconv.FormatBool(released), func(t *testing.T) {
			db := openDB(t)
			if released {
				releaseMigrate(t, db, autoStore(t, db), func(r numberedRun) bool { return r.m.Name != "0004_grants_level_key" })
			}
			const instances = 4
			var wg sync.WaitGroup
			results := make([]migrate.Result, instances)
			errs := make([]error, instances)
			for i := range instances {
				wg.Add(1)
				go func() {
					defer wg.Done()
					results[i], errs[i] = autoStore(t, db).Migrate(context.Background())
				}()
			}
			wg.Wait()
			adopted, applied := 0, map[string]int{}
			for i := range instances {
				if errs[i] != nil {
					t.Fatalf("instance %d: %v", i, errs[i])
				}
				adopted += len(results[i].Adopted)
				for _, c := range results[i].Applied {
					applied[c.Owner+" "+c.Object]++
					if released && !isNamingRename(c) && !isLaterAddition(c) {
						t.Errorf("released: instance %d changed %s %s beyond the convention's names", i, c.Owner, c.Object)
					}
				}
			}
			for k, n := range applied {
				if n != 1 {
					t.Errorf("%s applied %d times", k, n)
				}
			}
			if released && (len(applied) == 0 || adopted != len(numberedOf(t, autoStore(t, db)))-1) {
				t.Fatalf("released: applied %v, adopted %d", applied, adopted)
			}
		})
	}
}

// TestSQLiteTwoProcessesOnAFreshFile: two processes (two *sql.DB on one
// file) migrating a fresh SQLite file at the same moment both succeed and
// create each table once. FILESYSTEM_RECORDS_RACE_ROUNDS sets the number
// of rounds (20 by default).
func TestSQLiteTwoProcessesOnAFreshFile(t *testing.T) {
	twoProcessesOnFreshFiles(t, "?_pragma=busy_timeout(5000)")
}

// TestSQLiteTwoProcessesOnAFreshWALFile: the same with journal_mode(WAL)
// in the DSN, as the guides open SQLite.
func TestSQLiteTwoProcessesOnAFreshWALFile(t *testing.T) {
	twoProcessesOnFreshFiles(t, "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
}

// twoProcessesOnFreshFiles runs two processes' Migrate at once on a fresh
// file opened with pragmas, for FILESYSTEM_RECORDS_RACE_ROUNDS rounds, and
// requires every call to succeed and each change to be applied once.
func twoProcessesOnFreshFiles(t *testing.T, pragmas string) {
	onlySQLite(t)
	rounds := 20
	if v := os.Getenv("FILESYSTEM_RECORDS_RACE_ROUNDS"); v != "" {
		n, err := strconv.Atoi(v)
		must(t, err)
		rounds = n
	}
	var want int
	for round := range rounds {
		dsn := "file:" + filepath.Join(t.TempDir(), "race.db") + pragmas
		var wg sync.WaitGroup
		results := make([]migrate.Result, 2)
		errs := make([]error, 2)
		for i := range 2 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				db, err := sql.Open("sqlite", dsn)
				if err != nil {
					errs[i] = err
					return
				}
				defer func() { _ = db.Close() }()
				d, _ := filesystem.NewDisk("media", memory.New())
				mgr, _ := filesystem.NewManager(d)
				s, err := records.New(db, testDialect(), mgr, records.WithPlugins(allPlugins(t)...))
				if err != nil {
					errs[i] = err
					return
				}
				results[i], errs[i] = s.Migrate(context.Background())
			}()
		}
		wg.Wait()
		if errs[0] != nil || errs[1] != nil {
			t.Fatalf("round %d: Migrate = %v / %v", round, errs[0], errs[1])
		}
		got := len(results[0].Applied) + len(results[1].Applied)
		if round == 0 {
			want = got
		}
		if got != want || got == 0 {
			t.Fatalf("round %d: %d changes applied in all, want %d (each once)", round, got, want)
		}
	}
	t.Logf("%d rounds, two processes on a fresh file: every Migrate succeeded", rounds)
}

// TestSQLiteLockWait: on SQLite, a migration lock another process holds is
// waited for at most WithMigrationLockWait, then CodeUnavailable.
func TestSQLiteLockWait(t *testing.T) {
	onlySQLite(t)
	db := openDB(t)
	lockTable := migrate.DefaultLedgerTable + "_lock"
	exec(t, db, "CREATE TABLE "+lockTable+" (id INTEGER NOT NULL PRIMARY KEY, holder TEXT NOT NULL, taken_at BIGINT NOT NULL)")
	exec(t, db, "INSERT INTO "+lockTable+" (id, holder, taken_at) VALUES (1, 'other', "+strconv.FormatInt(time.Now().UnixNano(), 10)+")")
	s := autoStore(t, db, records.WithMigrationLockWait(300*time.Millisecond))
	start := time.Now()
	_, err := s.Migrate(t.Context())
	wantCode(t, err, filesystem.CodeUnavailable)
	if waited := time.Since(start); waited < 300*time.Millisecond || waited > 5*time.Second {
		t.Fatalf("waited %v for a lock bounded at 300ms", waited)
	}
	// A zero wait tries the lock once.
	start = time.Now()
	_, err = autoStore(t, db, records.WithMigrationLockWait(0)).Migrate(t.Context())
	wantCode(t, err, filesystem.CodeUnavailable)
	if waited := time.Since(start); waited > 2*time.Second {
		t.Fatalf("waited %v with no wait", waited)
	}
	exec(t, db, "DELETE FROM "+lockTable)
	if _, err := s.Migrate(t.Context()); err != nil {
		t.Fatalf("Migrate once the lock is free = %v", err)
	}
}

// generationsStore is a Store with every plugin, acl with
// WithLevelsPerSubject too, for rendering only: its database is never
// queried.
func generationsStore(t *testing.T, d sqlb.Dialect, plugins []records.Plugin) *records.Store {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	mgr, _ := filesystem.NewManager()
	s, err := records.New(db, d, mgr, records.WithPlugins(plugins...))
	must(t, err)
	return s
}

// TestGenerations: every owner's generation and state checksum on every
// engine, in testdata/generations.txt; a declaration that changes without
// a raised generation fails here. acl is recorded in its default shape;
// testdata/generations_acl_levels.txt records it under
// WithLevelsPerSubject.
func TestGenerations(t *testing.T) {
	for _, d := range []sqlb.Dialect{sqlb.SQLiteDialect{}, sqlb.PostgresDialect{}, sqlb.MySQLDialect{}} {
		cs, err := generationsStore(t, d, allPlugins(t)).Contributions()
		must(t, err)
		migratetest.Generations(t, filepath.Join("testdata", "generations.txt"), d, cs...)
		levels, err := generationsStore(t, d, []records.Plugin{acl.New(acl.WithLevelsPerSubject())}).Contributions()
		must(t, err)
		migratetest.Generations(t, filepath.Join("testdata", "generations_acl_levels.txt"), d, levels...)
	}
}

// TestInstallScriptGolden renders every table of the core and of every
// plugin on every engine (MigrationSQL) and compares the text with the
// golden files, so any change to the DDL the module declares (a type, an
// index, a quoting) is seen in review and chosen, never incidental.
func TestInstallScriptGolden(t *testing.T) {
	for _, d := range []sqlb.Dialect{sqlb.SQLiteDialect{}, sqlb.PostgresDialect{}, sqlb.MySQLDialect{}} {
		engine := sqlb.DialectName(d)
		t.Run(engine, func(t *testing.T) {
			compareGolden(t, filepath.Join("testdata", "install_"+engine+".sql"), renderInstall(t, d))
		})
	}
}

// renderInstall is MigrationSQL with every plugin installed, under opts.
func renderInstall(t *testing.T, d sqlb.Dialect, opts ...records.Option) string {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:") // never queried: MigrationSQL renders only
	must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	mgr, _ := filesystem.NewManager()
	s, err := records.New(db, d, mgr, append([]records.Option{records.WithPlugins(allPlugins(t)...)}, opts...)...)
	must(t, err)
	out, err := s.MigrationSQL()
	must(t, err)
	return out
}

// compareGolden compares a rendered script with its golden file, or
// rewrites the file under -update-install.
func compareGolden(t *testing.T, path, got string) {
	t.Helper()
	if *updateGolden {
		must(t, os.WriteFile(path, []byte(got), 0o600))
		return
	}
	want, err := os.ReadFile(path)
	must(t, err)
	if got != string(want) {
		t.Fatalf("%s changed; review the diff and rerun with -update-install if it is intended:\n%s", path, got)
	}
}

// pgTable, mysqlTable and sqliteTable declare an application's table with
// one key column.
func pgTable(t sqlb.Table, id sqlb.Expr[int64]) migrate.Table {
	return pg.CreateTable(t).Columns([]ddl.ColumnSpec{ddl.Column(id).As(ddl.RawType[int64]("BIGINT"))}).Clause(pg.PrimaryKey(id))
}

func mysqlTable(t sqlb.Table, id sqlb.Expr[int64]) migrate.Table {
	return mysql.CreateTable(t).Columns([]ddl.ColumnSpec{ddl.Column(id).As(ddl.RawType[int64]("BIGINT"))}).Clause(mysql.PrimaryKey(id))
}

func sqliteTable(t sqlb.Table, id sqlb.Expr[int64]) migrate.Table {
	return sqlite.CreateTable(t).Columns([]ddl.ColumnSpec{ddl.Column(id).As(ddl.RawType[int64]("INTEGER"))}).Clause(sqlite.PrimaryKey(id))
}

// numberedLockKey is the Postgres advisory key the numbered releases took:
// the first eight bytes, big-endian, of SHA-256 of their lock name.
func numberedLockKey() int64 {
	sum := sha256.Sum256([]byte("ubgo_filesystem_records_migrate"))
	return int64(binary.BigEndian.Uint64(sum[:]))
}

// numberedMySQLLock is the GET_LOCK name expression the numbered releases
// took on MySQL, spelled out because the test package cannot see it.
const numberedMySQLLock = "CONCAT('ubgo_fs_migrate_', LEFT(SHA1(COALESCE(DATABASE(), '')), 32))"

// numberedReleaseLock is the lock a numbered release took around its
// migrations, as a migrate.Locker for a test that runs one.
type numberedReleaseLock struct{ d sqlb.Dialect }

func (l numberedReleaseLock) Lock(ctx context.Context, conn *sql.Conn) error {
	switch sqlb.DialectName(l.d) {
	case records.EnginePostgres:
		_, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock($1)", numberedLockKey())
		return err
	case records.EngineMySQL:
		var got sql.NullInt64
		if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK("+numberedMySQLLock+", 60)").Scan(&got); err != nil {
			return err
		}
		if got.Int64 != 1 {
			return migrate.ErrLocked
		}
		return nil
	}
	return migrate.TableLock{Dialect: l.d, Table: records.TableNameMigrationLock, StaleAfter: migrate.DefaultStaleAfter}.Lock(ctx, conn)
}

func (l numberedReleaseLock) Unlock(ctx context.Context, conn *sql.Conn) error {
	switch sqlb.DialectName(l.d) {
	case records.EnginePostgres:
		_, err := conn.ExecContext(ctx, "SELECT pg_advisory_unlock($1)", numberedLockKey())
		return err
	case records.EngineMySQL:
		_, err := conn.ExecContext(ctx, "SELECT RELEASE_LOCK("+numberedMySQLLock+")")
		return err
	}
	return migrate.TableLock{Dialect: l.d, Table: records.TableNameMigrationLock}.Unlock(ctx, conn)
}

// TestAutoMode_TheNumberedReleasesLock: while a numbered release holds the
// lock it took around its migrations (the same advisory key on Postgres,
// the same per-database GET_LOCK name on MySQL, the fs_sqlb_migrations_lock
// row on SQLite), Migrate waits for it and changes nothing; once it is
// released, Migrate runs. Without LegacyLedger.Lock the run would not wait.
func TestAutoMode_TheNumberedReleasesLock(t *testing.T) {
	db := openDB(t)
	var release func()
	if engine() == records.EngineSQLite {
		// The lock is a row: held without holding a connection, since the
		// SQLite test pool has one.
		exec(t, db, "CREATE TABLE "+records.TableNameMigrationLock+" (id INTEGER NOT NULL PRIMARY KEY, holder TEXT NOT NULL, taken_at BIGINT NOT NULL)")
		exec(t, db, "INSERT INTO "+records.TableNameMigrationLock+" (id, holder, taken_at) VALUES (1, 'numbered', "+strconv.FormatInt(time.Now().UnixNano(), 10)+")")
		release = func() { exec(t, db, "DELETE FROM "+records.TableNameMigrationLock) }
	} else {
		holder, err := db.Conn(t.Context())
		must(t, err)
		lock := numberedReleaseLock{d: testDialect()}
		must(t, lock.Lock(t.Context(), holder))
		release = func() {
			must(t, lock.Unlock(t.Context(), holder))
			_ = holder.Close()
		}
	}
	s := autoStore(t, db, records.WithMigrationLockWait(300*time.Millisecond))
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	res, err := s.Migrate(ctx)
	waited := filesystem.CodeOf(err) == filesystem.CodeUnavailable || errors.Is(err, context.DeadlineExceeded)
	if !waited || len(res.Applied) != 0 {
		t.Fatalf("Migrate while a numbered release holds its lock = %v, %v; want it to wait and change nothing", res.Applied.Text(), err)
	}
	release()
	if res, err := s.Migrate(t.Context()); err != nil || len(res.Applied) == 0 {
		t.Fatalf("Migrate once the lock is free = %d applied, %v", len(res.Applied), err)
	}
}

// TestAutoMode_ANumberedReleaseStartingBeside: a numbered release and this
// one on a fresh database, in both orders, one after the other, never
// raced: v0.1.3 to v0.1.5's Ledger.Apply on TableNameLedger under their
// lock, and v0.1.0 to v0.1.2's own runner on TableNameMigrations. Started
// first, the numbered release makes the database and this release adopts it
// with no change. Started after this release made the database, it finds
// every migration recorded (LegacyLedger.Complete) and runs none: before,
// its plain ADD COLUMN failed on SQLite on the column Migrate had made
// (about one round in thirty of the race this test used to be). The
// exclusion of a numbered release running at the same moment is
// TestAutoMode_TheNumberedReleasesLock's.
func TestAutoMode_ANumberedReleaseStartingBeside(t *testing.T) {
	for _, old := range []struct {
		name  string
		start func(t *testing.T, db *sql.DB, s *records.Store) []string
	}{{"v0.1.5", v015Start}, {"v0.1.2", v012Start}} {
		t.Run(old.name+" first", func(t *testing.T) {
			db := openDB(t)
			s := autoStore(t, db)
			if ran := old.start(t, db, s); len(ran) == 0 {
				t.Fatal("the numbered release ran nothing on a fresh database")
			}
			res, err := s.Migrate(t.Context())
			if err != nil || len(res.Adopted) == 0 {
				t.Fatalf("Migrate after the numbered release = adopted %d, applied %v, %v", len(res.Adopted), res.Applied.Text(), err)
			}
			for _, c := range res.Applied {
				if !isNamingRename(c) && !isLaterAddition(c) {
					t.Fatalf("Migrate after the numbered release changed %s %s beyond the convention's names", c.Owner, c.Object)
				}
			}
			if ran := old.start(t, db, s); len(ran) != 0 {
				t.Fatalf("the numbered release started again ran %v", ran)
			}
		})
		t.Run("this release first, then "+old.name, func(t *testing.T) {
			db := openDB(t)
			s := autoStore(t, db)
			res, err := s.Migrate(t.Context())
			if err != nil || len(res.Applied) == 0 || len(res.Completed) == 0 {
				t.Fatalf("Migrate on a fresh database = %d applied, %d completed, %v", len(res.Applied), len(res.Completed), err)
			}
			if ran := old.start(t, db, s); len(ran) != 0 {
				t.Fatalf("the numbered release after Migrate ran %v", ran)
			}
			again, err := s.Migrate(t.Context())
			if err != nil || len(again.Applied)+len(again.Adopted)+len(again.Completed) != 0 {
				t.Fatalf("the next start = applied %v, adopted %d, completed %d, %v", again.Applied.Text(), len(again.Adopted), len(again.Completed), err)
			}
		})
	}
}

// startable is every numbered migration a numbered release ran on a fresh
// database: all but 0004_grants_level_key, as releaseMigrate's callers pick.
func startable(r numberedRun) bool { return r.m.Name != "0004_grants_level_key" }

// v015Start is records v0.1.3 to v0.1.5 starting: Ledger.Apply on
// TableNameLedger under the numbered releases' lock, which runs each
// migration that ledger does not record and returns what it ran.
func v015Start(t *testing.T, db *sql.DB, s *records.Store) []string {
	t.Helper()
	var lms []migrate.Migration
	for _, r := range numberedOf(t, s) {
		if !startable(r) {
			continue
		}
		script := make(ddl.Script, len(r.m.Statements))
		for i, st := range r.m.Statements {
			script[i] = ddl.Statement{SQL: st, Transactional: true}
		}
		lms = append(lms, migrate.Migration{Owner: r.owner, Name: r.m.Name, Script: script})
	}
	l, err := migrate.NewLedger(s.Dialect(), s.TableName(records.TableNameLedger), numberedReleaseLock{d: s.Dialect()})
	must(t, err)
	ran, err := l.WithClock(func() time.Time { return releaseTime }).ApplyDB(t.Context(), db, lms...)
	if err != nil {
		t.Fatalf("v0.1.5 starting: %v", err)
	}
	return ran
}

// v012Start is records v0.1.0 to v0.1.2 starting: TableNameMigrations
// created if it is not there, then each migration it does not record run
// and recorded, as v012Migrate builds; it returns what it ran.
func v012Start(t *testing.T, db *sql.DB, s *records.Store) []string {
	t.Helper()
	table := s.TableName(records.TableNameMigrations)
	exec(t, db, strings.ReplaceAll(earlierLedgerDDL[engine()], records.TableNameMigrations, table))
	rows, err := db.QueryContext(t.Context(), "SELECT owner, name FROM "+table)
	must(t, err)
	done := map[string]bool{}
	for rows.Next() {
		var owner, name string
		must(t, rows.Scan(&owner, &name))
		done[owner+"/"+name] = true
	}
	must(t, rows.Err())
	must(t, rows.Close())
	var ran []string
	v012Migrate(t, db, s, func(r numberedRun) bool {
		if !startable(r) || done[r.owner+"/"+r.m.Name] {
			return false
		}
		ran = append(ran, r.owner+"/"+r.m.Name)
		return true
	}, func(int) time.Time { return releaseTime })
	return ran
}

// declaredNames is every table and index name the core and every plugin of
// the module declare under opts, on Postgres.
func declaredNames(t *testing.T, opts ...records.Option) (tables, indexes []string) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:") // never queried: Contributions renders only
	must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	s, err := records.New(db, sqlb.PostgresDialect{}, mustManager(t), append([]records.Option{records.WithPlugins(allPlugins(t)...)}, opts...)...)
	must(t, err)
	cs, err := s.Contributions()
	must(t, err)
	for _, c := range cs {
		for _, tbl := range c.Tables {
			d, err := tbl.Describe()
			must(t, err)
			tables = append(tables, d.Name)
			for _, ix := range d.Indexes {
				indexes = append(indexes, ix.Name)
			}
		}
	}
	return tables, indexes
}

// TestMaxTablePrefixFitsEveryName: under the longest WithTablePrefix the
// longest table name the core and every plugin declare is exactly
// MaxObjectNameBytes, and every index name fits too: a convention index name the
// prefix makes too long is shortened (records.IndexName), so only the
// tables bound the prefix. records v0.1.0 to v0.1.5 allowed a 32-byte
// prefix, which made the folders plugin's 33-byte index name 65 bytes and
// refused every Migrate.
func TestMaxTablePrefixFitsEveryName(t *testing.T) {
	plainTables, _ := declaredNames(t)
	longest := ""
	for _, n := range append(plainTables, records.TableNameLedger, records.TableNameMigrations, records.TableNameMigrationLock) {
		if len(n) > len(longest) {
			longest = n
		}
	}
	if got := records.MaxTablePrefixBytes + len(longest); got != records.MaxObjectNameBytes {
		t.Fatalf("%s under a %d-byte prefix is %d bytes, want exactly %d: MaxTablePrefixBytes is not the bound the names give", longest, records.MaxTablePrefixBytes, got, records.MaxObjectNameBytes)
	}
	prefix := strings.Repeat("p", records.MaxTablePrefixBytes-1) + "_"
	tables, indexes := declaredNames(t, records.WithTablePrefix(prefix))
	seen := map[string]bool{}
	for _, n := range append(tables, indexes...) {
		if len(n) > records.MaxObjectNameBytes || seen[n] {
			t.Errorf("%s (%d bytes) under the longest prefix: too long or twice", n, len(n))
		}
		seen[n] = true
	}
}

// TestIndexNamesAreEnts: every index the core and the bundled plugins
// declare takes the naming convention's name, the table's type in lower case and
// its columns (records.IndexName), and under WithTablePrefix the prefix
// before it; a name past MaxObjectNameBytes keeps its first bytes and ends
// in a hash, the same on every call.
func TestIndexNamesAreEnts(t *testing.T) {
	_, indexes := declaredNames(t)
	for _, want := range []string{"fsfile_scope_created_at_id", "fsattachment_scope_owner_type_owner_id_role_file_id", "fsfolderfoldershortcut_scope_target_id", "fsaudit_scope_seq"} {
		if !slices.Contains(indexes, want) {
			t.Errorf("no index %s among %v", want, indexes)
		}
	}
	for _, n := range indexes {
		if !strings.HasPrefix(n, "fs") || strings.HasPrefix(n, "fs_") {
			t.Errorf("index %s is not a convention name of an fs type", n)
		}
	}
	if got := records.IndexName(func(n string) string { return "app_" + n }, records.TableNameFiles, "FsFile", "scope", "status"); got != "app_fsfile_scope_status" {
		t.Errorf("prefixed = %s", got)
	}
	if got := records.IndexName(func(n string) string { return strings.Replace(n, "fs_", "storage_", 1) }, records.TableNameFiles, "FsFile", "expires_at"); got != "storagefiles_expires_at" {
		t.Errorf("mapped = %s", got)
	}
	long := strings.Repeat("p", 31) + "_"
	got := records.IndexName(func(n string) string { return long + n }, records.TableNameAttachments, "FsAttachment", "scope", "owner_type", "owner_id", "role", "file_id")
	again := records.IndexName(func(n string) string { return long + n }, records.TableNameAttachments, "FsAttachment", "scope", "owner_type", "owner_id", "role", "file_id")
	if len(got) != records.MaxObjectNameBytes || got != again || !strings.HasPrefix(got, long+"fsattachment_scope_own_") {
		t.Errorf("shortened = %s (%d bytes), again %s", got, len(got), again)
	}
}

// TestTablePrefixByTheNamesItMakes: a prefix is refused by the names it
// makes on the Store's engine, not by MaxTablePrefixBytes, and since the convention
// naming only by its table names: an index name it makes too long is
// shortened. A 32-byte prefix, the longest records v0.1.0 to v0.1.5 took,
// works with every plugin, folders included, which v0.1.6 to v0.1.11
// refused on Postgres and MySQL: a fresh database is created, and on
// SQLite and Postgres a database a numbered release made under it is
// adopted (Postgres had cut the folders index's 65-byte name to 63 bytes,
// which the rename starts from; on MySQL that numbered release failed). A
// prefix one byte past MaxTablePrefixBytes makes the folders table 64
// bytes, which Postgres refuses, naming it, before anything is created,
// and MySQL and SQLite take. A prefix that makes a core name too long is
// refused by New.
func TestTablePrefixByTheNamesItMakes(t *testing.T) {
	prefix := strings.Repeat("p", 31) + "_" // the longest v0.1.0 to v0.1.5 took
	opt := records.WithTablePrefix(prefix)
	if engine() != records.EngineMySQL {
		db := openDB(t)
		s := autoStore(t, db, opt)
		ran := releaseMigrate(t, db, s, func(r numberedRun) bool { return r.m.Name != "0004_grants_level_key" })
		wantAdoptedWithOnlyRenames(t, db, s, ran, s.TableName(records.TableNameLedger), func(db *sql.DB) *records.Store { return autoStore(t, db, opt) })
	}
	fresh := openDB(t)
	fs := autoStore(t, fresh, opt)
	if res, err := fs.Migrate(t.Context()); err != nil || len(res.Applied) == 0 {
		t.Fatalf("fresh Migrate under a 32-byte prefix = %d applied, %v", len(res.Applied), err)
	}
	if again, err := fs.Migrate(t.Context()); err != nil || len(again.Applied) != 0 {
		t.Fatalf("the next start = %v, %v", again.Applied.Text(), err)
	}

	// One byte past MaxTablePrefixBytes: New takes it, as it does not know
	// the plugins' names; Migrate and MigrationSQL refuse it where the
	// engine cuts.
	past := strings.Repeat("p", records.MaxTablePrefixBytes) + "_"
	other := openDB(t)
	wf := autoStore(t, other, records.WithTablePrefix(past))
	longest := past + folders.TableNameFolderShortcuts
	_, migrateErr := wf.Migrate(t.Context())
	_, sqlErr := wf.MigrationSQL()
	if engine() == records.EnginePostgres {
		for what, err := range map[string]error{"Migrate": migrateErr, "MigrationSQL": sqlErr} {
			if filesystem.CodeOf(err) != filesystem.CodeInvalidArgument || !strings.Contains(err.Error(), strconv.Quote(longest)+" is 64 bytes, more than the 63 Postgres keeps") {
				t.Fatalf("%s one byte past MaxTablePrefixBytes = %v, want the folders table named with its length", what, err)
			}
		}
		if readCentral(t, other) != nil {
			t.Fatal("a refused prefix created the ledger")
		}
	} else {
		if migrateErr != nil || sqlErr != nil {
			t.Fatalf("%s one byte past MaxTablePrefixBytes: Migrate = %v, MigrationSQL = %v", engine(), migrateErr, sqlErr)
		}
		recordstest.CountRows(t, other, longest) // fails when the table was not created
	}

	// A prefix that makes the core's own longest name pass the limit fails
	// at New on Postgres and MySQL, naming it; SQLite takes any length.
	long := strings.Repeat("p", 63) + "_"
	_, err := records.New(openDB(t), testDialect(), mustManager(t), records.WithTablePrefix(long))
	if engine() == records.EngineSQLite {
		if err != nil {
			t.Fatalf("SQLite New under a %d-byte prefix = %v", len(long), err)
		}
	} else if filesystem.CodeOf(err) != filesystem.CodeInvalidArgument || !strings.Contains(err.Error(), long+"fs_") || !strings.Contains(err.Error(), "more than the") {
		t.Fatalf("New under a %d-byte prefix = %v, want a core name refused with its length", len(long), err)
	}
}

// TestAutoMode_TheLongestPrefix: under the longest WithTablePrefix the
// longest table name is 63 bytes, the most Postgres keeps, and the longest
// index names are shortened to 63; a fresh database is created, a second
// start writes nothing, and a shortened index that drifted is replaced in
// place under its name.
func TestAutoMode_TheLongestPrefix(t *testing.T) {
	prefix := strings.Repeat("p", records.MaxTablePrefixBytes-1) + "_"
	table := prefix + folders.TableNameFolderShortcuts
	if len(table) != records.MaxObjectNameBytes {
		t.Fatalf("the longest table name is %d bytes", len(table))
	}
	fresh := openDB(t)
	fs := autoStore(t, fresh, records.WithTablePrefix(prefix))
	if res, err := fs.Migrate(t.Context()); err != nil || len(res.Applied) == 0 {
		t.Fatalf("fresh Migrate under the longest prefix = %d applied, %v", len(res.Applied), err)
	}
	if again, err := fs.Migrate(t.Context()); err != nil || len(again.Applied) != 0 {
		t.Fatalf("the next start = %v, %v", again.Applied.Text(), err)
	}
	// The folder-shortcut target index, shortened, drifts to one column;
	// the next start puts it back.
	index := fs.IndexName(folders.TableNameFolderShortcuts, "FsFolderFolderShortcut", "scope", "target_id")
	if len(index) != records.MaxObjectNameBytes || !slices.Contains(indexNames(t, fresh, table), index) {
		t.Fatalf("the shortened index %s (%d bytes) is not in the database", index, len(index))
	}
	q := func(n string) string { return testDialect().QuoteIdent(n) }
	if engine() == records.EngineMySQL {
		exec(t, fresh, "DROP INDEX "+q(index)+" ON "+q(table))
	} else {
		exec(t, fresh, "DROP INDEX "+q(index))
	}
	exec(t, fresh, "CREATE INDEX "+q(index)+" ON "+q(table)+" ("+q("target_id")+")")
	res, err := fs.Migrate(t.Context())
	if err != nil || len(res.Applied) != 1 || !strings.Contains(res.Applied[0].Object, index) {
		t.Fatalf("Migrate over the drifted index = %v, %v", res.Applied.Text(), err)
	}
	if again, err := fs.Migrate(t.Context()); err != nil || len(again.Applied) != 0 {
		t.Fatalf("the next start = %v, %v", again.Applied.Text(), err)
	}
}
