# Extending: a records plugin for legal holds

A records plugin written from scratch: legal holds. A held file cannot be trashed or purged until the hold is released. The plugin declares a table of its own, takes part in the file lifecycle through `FileHooks`, vetoes changes through `EventHooks`, joins the caller's transaction for its own writes, and sends a notification only after the transaction commits. Compliance holds, retention locks, per-file approvals and moderation flags are all this shape. It uses `github.com/ubgo/filesystem/records`, `upload`, the `memory` driver, `github.com/ubgo/sqlb` and SQLite (`modernc.org/sqlite`). The guide is [Write a records plugin](../../docs/extending/write-a-records-plugin.md).

## Run it

```sh
cd examples
go run ./extending-records-plugin
go test ./extending-records-plugin
```

It opens SQLite in memory (`:memory:`) and stores bytes on the memory driver, so nothing is left behind and no port is opened. A real plugin lives in a package of its own; it is in package `main` here so the example is one runnable file. The tests also check that a hold whose transaction rolls back notifies nobody, that a duplicate hold is refused, and that a trashed held file makes every sweep report it.

## What it does

1. Migrates the store: sqlb's auto mode creates the core's tables and the plugin's.
2. Uploads `minutes.txt` as `counsel@acme.test` and places it under hold. The notification runs after the hold commits.
3. Tries to trash and to purge the file: both are refused with the plugin's error and nothing changes.
4. Releases the hold, trashes the file and sweeps the trash, which now purges it.

```text
migrations: acme/legalhold: table "fs_legal_holds", ubgo/filesystem/records: table "fs_attachments", ubgo/filesystem/records: table "fs_files"
notified: counsel@acme.test held fil_jj6snbrfaeswdlyf56ceqz3en3 (litigation 2026-17)
trash: filesystem: permission: the file is under legal hold
purge: filesystem: permission: the file is under legal hold
after release: trashed and swept 1 file(s), <nil>
```

The file id changes on every run.

## The code

`Name` is the one required method of `records.Plugin`; it names the plugin in errors and events.

