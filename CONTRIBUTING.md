# Contributing to filesystem

## Working on several modules at once

The repository holds many modules (the core, each adapter, each contrib module, records, jobs, the `fs` command and the examples). A released module requires its sibling modules at a released version, never through a `replace` directive, because Go ignores `replace` in a dependency and a user could not install it. To build and test every module against the working tree instead, use a Go workspace:

```sh
task work   # the same as: go work init (once), then go work use -r .
```

`go.work` and `go.work.sum` are ignored by git and never committed. Run `task work` again after adding a module. Every `task` that builds or tests runs it first. To check a module the way a user builds it, against the published versions of its siblings, turn the workspace off: `cd adapters/s3 && GOWORK=off go test ./...`. The example modules under `examples/` are not released and keep their `replace` directives, so they always build against the working tree.

## The gate

```sh
task check
```

That runs gofmt, vet (on the host and for linux, windows, freebsd, netbsd, openbsd and dragonfly), golangci-lint in every module (`task lint`, with the root `.golangci.yml`; it needs golangci-lint v2), the tests of every module, the Markdown wrap check and docsync's drift check. Everything must be green before a change is proposed.

A change that touches SQL, a driver or a handler also runs against the real backends. Each of these tasks starts a throwaway container from `compose.yml`, runs, and removes it with its data afterwards, even when a test fails; run them one at a time:

```sh
task test:engines   # records and the modules with tables on SQLite, Postgres 17 and 18 and MySQL
task cover:records  # records coverage merged across the three engines
task test:rustfs    # the S3 conformance suite against RustFS
task test:s3        # the same against SeaweedFS, with prune_prefixes=true
task test:azure     # the Azure driver against Azurite
task test:clamav    # the scan package against a real clamd
```

`task --list` shows every other command. There is no CI that runs on push: `task check` is the real gate.

## The rules a change is reviewed against

**Storage code is held to a security bar.** Every key is cleaned and checked for traversal in the `Disk` before a driver sees it, signed URLs always expire, upload size and type limits are enforced on the server from the bytes rather than the client's claim, an error a client sees never names a disk or a storage key (`fshttp.ClientMessage`), and no feature ships without the test that would catch its absence.

**The core module depends only on the standard library.** `deps_test.go` fails otherwise. A package that needs a third-party module (a cloud SDK, an image codec, a SQL driver) is its own module that requires the core (and any sibling it uses) at a released version, with no `replace` directive, added to the Taskfile's `MODULES` list. The `records` module depends only on the core and `github.com/ubgo/sqlb`, and its own guard fails otherwise.

**Capabilities are authoritative.** A driver declares what it can do in `Capabilities()`; `NewDisk` refuses a driver that declares an interface it does not implement, the `Disk` calls an optional method only when its bit is true, and the conformance suite (`filesystemtest`) exercises every declared capability. A driver that cannot do something leaves the bit off rather than faking it.

**Cross-cutting behaviour is an interceptor, never a wrapper driver.** Retry, timeouts, logging and metrics wrap operations (`Interceptor` over `*Op`) so capabilities are never hidden. A wrapper driver exists only where keys or targets change (scoped, mirrored disks) and declares what it forwards.

**Records keep the object-first ordering.** Object first, row second when a file is created; row first, object last (after the commit) when it goes; an upload whose transaction rolls back deletes its object. Plugins reach the tables through the records hook interfaces, never by writing another plugin's rows.

**One file per table.** Every table the core, a plugin or an adapter declares lives in its own `table_<name>.go` beside its package (`records/table_files.go`, `records/share/table_share_events.go`, `adapters/sqlblob/table_blobs.go`): a comment saying what one row is, the columns one per line in the table's real order with their spelling (`types.Key`, `types.Timestamp`) and any default on the line, a `// NULL` comment on a pointer column (the only kind that allows NULL), the primary key, and each index with a one-line comment naming the query or rule it serves. A `Contribution` is a short list, one line per table. A table's shape changes only with a higher `Generation` and the golden files (`testdata/install_*.sql`, `testdata/generations*.txt`) updated in the same change.

**One naming convention.** A table's name is snake_case of the plural of its type (`fs_audits` for `FsAudit`), its `records.Table` sets `Type`, and its indexes give no `Name`, so they take the convention's `<type>_<columns>` (`fsaudit_scope_seq`, `records.IndexName`); constraints keep their names. A rename sets `Was` on the table or index, raises the owner's `Generation`, and ships with an upgrade test from a database the previous release made (`records/testdata/upgrade/README.md`).

