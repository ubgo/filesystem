package records

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/sqlb"
	"github.com/ubgo/sqlb/contrib/migrate"
	"github.com/ubgo/sqlb/ddl"
)

// The records tables in github.com/ubgo/sqlb's contrib/migrate auto mode.
// The core and every plugin with tables declare them once, in the shape
// this release needs, and hand them over as a migrate.Contribution of
// their own owner. An application that migrates its other modules the same
// way passes Store.Contributions in its one migrate.Auto call, with
// Store.LegacyLedgers in its Config.Legacy; Store.Migrate is that call for
// an application that uses records alone.
//
// Databases the numbered releases (v0.1.0 to v0.1.5) migrated keep their
// history in their own ledgers, TableNameLedger and, before v0.1.3,
// TableNameMigrations, which auto mode only reads: each row is checked once
// against the numbered migration it names (frozen in numbered.go and in
// each plugin) and copied into the auto-mode ledger as a baseline row, so
// nothing runs again. On a database a numbered release made those ledgers
// are only read, so a numbered release still starts beside this one during
// a rolling deploy. On one this release made, or brought forward from an
// earlier numbered release, Auto writes each numbered migration they lack
// into both, as the numbered releases wrote it (LegacyLedger.Complete), so
// a numbered release started there afterwards, a rollback, finds every
// migration done and runs none over the tables auto mode made.

// Engine names, as sqlb reports them.
const (
	EnginePostgres = sqlb.DialectPostgres
	EngineMySQL    = sqlb.DialectMySQL
	EngineSQLite   = sqlb.DialectSQLite
)

// MigrationOwner is the core's owner in the migration ledger: the owner of fs_files
// and fs_attachments. Under WithTableNames or WithTablePrefix the recorded
// owner ends in "@<instance>" (Store.OwnerName), so two Stores in one
// database never share ledger rows.
const MigrationOwner = "ubgo/filesystem/records"

// Generation is the generation of the core's declared tables: 1 for the
// shape the numbered migrations left (0001 to 0007). Raise it with every
// change to the core's tables; TestGenerations fails the change that
// forgets.
const Generation = 1

// CoreOwner is the owner the numbered releases recorded the core's
// migrations under in their ledgers, which no plugin may be named, so the
// rows of the two can never be confused when they are adopted.
const CoreOwner = "records"

// PluginOwner is the ledger owner of the plugin of this module named name
// (acl, audit, ...): "ubgo/filesystem/records/<name>". A plugin of another
// module names its own owner after its module path.
func PluginOwner(name string) string { return MigrationOwner + "/" + name }

func engineOf(d sqlb.Dialect) string { return sqlb.DialectName(d) }

func supported(engine string) error {
	switch engine {
	case EnginePostgres, EngineMySQL, EngineSQLite:
		return nil
	}
	return filesystem.Errorf(filesystem.CodeUnsupported, "records: engine %q is not supported", engine)
}

// Engine is the Store's engine name: EnginePostgres, EngineMySQL or
// EngineSQLite, for a plugin that declares its tables per engine
// (TypesFor).
func (s *Store) Engine() string { return engineOf(s.dialect) }

// Contributor is a plugin with tables of its own. It declares them in the
// shape its release needs, for the Store it is installed in (Store.Declare
// spells them for the Store's engine and table names), and the Store hands
// them to migrate.Auto under the plugin's owner.
type Contributor interface {
	Contribution(s *Store) (Contribution, error)
}

