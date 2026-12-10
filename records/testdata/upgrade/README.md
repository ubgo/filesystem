# Upgrade fixtures

A database the release before the naming convention made, for the upgrade tests (`TestUpgrade_NamingConventionRenamesInPlace` in records, contrib/imaging/variants and contrib/videoplatform). Each is an empty database that records v0.1.11 (with contrib/imaging v0.1.5 and contrib/videoplatform v0.1.4) migrated, dumped with every row of its ledgers, gzipped:

| File | What it holds |
|---|---|
| `records/testdata/upgrade/v0.1.11/<engine>-<config>.sql.gz` | records with every bundled plugin, acl with `WithLevelsPerSubject` |
| `contrib/imaging/variants/testdata/upgrade/v0.1.11/<engine>-<config>.sql.gz` | records' core and the variants plugin |
| `contrib/videoplatform/testdata/upgrade/v0.1.11/<engine>-<config>.sql.gz` | records' core and the videoplatform plugin |

`<engine>` is `sqlite`, `postgres` (made on Postgres 17, loaded on 17 and 18) or `mysql` (MySQL 8.4); `<config>` is `plain` (the default names) or `app` (`records.WithTablePrefix("app_")`). A test loads one with `recordstest.LoadScript`, adds a row to every table with `recordstest.SeedRows`, migrates it with this tree, and compares it with a fresh install with `recordstest.Schema`.

## Writing them again

```sh
records/testdata/upgrade/gen/gen.sh
```

It needs Docker and Go. `gen/` is a module of its own, pinned in its `go.mod` to the releases above, so the fixtures are what those releases made, never what this tree declares; it builds with `GOWORK=off` only and is skipped by every `./...` (it lives under `testdata`). `gen.sh` starts a throwaway `postgres:17` and `mysql:8.4` container on free local ports, runs `gen` once per module set, engine and configuration (`gen -engine sqlite|postgres|mysql -dsn <empty database> -prefix <prefix> -set records|variants|videoplatform`; on SQLite `gen` prints the script itself), dumps Postgres with `pg_dump --inserts --no-owner --no-privileges --no-comments --quote-all-identifiers` and MySQL with `mysqldump --compact --skip-extended-insert`, drops the session settings so a test's own schema and connection apply, writes the files above, and removes both containers on exit, pass or fail. The output is deterministic but for the ledger's timestamps; rewrite them only when the release they stand for changes.