<!-- ds:block id=plugin-name-2xqe7aq8 -->
**Plugin.Name** · [`examples/extending-records-plugin/main.go:96`](main.go#L96-L96)

```go
func (p *Plugin) Name() string { return PluginName }
```
<!-- /ds:block hash=9fd92c -->

`Contribution` declares the plugin's table from the same typed columns its queries use, spelled for the Store's engine by `records.TypesFor`, so one declaration serves SQLite, Postgres and MySQL. A schema change is a change of the declaration and a higher `Generation`.

<!-- ds:block id=plugin-migrations-e4sm8uz8 -->
**Plugin.Contribution** · [`examples/extending-records-plugin/main.go:117-133`](main.go#L117-L133)

```go
func (p *Plugin) Contribution(s *records.Store) (records.Contribution, error) {
	types := records.TypesFor(s.Engine())
	// fs_legal_holds: one row is one file of a scope under a legal hold,
	// who placed it, when and why. Every column is NOT NULL (none is a
	// pointer). One column per line, in the table's order.
	return s.Contribute(MigrationOwner, Generation, nil, records.Table{
		Table: Table,
		Columns: []records.ColumnSpec{
			records.Column(Scope, types.Key),
			records.Column(FileID, types.Key),
			records.Column(Reason, types.Text),
			records.Column(HeldBy, types.Key),
			records.Column(HeldAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(Scope), records.Key(FileID)},
	})
}
```
<!-- /ds:block hash=a418cc -->

`isHeld` runs on the store's connection, so inside a hook it reads within the operation's transaction.

<!-- ds:block id=plugin-isheld-cews2uet -->
**Plugin.isHeld** · [`examples/extending-records-plugin/main.go:141-150`](main.go#L141-L150)

```go
func (p *Plugin) isHeld(ctx context.Context, s *records.Store, scope, fileID string) (bool, error) {
	var id string
	q := sqlb.NewSelect(s.Dialect()).Columns(sqlb.Bind(FileID, &id)).From(Table).
		Where(sqlb.Eq(Scope, scope), sqlb.Eq(FileID, fileID))
	err := s.One(ctx, q)
	if errors.Is(err, sqlb.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
```
<!-- /ds:block hash=a48a85 -->

`Hold` writes the row inside `Store.Tx` with the Store's actor (`s.Actor`, which honours `WithActorFunc`), refuses a trashed file or a duplicate hold, and queues the notification with `AfterCommit` so a rolled-back hold tells nobody. `Release` deletes the row and answers `CodeNotFound` when there was none.

<!-- ds:block id=plugin-hold-mg4j96bw -->
**Plugin.Hold** · [`examples/extending-records-plugin/main.go:158-179`](main.go#L158-L179)

```go
func (p *Plugin) Hold(ctx context.Context, s *records.Store, scope, fileID, reason string) error {
	return s.Tx(ctx, func(ctx context.Context, _ *sql.Tx) error {
		f, err := s.File(ctx, scope, fileID)
		if err != nil {
			return err
		}
		if f.DeletedAt != nil {
			return filesystem.Errorf(filesystem.CodeInvalidArgument, "%s: restore file %s before holding it", PluginName, fileID)
		}
		h := Hold{Scope: scope, FileID: fileID, Reason: reason, HeldBy: s.Actor(ctx), HeldAt: time.Now().UTC().Truncate(time.Microsecond)}
		ins := sqlb.NewInsert(s.Dialect()).Into(Table).Row(sqlb.Set(Scope, h.Scope), sqlb.Set(FileID, h.FileID),
			sqlb.Set(Reason, h.Reason), sqlb.Set(HeldBy, h.HeldBy), sqlb.Set(HeldAt, h.HeldAt))
		if _, err := s.Exec(ctx, ins); err != nil {
			if records.IsUniqueViolation(err) {
				return filesystem.Errorf(filesystem.CodeExists, "%s: file %s is already held", PluginName, fileID)
			}
			return err
		}
		s.AfterCommit(ctx, func(ctx context.Context) { p.notify(ctx, h) })
		return nil
	})
}
```
<!-- /ds:block hash=fad90e -->

<!-- ds:block id=plugin-release-ce86gtzx -->
**Plugin.Release** · [`examples/extending-records-plugin/main.go:183-193`](main.go#L183-L193)

```go
func (p *Plugin) Release(ctx context.Context, s *records.Store, scope, fileID string) error {
	del := sqlb.NewDelete(s.Dialect()).From(Table).Where(sqlb.Eq(Scope, scope), sqlb.Eq(FileID, fileID))
	n, err := s.Exec(ctx, del)
	if err != nil {
		return err
	}
	if n == 0 {
		return filesystem.Errorf(filesystem.CodeNotFound, "%s: file %s is not held", PluginName, fileID)
	}
	return nil
}
```
<!-- /ds:block hash=198306 -->

`BeforePurge` refuses to purge a held file, whether through `Purge`, `PurgeOwner` or `SweepTrash`; the error rolls the purge back before any row or object is deleted.

<!-- ds:block id=plugin-beforepurge-az88amcp -->
**Plugin.BeforePurge** · [`examples/extending-records-plugin/main.go:205-214`](main.go#L205-L214)

```go
func (p *Plugin) BeforePurge(ctx context.Context, s *records.Store, f records.File) error {
	held, err := p.isHeld(ctx, s, f.Scope, f.ID)
	if err != nil {
		return err
	}
	if held {
		return filesystem.NewError(filesystem.CodePermission, errHeld)
	}
	return nil
}
```
<!-- /ds:block hash=40ff36 -->

There is no file hook before a trash, but every change emits an event inside its own transaction and an error from `OnEvent` rolls it back. That is how the plugin vetoes trashing a held file.

<!-- ds:block id=plugin-onevent-7x79zumk -->
**Plugin.OnEvent** · [`examples/extending-records-plugin/main.go:220-232`](main.go#L220-L232)

```go
func (p *Plugin) OnEvent(ctx context.Context, s *records.Store, e records.Event) error {
	if e.Kind != records.EventFileTrashed {
		return nil
	}
	held, err := p.isHeld(ctx, s, e.Scope, e.FileID)
	if err != nil {
		return err
	}
	if held {
		return filesystem.NewError(filesystem.CodePermission, errHeld)
	}
	return nil
}
```
<!-- /ds:block hash=c1cd32 -->

`newStore` installs the plugin with `records.WithPlugins` and migrates; `Migrate` creates the core's tables and the plugin's, owner by owner.

<!-- ds:block id=newstore-ubxccq5d -->
**newStore** · [`examples/extending-records-plugin/main.go:248-272`](main.go#L248-L272)

```go
func newStore(ctx context.Context, p *Plugin) (*records.Store, []string, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, nil, err
	}
	db.SetMaxOpenConns(1)
	disk, err := filesystem.NewDisk(diskName, memory.New())
	if err != nil {
		return nil, nil, err
	}
	disks, err := filesystem.NewManager(disk)
	if err != nil {
		return nil, nil, err
	}
	store, err := records.New(db, sqlb.SQLiteDialect{}, disks, records.WithPlugins(p))
	if err != nil {
		return nil, nil, err
	}
	res, err := store.Migrate(ctx)
	applied := make([]string, len(res.Applied))
	for i, c := range res.Applied {
		applied[i] = c.Owner + ": " + c.Object
	}
	return store, applied, err
}
```
<!-- /ds:block hash=011be5 -->

## Files

| File | What it holds |
|---|---|
| `main.go` | The `legalhold` plugin (table, `Contribution`, `Hold`, `Release`, hooks), `newStore` and the demo `run` |
| `main_test.go` | The demo output, a rolled-back hold that notifies nobody, and a trashed held file that fails every sweep |

## Next

- [Write a records plugin](../../docs/extending/write-a-records-plugin.md): the guide for this program.
- [Events and hooks](../../docs/records/events-and-hooks.md) and [Migrations](../../docs/records/migrations.md): the exact moment each hook runs, and how the tables are migrated.
- Built-in plugins written the same way: [records-quota](../records-quota), [records-share](../records-share), [records-variants](../records-variants).