// Contribution is a plugin's tables as auto mode takes them: the
// migrate.Contribution (Owner the plugin's base owner, which the Store
// gives the instance suffix; Generation; Tables from Store.Declare;
// Statements for its data work) and, for a plugin that had numbered
// migrations, their frozen history.
type Contribution struct {
	migrate.Contribution
	// Numbered is the plugin's numbered migrations as the releases before
	// auto mode ran them, for the Store's engine and under the default
	// names, in the order they ran. The Store adopts the rows its earlier
	// ledgers hold for them (recorded under the plugin's Name) and checks
	// each against its statements; nothing runs. Empty for a plugin that
	// never had numbered migrations.
	Numbered []Migration
	// NotMade names the numbered migrations of Numbered this configuration
	// does not make: one only an option added, such as acl's
	// 0004_grants_level_key without WithLevelsPerSubject. The Store does not
	// record them in the earlier ledgers for the numbered releases
	// (LegacyLedger.Complete), so a numbered release with the same
	// configuration, which does not list them, reads its ledger as one it
	// made itself.
	NotMade []string
}

// Migration is one numbered migration as records' Migrate ran it before
// auto mode: frozen history, never run again. Its statements are exactly
// what ran, under the default table names, so adopting a database checks
// each recorded checksum against them.
type Migration struct {
	Name       string
	Statements []string
}

