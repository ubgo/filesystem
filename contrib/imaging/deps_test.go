package imaging_test

import (
	"bufio"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// databaseModules are the module paths (and their sub-paths) the imaging
// module must never require, directly or as an indirect line of its go.mod:
// a consumer's go build selects every module this go.mod names, so one line
// here moves an application's own sqlb or SQLite driver to our version. The
// records plugins built on imaging (variants, dimensions, focal) are modules
// of their own for this reason.
var databaseModules = []string{
	"github.com/ubgo/sqlb",
	"github.com/ubgo/filesystem/records",
	"modernc.org/sqlite",
	"modernc.org/libc",
	"github.com/mattn/go-sqlite3",
	"github.com/ncruces/go-sqlite3",
	"github.com/jackc/pgx",
	"github.com/lib/pq",
	"github.com/go-sql-driver/mysql",
	"gorm.io",
	"entgo.io",
}

// databaseImports are the imports no file of the module may have, tests
// included: a test import becomes a go.mod requirement too.
var databaseImports = append([]string{"database/sql"}, databaseModules...)

// matches reports whether path is one of prefixes or below one of them.
func matches(path string, prefixes []string) bool {
	for _, p := range prefixes {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

// requiredModules returns every module path a go.mod requires, from single
// require lines and require blocks, indirect ones included.
func requiredModules(t *testing.T, gomod string) []string {
	t.Helper()
	f, err := os.Open(gomod)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }() // read-only; a close error changes nothing
	var out []string
	inBlock := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "require (":
			inBlock = true
			continue
		case inBlock && line == ")":
			inBlock = false
			continue
		case strings.HasPrefix(line, "require "):
			line = strings.TrimSpace(strings.TrimPrefix(line, "require "))
		case !inBlock:
			continue
		}
		if fields := strings.Fields(line); len(fields) >= 2 && !strings.HasPrefix(fields[0], "//") {
			out = append(out, fields[0])
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// databaseRequirements returns the database modules a go.mod requires.
func databaseRequirements(t *testing.T, gomod string) []string {
	t.Helper()
	var bad []string
	for _, m := range requiredModules(t, gomod) {
		if matches(m, databaseModules) {
			bad = append(bad, m)
		}
	}
	return bad
}

// databaseImportsUnder returns "file: import" for every database import in
// the .go files under root, skipping nested modules (a directory with its
// own go.mod) and testdata, which are not part of this module.
func databaseImportsUnder(t *testing.T, root string) (bad []string, scanned int) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path == root {
				return nil
			}
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		scanned++
		for _, im := range f.Imports {
			p, err := strconv.Unquote(im.Path.Value)
			if err != nil {
				return err
			}
			if matches(p, databaseImports) {
				bad = append(bad, path+": "+p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return bad, scanned
}

func TestGuard_GoModRequiresNoDatabaseModule(t *testing.T) {
	if mods := requiredModules(t, "go.mod"); len(mods) == 0 {
		t.Fatal("read no requirement from go.mod; the guard would pass vacuously")
	}
	for _, m := range databaseRequirements(t, "go.mod") {
		t.Errorf("go.mod requires %s; contrib/imaging must not require sqlb, records or a SQL driver (put the package that needs it in a nested module, as variants, dimensions and focal are)", m)
	}
}

func TestGuard_NoFileImportsADatabase(t *testing.T) {
	bad, scanned := databaseImportsUnder(t, ".")
	if scanned == 0 {
		t.Fatal("scanned no file; the guard would pass vacuously")
	}
	for _, b := range bad {
		t.Errorf("%s; contrib/imaging must not import sqlb, records or a SQL driver, not even in a test", b)
	}
}

func TestGuard_DetectsPlantedDatabaseDependencies(t *testing.T) {
	dir := t.TempDir()
	gomod := filepath.Join(dir, "go.mod")
	src := "module example.com/x\n\ngo 1.26.0\n\nrequire golang.org/x/image v0.46.0\n\nrequire (\n\tgithub.com/ubgo/sqlb/contrib/migrate v0.1.25\n\tmodernc.org/sqlite v1.60.1 // indirect\n)\n"
	if err := os.WriteFile(gomod, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := databaseRequirements(t, gomod); len(got) != 2 || got[0] != "github.com/ubgo/sqlb/contrib/migrate" || got[1] != "modernc.org/sqlite" {
		t.Fatalf("planted requirements not detected: %v", got)
	}

	if err := os.WriteFile(filepath.Join(dir, "x_test.go"), []byte("package x\n\nimport _ \"database/sql\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(dir, "plugin")
	if err := os.MkdirAll(nested, 0o750); err != nil {
		t.Fatal(err)
	}
	// A nested module may import a database; it is not part of this module.
	for name, body := range map[string]string{"go.mod": "module example.com/x/plugin\n", "p.go": "package plugin\n\nimport _ \"github.com/ubgo/sqlb\"\n"} {
		if err := os.WriteFile(filepath.Join(nested, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	bad, _ := databaseImportsUnder(t, dir)
	if len(bad) != 1 || !strings.HasSuffix(bad[0], "x_test.go: database/sql") {
		t.Fatalf("planted import not detected, or a nested module scanned: %v", bad)
	}
}
