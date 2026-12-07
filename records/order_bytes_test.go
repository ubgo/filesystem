package records_test

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/sqlb"
)

// localeTraps are names a locale-aware collation sorts unlike byte order:
// en_US puts "a2.png" before "a.png" (it skips punctuation), "a.png"
// before "B.png" (it folds case first) and "a-c.png" after "ab.png".
var localeTraps = []string{"b.png", "a2.png", "B.png", "a.png", "ab.png", "a-c.png", "A.png", "é.png", "Z.png"}

// logCollation records the database's collation, so a run's log says
// which locale the order was measured in.
func logCollation(t *testing.T, e *env) {
	t.Helper()
	if engine() != records.EnginePostgres {
		return
	}
	var coll string
	if err := e.db.QueryRowContext(t.Context(), "SELECT datcollate FROM pg_database WHERE datname = current_database()").Scan(&coll); err != nil {
		t.Fatal(err)
	}
	t.Logf("postgres database collation %q", coll)
}

// TestOrderNameIsByteOrderInEveryLocale: OrderName and OrderNameDesc list
// and page names in Go's string order on every engine, whatever the
// database's locale, so two deployments list one set of files alike and a
// cursor continues where the page stopped.
func TestOrderNameIsByteOrderInEveryLocale(t *testing.T) {
	e := newEnv(t, nil)
	logCollation(t, e)
	for _, name := range localeTraps {
		e.put(t, "t", name)
	}
	want := slices.Clone(localeTraps)
	slices.Sort(want)
	desc := slices.Clone(want)
	slices.Reverse(desc)
	for o, w := range map[records.FileOrder][]string{records.OrderName: want, records.OrderNameDesc: desc} {
		for _, limit := range []int{0, 1, 4} {
			if got := e.pagedNames(t, o, limit); !slices.Equal(got, w) {
				t.Fatalf("order %q limit %d: %v, want %v", o, limit, got, w)
			}
		}
	}
}

// TestOrderTieBreakIsByteOrder: files created in the same microsecond
// tie on created_at (and on name and content type), and the ID breaks the
// tie in byte order, in the built-in orders and in a Store's own, even
// when an ID generator (WithIDs) makes IDs a locale sorts differently.
func TestOrderTieBreakIsByteOrder(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	ids := []string{"fil_b", "fil_B", "fil_a-c", "fil_ab", "fil_A"}
	next, other := 0, 0
	gen := func(prefix string) string {
		if prefix != records.IDPrefixFile {
			other++
			return prefix + strconv.Itoa(other)
		}
		next++
		return ids[next-1]
	}
	// byType is a Store's own order whose key ties on every file here.
	byType := records.KeysetOrder(records.FileContentType, sqlb.SortAsc,
		func(v string) (string, error) { return v, nil }, func(v string) string { return v })
	e := newEnv(t, nil, records.WithClock(func() time.Time { return at }), records.WithIDs(gen), records.WithFileOrder("by_type", byType))
	logCollation(t, e)
	for range ids {
		e.put(t, "t", "x.png")
	}
	byID := slices.Clone(ids)
	slices.Sort(byID)
	desc := slices.Clone(byID)
	slices.Reverse(desc)
	for o, w := range map[records.FileOrder][]string{records.OrderOldest: byID, records.OrderNewest: desc, records.OrderName: byID, "by_type": byID} {
		for _, limit := range []int{0, 1, 2} {
			if got := e.pagedIDs(t, o, limit); !slices.Equal(got, w) {
				t.Fatalf("order %q limit %d: %v, want %v", o, limit, got, w)
			}
		}
	}
}

// TestFacetsTieIsByteOrder: two facet values with one count each come in
// byte order of the value.
func TestFacetsTieIsByteOrder(t *testing.T) {
	e := newEnv(t, nil)
	logCollation(t, e)
	for i, ct := range []string{"image/xb", "image/x-c", "image/xa"} {
		key := string(rune('a'+i)) + ".bin"
		if _, err := e.disk.WriteBytes(t.Context(), key, []byte("x"), filesystem.WriteOptions{}); err != nil {
			t.Fatal(err)
		}
		if _, err := e.store.CreateFile(t.Context(), records.NewFile{Scope: "t", Disk: "media", Key: key, Filename: key, ContentType: ct}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := e.store.Facets(t.Context(), records.FileQuery{Scope: "t"}, records.FacetContentType)
	if err != nil {
		t.Fatal(err)
	}
	var values []string
	for _, c := range got {
		values = append(values, c.Value)
	}
	if want := []string{"image/x-c", "image/xa", "image/xb"}; !slices.Equal(values, want) {
		t.Fatalf("facets %v, want %v", values, want)
	}
}

// pagedNames lists scope "t" in o, limit files a page, following cursors.
func (e *env) pagedNames(t *testing.T, o records.FileOrder, limit int) []string {
	t.Helper()
	var out []string
	for _, f := range e.paged(t, o, limit) {
		out = append(out, f.Filename)
	}
	return out
}

// pagedIDs is pagedNames with the files' IDs.
func (e *env) pagedIDs(t *testing.T, o records.FileOrder, limit int) []string {
	t.Helper()
	var out []string
	for _, f := range e.paged(t, o, limit) {
		out = append(out, f.ID)
	}
	return out
}

func (e *env) paged(t *testing.T, o records.FileOrder, limit int) []records.File {
	t.Helper()
	var out []records.File
	cursor := ""
	for range 20 {
		page, err := e.store.Files(t.Context(), records.FileQuery{Scope: "t", Order: o, Limit: limit, Cursor: cursor})
		if err != nil {
			t.Fatalf("order %q: %v", o, err)
		}
		out = append(out, page.Files...)
		if cursor = page.NextCursor; cursor == "" {
			return out
		}
	}
	t.Fatalf("order %q limit %d: more pages than files", o, limit)
	return nil
}
