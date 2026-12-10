package recordstest

import (
	"bufio"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ubgo/sqlb/catalog"
)

// The helpers of an upgrade test: a database an earlier release made is
// loaded from a fixture (LoadScript), given a row in every table
// (SeedRows), migrated by this release, and compared with a fresh install
// (Schema) and with its rows before (CountRows). records' naming-convention
// upgrade tests, and those of contrib/imaging/variants and
// contrib/videoplatform, use them over the fixtures in their
// testdata/upgrade (records/testdata/upgrade/README.md).

// LoadScript runs the gzipped SQL script at path on db, one statement at a
// time, in order. A statement ends with the line that ends in ";", so the
// script holds no ";" at the end of a line inside a value: what pg_dump
// --inserts, mysqldump --skip-extended-insert and records' fixture
// generator write.
func LoadScript(t testing.TB, db *sql.DB, path string) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	var st strings.Builder
	n := 0
	for sc.Scan() {
		st.WriteString(sc.Text())
		st.WriteString("\n")
		if !strings.HasSuffix(strings.TrimSpace(sc.Text()), ";") {
			continue
		}
		n++
		if _, err := db.ExecContext(context.Background(), st.String()); err != nil {
			t.Fatalf("%s, statement %d: %v\n%s", path, n, err, st.String())
		}
		st.Reset()
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(st.String()) != "" {
		t.Fatalf("%s ends inside a statement:\n%s", path, st.String())
	}
}

// ownTables is the catalogue of every table in the schema db's connection
// uses (Postgres current_schema(), MySQL DATABASE(), SQLite main) by its
// bare name: the tables of the one test, never another test's beside it in
// the same server. It returns that schema's name too ("" on SQLite).
func ownTables(t testing.TB, db *sql.DB) (map[string]catalog.Table, string) {
	t.Helper()
	ctx := context.Background()
	d := Dialect()
	var current string
	switch Engine() {
	case "postgres":
		if err := db.QueryRowContext(ctx, "SELECT current_schema()").Scan(&current); err != nil {
			t.Fatal(err)
		}
	case "mysql":
		if err := db.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&current); err != nil {
			t.Fatal(err)
		}
	}
	tables, err := catalog.Tables(ctx, db, d)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := catalog.Read(ctx, db, d, tables)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]catalog.Table{}
	for _, table := range snap.Tables {
		if table.Schema != "" && current != "" && table.Schema != current {
			continue
		}
		table.Schema = ""
		out[table.Name] = table
	}
	return out, current
}

// isLedger reports whether table is a migration ledger or its lock (sqlb's,
// or one of the numbered releases'), whose rows the migrator writes.
func isLedger(table string) bool { return strings.Contains(table, "migrations") }

// SeedRows inserts one row into every table of db's schema but the migration
// ledgers, each column given a value of its kind (1 for an integer, a
// timestamp for a time, text otherwise), and returns the tables it filled.
// An upgrade test then checks with CountRows that every row is still there
// under the table's new name.
func SeedRows(t testing.TB, db *sql.DB) []string {
	t.Helper()
	d := Dialect()
	snap, _ := ownTables(t, db)
	var filled []string
	for _, name := range slices.Sorted(maps.Keys(snap)) {
		table := snap[name]
		if isLedger(table.Name) {
			continue
		}
		cols := make([]string, len(table.Columns))
		vals := make([]string, len(table.Columns))
		for i, c := range table.Columns {
			cols[i] = d.QuoteIdent(c.Name)
			switch typ := strings.ToLower(c.Type); {
			case strings.Contains(typ, "int"):
				vals[i] = "1"
			case strings.Contains(typ, "time") || strings.Contains(typ, "date"):
				vals[i] = "'2026-01-02 03:04:05'"
			default:
				vals[i] = "'" + c.Name + "-" + strconv.Itoa(i) + "'"
			}
		}
		Exec(t, db, "INSERT INTO "+d.QuoteIdent(table.Name)+" ("+strings.Join(cols, ", ")+") VALUES ("+strings.Join(vals, ", ")+")")
		filled = append(filled, table.Name)
	}
	return filled
}

// CountRows is the number of rows of table on db.
func CountRows(t testing.TB, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), "SELECT count(*) FROM "+Dialect().QuoteIdent(table)).Scan(&n); err != nil {
		t.Fatalf("%s: %v", table, err)
	}
	return n
}

// Schema is every table of the schema db's connection uses as sqlb's
// catalogue reads it (columns, key, indexes and constraints, each under its
// name), one line per table by its bare name in name order, so two
// databases, or two schemas of one server, compare as text: a database an upgrade renamed
// and a fresh install of the same release must be equal.
func Schema(t testing.TB, db *sql.DB) string {
	t.Helper()
	snap, current := ownTables(t, db)
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(snap)) {
		table := snap[k]
		table.EstimatedRows = 0 // statistics, not shape
		js, err := json.Marshal(table)
		if err != nil {
			t.Fatal(err)
		}
		line := string(js)
		if current != "" {
			// A dependent object names its table qualified by the schema,
			// which is the test's own.
			line = strings.ReplaceAll(line, `"`+current+`.`, `"`)
		}
		fmt.Fprintf(&b, "%s: %s\n", k, line)
	}
	return b.String()
}
