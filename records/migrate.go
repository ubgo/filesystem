package records

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/sqlb"
	"github.com/ubgo/sqlb/contrib/migrate"
	"github.com/ubgo/sqlb/ddl"
)

// Engine names, as sqlb reports them.
const (
	EnginePostgres = sqlb.DialectPostgres
	EngineMySQL    = sqlb.DialectMySQL
	EngineSQLite   = sqlb.DialectSQLite
)

// CoreOwner owns the core migrations in the ledger; no plugin may use it.
const CoreOwner = "records"

// Migration is one named schema change owned by the core or a plugin. Name
// identifies it for ever; changing its Statements after it ran makes the
// next Migrate fail with CodeInvalidArgument rather than skip or re-run it.
// A migration needs at least one statement, and an owner names each of its
// migrations once.
//
// Migrate records migrations in the ledger of github.com/ubgo/sqlb's
// contrib/migrate (the table TableNameLedger), each statement running in
// the migration's transaction where the engine allows.
type Migration struct {
	Owner      string
	Name       string
	Statements []string
}

// Checksum is the checksum the ledger of records v0.1.2 and earlier
// (TableNameMigrations) recorded for the migration: SHA-256 over each
// statement followed by a NUL byte. Migrate checks it against that ledger's
// rows when it carries them over, so a migration edited after it ran is
// refused there too. The ledger Migrate writes now records sqlb's checksum
// of the same statements (migrate.Checksum), which also covers how each
// statement runs.
func (m Migration) Checksum() string {
	h := sha256.New()
	for _, st := range m.Statements {
		h.Write([]byte(st))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func engineOf(d sqlb.Dialect) string { return sqlb.DialectName(d) }

func supported(engine string) error {
	switch engine {
	case EnginePostgres, EngineMySQL, EngineSQLite:
		return nil
	}
	return filesystem.Errorf(filesystem.CodeUnsupported, "records: engine %q is not supported", engine)
}

// SQLTypes are each engine's spellings of the types fs_ tables use, so a
// plugin writing its own migration uses the same ones.
type SQLTypes struct {
	// Key is an ID or scope: indexed, up to 191 characters (MySQL's indexed
	// utf8mb4 width).
	Key string
	// Short is an owner type or role: indexed, up to 64 characters, so a
	// composite unique index stays under MySQL's 3072-byte limit.
	Short string
	// Text is a display string up to 255 characters.
	Text string
	// Long is up to 1024 characters (a storage key), not indexed.
	Long string
	// Int is a 64-bit integer.
	Int string
	// Timestamp is a UTC instant with microsecond precision.
	Timestamp string
	// Doc is large text such as JSON, not indexed.
	Doc string
}

// TypesFor returns the spellings for a supported engine.
func TypesFor(engine string) SQLTypes {
	switch engine {
	case EngineMySQL:
		return SQLTypes{Key: "VARCHAR(191)", Short: "VARCHAR(64)", Text: "VARCHAR(255)", Long: "VARCHAR(1024)", Int: "BIGINT", Timestamp: "DATETIME(6)", Doc: "MEDIUMTEXT"}
	case EngineSQLite:
		return SQLTypes{Key: "TEXT", Short: "TEXT", Text: "TEXT", Long: "TEXT", Int: "INTEGER", Timestamp: "TIMESTAMP", Doc: "TEXT"}
	}
	return SQLTypes{Key: "TEXT", Short: "TEXT", Text: "TEXT", Long: "TEXT", Int: "BIGINT", Timestamp: "TIMESTAMPTZ", Doc: "TEXT"}
}

// objectKeyPrefix is how many characters of storage_key MySQL indexes in
// fs_files_object: 255 utf8mb4 characters are 1020 bytes, which with the
// disk (256 bytes) stays under MySQL's 3072-byte key limit.
const objectKeyPrefix = 255

// coreMigrations creates the fs_ tables for a supported engine, built
// with sqlb/ddl from the typed columns the queries use (see DDL).
func coreMigrations(engine string) ([]Migration, error) {
	t := TypesFor(engine)
	tables, err1 := NewDDL(engine).CreateTable(Table{
		Table: TableFiles,
		Columns: []ddl.ColumnSpec{
			Column(FileID, t.Key), Column(FileScope, t.Key), Column(FileDisk, t.Short), Column(FileKey, t.Long),
			Column(FileFilename, t.Text), Column(FileContentType, t.Text), Column(FileSize, t.Int), Column(FileSHA256, t.Short),
			Column(FileVisibility, t.Short), Column(FileMetadata, t.Doc), Column(FileCreatedAt, t.Timestamp), Column(FileDeletedAt, t.Timestamp),
		},
		PrimaryKey: []ddl.ColumnRef{FileID},
		Indexes: []Index{
			{Name: "fs_files_scope_created", Columns: []IndexColumn{Key(FileScope), Key(FileCreatedAt), Key(FileID)}},
			{Name: "fs_files_scope_sha256", Columns: []IndexColumn{Key(FileScope), Key(FileSHA256)}},
		},
	}).CreateTable(Table{
		Table: TableAttachments,
		Columns: []ddl.ColumnSpec{
			Column(AttachmentID, t.Key), Column(AttachmentScope, t.Key), Column(AttachmentFileID, t.Key), Column(AttachmentOwnerType, t.Short),
			Column(AttachmentOwnerID, t.Key), Column(AttachmentRole, t.Short), Column(AttachmentPosition, t.Int), Column(AttachmentCreatedAt, t.Timestamp),
		},
		PrimaryKey: []ddl.ColumnRef{AttachmentID},
		Indexes: []Index{
			{Name: "fs_attachments_owner", Unique: true, Columns: []IndexColumn{
				Key(AttachmentScope), Key(AttachmentOwnerType), Key(AttachmentOwnerID), Key(AttachmentRole), Key(AttachmentFileID),
			}},
			{Name: "fs_attachments_file", Columns: []IndexColumn{Key(AttachmentFileID)}},
		},
	}).Statements()
	uploadedBy, err2 := NewDDL(engine).AddColumn(TableFiles, Column(FileUploadedBy, t.Key).Default("")).Statements()
	status, err3 := NewDDL(engine).
		AddColumn(TableFiles, Column(FileStatus, t.Short).Default(StatusReady)).
		AddColumn(TableFiles, Column(FileStatusDetail, t.Text).Default("")).
		// A retry job or an admin page lists one status of a large scope
		// ("every failed file of this tenant").
		CreateIndex(TableFiles, Index{Name: "fs_files_scope_status", Columns: []IndexColumn{Key(FileScope), Key(FileStatus)}}).
		Statements()
	// Shared objects (blobs.go): every deletion asks whether another file
	// still names the object, by disk and key. MySQL caps an index key at
	// 3072 bytes, so it indexes the first objectKeyPrefix characters.
	object, err4 := NewDDL(engine).
		CreateIndex(TableFiles, Index{Name: "fs_files_object", Columns: []IndexColumn{Key(FileDisk), KeyPrefix(FileKey, objectKeyPrefix)}}).
		Statements()
	source, err5 := NewDDL(engine).
		AddColumn(TableFiles, Column(FileSourceChannel, t.Short).Default("")).
		AddColumn(TableFiles, Column(FileSourceClient, t.Text).Default("")).
		AddColumn(TableFiles, Column(FileSourceIP, t.Short).Default("")).
		Statements()
	// SweepExpired reads by expires_at across every scope.
	expiry, err6 := NewDDL(engine).
		AddColumn(TableFiles, Column(FileExpiresAt, t.Timestamp)).
		AddColumn(TableFiles, Column(FileViewOnce, t.Int).Default(0)).
		CreateIndex(TableFiles, Index{Name: "fs_files_expires", Columns: []IndexColumn{Key(FileExpiresAt)}}).
		Statements()
	// Extra digests (upload.Policy.Checksums): nullable, so files stored
	// before it, and files without any, read nil.
	checksums, err7 := NewDDL(engine).AddColumn(TableFiles, Column(FileChecksums, t.Doc)).Statements()
	return []Migration{
		{Owner: CoreOwner, Name: "0001_files_and_attachments", Statements: tables},
		{Owner: CoreOwner, Name: "0002_files_uploaded_by", Statements: uploadedBy},
		{Owner: CoreOwner, Name: "0003_files_status", Statements: status},
		{Owner: CoreOwner, Name: "0004_files_object", Statements: object},
		{Owner: CoreOwner, Name: "0005_files_source", Statements: source},
		{Owner: CoreOwner, Name: "0006_files_expiry", Statements: expiry},
		{Owner: CoreOwner, Name: "0007_files_checksums", Statements: checksums},
	}, errors.Join(err1, err2, err3, err4, err5, err6, err7)
}

// Migrations returns every migration in apply order: the core's, then each
// plugin's in installation order.
func (s *Store) Migrations() ([]Migration, error) {
	engine := engineOf(s.dialect)
	// The core is the first source, owned by CoreOwner; each Migrator
	// plugin follows, in installation order, through the same checks.
	type source struct {
		owner string
		list  func(engine string) ([]Migration, error)
	}
	sources := []source{{CoreOwner, coreMigrations}}
	for _, p := range s.plugins {
		if mg, ok := p.(Migrator); ok {
			sources = append(sources, source{p.Name(), mg.Migrations})
		}
	}
	var out []Migration
	for _, src := range sources {
		ms, err := src.list(engine)
		if err != nil {
			return nil, fmt.Errorf("records: %q migrations: %w", src.owner, err)
		}
		for _, m := range ms {
			if m.Owner != src.owner {
				return nil, filesystem.Errorf(filesystem.CodeInvalidArgument, "records: %q ships a migration owned by %q", src.owner, m.Owner)
			}
		}
		out = append(out, ms...)
	}
	return s.renamed(out)
}

// renamed applies WithTableNames to every statement of ms, after checking
// that the mapping gives every name ms and the ledger create a valid,
// distinct one. Without a mapping it returns ms as built.
func (s *Store) renamed(ms []Migration) ([]Migration, error) {
	if s.names == nil {
		return ms, nil
	}
	// The ledger, its SQLite lock and the earlier ledger Migrate reads are
	// mapped too, so they are checked with everything else.
	all := []string{TableNameLedger, TableNameMigrationLock, TableNameMigrations}
	for _, m := range ms {
		all = append(all, m.Statements...)
	}
	if err := s.checkNames(all); err != nil {
		return nil, err
	}
	out := make([]Migration, len(ms))
	for i, m := range ms {
		sts := make([]string, len(m.Statements))
		for j, st := range m.Statements {
			sts[j] = s.rename(st)
		}
		out[i] = Migration{Owner: m.Owner, Name: m.Name, Statements: sts}
	}
	return out, nil
}

// ledgerMigrations is ms as the ledger's migrations: each statement runs in
// the migration's transaction, where the engine has transactional DDL, and
// commits with the row recording it. MySQL commits DDL implicitly, so there
// a failure part-way leaves the change without its row; every statement
// DDL builds can run again (see DDL), which is what makes the next Migrate
// safe.
func ledgerMigrations(ms []Migration) []migrate.Migration {
	out := make([]migrate.Migration, len(ms))
	for i, m := range ms {
		script := make(ddl.Script, len(m.Statements))
		for j, st := range m.Statements {
			script[j] = ddl.Statement{SQL: st, Transactional: true}
		}
		out[i] = migrate.Migration{Owner: m.Owner, Name: m.Name, Script: script}
	}
	return out
}

// ledger is the Store's migration ledger, under its table names, held by
// lock (nil: the caller holds the lock itself).
func (s *Store) ledger(lock migrate.Locker) (migrate.Ledger, error) {
	l, err := migrate.NewLedger(s.dialect, s.TableName(TableNameLedger), lock)
	if err != nil {
		return migrate.Ledger{}, migrationError(err)
	}
	return l, nil
}

// MigrationSQL renders every migration as one SQL script, for review or for
// applying with an external tool. The script creates the ledger table
// (TableNameLedger) first and records each migration in it after its
// statements, with the statements sqlb's ledger itself runs, so a later
// Migrate sees the script's migrations as applied instead of running them
// again. Every migration is recorded at one instant, the Store's clock when
// the script is rendered, so the text is the same for a fixed clock.
//
// It reads no database, so it renders every migration: apply it once, to a
// database Migrate has not set up. A database Migrate already set up, by
// this release or by one that kept the earlier ledger (TableNameMigrations),
// moves forward with Migrate, which runs only what is missing.
func (s *Store) MigrationSQL() (string, error) {
	ms, err := s.Migrations()
	if err != nil {
		return "", err
	}
	at := s.clock()
	l, err := s.ledger(nil)
	if err != nil {
		return "", err
	}
	l = l.WithClock(func() time.Time { return at })
	// Script is what Apply would run on an empty ledger: the ledger's
	// table, then each migration's statements followed by the row
	// recording it. It refuses the migrations Apply refuses.
	lms := ledgerMigrations(ms)
	script, err := l.Script(lms...)
	if err != nil {
		return "", migrationError(err)
	}
	table, err := l.TableScript()
	if err != nil {
		return "", migrationError(err)
	}
	var b strings.Builder
	b.WriteString("-- " + s.TableName(TableNameLedger) + " (the ledger Migrate reads)\n")
	if err := writeStatements(&b, script[:len(table)]); err != nil {
		return "", err
	}
	b.WriteString("\n")
	rest := script[len(table):]
	for _, m := range lms {
		n := len(m.Script) + 1 // the statements, then the row recording them
		fmt.Fprintf(&b, "-- %s %s\n", m.Owner, m.Name)
		if err := writeStatements(&b, rest[:n]); err != nil {
			return "", err
		}
		b.WriteString("\n")
		rest = rest[n:]
	}
	return b.String(), nil
}

// writeStatements writes each statement followed by ";\n". A statement
// whose flags plain text cannot carry (a SkipIf guard, a check that must
// return no rows) is refused rather than written unguarded; the
// statements records builds carry none (MySQL guards are spelled out in
// SQL, see DDL), so this holds as long as that stays true.
func writeStatements(b *strings.Builder, script ddl.Script) error {
	for _, st := range script {
		if st.SkipIf != "" || st.MustReturnNoRows {
			return filesystem.Errorf(filesystem.CodeUnsupported, "records: statement %q needs a runner that honours its guard", st.SQL)
		}
		b.WriteString(st.SQL)
		b.WriteString(";\n")
	}
	return nil
}

// migrationLockName is the name the Postgres advisory-lock key is derived
// from. records v0.1.2 and earlier took the same key, so an instance still
// on such a release and one on this release never migrate at once.
const migrationLockName = "ubgo_filesystem_records_migrate"

// mysqlLockName is the SQL expression naming the MySQL migration lock of
// the current database. MySQL lock names are server-wide (Postgres
// advisory locks are per database) and at most 64 characters, so the name
// carries a hash of the database name: two databases on one server, such
// as two apps, migrate independently instead of failing each other's
// bounded wait. It is the name records v0.1.2 and earlier used.
const mysqlLockName = "CONCAT('ubgo_fs_migrate_', LEFT(SHA1(COALESCE(DATABASE(), '')), 32))"

// mysqlLock is the MySQL migration lock: GET_LOCK on mysqlLockName, which
// the server computes for the current database, waiting at most wait
// (whole seconds). sqlb's MySQLNamedLock takes a literal name, and this
// name depends on the database the connection is in.
type mysqlLock struct{ wait time.Duration }

// Lock takes the lock or fails with CodeUnavailable when the wait runs out.
func (m mysqlLock) Lock(ctx context.Context, conn *sql.Conn) error {
	var got sql.NullInt64
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK("+mysqlLockName+", ?)", int64(m.wait/time.Second)).Scan(&got); err != nil {
		return fmt.Errorf("records: migration lock: %w", err)
	}
	if !got.Valid || got.Int64 != 1 {
		return filesystem.Errorf(filesystem.CodeUnavailable, "records: another process holds the migration lock")
	}
	return nil
}

// Unlock releases it.
func (mysqlLock) Unlock(ctx context.Context, conn *sql.Conn) error {
	_, err := conn.ExecContext(ctx, "SELECT RELEASE_LOCK("+mysqlLockName+")")
	return err
}

// boundedLock is a lock whose wait is cut off after wait, so a lock held
// by a stuck process fails the deploy with CodeUnavailable instead of
// hanging it. Only the wait is bounded: the migration itself runs on the
// caller's context.
type boundedLock struct {
	migrate.Locker
	wait time.Duration
}

// Lock waits at most b.wait.
func (b boundedLock) Lock(ctx context.Context, conn *sql.Conn) error {
	wctx, cancel := context.WithTimeout(ctx, b.wait)
	defer cancel()
	err := b.Locker.Lock(wctx, conn)
	if errors.Is(err, migrate.ErrLocked) && ctx.Err() == nil {
		return filesystem.Errorf(filesystem.CodeUnavailable, "records: another process holds the migration lock: %w", err)
	}
	return err
}

// migrationLock is the cross-process lock Migrate holds: the advisory lock
// on Postgres (no bound, as before), the per-database named lock on MySQL
// and a lock row in TableNameMigrationLock on SQLite, both bounded by
// WithMigrationLockWait.
func (s *Store) migrationLock() migrate.Locker {
	switch engineOf(s.dialect) {
	case EnginePostgres:
		return migrate.EngineLock(s.dialect, migrationLockName)
	case EngineMySQL:
		return mysqlLock{wait: s.lockWait}
	}
	return boundedLock{
		Locker: migrate.TableLock{Dialect: s.dialect, Table: s.TableName(TableNameMigrationLock), StaleAfter: migrate.DefaultStaleAfter},
		wait:   s.lockWait,
	}
}

// migrationError gives the ledger's errors this module's codes: a changed
// or malformed migration is CodeInvalidArgument, a lock held past the wait
// CodeUnavailable. Anything else is returned as it is.
func migrationError(err error) error {
	var fe *filesystem.Error
	switch {
	case err == nil, errors.As(err, &fe):
		return err
	case errors.Is(err, migrate.ErrChecksumMismatch), errors.Is(err, migrate.ErrBadMigration), errors.Is(err, migrate.ErrUnknownMigration):
		return filesystem.Errorf(filesystem.CodeInvalidArgument, "records: %w", err)
	case errors.Is(err, migrate.ErrLocked):
		return filesystem.Errorf(filesystem.CodeUnavailable, "records: %w", err)
	}
	return fmt.Errorf("records: %w", err)
}

// Migrate applies every migration the ledger has not recorded and returns
// the ones it applied, as "owner/name". It holds a cross-process lock while
// it works (an advisory lock on Postgres, GET_LOCK on MySQL, a lock row on
// SQLite, where every transaction also begins IMMEDIATE), so several
// processes starting together, on any engine, apply each migration once:
// the others wait and find the work done. A migration whose statements
// changed after it ran stops Migrate with CodeInvalidArgument; a lock held
// longer than WithMigrationLockWait (MySQL, SQLite) is CodeUnavailable.
//
// A database migrated by records v0.1.2 or earlier, whose ledger is
// TableNameMigrations, is carried over on the first Migrate: each migration
// that ledger records is checked against its checksum (Migration.Checksum)
// and recorded in the new ledger as applied, at the time it originally ran,
// without running again; then whatever is still missing runs. The earlier
// table is read, never written or dropped; drop it by hand once no
// instance of an earlier release is left. Carrying over is repeatable, so
// a first Migrate that stopped part-way finishes on the next one.
func (s *Store) Migrate(ctx context.Context) ([]string, error) {
	ms, err := s.Migrations()
	if err != nil {
		return nil, err
	}
	lms := ledgerMigrations(ms)
	if engineOf(s.dialect) == EngineSQLite {
		return s.migrateSQLite(ctx, ms, lms)
	}
	// Postgres and MySQL: one lock, the one earlier releases took,
	// is held across reading the earlier ledger, carrying it over and
	// applying the rest, so an instance of an earlier release migrating at
	// the same moment cannot slip a migration in between.
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()
	lock := s.migrationLock()
	if err := lock.Lock(ctx, conn); err != nil {
		return nil, migrationError(err)
	}
	defer func() {
		// A session lock that could not be released must not go back to
		// the pool with its connection, where it would stay held: the
		// connection is discarded instead, and the server releases the
		// lock when the session ends. Migrate's own result stands.
		if err := lock.Unlock(context.WithoutCancel(ctx), conn); err != nil {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
	}()
	l, err := s.ledger(nil)
	if err != nil {
		return nil, err
	}
	if err := s.carryOver(ms, func(read migrate.PrepareRan) error {
		_, err := l.AdoptPrepared(ctx, conn, read, lms...)
		return err
	}); err != nil {
		return nil, err
	}
	done, err := l.Apply(ctx, conn, lms...)
	return done, migrationError(err)
}

// migrateSQLite is Migrate on SQLite, through the ledger's own connection
// handling: opening a connection to a file another process is switching to
// WAL is refused for contention, and the ledger waits that out. Each call
// takes the lock row; earlier releases took no lock on SQLite, so there is
// no earlier instance to keep out between them. The earlier ledger is read
// on the connection the ledger pinned, under its lock, so that read waits
// with it too, whatever journal mode the DSN sets.
func (s *Store) migrateSQLite(ctx context.Context, ms []Migration, lms []migrate.Migration) ([]string, error) {
	l, err := s.ledger(s.migrationLock())
	if err != nil {
		return nil, err
	}
	if err := s.carryOver(ms, func(read migrate.PrepareRan) error {
		_, err := l.AdoptPreparedDB(ctx, s.db, read, lms...)
		return err
	}); err != nil {
		return nil, err
	}
	done, err := l.ApplyDB(ctx, s.db, lms...)
	return done, migrationError(err)
}

// carryOver moves a database off the earlier ledger (TableNameMigrations):
// adopt runs one of the ledger's AdoptPrepared forms with the step it is
// given, which the ledger calls on its own connection, under its lock, and
// which reads the earlier ledger there. A database without it answers that
// nothing ran (never a nil Ran, which would adopt everything). When reading
// the earlier ledger fails, its own error is returned as readEarlierLedger
// built it; any other error is the ledger's, coded.
func (s *Store) carryOver(ms []Migration, adopt func(migrate.PrepareRan) error) error {
	var readErr error
	err := adopt(func(ctx context.Context, conn *sql.Conn) (migrate.Ran, error) {
		earlier, err := s.readEarlierLedger(ctx, conn, ms)
		if err != nil {
			readErr = err
			return nil, err
		}
		return earlier.ran, nil
	})
	if readErr != nil {
		return readErr
	}
	return migrationError(err)
}

// earlierLedger is what the ledger of records v0.1.2 and earlier
// (TableNameMigrations) records: when each migration ran, by owner and
// name, for the migrations the Store still has.
type earlierLedger map[[2]string]time.Time

// ran answers the ledger's Adopt: a migration the earlier ledger records
// ran at the time it records.
func (e earlierLedger) ran(m migrate.Migration) (time.Time, bool) {
	at, ok := e[[2]string{m.Owner, m.Name}]
	return at, ok
}

// readEarlierLedger reads TableNameMigrations, if the database has it, and
// checks each row against the migration of the same owner and name with
// the checksum that ledger used: one that differs is CodeInvalidArgument,
// before anything is recorded. A row for a migration the Store no longer
// has (a plugin removed) is left alone, as the earlier ledger left it.
func (s *Store) readEarlierLedger(ctx context.Context, conn *sql.Conn, ms []Migration) (earlierLedger, error) {
	table := s.TableName(TableNameMigrations)
	var exists bool
	var err error
	switch engineOf(s.dialect) {
	case EnginePostgres:
		err = conn.QueryRowContext(ctx, "SELECT to_regclass($1) IS NOT NULL", table).Scan(&exists)
	case EngineMySQL:
		err = conn.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?)", table).Scan(&exists)
	default:
		err = conn.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)", table).Scan(&exists)
	}
	if err != nil {
		return nil, fmt.Errorf("records: look for the earlier ledger %s: %w", table, err)
	}
	if !exists {
		return nil, nil
	}
	rows, err := conn.QueryContext(ctx, "SELECT owner, name, checksum, applied_at FROM "+table)
	if err != nil {
		return nil, fmt.Errorf("records: read the earlier ledger %s: %w", table, err)
	}
	defer func() { _ = rows.Close() }()
	byID := make(map[[2]string]Migration, len(ms))
	for _, m := range ms {
		byID[[2]string{m.Owner, m.Name}] = m
	}
	out := earlierLedger{}
	for rows.Next() {
		var owner, name, sum string
		var at time.Time
		if err := rows.Scan(&owner, &name, &sum, &at); err != nil {
			return nil, fmt.Errorf("records: read the earlier ledger %s: %w", table, err)
		}
		m, ok := byID[[2]string{owner, name}]
		if !ok {
			continue
		}
		if sum != m.Checksum() {
			return nil, filesystem.Errorf(filesystem.CodeInvalidArgument, "records: %w: %s/%s (in %s)", migrate.ErrChecksumMismatch, owner, name, table)
		}
		out[[2]string{owner, name}] = at.UTC()
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("records: read the earlier ledger %s: %w", table, err)
	}
	return out, nil
}
