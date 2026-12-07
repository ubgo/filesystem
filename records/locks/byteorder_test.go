package locks_test

import (
	"slices"
	"testing"
	"time"

	"github.com/ubgo/filesystem/records/locks"
)

// TestSharedLocksOfIsByteOrder: a file's shared locks come by owner in
// Go's string order on every engine and database locale, with owners
// en_US sorts otherwise (it folds case first and skips punctuation).
func TestSharedLocksOfIsByteOrder(t *testing.T) {
	ctx := t.Context()
	e := newEnv(t, locks.WithSharedLocks())
	f := e.file(t)
	owners := []string{"user:b", "user:B", "user:ab", "user:a-c", "user:a2"}
	for _, o := range owners {
		if _, err := e.locks.LockShared(ctx, e.store, "t", f.ID, o, time.Hour); err != nil {
			t.Fatal(err)
		}
	}
	held, err := e.locks.SharedLocksOf(ctx, e.store, "t", f.ID)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range held {
		got = append(got, l.Owner)
	}
	want := slices.Clone(owners)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("SharedLocksOf owners %v, want %v", got, want)
	}
}