**Every closed-set value is a named constant, every export has a doc comment** that says why it exists and what stays true, and no diagnostic is suppressed: no `//nolint`, no skipped test, no loosened assertion. A lint finding is fixed at its cause; an unchecked error that is truly right to ignore (a best-effort clean-up) is written `_ =` with a one-line reason. The only exclusions are the rules in `.golangci.yml`, each with the reason it is correct.

**Guide code is copied, never typed.** A code block in `docs/` or an example README sits between `<!-- ds:block id=… -->` markers and is written by `ds refresh` from an example `task check` compiles and tests (docsync repo mode). `ds check` fails when a copy is edited by hand or its source changes; run `ds refresh` after changing the example, and re-run a walkthrough for real when its output changes.

**A test for every behaviour.** New logic comes with the test that fails without it; prove it by breaking the code and watching the test fail. Database error paths are tested with the fault-injecting driver (`recordstest.OpenFaulty`), which fails each database step of an operation in turn; storage error paths with an interceptor that fails the Nth operation.

## Where a contribution lives

| You are adding | Where it goes | What it ships with |
|---|---|---|
| A storage driver | `adapters/<name>/`, its own module; implement the six-method `filesystem.Driver` plus the optional interfaces your backend really supports | the conformance suite passing against a fake or a container, a DSN opener, a README with its capabilities and limits, and a guide under `docs/adapters/`; [write a driver](docs/extending/write-a-driver.md) is the checklist |
| An interceptor | `layer/` when it needs only the standard library, its own module otherwise | tests for the operations it changes and the ones it must leave alone; [write an interceptor](docs/extending/write-an-interceptor.md) |
| A records plugin | `records/<name>/` when it needs only sqlb, its own module otherwise; it implements the hook interfaces it needs and declares its own tables (`records.Contributor`, a `MigrationOwner` and a `Generation`) | tests on the three engines, a fault-sweep case for every database step, a README and a guide under `docs/plugins/`; [write a records plugin](docs/extending/write-a-records-plugin.md) |
| An integration (a framework, tracing, a resumable-upload protocol) | `contrib/<name>/`, its own module | an example under `examples/` that its test drives end to end, and a guide under `docs/integrations/` |

Open an issue before starting a new driver, plugin or module so the scope is agreed first; a fix or a documentation change needs no discussion beyond the pull request.

## Pull requests

Keep a pull request to one change. Update the README, the package README, the guide page and CHANGELOG.md for anything a user can see; tag a security fix **[security]** and a breaking change **[breaking]**.

## Releases

Every module is tagged on its own: the core `vX.Y.Z`, every other module `<module path>/vX.Y.Z` (for example `contrib/imaging/webp/v0.1.0`). A published version can never be changed, so a module is tagged only after it passes `GOWORK=off go vet ./...` and `GOWORK=off go test ./...` at the tagged commit. Modules are released in dependency order: a module is tagged after every sibling it requires, and its `go.mod` is moved to the siblings' new versions first, so `GOWORK=off` builds it the way a user does. The example modules are never tagged.

A warm module cache hides a requirement that cannot be fetched any more: `v0.1.0` of `records` and every module built on it shipped requiring a commit of `github.com/ubgo/sqlb` that was no longer on any branch or tag, and every check passed because the developer's cache still held it. So every check below runs with `GOWORK=off` and an empty module cache made for the run and removed afterwards.

The release order, one layer of modules at a time (a layer is the modules whose changed siblings are all tagged already):

1. Move each changed module's `go.mod` to the new versions of the siblings it requires and to tagged versions of every outside module (never a pseudo-version of a commit that may leave its branch), then `GOWORK=off go mod tidy`.
2. `task release:check`: resolves and vets every released module with `GOWORK=off` and an empty module cache. Also run `GOWORK=off go test ./...` in each changed module with an empty cache (`GOMODCACHE=$(mktemp -d)`, removed afterwards with `go clean -modcache`).
3. Open the pull request, squash-merge it, and check that the squashed commit is on `main` (`git merge-base --is-ancestor <commit> origin/main`).
4. Tag each changed module `<module path>/vX.Y.Z` on the squashed commit and push the tags. A module that did not change keeps its version.
5. Wait until the proxy serves every new tag (`https://proxy.golang.org/<module>/@v/<version>.info` answers 200) before starting the next layer.
6. After the last layer: `task release:verify` installs every released module at its latest version from outside the repository with an empty module cache (`VERSION=vX.Y.Z` checks one version for every module instead), then the CHANGELOG entry and the GitHub release.
