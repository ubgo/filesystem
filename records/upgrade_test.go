package records_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/memory"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/sqlb"
	"github.com/ubgo/sqlb/contrib/migrate"
)

// The tests in this file prove that a database migrated by records v0.1.2
// or earlier, whose ledger is fs_migrations, moves onto sqlb's ledger
// without running anything again. The earlier state is built two ways,
// both from v0.1.2's code kept here: by applying the script v0.1.2's
// MigrationSQL rendered (earlierScriptText, which renders it byte for byte
// as that release did for the same migrations), and by earlierMigrate,
// which does what v0.1.2's Migrate did, so the times it records are known.

// earlierLedgerDDL is the CREATE TABLE of v0.1.2's ledger, per engine, as
// that release rendered it.
var earlierLedgerDDL = map[string]string{
	records.EngineSQLite:   `CREATE TABLE IF NOT EXISTS "fs_migrations" ("owner" TEXT NOT NULL, "name" TEXT NOT NULL, "checksum" TEXT NOT NULL, "applied_at" TIMESTAMP NOT NULL, PRIMARY KEY ("owner", "name"))`,
	records.EnginePostgres: `CREATE TABLE IF NOT EXISTS "fs_migrations" ("owner" TEXT NOT NULL, "name" TEXT NOT NULL, "checksum" TEXT NOT NULL, "applied_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("owner", "name"))`,
	records.EngineMySQL:    "CREATE TABLE IF NOT EXISTS `fs_migrations` (`owner` VARCHAR(64) NOT NULL, `name` VARCHAR(191) NOT NULL, `checksum` VARCHAR(64) NOT NULL, `applied_at` DATETIME(6) NOT NULL, PRIMARY KEY (`owner`, `name`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
}

// earlierScriptText is v0.1.2's MigrationSQL for s's migrations on engine:
// the ledger first, then each migration's statements and the insert
// recording it at CURRENT_TIMESTAMP with v0.1.2's checksum.
func earlierScriptText(t *testing.T, s *records.Store, engine string) string {
	t.Helper()
	ms, err := s.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	quote := func(v string) string { return "'" + strings.ReplaceAll(v, "'", "''") + "'" }
	var b strings.Builder
	b.WriteString("-- " + records.TableNameMigrations + " (the ledger Migrate reads)\n" + earlierLedgerDDL[engine] + ";\n\n")
	for _, m := range ms {
		b.WriteString("-- " + m.Owner + " " + m.Name + "\n")
		for _, st := range m.Statements {
			b.WriteString(st + ";\n")
		}
		values := " INTO " + records.TableNameMigrations + " (owner, name, checksum, applied_at) VALUES (" +
			quote(m.Owner) + ", " + quote(m.Name) + ", " + quote(m.Checksum()) + ", CURRENT_TIMESTAMP)"
		if engine == records.EngineMySQL {
			b.WriteString("INSERT IGNORE" + values + ";\n\n")
		} else {
			b.WriteString("INSERT" + values + " ON CONFLICT (owner, name) DO NOTHING;\n\n")
		}
	}
	return b.String()
}