// Checksum is the checksum the ledger of records v0.1.2 and earlier
// (TableNameMigrations) recorded for the migration: SHA-256 over each
// statement followed by a NUL byte. Adopting that ledger checks each row
// against it.
func (m Migration) Checksum() string {
	h := sha256.New()
	for _, st := range m.Statements {
		h.Write([]byte(st))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// script is the migration as records v0.1.3 to v0.1.5 handed it to sqlb's
// ledger: each statement in the migration's transaction. Its
// migrate.Checksum is what TableNameLedger records.
func (m Migration) script() ddl.Script {
	out := make(ddl.Script, len(m.Statements))
	for i, st := range m.Statements {
		out[i] = ddl.Statement{SQL: st, Transactional: true}
	}
	return out
}

// instance is the owner suffix of a Store under WithTableNames (or
// WithTablePrefix): "@" and the name fs_files has there, empty under the
// default names.
func (s *Store) instance() string {
	if s.names == nil {
		return ""
	}
	return "@" + s.TableName(TableNameFiles)
}

// OwnerName is base's owner in this Store's ledger: base itself under the
// default table names, base + "@<name of fs_files>" under WithTableNames
// or WithTablePrefix (WithTablePrefix("app_") makes the core's owner
// "ubgo/filesystem/records@app_fs_files").
func (s *Store) OwnerName(base string) string { return base + s.instance() }

// part is one owner's contribution and the owner its numbered migrations
// were recorded under.
type part struct {
	legacyOwner string
	c           Contribution
}

// coreContribution is the core's tables: fs_files and fs_attachments in
// the shape migrations 0001 to 0007 left them.
func (s *Store) coreContribution() (Contribution, error) {
	t := TypesFor(s.Engine())
	return s.Contribute(MigrationOwner, Generation, numbered(s.Engine()),
		Table{
			Table: TableFiles,
			Columns: []ColumnSpec{
				Column(FileID, t.Key), Column(FileScope, t.Key), Column(FileDisk, t.Short), Column(FileKey, t.Long),
				Column(FileFilename, t.Text), Column(FileContentType, t.Text), Column(FileSize, t.Int), Column(FileSHA256, t.Short),
				Column(FileVisibility, t.Short), Column(FileMetadata, t.Doc), Column(FileCreatedAt, t.Timestamp), Column(FileDeletedAt, t.Timestamp),
				Column(FileUploadedBy, t.Key).Default(""),
				Column(FileStatus, t.Short).Default(StatusReady), Column(FileStatusDetail, t.Text).Default(""),
				Column(FileSourceChannel, t.Short).Default(""), Column(FileSourceClient, t.Text).Default(""), Column(FileSourceIP, t.Short).Default(""),
				Column(FileExpiresAt, t.Timestamp), Column(FileViewOnce, t.Int).Default(0),
				// Extra digests (upload.Policy.Checksums): nullable, so files
				// stored before them, and files without any, read nil.
				Column(FileChecksums, t.Doc),
			},
			PrimaryKey: []IndexColumn{Key(FileID)},
			Indexes: []Index{
				{Name: "fs_files_scope_created", Columns: []IndexColumn{Key(FileScope), Key(FileCreatedAt), Key(FileID)}},
				{Name: "fs_files_scope_sha256", Columns: []IndexColumn{Key(FileScope), Key(FileSHA256)}},
				// A retry job or an admin page lists one status of a large
				// scope ("every failed file of this tenant").
				{Name: "fs_files_scope_status", Columns: []IndexColumn{Key(FileScope), Key(FileStatus)}},
				// Shared objects (blobs.go): every deletion asks whether
				// another file still names the object, by disk and key.
				// MySQL caps an index key at 3072 bytes, so it indexes the
				// first objectKeyPrefix characters.
				{Name: "fs_files_object", Columns: []IndexColumn{Key(FileDisk), KeyPrefix(FileKey, objectKeyPrefix)}},
				// SweepExpired reads by expires_at across every scope.
				{Name: "fs_files_expires", Columns: []IndexColumn{Key(FileExpiresAt)}},
			},
		},
		Table{
			Table: TableAttachments,
			Columns: []ColumnSpec{
				Column(AttachmentID, t.Key), Column(AttachmentScope, t.Key), Column(AttachmentFileID, t.Key), Column(AttachmentOwnerType, t.Short),
				Column(AttachmentOwnerID, t.Key), Column(AttachmentRole, t.Short), Column(AttachmentPosition, t.Int), Column(AttachmentCreatedAt, t.Timestamp),
			},
			PrimaryKey: []IndexColumn{Key(AttachmentID)},
			Indexes: []Index{
				{Name: "fs_attachments_owner", Unique: true, Columns: []IndexColumn{
					Key(AttachmentScope), Key(AttachmentOwnerType), Key(AttachmentOwnerID), Key(AttachmentRole), Key(AttachmentFileID),
				}},
				{Name: "fs_attachments_file", Columns: []IndexColumn{Key(AttachmentFileID)}},
			},
		},
	)
}

// objectKeyPrefix is how many characters of storage_key MySQL indexes in
// fs_files_object: 255 utf8mb4 characters are 1020 bytes, which with the
// disk (256 bytes) stays under MySQL's 3072-byte key limit.
const objectKeyPrefix = 255

// parts is every owner the Store migrates, in order: the core, then each
// Contributor plugin in installation order, each owner given the Store's
// instance suffix.
func (s *Store) parts() ([]part, error) {
	core, err := s.coreContribution()
	if err != nil {
		return nil, err
	}
	out := []part{{legacyOwner: CoreOwner, c: core}}
	for _, p := range s.plugins {
		cp, ok := p.(Contributor)
		if !ok {
			continue
		}
		c, err := cp.Contribution(s)
		if err != nil {
			return nil, fmt.Errorf("records: plugin %q contribution: %w", p.Name(), err)
		}
		if c.Owner == "" {
			return nil, filesystem.Errorf(filesystem.CodeInvalidArgument, "records: plugin %q contributes no owner", p.Name())
		}
		out = append(out, part{legacyOwner: p.Name(), c: c})
	}
	for i := range out {
		out[i].c.Owner = s.OwnerName(out[i].c.Owner)
	}
	if err := s.checkDeclaredNames(out); err != nil {
		return nil, err
	}
	return out, nil
}

// checkDeclaredNames verifies WithTableNames over every name the owners
// of ps declare and every legacy ledger and lock table the Store reads:
// each maps to a valid identifier within the engine's limit
// (objectNameLimit), and no two map to one. The lock table is a name only
// on SQLite, the one engine whose numbered releases' lock is a table.
func (s *Store) checkDeclaredNames(ps []part) error {
	if s.names == nil {
		return nil
	}
	names := []string{TableNameLedger, TableNameMigrations}
	if s.Engine() == EngineSQLite {
		names = append(names, TableNameMigrationLock)
	}
	for _, p := range ps {
		for _, t := range p.c.Tables {
			d, err := t.Describe()
			if err != nil {
				continue // Auto reports a table that cannot describe itself
			}
			names = append(names, d.Name)
			for _, ix := range d.Indexes {
				names = append(names, ix.Name)
			}
		}
	}
	return s.checkMapped(names)
}

// Contributions returns the contribution of every owner Migrate applies:
// the core's (MigrationOwner), then each Contributor plugin's in installation
// order, under this Store's owner names (OwnerName). An application that
// migrates its other modules with contrib/migrate passes them in its one
// migrate.Auto call, with LegacyLedgers in its Config.Legacy, instead of
// calling Migrate.
func (s *Store) Contributions() ([]migrate.Contribution, error) {
	ps, err := s.parts()
	if err != nil {
		return nil, err
	}
	out := make([]migrate.Contribution, len(ps))
	for i, p := range ps {
		out[i] = p.c.Contribution
	}
	return out, nil
}

// LegacyLedgers returns Config.Legacy's entries for every owner of
// Contributions that had numbered migrations: the rows the numbered
// releases recorded in TableNameLedger (v0.1.3 to v0.1.5) and in
// TableNameMigrations (v0.1.0 to v0.1.2), under this Store's table names,
// each checked once against the migration it names and adopted as a
// baseline row of the owner. A row no numbered release wrote is reported
// as one a newer release ran. The old ledgers are only read, so a numbered
// release still starts beside this one, and the core's entry names the
// lock the numbered releases took (LegacyLedger.Lock), so the two never
// migrate at once.
func (s *Store) LegacyLedgers() ([]migrate.LegacyLedger, error) {
	ps, err := s.parts()
	if err != nil {
		return nil, err
	}
	return s.legacyLedgers(ps), nil
}

func (s *Store) legacyLedgers(ps []part) []migrate.LegacyLedger {
	var out []migrate.LegacyLedger
	for _, p := range ps {
		if len(p.c.Numbered) == 0 {
			continue
		}
		out = append(out, s.legacyFor(p)...)
	}
	return out
}

// legacyFor is p's two entries: TableNameLedger first, whose rows carry
// the time each migration first ran (v0.1.3 carried the earlier ledger's
// time over), then TableNameMigrations, whose rows are converted to the
// central ledger's checksum and time layout. The core's first entry names
// the lock the numbered releases took (numberedLock).
func (s *Store) legacyFor(p part) []migrate.LegacyLedger {
	from, to := p.legacyOwner, p.c.Owner
	known := make([]migrate.Migration, len(p.c.Numbered))
	byName := make(map[string]Migration, len(p.c.Numbered))
	for i, m := range p.c.Numbered {
		m = s.renamedMigration(m)
		byName[m.Name] = m
		known[i] = migrate.Migration{Owner: to, Name: m.Name, Script: m.script()}
	}
	// made is whether this configuration makes what m made.
	made := func(m migrate.Migration) bool { return !slices.Contains(p.c.NotMade, m.Name) }
	var lock migrate.LockConfig
	if from == CoreOwner {
		// The core's entry carries the numbered releases' lock, so it is
		// taken once per run whatever plugins are installed.
		lock = s.numberedLock()
	}
	return []migrate.LegacyLedger{
		{
			Table: s.TableName(TableNameLedger), Owner: to, Known: known, Lock: lock,
			Translate: func(r migrate.LegacyRow) (migrate.LegacyRow, error) {
				if r.Owner == from {
					r.Owner = to
				}
				return r, nil
			},
			// The row v0.1.3 to v0.1.5's Ledger.Apply wrote, under the old
			// owner; the table as Ledger.Apply creates it.
			Complete: &migrate.LegacyCompletion{Made: made, Row: func(m migrate.Migration, at time.Time) (migrate.LegacyRow, error) {
				return migrate.LegacyRow{Owner: from, Name: m.Name, Checksum: migrate.Checksum(m.Script), AppliedAt: at.UTC().Format(time.RFC3339Nano)}, nil
			}},
		},
		{
			Table: s.TableName(TableNameMigrations), Owner: to, Known: known,
			Translate: func(r migrate.LegacyRow) (migrate.LegacyRow, error) {
				if r.Owner != from {
					return r, nil
				}
				r.Owner = to
				if m, ok := byName[r.Name]; ok {
					// The row's own checksum is the one this ledger wrote;
					// it must match the frozen statements before it is
					// recorded under sqlb's checksum of them.
					if r.Checksum != m.Checksum() {
						return r, filesystem.Errorf(filesystem.CodeInvalidArgument, "records: %w: %s/%s (in %s)", migrate.ErrChecksumMismatch, from, r.Name, s.TableName(TableNameMigrations))
					}
					r.Checksum = migrate.Checksum(m.script())
				}
				at, err := parseLegacyTime(r.AppliedAt)
				if err != nil {
					return r, fmt.Errorf("records: %s/%s in %s: %w", from, r.Name, s.TableName(TableNameMigrations), err)
				}
				r.AppliedAt = at.UTC().Format(time.RFC3339Nano)
				return r, nil
			},
			// The row v0.1.0 to v0.1.2 wrote: the old owner, their
			// checksum of the frozen statements, applied_at as SQLite's
			// CURRENT_TIMESTAMP text, which every engine's column takes;
			// the table as they created it.
			Complete: &migrate.LegacyCompletion{
				Made: made,
				Row: func(m migrate.Migration, at time.Time) (migrate.LegacyRow, error) {
					old, ok := byName[m.Name]
					if !ok {
						return migrate.LegacyRow{}, fmt.Errorf("records: %s/%s is not a numbered migration of %s", from, m.Name, to)
					}
					return migrate.LegacyRow{Owner: from, Name: m.Name, Checksum: old.Checksum(), AppliedAt: at.UTC().Format(time.DateTime)}, nil
				},
				Create: []string{s.earlierLedgerDDL()},
			},
		},
	}
}

// earlierLedgerDDL is the CREATE TABLE of TableNameMigrations, the ledger
// of records v0.1.0 to v0.1.2, as those releases rendered it on the
// Store's engine, under the Store's name for it: what Complete creates
// when a database has no such table, so those releases read it as their
// own. Frozen; never edit it.
func (s *Store) earlierLedgerDDL() string {
	table := s.TableName(TableNameMigrations)
	switch s.Engine() {
	case EnginePostgres:
		return `CREATE TABLE IF NOT EXISTS "` + table + `" ("owner" TEXT NOT NULL, "name" TEXT NOT NULL, "checksum" TEXT NOT NULL, "applied_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("owner", "name"))`
	case EngineMySQL:
		return "CREATE TABLE IF NOT EXISTS `" + table + "` (`owner` VARCHAR(64) NOT NULL, `name` VARCHAR(191) NOT NULL, `checksum` VARCHAR(64) NOT NULL, `applied_at` DATETIME(6) NOT NULL, PRIMARY KEY (`owner`, `name`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`"
	}
	return `CREATE TABLE IF NOT EXISTS "` + table + `" ("owner" TEXT NOT NULL, "name" TEXT NOT NULL, "checksum" TEXT NOT NULL, "applied_at" TIMESTAMP NOT NULL, PRIMARY KEY ("owner", "name"))`
}

// numberedLockName is the name the Postgres advisory key of the numbered
// releases' migration lock was derived from; records v0.1.0 to v0.1.5 all
// took it.
const numberedLockName = "ubgo_filesystem_records_migrate"

// numberedMySQLLockName is the SQL expression naming the numbered
// releases' MySQL migration lock: a hash of the current database's name,
// so two databases on one server never shared it.
const numberedMySQLLockName = "CONCAT('ubgo_fs_migrate_', LEFT(SHA1(COALESCE(DATABASE(), '')), 32))"

// numberedLock is the lock records v0.1.0 to v0.1.5 took around their
// migrations, which every auto-mode run takes too (LegacyLedger.Lock), so a
// numbered release starting beside this one during the switch, on a fresh
// database, waits for it or it for the numbered release instead of both
// creating the same tables: the same advisory key on Postgres, the same
// per-database GET_LOCK name on MySQL (no Name spells it, so it is a Locker
// of its own), and the lock row of TableNameMigrationLock on SQLite
// (v0.1.3 to v0.1.5; earlier releases took none there). It waits
// WithMigrationLockWait on MySQL and SQLite, as the ledger's lock does.
func (s *Store) numberedLock() migrate.LockConfig {
	wait := s.lockWait
	if wait == 0 {
		wait = migrate.LockNoWait
	}
	switch s.Engine() {
	case EnginePostgres:
		return migrate.LockConfig{Name: numberedLockName}
	case EngineMySQL:
		return migrate.LockConfig{Locker: numberedMySQLLock{wait: s.lockWait}}
	}
	return migrate.LockConfig{Locker: migrate.TableLock{Dialect: s.dialect, Table: s.TableName(TableNameMigrationLock), StaleAfter: migrate.DefaultStaleAfter, Wait: wait}}
}

// numberedMySQLLock is the numbered releases' MySQL lock: GET_LOCK on
// numberedMySQLLockName, which the server computes for the connection's
// database, waiting at most wait (whole seconds; zero tries once).
type numberedMySQLLock struct{ wait time.Duration }

// Lock takes the lock, or fails with an error wrapping migrate.ErrLocked
// when the wait runs out.
func (m numberedMySQLLock) Lock(ctx context.Context, conn *sql.Conn) error {
	var got sql.NullInt64
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK("+numberedMySQLLockName+", ?)", int64(m.wait/time.Second)).Scan(&got); err != nil {
		return fmt.Errorf("records: the numbered releases' migration lock: %w", err)
	}
	if !got.Valid || got.Int64 != 1 {
		return fmt.Errorf("records: the numbered releases' migration lock: %w", migrate.ErrLocked)
	}
	return nil
}

// Unlock releases it.
func (numberedMySQLLock) Unlock(ctx context.Context, conn *sql.Conn) error {
	_, err := conn.ExecContext(ctx, "SELECT RELEASE_LOCK("+numberedMySQLLockName+")")
	return err
}

// renamedMigration is m under the Store's table names, as the numbered
// releases ran it under WithTableNames.
func (s *Store) renamedMigration(m Migration) Migration {
	if s.names == nil {
		return m
	}
	sts := make([]string, len(m.Statements))
	for i, st := range m.Statements {
		sts[i] = s.rename(st)
	}
	return Migration{Name: m.Name, Statements: sts}
}

// legacyTimeLayouts are the forms TableNameMigrations' applied_at reaches
// database/sql in: RFC 3339 from a driver that returns a time.Time, and
// each engine's text otherwise (Postgres timestamptz, MySQL DATETIME(6)
// read without parseTime, SQLite's CURRENT_TIMESTAMP).
var legacyTimeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05.999999999-07",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04:05.999999999",
}

