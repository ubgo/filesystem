package recordstest

import (
	"database/sql"
	"testing"

	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/sqlb/contrib/migrate"
)

// NumberedRelease builds, on db, the database the last numbered release
// of s's owners left (records v0.1.3 to v0.1.5): every numbered migration
// s.LegacyLedgers knows for the owners recordedAs names, run in order
// through sqlb's ledger in TableNameLedger (under s's table names), each
// recorded under the owner that release used. recordedAs maps an owner as
// s records it (s.OwnerName of the base owner) to that release's owner:
// records.CoreOwner for the core, the plugin's Name for a plugin. A plugin
// test then runs s.Migrate and requires it to adopt every row and change
// nothing: the proof that its switch to auto mode is safe.
func NumberedRelease(t testing.TB, db *sql.DB, s *records.Store, recordedAs map[string]string) {
	t.Helper()
	legacy, err := s.LegacyLedgers()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var ms []migrate.Migration
	for _, l := range legacy {
		old, ok := recordedAs[l.Owner]
		if !ok || seen[l.Owner] {
			continue
		}
		seen[l.Owner] = true
		for _, m := range l.Known {
			ms = append(ms, migrate.Migration{Owner: old, Name: m.Name, Script: m.Script})
		}
	}
	for owner := range recordedAs {
		if !seen[owner] {
			t.Fatalf("recordstest: %s has no numbered migrations in the Store's legacy ledgers", owner)
		}
	}
	lock, err := migrate.NewLock(s.Dialect(), migrate.LockConfig{Kind: migrate.LockNone})
	if err != nil {
		t.Fatal(err)
	}
	l, err := migrate.NewLedger(s.Dialect(), s.TableName(records.TableNameLedger), lock)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.ApplyDB(t.Context(), db, ms...); err != nil {
		t.Fatal(err)
	}
}
