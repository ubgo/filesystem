// Command gen writes the upgrade fixtures of records' naming-convention tests: a
// database records v0.1.11 (and contrib/imaging v0.1.5, contrib/videoplatform
// v0.1.4) migrated, the last releases before the naming convention, as those releases
// left it, ledger rows included. It is its own module, pinned to those
// releases, so the fixtures are what they made and not what this tree
// declares. gen.sh runs it for every engine and configuration; see
// ../README.md.
//
// gen migrates the database at -dsn (empty) with the module set -set and
// the table prefix -prefix. On SQLite it then prints the database as a
// script of statements; on Postgres and MySQL gen.sh dumps it.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/contrib/imaging"
	"github.com/ubgo/filesystem/contrib/imaging/variants"
	"github.com/ubgo/filesystem/contrib/videoplatform"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/filesystem/records/acl"
	"github.com/ubgo/filesystem/records/audit"
	"github.com/ubgo/filesystem/records/egress"
	"github.com/ubgo/filesystem/records/folders"
	"github.com/ubgo/filesystem/records/locks"
	"github.com/ubgo/filesystem/records/quota"
	"github.com/ubgo/filesystem/records/share"
	"github.com/ubgo/filesystem/records/tags"
	"github.com/ubgo/filesystem/records/uploadsessions"
	"github.com/ubgo/filesystem/records/versions"
	"github.com/ubgo/filesystem/records/webhooks"
	"github.com/ubgo/sqlb"
)

// platform is a video platform that is never called: the fixture needs
// only videoplatform's table.
type platform struct{}

func (platform) Name() string { return "fixture" }
func (platform) Ingest(context.Context, videoplatform.Source) (videoplatform.Asset, error) {
	return videoplatform.Asset{}, nil
}
func (platform) Asset(context.Context, string) (videoplatform.Asset, error) {
	return videoplatform.Asset{}, nil
}
func (platform) Delete(context.Context, string) error { return nil }
func (platform) Webhook(*http.Request, []byte) (videoplatform.Asset, error) {
	return videoplatform.Asset{}, nil
}

func main() {
	engine := flag.String("engine", "sqlite", "sqlite, postgres or mysql")
	dsn := flag.String("dsn", "", "the DSN of an empty database")
	prefix := flag.String("prefix", "", "records.WithTablePrefix, empty for the default names")
	set := flag.String("set", "records", "records (every records plugin, acl with levels per subject), variants or videoplatform (each with the core)")
	flag.Parse()
	if err := run(*engine, *dsn, *prefix, *set); err != nil {
		log.Fatal(err)
	}
}

func run(engine, dsn, prefix, set string) error {
	ctx := context.Background()
	d, driver := map[string]sqlb.Dialect{"sqlite": sqlb.SQLiteDialect{}, "postgres": sqlb.PostgresDialect{}, "mysql": sqlb.MySQLDialect{}}[engine], map[string]string{"sqlite": "sqlite", "postgres": "pgx", "mysql": "mysql"}[engine]
	if d == nil {
		return fmt.Errorf("unknown engine %q", engine)
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	plugins, err := pluginsOf(set)
	if err != nil {
		return err
	}
	opts := []records.Option{records.WithPlugins(plugins...)}
	if prefix != "" {
		opts = append(opts, records.WithTablePrefix(prefix))
	}
	mgr, err := filesystem.NewManager()
	if err != nil {
		return err
	}
	s, err := records.New(db, d, mgr, opts...)
	if err != nil {
		return err
	}
	if _, err := s.Migrate(ctx); err != nil {
		return err
	}
	if engine == "sqlite" {
		return dumpSQLite(ctx, db)
	}
	return nil
}

// pluginsOf is the plugins of a module set.
func pluginsOf(set string) ([]records.Plugin, error) {
	switch set {
	case "variants":
		v, err := variants.New(map[string]imaging.Transform{"thumb": {Mode: imaging.ModeFit, Width: 64, Height: 64, Format: imaging.FormatPNG}}, imaging.Options{})
		return []records.Plugin{v}, err
	case "videoplatform":
		return []records.Plugin{videoplatform.New(platform{})}, nil
	case "records":
		q, err := quota.New(func(context.Context, string) (quota.Limit, error) { return quota.Limit{}, nil })
		if err != nil {
			return nil, err
		}
		v, err := versions.New()
		if err != nil {
			return nil, err
		}
		w, err := webhooks.New()
		if err != nil {
			return nil, err
		}
		return []records.Plugin{acl.New(acl.WithLevelsPerSubject()), audit.New(), egress.New(), folders.New(), locks.New(), q, share.New(), tags.New(), uploadsessions.New(), v, w}, nil
	}
	return nil, fmt.Errorf("unknown set %q", set)
}

// dumpSQLite prints every table and index of db and every row, as SQLite
// stores them, as one script: the tables first, then their rows, then the
// indexes, each in name order.
func dumpSQLite(ctx context.Context, db *sql.DB) error {
	type object struct{ kind, name, sql string }
	rows, err := db.QueryContext(ctx, "SELECT type, name, sql FROM sqlite_master WHERE sql IS NOT NULL ORDER BY type DESC, name")
	if err != nil {
		return err
	}
	var objs []object
	for rows.Next() {
		var o object
		if err := rows.Scan(&o.kind, &o.name, &o.sql); err != nil {
			return err
		}
		objs = append(objs, o)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	out := os.Stdout
	for _, o := range objs {
		if o.kind != "table" {
			continue
		}
		fmt.Fprintf(out, "%s;\n", o.sql)
		if err := dumpRows(ctx, db, o.name); err != nil {
			return err
		}
	}
	for _, o := range objs {
		if o.kind == "index" {
			fmt.Fprintf(out, "%s;\n", o.sql)
		}
	}
	return nil
}

// dumpRows prints an INSERT of every row of table, values written by
// SQLite's quote().
func dumpRows(ctx context.Context, db *sql.DB, table string) error {
	cols, err := db.QueryContext(ctx, "SELECT name FROM pragma_table_info(?) ORDER BY cid", table)
	if err != nil {
		return err
	}
	var quoted []string
	for cols.Next() {
		var c string
		if err := cols.Scan(&c); err != nil {
			return err
		}
		quoted = append(quoted, `quote("`+c+`")`)
	}
	if err := cols.Close(); err != nil {
		return err
	}
	rows, err := db.QueryContext(ctx, `SELECT `+strings.Join(quoted, ` || ', ' || `)+` FROM "`+table+`" ORDER BY rowid`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return err
		}
		fmt.Fprintf(os.Stdout, "INSERT INTO \"%s\" VALUES (%s);\n", table, v)
	}
	return rows.Err()
}
