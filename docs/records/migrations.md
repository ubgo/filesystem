# Migrations

The records module declares its tables once, in the shape the release needs, and every plugin with a table declares its own beside them. [`github.com/ubgo/sqlb`'s auto mode](https://github.com/ubgo/sqlb/tree/main/contrib/migrate#auto-mode) compares those declarations with the live database and makes the safe changes, recording each one in one central ledger. This page covers running it at start-up (`Migrate`), passing the module's tables to an application's own `migrate.Auto` call, rendering them as a script (`MigrationSQL`), several instances starting together, a release that changes a table, declaring the tables of a plugin of your own, other table names, and the move from the numbered migrations of `records` `v0.1.0` to `v0.1.5`. Read it before your first production deploy, and before you write a plugin with a table.

## Before you start

- A Store, as built in [Files](files.md).
- The example is [`examples/records-migrations`](../../examples/records-migrations): a Store with a small `notes` plugin in two releases, and an application that migrates its own table in the same run. `go run ./records-migrations` in `examples/` prints the demo; `go run ./records-migrations sql` prints the SQLite script; `go test ./records-migrations` checks both.

## Step 1 — Migrate on start

`Migrate(ctx)` is `migrate.Auto` over the Store's contributions: the core's tables (`fs_files`, `fs_attachments`, owner `ubgo/filesystem/records`), then each installed plugin's, in installation order. It creates what the database lacks, adds what a release declared since (a column, an index), changes nothing on a database already in shape, and returns the `migrate.Result`: every change applied, every row it adopted from the ledgers of the numbered releases ([Moving from the numbered migrations](#moving-from-the-numbered-migrations)), and what it left in place.

<!-- ds:block id=newstore-2dna975c -->
**newStore** · [`examples/records-migrations/main.go:106-116`](../../examples/records-migrations/main.go#L106-L116)

```go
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
```
<!-- /ds:block hash=b0aa98 -->

<!-- ds:block id=migrateonstart-cjhttfvq -->
**migrateOnStart** · [`examples/records-migrations/main.go:122-125`](../../examples/records-migrations/main.go#L122-L125)

```go
func migrateOnStart(ctx context.Context, s *records.Store) ([]string, error) {
	res, err := s.Migrate(ctx)
	return applied(res), err
}
```
<!-- /ds:block hash=913c2c -->

Check: the first start prints ``first start applied: [acme/notes: table "app_file_notes" ubgo/filesystem/records: table "fs_attachments" ubgo/filesystem/records: table "fs_files"]``, the second `second start applied: []`. Running it on every start is the intended use: with nothing to do it reads the ledger and the catalogue and writes nothing.

What `Migrate` does, step by step (sqlb's [Auto mode](https://github.com/ubgo/sqlb/tree/main/contrib/migrate#auto-mode) has the whole contract):

1. Validates every contribution before it uses a connection: an invalid table name, two owners declaring one table, a plugin with no owner are `invalid_argument` with nothing run.
2. Takes the migration lock (step 4) and brings the ledger `sqlb_migrations` to its current shape.
3. For each owner, adopts the rows the numbered releases recorded for it (`Store.LegacyLedgers`), once, as baseline rows; nothing runs again.
4. Reads the owner's tables from the catalogue, compares them with its declarations, and applies each safe change in a transaction of its own with its ledger row (on MySQL, which commits DDL at once, the row follows the change).
5. Records, in each earlier ledger, every numbered migration it lacks for the owner, as the numbered releases wrote it, creating the ledger when it is not there (`LegacyLedger.Complete`), so a numbered release started on the database afterwards finds every migration done; on a database a numbered release set up there is nothing to write.
6. Records the owner's state (its declarations' checksum and generation) last, and only when it moved, so a second start writes nothing.

A database a newer release migrated is judged by generation ([Step 5](#step-5--a-release-that-changes-a-table)); a change auto mode does not make in place (a primary key that differs, a `NOT NULL` column with no default added to a table that may have rows) refuses the owner with `invalid_argument`, naming every refusal, and none of that owner's changes run.

## The tables the core declares

| Table | Columns | Indexes |
|---|---|---|
| `fs_files` | `id`, `scope`, `disk`, `storage_key`, `filename`, `content_type`, `size`, `sha256`, `visibility`, `metadata` (JSON text), `created_at`, `deleted_at` (null while live), `uploaded_by`, `status` (`ready`, `processing`, `failed`), `status_detail`, `source_channel`, `source_client`, `source_ip`, `expires_at`, `view_once`, `checksums` (JSON text, null without extra digests) | `(scope, created_at, id)` for listings, `(scope, sha256)` for duplicate lookups, `(scope, status)` for one processing status, `(disk, storage_key)` for shared objects (the first 255 characters of the key on MySQL), `(expires_at)` for `SweepExpired` |
| `fs_attachments` | `id`, `scope`, `file_id`, `owner_type`, `owner_id`, `role`, `position`, `created_at` | unique `(scope, owner_type, owner_id, role, file_id)`, `(file_id)` |
| `sqlb_migrations` | sqlb's central ledger: one row per change, adopted row and owner state | primary key `(owner, name)` |
| `sqlb_migrations_lock` | SQLite only: one row while a run holds the lock | primary key `id` |
| `fs_sqlb_migrations`, `fs_migrations` | The numbered releases' ledgers: read once to adopt their rows; on a database `Migrate` set up (or brought forward), created and given every numbered migration they lack (step 5), so a numbered release reads them complete | primary key `(owner, name)` |
| `fs_sqlb_migrations_lock` | SQLite only: the numbered releases' lock row, which every run takes too (step 4) | primary key `id` |

Every statement names the tables unqualified, so they live wherever the Store's connection points: put them in a Postgres schema of your own with `search_path=storage` (that schema alone) in the pgx DSN, a MySQL database per connection, or a SQLite file per Store. The Postgres and MySQL test suites run every test this way, each in a schema or database of its own.

There are no foreign keys between them or to your tables: the Store keeps them consistent, and your owner rows live in tables it never reads. On MySQL every table is ``ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin` ``, so keys and names compare byte for byte: with MySQL's default collation `a.png` would equal `A.png`. The declarations state that collation, so auto mode compares it: a table whose default collation drifted is reported, never adopted in silence, and so is a column collation a declaration does not state. Identifiers are quoted on every engine, since the statements are built by `sqlb/ddl`.

## Step 2 — The application's one Auto

An application that migrates its own tables, or other modules, with auto mode makes one `migrate.Auto` call over every contribution instead of calling `Migrate`, so the whole database is on one ledger: the Store's `Contributions`, its own, and the Store's `LegacyLedgers` in `Config.Legacy`.

<!-- ds:block id=appstart-rveiwcfo -->
**appStart** · [`examples/records-migrations/main.go:145-161`](../../examples/records-migrations/main.go#L145-L161)

```go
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
```
<!-- /ds:block hash=10bfb6 -->

Check: the demo's last start prints ``the app's one Auto applied: [acme/app: table "app_posts"]``: the module's tables were already in shape, so only the application's is created. Both calls share the ledger and its lock, so an application can move from `Migrate` to its own `Auto` from one release to the next, and back. `Store.MigrateConfig` is the `migrate.Config` `Migrate` runs with: pass it, with `Contributions`, to `migrate.PlanDB`, `Check` or `Inspect`, or to the [command line](https://github.com/ubgo/sqlb/tree/main/contrib/migrate#the-command-line) an application embeds, so they plan exactly as `Migrate` runs. The `adapters/sqlblob` driver hands over its table the same way (`Driver.Contribution`, [sqlblob](../adapters/sqlblob.md)).

## Step 3 — Render the script instead

`MigrationSQL()` returns every declared table and index as one script, in foreign-key order (`migrate.Install`), without touching the database. Use it to review a release's schema, or to create it with an external tool when your deploy process requires one.

<!-- ds:block id=script-54jkpwk3 -->
**script** · [`examples/records-migrations/main.go:166-168`](../../examples/records-migrations/main.go#L166-L168)

```go
func script(s *records.Store) (string, error) {
	return s.MigrationSQL()
}
```
<!-- /ds:block hash=9307cd -->

The script records nothing: a later `Migrate` finds every table as declared and writes only each owner's state row, so you can switch between the two. It is for an empty database; a database already set up moves forward with `Migrate`, which makes only what is missing. On Postgres and SQLite the tables and indexes say `IF NOT EXISTS`, as every numbered release wrote them; MySQL has no `CREATE INDEX IF NOT EXISTS`, so there they are plain `CREATE` statements. The module's tests compare the script on every engine with checked-in files (`records/testdata/install_<engine>.sql`), so a change to the declared DDL is a reviewed choice, never a side effect.

## Step 4 — Several instances at once

`Migrate` takes the ledger's lock before each change and reads the ledger again under it, so instances starting together apply each change once: the others wait and find the work done.

| Engine | Lock | Waiting |
|---|---|---|
| Postgres | a transaction-level advisory lock named after the ledger (`sqlb_migrations`) | without a bound; the server releases it when the holder's transaction ends |
| MySQL | `GET_LOCK` named after the ledger and the connection's database, so two applications on one server, each in its own database, never wait on each other's runs | at most `WithMigrationLockWait` (whole seconds; default `records.DefaultMigrationLockWait`, 60s; 0 fails at once). A lock still held after that is `unavailable` |
| SQLite | a row in `sqlb_migrations_lock` | at most `WithMigrationLockWait`, then `unavailable`. A row left by a process that crashed mid-run is taken over after 15 minutes (`migrate.DefaultStaleAfter`); delete it by hand to go on sooner |

Every run also takes the lock the numbered releases (`v0.1.0` to `v0.1.5`) took around their migrations, named in the core's `Store.LegacyLedgers` entry (`LegacyLedger.Lock`): the advisory key of `ubgo_filesystem_records_migrate` on Postgres, `GET_LOCK` on a hash of the database's name on MySQL, the row of `fs_sqlb_migrations_lock` on SQLite, waited for like the ledger's. A numbered release starting beside this one during the switch, on a fresh database, therefore waits for it or it for the numbered release, instead of both creating the same tables (on MySQL, whose DDL commits at once, one of the two failed every time before). The module's tests race the two ten times on every engine, and hold the old lock to see `Migrate` wait.

A negative wait makes `records.New` fail with `invalid_argument`. On SQLite, two processes migrating one fresh file at the same moment both succeed and create each table once, whether the DSN sets only a busy timeout (`_pragma=busy_timeout(5000)`) or also `journal_mode(WAL)`: the module's tests run each 20 times in a row. Open the file with a busy timeout.

## Step 5 — A release that changes a table

A release changes a table by changing its declaration and raising the owner's generation. The demo's `notes` plugin adds a column in its second release:

<!-- ds:block id=notes-contribution-p67p2143 -->
**Notes.Contribution** · [`examples/records-migrations/main.go:78-91`](../../examples/records-migrations/main.go#L78-L91)

```go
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
```
<!-- /ds:block hash=3f8fa6 -->

Check: the demo prints ``plugin release 2 applied: [acme/notes: table "app_file_notes" column "author"]``. A `NOT NULL` column needs a default, for the rows already there.

Every ledger row records the generation it was written under. When an older release meets a database a newer one migrated (a rolling deploy, a rollback), it changes nothing for that owner and starts, as long as everything recorded after its generation only added (the default, `migrate.NewerRefuseBreaking`); a breaking change refuses it. The demo runs the first release again and prints ``plugin release 1 on the newer database: acme/notes generation 1, the database has 2; changed nothing``. Forgetting to raise a generation is a test failure: `migratetest.Generations` records each owner's generation and state checksum per engine in a file the module commits (`records/testdata/generations.txt`, and one per plugin module), and fails when a state changed under the same generation.

## Step 6 — Tables for your own plugin

A plugin with a table implements `records.Contributor`: `Contribution(s *records.Store) (records.Contribution, error)`. It declares its tables with `records.Table` from its typed columns and hands them to `s.Contribute(owner, generation, numbered, tables...)`, which spells them for the Store's engine and table names (`Store.Declare`). The owner is named after the plugin's module (`acme/notes`; the bundled plugins are `ubgo/filesystem/records/<name>`); the Store adds its instance suffix under other table names (step 7). `numbered` is nil for a plugin that never had numbered migrations ([Moving from the numbered migrations](#moving-from-the-numbered-migrations)). A plugin adds `Statements` to the result for data work of its own (a backfill a release needs, as `migrate.Once`).

The declaration vocabulary:

- `records.Table{Table, Type, Was, Columns, PrimaryKey, Indexes}`: one table in the shape the release needs. Name it with the `fs_` prefix (`records.ObjectPrefix`), as the bundled plugins do: that is how it follows a Store's table names. A table named otherwise keeps its name under any mapping. `Type` is its type name (`FsNote` for `fs_notes`), which names every index that gives no name of its own by the naming convention ([Table and index names](#table-and-index-names)); `Was` is the table's name in an earlier release, which `Migrate` renames in place.
- `records.Column(col, spelling)`: the typed column, spelled with `TypesFor`; nullability follows the Go type (a pointer column is `NULL`), and `.Default(v)` gives a default.
- `records.Key(col)` and `records.KeyPrefix(col, n)`: a column of a primary key or an index; `KeyPrefix` indexes the first `n` characters on MySQL, whose index keys are capped at 3072 bytes, and the whole column elsewhere.
- `records.Index{Name, Unique, Columns, Was}`: a secondary index. Leave `Name` empty to take the convention's name from the table's `Type` (`fsnote_scope_created_at`); a name given here starts with `fs_` and the table's name. `Was` is the index's name in an earlier release, which `Migrate` renames in place.

The bundled modules keep one table per file, `table_<name>.go` beside the plugin (`records/share/table_shares.go`, `table_share_events.go`): a comment saying what one row is, the columns one per line in their real order with the spelling and any default on the line (a pointer column, the one kind that allows `NULL`, says so in a comment), the key, and each index with a comment naming the query or rule it serves. `Contribution` is then a short list, one line per table. The share plugin's `fs_shares`, as an example:

<!-- ds:block id=plugin-contribution-anb3vku9 -->
**sharesTable** · [`records/share/table_shares.go:11-39`](../../records/share/table_shares.go#L11-L39)

```go
func sharesTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Table,
		Type:  "FsShare",
		Columns: []records.ColumnSpec{
			records.Column(ID, types.Key),
			records.Column(Scope, types.Key),
			records.Column(FileID, types.Key),
			records.Column(TokenHash, types.Short),
			records.Column(ExpiresAt, types.Timestamp),
			records.Column(MaxDownloads, types.Int),
			records.Column(Downloads, types.Int),
			records.Column(RevokedAt, types.Timestamp), // NULL: a link not revoked
			records.Column(CreatedAt, types.Timestamp),
			records.Column(PasswordHash, types.Text).Default(""),
			records.Column(TargetKind, types.Short).Default(KindFile),
			records.Column(TargetRef, types.Key).Default(""),
			records.Column(Mode, types.Short).Default(ModeDownload),
		},
		PrimaryKey: []records.IndexColumn{records.Key(ID)},
		Indexes: []records.Index{
			// A request finds its link by the token's hash, which is
			// unique.
			{Was: "fs_shares_token", Unique: true, Columns: []records.IndexColumn{records.Key(TokenHash)}},
			// A file's links (listing them, removing them with the file).
			{Was: "fs_shares_file", Columns: []records.IndexColumn{records.Key(FileID)}},
		},
	}
}
```
<!-- /ds:block hash=081af2 -->

`records.TypesFor(engine)` returns the type names the `fs_` tables use, so a plugin's columns match them on every engine (`Store.Engine` is the Store's):

<!-- ds:block id=keytypes-rwytdkrm -->
**keyTypes** · [`examples/records-migrations/main.go:172-177`](../../examples/records-migrations/main.go#L172-L177)

```go
func keyTypes(w io.Writer) {
	for _, engine := range []string{records.EngineSQLite, records.EnginePostgres, records.EngineMySQL} {
		t := records.TypesFor(engine)
		fmt.Fprintf(w, "%-8s Key=%s Short=%s Timestamp=%s Doc=%s\n", engine, t.Key, t.Short, t.Timestamp, t.Doc)
	}
}
```
<!-- /ds:block hash=26764b -->

```text
sqlite   Key=TEXT Short=TEXT Timestamp=TIMESTAMP Doc=TEXT
postgres Key=TEXT Short=TEXT Timestamp=TIMESTAMPTZ Doc=TEXT
mysql    Key=VARCHAR(191) Short=VARCHAR(64) Timestamp=DATETIME(6) Doc=MEDIUMTEXT
```

| Field | For |
|---|---|
| `Key` | IDs and scopes: indexed, up to 191 characters (MySQL's indexed utf8mb4 width) |
| `Short` | Owner types, roles, kinds: indexed, up to 64 characters, so composite indexes stay under MySQL's 3072-byte limit |
| `Text` | Display strings up to 255 characters |
| `Long` | Up to 1024 characters (a storage key), not indexed |
| `Int` | 64-bit integers |
| `Timestamp` | UTC instants with microsecond precision |
| `Doc` | Large text such as JSON, not indexed; MySQL gives it no literal default |

Table, index and column names are pasted into the SQL as identifiers: pass your own constants, never user input. Prove the plugin's tables with `migratetest.Generations` over its contribution on every engine, as the bundled plugins do.

## Step 7 — Other table names

When the namespace is not enough (two Stores in one Postgres schema, a house rule such as `storage_files`, a database whose `fs_` names are taken), rename every table and index with one option on the Store:

```go
store, err := records.New(db, sqlb.PostgresDialect{}, disks,
	records.WithTablePrefix("app_"), // fs_files becomes app_fs_files
)
```

Or map each name with a function of your own:

```go
records.WithTableNames(func(name string) string {
	return "storage_" + strings.TrimPrefix(name, records.ObjectPrefix) // fs_files becomes storage_files
})
```

What it covers and what it does not:

| | |
|---|---|
| Queries | Every statement the Store and its plugins run (`Exec`, `One`, `Each`, `Build`) names the mapped tables. |
| Declarations | `Migrate`, `Contributions` and `MigrationSQL` declare the mapped tables, and indexes named after them: under `WithTablePrefix("app_")` the prefix starts every index name (`app_fsfile_scope_created_at_id`), under another mapping an index starts with its table's mapped name without its underscores (`storagefiles_expires_at`); `store.IndexName` and `records.IndexName` give the name. Every owner ends in `@` and the mapped name of `fs_files` (`ubgo/filesystem/records@app_fs_files`, `Store.OwnerName`), so a default Store and a prefixed one keep apart in one ledger. The ledger itself, `sqlb_migrations`, is not mapped; the numbered releases' ledgers are read under their mapped names. |
| Your SQL | Name the tables with `store.TableName(records.TableNameFiles)`; the typed columns (`records.FileID`) carry the default names, so a query you render yourself with them names `fs_files`. Run it through `store.Exec`, `One` or `Each`, which map it. |
| Checks | A mapping that gives two names one table, or a name that is not an identifier of letters, digits and `_` within the engine's limit (Postgres 63 bytes, which it would cut silently; MySQL 64 characters; SQLite none), is refused (`invalid_argument`) with the name, its length and the limit: by `records.New` for the core's tables, indexes and ledgers, by `Migrate`, `Contributions` and `MigrationSQL` for each installed plugin's. `WithTablePrefix` takes `[a-z_][a-z0-9_]*`, and its length is limited only by the table names it makes: up to 37 bytes (`records.MaxTablePrefixBytes`) fits every plugin on every engine, since the longest table name the module ships is the folders plugin's 26-byte `fs_folder_folder_shortcuts`; a Store without folders takes a longer one. Index names never refuse a prefix: one longer than 63 bytes keeps its first 54 and ends in `_` and 8 hex digits of its SHA-256 (`records.IndexName`). |
| ORMs | `contrib/ent`: the mixins take the same mapping in `Names` (`fsent.FileMixin{Names: names}`; [ent](../integrations/ent.md#step-1--declare-the-schemas)). `contrib/gorm`: open GORM with `NamingStrategy: fsgorm.NewNamer(nil, names)` ([GORM](../integrations/gorm.md#step-1--open-gorm-on-the-stores-database)). `contrib/sqlc`: generate from `sqlc.FSWith(names)` ([sqlc](../integrations/sqlc.md#step-1--lay-out-the-files)). |
| Existing data | A mapping is never renamed: pick the names before the first `Migrate`. The one rename the module makes is its own move to the naming convention.s names ([Table and index names](#table-and-index-names)), under the Store's mapping. |

The module's tests compare the script under `WithTablePrefix("app_")` too (`records/testdata/install_<engine>_prefixed.sql`), adopt a prefixed database a numbered release made beside a default Store in the same database, and run every plugin against a prefixed Store.

Try it: [`examples/integrations-orm`](../../examples/integrations-orm) runs this section in `prefix.go` ([`openPrefixedStore`](ds:block?id=openprefixedstore-g4t8w2nc), [`prefixedReaders`](ds:block?id=prefixedreaders-u6m3x9kd)): `go run ./integrations-orm` from `examples/`, then look for `prefix: the Store writes app_fs_files`.

## Table and index names

Every table and index the core and the bundled plugins declare follows one naming convention, so a reader, a tool or an ORM derives each name from the table's type alone. A table's type is the words of its name, singular, each capitalised (`fs_files` is `FsFile`), and:

- the table is snake_case of the plural of the type, by the English inflection rules (a final `y` after a consonant becomes `ies`): `fs_files`, `fs_audits`, `fs_egress_dailies`, `fs_quota_usages`;
- an index, unique or not, is the type in lower case and its columns, joined by `_`: `fsfile_scope_created_at_id`, `fsattachment_scope_owner_type_owner_id_role_file_id`;
- constraints keep the names they had.

`records.IndexName(names, table, type, columns...)` (and `store.IndexName`) gives an index's name, under a mapping too (step 7). The core and the plugins have no unique column and no foreign key, so the convention's names for those never arise.

Releases up to `records` `v0.1.11` (and `contrib/imaging` `v0.1.5`, `contrib/videoplatform` `v0.1.4`) named six tables in the singular (`fs_audit`, `fs_audit_chain`, `fs_egress_daily`, `fs_quota_usage`, `fs_quota_uploader_usage`, `fs_quota_dimension_usage`) and every index `<table>_<purpose>` (`fs_files_scope_created`). The first start of a later release renames each in place, under the Store's mapping (contrib/migrate rename hints, `records.Table.Was` and `records.Index.Was`): the rows stay, nothing is dropped or rebuilt, every other column, key and default is left as it is, and the owner's generation moves from 1 to 2. On Postgres a name a numbered release made longer than 63 bytes was cut to 63 when it was created, and the rename starts from that. A database renamed this way is the database a fresh install makes, table for table (`TestUpgrade_NamingConventionRenamesInPlace`, on SQLite, Postgres 17 and 18 and MySQL 8.4, with the default names and under a prefix, from a database `v0.1.11` made, and from every numbered release through the adoption above).

A rename is breaking: a release before it still uses the old names. After the first start of this release, do not start an earlier one on the same database: an earlier auto-mode release changes nothing for an owner whose recorded generation is higher than its own (it reports what differs), and a numbered release finds its ledger complete; either then queries the six tables under names that are gone. Roll forward, not back.

## Moving from the numbered migrations

`records` `v0.1.0` to `v0.1.5` created the tables with numbered migrations: the core's `0001` to `0007` and each bundled plugin's, recorded in `fs_sqlb_migrations` (`v0.1.3` to `v0.1.5`, sqlb's ledger) or `fs_migrations` (`v0.1.0` to `v0.1.2`, the module's own, with its own checksum), under the owner `records` or the plugin's name. Every one of those releases ran every migration, so a database they set up is in the shape this release declares. Nothing is needed to move: the first `Migrate`, or the application's `Auto` with `Store.LegacyLedgers` in `Config.Legacy`, adopts it.

1. Each owner's rows are read from both earlier ledgers, renamed to the owner's new name, and checked against the numbered migration they name, kept frozen in the module (each package's `numbered.go`, exactly the statements every release ran): a row of `fs_sqlb_migrations` by sqlb's checksum, a row of `fs_migrations` by the checksum that ledger recorded, then converted to sqlb's. One that differs stops the start with `invalid_argument` before anything is recorded.
2. Each row is recorded in `sqlb_migrations` as a baseline row, at the time it ran. A row both ledgers hold (a database `v0.1.3` carried over) is recorded once.
3. The tables match the declarations but for their names, so each table and index a numbered release named otherwise is renamed in place to the convention's name ([Table and index names](#table-and-index-names)) and nothing else changes; each owner's state row is written.

A row no numbered release wrote (a migration this code does not know) is reported as one a newer release ran, and the start refuses. On a database a numbered release set up, the earlier ledgers are only read, never dropped, so a numbered release still starts beside this one during a rolling deploy: it reads its own ledger and finds everything applied, and on a fresh database the two take turns under the numbered releases' lock (step 4). On a database this release set up, or brought forward from an earlier numbered release, `Migrate` writes into both every numbered migration they lack, in the form those releases wrote (step 5), so a numbered release started there afterwards, a rollback, runs nothing; before, `v0.1.0` to `v0.1.5` started after a fresh `Migrate` ran their migrations again, and on SQLite the first plain `ADD COLUMN` failed on the column already there. Those two small tables are therefore created on every database; a dropped one comes back on the next start.

`acl.WithLevelsPerSubject` replaced the narrower unique key in migration `0004`. Its declaration has the wider key, and a statement drops the narrower one after the wider one exists: on a database that ran `0004` it is recorded as done without running, and on one the default plugin migrated, turning the option on adds the wider key and drops the narrower one, every grant kept.

A plugin of your own that implemented `records.Migrator` moves the same way: implement `records.Contributor`, declare its tables in the shape its last migration left, and put its numbered migrations, exactly as they ran for each engine (what its `Migrations(engine)` returned, under the default names), in `Contribution.Numbered`; the Store adopts their rows from both ledgers under the plugin's `Name`. A numbered migration only an option of the plugin added goes in `Contribution.NotMade` while the option is off, so the Store does not record it in the earlier ledgers for a numbered release that does not list it (acl does this for `0004_grants_level_key` without `WithLevelsPerSubject`). `recordstest.NumberedRelease` builds the database the last numbered release left, so the plugin's test can require that `Migrate` adopts it with no change.

The module's tests build those databases from the frozen migrations: as `v0.1.3` to `v0.1.5`'s `Migrate` ran them, as `v0.1.2`'s did (with its ledger, checksum and times), and as `v0.1.3` carried `v0.1.2`'s over, on SQLite, Postgres and MySQL, with every plugin, under a table prefix, with the core and one plugin only (the rest created), with several instances at once, and in the application's one `Auto` beside a `sqlblob` table.

## What can go wrong

- `invalid_argument: records: migrate: refused, nothing changed for <owner>`, naming each object: the database differs from the declarations in a way auto mode does not change in place. Fix the database, or the declaration, and start again.
- `invalid_argument: … migrate: a migration changed after it was applied: records/0003_files_status (in fs_migrations)`, or the same from `fs_sqlb_migrations`: a row of an earlier ledger does not match the numbered migration it names: someone edited the ledger or the migration, or other code wrote it. Nothing was adopted.
- `invalid_argument: … migrate: the database has a migration this code does not know`: an earlier ledger records a migration no numbered release of this code ran, such as one a newer numbered release did.
- `unavailable: records: … another process holds the migration lock` (MySQL, SQLite): another instance is migrating, or crashed while holding the lock (on SQLite the row in `sqlb_migrations_lock`). Raise `WithMigrationLockWait` or find the stuck process.
- A deploy hangs at start-up on Postgres: another instance holds the ledger's advisory lock. Look for it in `pg_locks`.
- `invalid_argument: records: two table names map to "x"` or `… not an identifier`: the `WithTableNames` function is not injective or returns a name the engines cannot take. Nothing was created.

## Next

- [Events and hooks](events-and-hooks.md): the plugin interfaces besides `Contributor`.
- [Production checklist](../start/production.md): where migrations fit in a deploy.
- [Write a records plugin](../extending/write-a-records-plugin.md).
