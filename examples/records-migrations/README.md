# Creating and evolving the records schema

How the records tables are created and changed over time with [`github.com/ubgo/sqlb`'s auto mode](https://github.com/ubgo/sqlb/tree/main/contrib/migrate#auto-mode): `Migrate` brings the database to the tables the release declares, once, under a lock; a plugin declares its own table (`records.Contributor`) and adds a column in its next release with a raised generation; the first release, meeting the newer database, starts and changes nothing; an application migrates its own table and the module's in one `migrate.Auto` call; `MigrationSQL` renders every table as one script for a review or an external tool; and `TypesFor` gives the per-engine type names. It uses `github.com/ubgo/filesystem/records` on SQLite, with `github.com/ubgo/sqlb` (its `ddl` package and `contrib/migrate`) for the declarations. The guide [Migrations](../../docs/records/migrations.md) explains each step.

## Run it

```sh
cd examples
go run ./records-migrations        # the demo
go run ./records-migrations sql    # the SQLite script only
go test ./records-migrations
```

It needs no network, database server or environment variables. The demo's SQLite database lives in a temporary directory that is deleted when the program exits; the `sql` mode uses an in-memory SQLite database and runs no statement.

## What it does

```sh
go run ./records-migrations
```

```text
first start applied: [acme/notes: table "app_file_notes" ubgo/filesystem/records: table "fs_attachments" ubgo/filesystem/records: table "fs_files"] <nil>
second start applied: [] <nil>
plugin release 2 applied: [acme/notes: table "app_file_notes" column "author"] <nil>
plugin release 1 on the newer database: acme/notes generation 1, the database has 2; changed nothing (<nil>)
the app's one Auto applied: [acme/app: table "app_posts"] <nil>
sqlite   Key=TEXT Short=TEXT Timestamp=TIMESTAMP Doc=TEXT
postgres Key=TEXT Short=TEXT Timestamp=TIMESTAMPTZ Doc=TEXT
mysql    Key=VARCHAR(191) Short=VARCHAR(64) Timestamp=DATETIME(6) Doc=MEDIUMTEXT
```

1. The first start creates the core's two tables (owner `ubgo/filesystem/records`) and the `notes` plugin's (owner `acme/notes`), each change recorded in sqlb's central ledger `sqlb_migrations`, then each owner's state.
2. The second start applies nothing: run `Migrate` on every start.
3. The plugin's second release declares a new column and raises its generation; `Migrate` adds the column, `NOT NULL` with a default for the rows already there.
4. The first release, started on the database the second migrated (a rollback, or a rolling deploy), knows from the generation that it is older: it changes nothing, and starts because the newer release only added.
5. The application's own start: one `migrate.Auto` over the Store's contributions and its own table, with the Store's legacy ledgers in `Config.Legacy`. The module's tables are in shape, so only the application's is created.
6. `TypesFor` gives each engine's names for keys, short strings, timestamps and documents, so one plugin declaration works on all three.

The `sql` mode prints the script and exits (10 lines; the first one):

```sh
go run ./records-migrations sql
```

```text
CREATE TABLE IF NOT EXISTS "app_file_notes" ("file_id" TEXT NOT NULL, "body" TEXT NOT NULL, PRIMARY KEY ("file_id"));
```

## The code

A plugin with a table of its own, and a column added in its second release, declared once with `TypesFor`:

<!-- ds:block id=notes-contribution-p67p2143 -->
**Notes.Contribution** · [`examples/records-migrations/main.go:78-91`](main.go#L78-L91)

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

A Store with the plugin installed; building it does not migrate:

<!-- ds:block id=newstore-2dna975c -->
**newStore** · [`examples/records-migrations/main.go:106-116`](main.go#L106-L116)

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

What an app that uses records alone runs at every start, and the script for teams that create the schema with their own tool:

<!-- ds:block id=migrateonstart-cjhttfvq -->
**migrateOnStart** · [`examples/records-migrations/main.go:122-125`](main.go#L122-L125)

```go
func migrateOnStart(ctx context.Context, s *records.Store) ([]string, error) {
	res, err := s.Migrate(ctx)
	return applied(res), err
}
```
<!-- /ds:block hash=913c2c -->

<!-- ds:block id=script-54jkpwk3 -->
**script** · [`examples/records-migrations/main.go:166-168`](main.go#L166-L168)

```go
func script(s *records.Store) (string, error) {
	return s.MigrationSQL()
}
```
<!-- /ds:block hash=9307cd -->

What an app that migrates its own tables with auto mode runs instead:

<!-- ds:block id=appstart-rveiwcfo -->
**appStart** · [`examples/records-migrations/main.go:145-161`](main.go#L145-L161)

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

The per-engine type names:

<!-- ds:block id=keytypes-rwytdkrm -->
**keyTypes** · [`examples/records-migrations/main.go:172-177`](main.go#L172-L177)

```go
func keyTypes(w io.Writer) {
	for _, engine := range []string{records.EngineSQLite, records.EnginePostgres, records.EngineMySQL} {
		t := records.TypesFor(engine)
		fmt.Fprintf(w, "%-8s Key=%s Short=%s Timestamp=%s Doc=%s\n", engine, t.Key, t.Short, t.Timestamp, t.Doc)
	}
}
```
<!-- /ds:block hash=26764b -->

## Files

| File | What it holds |
|---|---|
| `main.go` | The program: the `Notes` plugin in two releases, migrate on start, the older release, the app's one `Auto`, type names, and the `sql` mode |
| `main_test.go` | Runs the same steps, renders the script for each engine, and checks the contributions' order and a negative lock wait |

## Next

- The guide: [Migrations](../../docs/records/migrations.md).
- Related examples: [start-production](../start-production) for `migrate` and `migrate-sql` commands in a deployed app, [records-events](../records-events) for a plugin with a table of its own.
