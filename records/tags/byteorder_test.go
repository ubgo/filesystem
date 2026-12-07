package tags_test

import (
	"slices"
	"strings"
	"testing"
)

// TestTagsAndCountsAreByteOrder: a file's tags, and the counts' tie by
// tag, come in Go's string order on every engine and database locale. The
// tags are ones en_US sorts otherwise: it skips punctuation and spaces,
// so "a2" comes before "a.x" and "ab" before "a-c" there.
func TestTagsAndCountsAreByteOrder(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t)
	f := e.file(t, scope, "f")
	traps := []string{"b", "a2", "a.x", "ab", "a-c", "a b", "é"}
	if _, err := e.p.Set(ctx, e.store, scope, f.ID, traps...); err != nil {
		t.Fatal(err)
	}
	want := slices.Clone(traps)
	slices.Sort(want)
	got, err := e.p.Tags(ctx, e.store, scope, f.ID)
	wantTags(t, got, err, strings.Join(want, ","))
	counts, err := e.p.Counts(ctx, e.store, scope)
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, c := range counts {
		order = append(order, c.Tag)
	}
	if !slices.Equal(order, want) {
		t.Fatalf("counts by tag %v, want %v", order, want)
	}
}
