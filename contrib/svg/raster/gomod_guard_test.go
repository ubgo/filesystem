package raster_test

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// imagingModule is the module this one builds on. Up to v0.1.6 its go.mod
// required sqlb, records and SQLite for the records plugins it then held, so
// requiring any of those versions puts them in every application that adds
// this module. firstDatabaseFreeImaging is the first version without them.
const (
	imagingModule            = "github.com/ubgo/filesystem/contrib/imaging"
	firstDatabaseFreeImaging = "v0.1.7"
)

// databaseModules are the module paths (and their sub-paths) this module's
// go.mod must never name: a consumer's build selects every module named here.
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

// requirements returns module path to version for every require line of a
// go.mod, single lines and blocks, indirect ones included.
func requirements(t *testing.T, gomod string) map[string]string {
	t.Helper()
	f, err := os.Open(gomod)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }() // read-only; a close error changes nothing
	out := map[string]string{}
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
			out[fields[0]] = fields[1]
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// olderThan reports whether version a sorts before b; both are vX.Y.Z
// release versions (a pseudo-version compares by its X.Y.Z base).
func olderThan(t *testing.T, a, b string) bool {
	t.Helper()
	parse := func(v string) [3]int {
		var n [3]int
		parts := strings.SplitN(strings.TrimPrefix(v, "v"), ".", 3)
		if len(parts) != 3 {
			t.Fatalf("version %q is not vX.Y.Z", v)
		}
		parts[2], _, _ = strings.Cut(parts[2], "-")
		for i, p := range parts {
			x, err := strconv.Atoi(p)
			if err != nil {
				t.Fatalf("version %q is not vX.Y.Z", v)
			}
			n[i] = x
		}
		return n
	}
	x, y := parse(a), parse(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return false
}

// goModFaults lists what in a go.mod would bring a database module to a
// consumer: a database module itself, or a contrib/imaging older than
// firstDatabaseFreeImaging.
func goModFaults(t *testing.T, gomod string) []string {
	t.Helper()
	req := requirements(t, gomod)
	if len(req) == 0 {
		t.Fatalf("read no requirement from %s; the guard would pass vacuously", gomod)
	}
	var out []string
	for m := range req {
		for _, db := range databaseModules {
			if m == db || strings.HasPrefix(m, db+"/") {
				out = append(out, "requires "+m)
			}
		}
	}
	if v, ok := req[imagingModule]; ok && olderThan(t, v, firstDatabaseFreeImaging) {
		out = append(out, "requires "+imagingModule+" "+v+", older than "+firstDatabaseFreeImaging)
	}
	return out
}

func TestGuard_GoModBringsNoDatabaseModule(t *testing.T) {
	for _, f := range goModFaults(t, "go.mod") {
		t.Errorf("go.mod %s; an application adding this module would get sqlb or a SQL driver", f)
	}
}

func TestGuard_GoModDetectsPlantedFaults(t *testing.T) {
	gomod := filepath.Join(t.TempDir(), "go.mod")
	src := "module example.com/x\n\ngo 1.26.0\n\nrequire " + imagingModule + " v0.1.6\n\nrequire (\n\tmodernc.org/sqlite v1.60.1 // indirect\n)\n"
	if err := os.WriteFile(gomod, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := goModFaults(t, gomod); len(got) != 2 {
		t.Fatalf("planted faults not both detected: %v", got)
	}
	src = "module example.com/x\n\ngo 1.26.0\n\nrequire " + imagingModule + " v0.1.10\n"
	if err := os.WriteFile(gomod, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := goModFaults(t, gomod); len(got) != 0 {
		t.Fatalf("v0.1.10 taken as older than %s: %v", firstDatabaseFreeImaging, got)
	}
}