// renderStore is a Store with every plugin installed, for rendering only:
// its database is never queried.
func renderStore(t *testing.T, d sqlb.Dialect) *records.Store {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mgr, _ := filesystem.NewManager()
	s, err := records.New(db, d, mgr, records.WithPlugins(allPlugins(t)...))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// earlierScript returns the statements of v0.1.2's MigrationSQL for the
// test engine, every plugin installed, without its comments.
func earlierScript(t *testing.T) []string {
	t.Helper()
	var lines []string
	for _, line := range strings.Split(earlierScriptText(t, renderStore(t, testDialect()), engine()), "\n") {
		if !strings.HasPrefix(line, "--") {
			lines = append(lines, line)
		}
	}
	var out []string
	for _, st := range strings.Split(strings.Join(lines, "\n"), ";\n") {
		if st = strings.TrimSpace(st); st != "" {
			out = append(out, st)
		}
	}
	return out
}

// earlierMigrate does what v0.1.2's Migrate did for the migrations pick
// selects: it creates fs_migrations (the CREATE TABLE of v0.1.2's script,
// under the Store's table names) and, for each migration, runs its
// statements and records it with v0.1.2's checksum at the time at gives
// it, in one transaction on Postgres and SQLite and statement by
// statement on MySQL.
func earlierMigrate(t *testing.T, db *sql.DB, s *records.Store, pick func(records.Migration) bool, at func(i int) time.Time) []records.Migration {
	t.Helper()
	ctx := t.Context()
	create := strings.ReplaceAll(earlierLedgerDDL[engine()], records.TableNameMigrations, s.TableName(records.TableNameMigrations))
	exec(t, db, create)
	ms, err := s.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	insert := "INSERT INTO " + s.TableName(records.TableNameMigrations) + " (owner, name, checksum, applied_at) VALUES (?, ?, ?, ?)"
	if engine() == records.EnginePostgres {
		insert = "INSERT INTO " + s.TableName(records.TableNameMigrations) + " (owner, name, checksum, applied_at) VALUES ($1, $2, $3, $4)"
	}
	var ran []records.Migration
	for i, m := range ms {
		if !pick(m) {
			continue
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range m.Statements {
			if _, err := tx.ExecContext(ctx, st); err != nil {
				t.Fatalf("%s/%s: %s: %v", m.Owner, m.Name, st, err)
			}
		}
		if _, err := tx.ExecContext(ctx, insert, m.Owner, m.Name, m.Checksum(), at(i)); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		ran = append(ran, m)
	}
	return ran
}

// ledgerRow is one row of the new ledger.
type ledgerRow struct {
	checksum string
	at       time.Time
}

// readLedger reads the new ledger, by "owner/name".
func readLedger(t *testing.T, db *sql.DB, s *records.Store) map[string]ledgerRow {
	t.Helper()
	rows, err := db.QueryContext(t.Context(), "SELECT owner, name, checksum, applied_at FROM "+s.TableName(records.TableNameLedger))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]ledgerRow{}
	for rows.Next() {
		var owner, name, sum, at string
		if err := rows.Scan(&owner, &name, &sum, &at); err != nil {
			t.Fatal(err)
		}
		when, err := time.Parse(time.RFC3339Nano, at)
		if err != nil {
			t.Fatal(err)
		}
		out[owner+"/"+name] = ledgerRow{checksum: sum, at: when}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// readEarlier reads fs_migrations' applied_at, by "owner/name".
func readEarlier(t *testing.T, db *sql.DB, s *records.Store) map[string]time.Time {
	t.Helper()
	rows, err := db.QueryContext(t.Context(), "SELECT owner, name, applied_at FROM "+s.TableName(records.TableNameMigrations))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]time.Time{}
	for rows.Next() {
		var owner, name string
		var at time.Time
		if err := rows.Scan(&owner, &name, &at); err != nil {
			t.Fatal(err)
		}
		out[owner+"/"+name] = at.UTC()
	}
	return out
}

// upgradeStore is a Store with every plugin installed over db.
func upgradeStore(t *testing.T, db *sql.DB, opts ...records.Option) *records.Store {
	t.Helper()
	mgr, _ := filesystem.NewManager()
	s, err := records.New(db, testDialect(), mgr, append([]records.Option{records.WithPlugins(allPlugins(t)...)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// ids returns every migration as "owner/name".
func ids(t *testing.T, s *records.Store) []string {
	t.Helper()
	ms, err := s.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.Owner + "/" + m.Name
	}
	return out
}

// TestUpgradeFromV012Script: a database set up by applying v0.1.2's
// MigrationSQL (earlierScriptText), every plugin included, moves onto the new ledger with
// nothing run, every migration recorded at the time fs_migrations has for
// it, and fs_migrations left as it was.
func TestUpgradeFromV012Script(t *testing.T) {
	db := openDB(t)
	for _, st := range earlierScript(t) {
		exec(t, db, st)
	}
	s := upgradeStore(t, db)
	earlier := readEarlier(t, db, s)
	all := ids(t, s)
	if len(earlier) != len(all) {
		t.Fatalf("v0.1.2's script recorded %d migrations, the Store has %d", len(earlier), len(all))
	}
	done, err := s.Migrate(t.Context())
	if err != nil || len(done) != 0 {
		t.Fatalf("Migrate = %v, %v; want nothing run", done, err)
	}
	got := readLedger(t, db, s)
	for _, id := range all {
		row, ok := got[id]
		if !ok {
			t.Fatalf("%s not carried over", id)
		}
		if !row.at.Equal(earlier[id]) {
			t.Errorf("%s recorded at %v, fs_migrations says %v", id, row.at, earlier[id])
		}
	}
	if after := readEarlier(t, db, s); len(after) != len(earlier) {
		t.Errorf("fs_migrations has %d rows after the upgrade, had %d", len(after), len(earlier))
	}
	// The schema is the one the code expects: the last core migration's
	// column is there.
	var n int
	if err := db.QueryRowContext(t.Context(), "SELECT COUNT("+records.ColFileChecksums+") FROM "+records.TableNameFiles).Scan(&n); err != nil {
		t.Fatalf("the upgraded schema: %v", err)
	}
	// Migrating again changes nothing.
	if done, err := s.Migrate(t.Context()); err != nil || len(done) != 0 {
		t.Fatalf("second Migrate = %v, %v", done, err)
	}
}

// TestUpgradeKeepsTimesAndRunsTheRest: a database v0.1.2's Migrate set up
// part of the way (the first core migrations and one plugin's) carries
// those over at their original times and runs only the rest, core and
// plugins. A row for a migration the Store no longer has (a plugin
// removed) is left alone.
func TestUpgradeKeepsTimesAndRunsTheRest(t *testing.T) {
	db := openDB(t)
	s := upgradeStore(t, db)
	t0 := time.Date(2025, 3, 4, 5, 6, 7, 891011000, time.UTC)
	at := func(i int) time.Time { return t0.Add(time.Duration(i) * time.Hour) }
	early := func(m records.Migration) bool {
		return m.Owner == records.CoreOwner && m.Name <= "0004" || m.Owner == "tags"
	}
	ran := earlierMigrate(t, db, s, early, at)
	exec(t, db, "INSERT INTO "+records.TableNameMigrations+" (owner, name, checksum, applied_at) VALUES ('gone', '0001_gone', 'x', CURRENT_TIMESTAMP)")
	var want []string
	for _, id := range ids(t, s) {
		if !slices.ContainsFunc(ran, func(m records.Migration) bool { return m.Owner+"/"+m.Name == id }) {
			want = append(want, id)
		}
	}
	done, err := s.Migrate(t.Context())
	if err != nil || !slices.Equal(done, want) {
		t.Fatalf("Migrate = %v, %v\nwant %v", done, err, want)
	}
	got := readLedger(t, db, s)
	all, _ := s.Migrations()
	for i, m := range all {
		if !early(m) {
			continue
		}
		if row := got[m.Owner+"/"+m.Name]; !row.at.Equal(at(i)) {
			t.Errorf("%s/%s recorded at %v, want its original %v", m.Owner, m.Name, row.at, at(i))
		}
	}
	if _, ok := got["gone/0001_gone"]; ok {
		t.Error("a migration the Store does not have was carried over")
	}
	if len(got) != len(all) {
		t.Errorf("ledger has %d rows, want %d", len(got), len(all))
	}
}

// TestUpgradeHalfDone: a first upgrade that stopped part-way, so both
// ledgers exist and the new one lacks some rows, converges on the next
// Migrate, with nothing run and the original times.
func TestUpgradeHalfDone(t *testing.T) {
	db := openDB(t)
	s := upgradeStore(t, db)
	t0 := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	earlierMigrate(t, db, s, func(records.Migration) bool { return true }, func(i int) time.Time { return t0.Add(time.Duration(i) * time.Minute) })
	if done, err := s.Migrate(t.Context()); err != nil || len(done) != 0 {
		t.Fatalf("first upgrade = %v, %v", done, err)
	}
	full := readLedger(t, db, s)
	exec(t, db, "DELETE FROM "+records.TableNameLedger+" WHERE owner <> 'records' OR name > '0003_files_status'")
	if n := len(readLedger(t, db, s)); n != 3 {
		t.Fatalf("half-done ledger has %d rows", n)
	}
	done, err := s.Migrate(t.Context())
	if err != nil || len(done) != 0 {
		t.Fatalf("Migrate on a half-done upgrade = %v, %v", done, err)
	}
	again := readLedger(t, db, s)
	if len(again) != len(full) {
		t.Fatalf("ledger has %d rows, want %d", len(again), len(full))
	}
	for id, row := range full {
		if again[id] != row {
			t.Errorf("%s = %+v, want %+v", id, again[id], row)
		}
	}
}

// TestUpgradeRefusesAChangedMigration: a row of fs_migrations whose
// checksum does not match the migration's statements stops Migrate with
// CodeInvalidArgument before anything is carried over or run.
func TestUpgradeRefusesAChangedMigration(t *testing.T) {
	db := openDB(t)
	s := upgradeStore(t, db)
	earlierMigrate(t, db, s, func(m records.Migration) bool { return m.Owner == records.CoreOwner }, func(int) time.Time { return time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC) })
	exec(t, db, "UPDATE "+records.TableNameMigrations+" SET checksum = 'edited' WHERE name = '0003_files_status'")
	_, err := s.Migrate(t.Context())
	wantCode(t, err, filesystem.CodeInvalidArgument)
	if !errors.Is(err, migrate.ErrChecksumMismatch) || !strings.Contains(err.Error(), "records/0003_files_status (in fs_migrations)") {
		t.Fatalf("error = %v", err)
	}
	// The earlier ledger is read under the new ledger's lock, after the
	// ledger has created its table, so the table is there and must be empty.
	var exists int
	q := "SELECT COUNT(*) FROM " + records.TableNameLedger
	if err := db.QueryRowContext(t.Context(), q).Scan(&exists); err != nil || exists != 0 {
		t.Fatalf("%d rows carried over despite the mismatch (%v)", exists, err)
	}
}

// TestUpgradePrefixed: the same under WithTablePrefix, where both ledgers
// carry the prefix.
func TestUpgradePrefixed(t *testing.T) {
	db := openDB(t)
	s := upgradeStore(t, db, records.WithTablePrefix("app_"))
	t0 := time.Date(2025, 6, 7, 8, 9, 10, 0, time.UTC)
	earlierMigrate(t, db, s, func(records.Migration) bool { return true }, func(int) time.Time { return t0 })
	done, err := s.Migrate(t.Context())
	if err != nil || len(done) != 0 {
		t.Fatalf("Migrate = %v, %v", done, err)
	}
	got := readLedger(t, db, s)
	if len(got) != len(ids(t, s)) || !got["records/0001_files_and_attachments"].at.Equal(t0) {
		t.Fatalf("prefixed ledger = %d rows, %+v", len(got), got["records/0001_files_and_attachments"])
	}
}

// TestUpgradeConcurrent: several instances upgrading one database at once
// (each its own connection, so each takes the lock as a process does)
// all succeed, carry over once, and run each missing migration once.
func TestUpgradeConcurrent(t *testing.T) {
	db := openDB(t)
	s := upgradeStore(t, db)
	earlierMigrate(t, db, s, func(m records.Migration) bool { return m.Owner == records.CoreOwner }, func(int) time.Time { return time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC) })
	var want []string
	for _, id := range ids(t, s) {
		if !strings.HasPrefix(id, records.CoreOwner+"/") {
			want = append(want, id)
		}
	}
	const instances = 4
	var wg sync.WaitGroup
	dones := make([][]string, instances)
	errs := make([]error, instances)
	for i := range instances {
		wg.Add(1)
		go func() {
			defer wg.Done()
			dones[i], errs[i] = upgradeStore(t, db).Migrate(context.Background())
		}()
	}
	wg.Wait()
	var all []string
	for i := range instances {
		if errs[i] != nil {
			t.Fatalf("instance %d: %v", i, errs[i])
		}
		all = append(all, dones[i]...)
	}
	slices.Sort(all)
	slices.Sort(want)
	if !slices.Equal(all, want) {
		t.Fatalf("applied across instances = %v\nwant each once: %v", all, want)
	}
}

// TestSQLiteTwoProcessesOnAFreshFile: two processes (two *sql.DB on one
// file) migrating a fresh SQLite file at the same moment both succeed and
// apply each migration once. records v0.1.2 took no lock on SQLite and
// failed this in 7 to 12 of 20 rounds. The DSN sets a busy timeout and
// leaves the journal mode alone. FILESYSTEM_RECORDS_RACE_ROUNDS sets the
// number of rounds (20 by default).
func TestSQLiteTwoProcessesOnAFreshFile(t *testing.T) {
	twoProcessesOnFreshFiles(t, "?_pragma=busy_timeout(5000)")
}

// TestSQLiteTwoProcessesOnAFreshWALFile: the same with journal_mode(WAL)
// in the DSN, as the guides open SQLite. Then the first statement on a new
// connection to a file another connection is switching to WAL is refused
// at once, whatever the busy timeout; records v0.1.3 read its earlier
// ledger on such a connection before the ledger took over and failed 16
// of 40 rounds. The read now runs on the ledger's own connection, under its
// lock.
func TestSQLiteTwoProcessesOnAFreshWALFile(t *testing.T) {
	twoProcessesOnFreshFiles(t, "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
}

// twoProcessesOnFreshFiles runs two processes' Migrate at once on a fresh
// file opened with pragmas, for FILESYSTEM_RECORDS_RACE_ROUNDS rounds, and
// requires every call to succeed and each migration to be applied once.
func twoProcessesOnFreshFiles(t *testing.T, pragmas string) {
	onlySQLite(t)
	rounds := 20
	if v := os.Getenv("FILESYSTEM_RECORDS_RACE_ROUNDS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			t.Fatal(err)
		}
		rounds = n
	}
	for round := range rounds {
		dsn := "file:" + filepath.Join(t.TempDir(), "race.db") + pragmas
		var wg sync.WaitGroup
		dones := make([][]string, 2)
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
				dones[i], errs[i] = s.Migrate(context.Background())
			}()
		}
		wg.Wait()
		if errs[0] != nil || errs[1] != nil {
			t.Fatalf("round %d: Migrate = %v / %v", round, errs[0], errs[1])
		}
		if got, want := len(dones[0])+len(dones[1]), len(ids(t, upgradeStore(t, openDB(t)))); got != want {
			t.Fatalf("round %d: %d migrations applied in all, want %d (each once)", round, got, want)
		}
	}
	t.Logf("%d rounds, two processes on a fresh file: every Migrate succeeded", rounds)
}

// TestSQLiteLockWait: on SQLite, a migration lock another process holds is
// waited for at most WithMigrationLockWait, then CodeUnavailable.
func TestSQLiteLockWait(t *testing.T) {
	onlySQLite(t)
	db := openDB(t)
	exec(t, db, "CREATE TABLE "+records.TableNameMigrationLock+" (id INTEGER NOT NULL PRIMARY KEY, holder TEXT NOT NULL, taken_at BIGINT NOT NULL)")
	exec(t, db, "INSERT INTO "+records.TableNameMigrationLock+" (id, holder, taken_at) VALUES (1, 'other', "+strconv.FormatInt(time.Now().UnixNano(), 10)+")")
	s := upgradeStore(t, db, records.WithMigrationLockWait(300*time.Millisecond))
	start := time.Now()
	_, err := s.Migrate(t.Context())
	wantCode(t, err, filesystem.CodeUnavailable)
	if waited := time.Since(start); waited < 300*time.Millisecond || waited > 5*time.Second {
		t.Fatalf("waited %v for a lock bounded at 300ms", waited)
	}
	exec(t, db, "DELETE FROM "+records.TableNameMigrationLock)
	if _, err := s.Migrate(t.Context()); err != nil {
		t.Fatalf("Migrate once the lock is free = %v", err)
	}
}

// TestPostgresLockSharedWithEarlierReleases: on Postgres, Migrate waits
// for the advisory lock records v0.1.2 took (the key it derived: the first
// eight bytes, big-endian, of SHA-256 of "ubgo_filesystem_records_migrate"),
// so an instance still on that release and one on this release never
// migrate at once.
func TestPostgresLockSharedWithEarlierReleases(t *testing.T) {
	if engine() != records.EnginePostgres {
		t.Skip("the advisory lock is Postgres's")
	}
	sum := sha256.Sum256([]byte("ubgo_filesystem_records_migrate"))
	key := int64(binary.BigEndian.Uint64(sum[:]))
	db := openDB(t)
	holder, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Close() }()
	if _, err := holder.ExecContext(t.Context(), "SELECT pg_advisory_lock($1)", key); err != nil {
		t.Fatal(err)
	}
	s := upgradeStore(t, db)
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	if _, err := s.Migrate(ctx); err == nil {
		t.Fatal("Migrate ran while an earlier release held the migration lock")
	}
	if _, err := holder.ExecContext(t.Context(), "SELECT pg_advisory_unlock($1)", key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Migrate(t.Context()); err != nil {
		t.Fatalf("Migrate once the lock is free = %v", err)
	}
}

// shipped is a plugin that ships exactly the migrations it is given.
type shipped struct {
	named
	ms []records.Migration
}

func (p shipped) Migrations(string) ([]records.Migration, error) { return p.ms, nil }

// TestMigrationsTheLedgerRefuses: a migration with no statements, or a
// name an owner ships twice, is refused with CodeInvalidArgument by
// Migrate and MigrationSQL before anything runs. records v0.1.2 recorded
// an empty migration and applied only the first of two with one name.
func TestMigrationsTheLedgerRefuses(t *testing.T) {
	for name, ms := range map[string][]records.Migration{
		"no statements": {{Owner: "p", Name: "0001_empty"}},
		"a name twice": {
			{Owner: "p", Name: "0001_x", Statements: []string{"CREATE TABLE p_one (id INTEGER)"}},
			{Owner: "p", Name: "0001_x", Statements: []string{"CREATE TABLE p_two (id INTEGER)"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			mgr, _ := filesystem.NewManager()
			s, err := records.New(openDB(t), testDialect(), mgr, records.WithPlugins(shipped{named: "p", ms: ms}))
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.Migrate(t.Context())
			wantCode(t, err, filesystem.CodeInvalidArgument)
			_, err = s.MigrationSQL()
			wantCode(t, err, filesystem.CodeInvalidArgument)
		})
	}
}

// TestUpgradeRefusesAChangedLedgerRow: during a carry-over, a row of the
// new ledger whose checksum does not match (the migration was edited
// after a half-done upgrade recorded it) stops Migrate with
// CodeInvalidArgument, as it would without a carry-over.
func TestUpgradeRefusesAChangedLedgerRow(t *testing.T) {
	db := openDB(t)
	s := upgradeStore(t, db)
	earlierMigrate(t, db, s, func(records.Migration) bool { return true }, func(int) time.Time { return time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC) })
	if _, err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	exec(t, db, "UPDATE "+records.TableNameLedger+" SET checksum = 'edited' WHERE name = '0002_files_uploaded_by'")
	_, err := s.Migrate(t.Context())
	wantCode(t, err, filesystem.CodeInvalidArgument)
	if !errors.Is(err, migrate.ErrChecksumMismatch) {
		t.Fatalf("error = %v", err)
	}
}