// parseLegacyTime reads an applied_at of TableNameMigrations; a time
// without a zone is UTC, as every engine wrote it.
func parseLegacyTime(v string) (time.Time, error) {
	for _, l := range legacyTimeLayouts {
		if t, err := time.Parse(l, v); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("applied_at %q is not a time", v)
}

// MigrateConfig is the migrate.Config Migrate runs Auto with: the central
// ledger (migrate.DefaultLedgerTable) under its default lock, waiting
// WithMigrationLockWait for another run's lock on MySQL and SQLite, and
// LegacyLedgers. Use it with Contributions for migrate.PlanDB, Check,
// Inspect or the contrib/migrate command line, so they plan exactly as
// Migrate runs. An application with its own Config adds LegacyLedgers to
// its Legacy instead.
func (s *Store) MigrateConfig() (migrate.Config, error) {
	ps, err := s.parts()
	if err != nil {
		return migrate.Config{}, err
	}
	return s.migrateConfig(ps), nil
}

func (s *Store) migrateConfig(ps []part) migrate.Config {
	cfg := migrate.Config{Dialect: s.dialect, Legacy: s.legacyLedgers(ps)}
	if s.Engine() != EnginePostgres {
		// A zero wait is "wait for ever" to sqlb; records' zero has always
		// meant "fail at once if the lock is held".
		cfg.Ledger.Lock.Wait = s.lockWait
		if s.lockWait == 0 {
			cfg.Ledger.Lock.Wait = migrate.LockNoWait
		}
	}
	return cfg
}

// Migrate brings the database to this release's tables with migrate.Auto
// over Contributions and MigrateConfig, and returns what it did: on a
// fresh database it creates every table; on one a numbered release
// migrated it adopts that release's ledger rows and changes nothing; on
// one an auto-mode release migrated it applies what this release added.
// Every change commits with its ledger row under the ledger's lock, so
// several processes starting together apply each change once: the others
// wait and find the work done. It never drops anything.
//
// A lock held longer than WithMigrationLockWait (MySQL, SQLite) is
// CodeUnavailable; a contribution or a legacy row that cannot be used (a
// changed numbered migration, an invalid table name) is
// CodeInvalidArgument, and so is a database a newer release migrated or
// one Auto refuses to change, with the migrate error (ErrRefused,
// ErrNewerDatabase, ErrUnknownMigration) wrapped.
func (s *Store) Migrate(ctx context.Context) (migrate.Result, error) {
	ps, err := s.parts()
	if err != nil {
		return migrate.Result{}, err
	}
	cs := make([]migrate.Contribution, len(ps))
	for i, p := range ps {
		cs[i] = p.c.Contribution
	}
	res, err := migrate.Auto(ctx, s.db, s.migrateConfig(ps), cs...)
	return res, migrationError(err)
}

// MigrationSQL renders every table of Contributions as one SQL script
// (migrate.Install: each table and its indexes, in foreign-key order), for
// review or for applying with an external tool to an empty database. A
// later Migrate finds every table as declared and records only each
// owner's state.
func (s *Store) MigrationSQL() (string, error) {
	cs, err := s.Contributions()
	if err != nil {
		return "", err
	}
	script, err := migrate.Install(cs...)
	if err != nil {
		// Install reads no database: every error is about the declarations
		// (a table two owners declare, a table that cannot be built).
		return "", filesystem.Errorf(filesystem.CodeInvalidArgument, "records: %w", err)
	}
	var b strings.Builder
	for _, st := range script {
		if st.SkipIf != "" || st.MustReturnNoRows {
			return "", filesystem.Errorf(filesystem.CodeUnsupported, "records: statement %q needs a runner that honours its guard", st.SQL)
		}
		b.WriteString(st.SQL)
		b.WriteString(";\n")
	}
	return b.String(), nil
}

// migrationError gives the migrator's errors this module's codes: a
// contribution, a configuration or a legacy row that cannot be used, and a
// database Auto refuses to change (a newer release's, or a change it does
// not make), are CodeInvalidArgument, as a changed or unknown numbered
// migration always was; a lock held past the wait is CodeUnavailable.
// Anything else is returned as it is.
func migrationError(err error) error {
	var fe *filesystem.Error
	switch {
	case err == nil, errors.As(err, &fe):
		return err
	case errors.Is(err, migrate.ErrLocked), errors.Is(err, migrate.ErrLockTimeout):
		return filesystem.Errorf(filesystem.CodeUnavailable, "records: %w", err)
	case errors.Is(err, migrate.ErrInvalid), errors.Is(err, migrate.ErrChecksumMismatch), errors.Is(err, migrate.ErrBadMigration),
		errors.Is(err, migrate.ErrRefused), errors.Is(err, migrate.ErrNewerDatabase), errors.Is(err, migrate.ErrUnknownMigration):
		return filesystem.Errorf(filesystem.CodeInvalidArgument, "records: %w", err)
	}
	return fmt.Errorf("records: %w", err)
}
