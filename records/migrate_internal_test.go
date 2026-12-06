package records

import (
	"testing"
	"time"

	"github.com/ubgo/sqlb/contrib/migrate"
)

// TestLegacyTimes: every form fs_migrations' applied_at reaches the
// translator in is read as the instant it names, a time without a zone as
// UTC, and the row is handed on in RFC 3339; anything else stops the
// adoption.
func TestLegacyTimes(t *testing.T) {
	want := time.Date(2025, 3, 4, 5, 6, 7, 890000000, time.UTC)
	for _, v := range []string{
		"2025-03-04T05:06:07.89Z",      // a driver that returns time.Time (pgx, parseTime=true, modernc)
		"2025-03-04 05:06:07.89+00:00", // Postgres timestamptz as text
		"2025-03-04 05:06:07.89+00",    // the same, short zone
		"2025-03-04 05:06:07.890000",   // MySQL DATETIME(6) without parseTime
		"2025-03-04T07:06:07.89+02:00", // another zone
		"2025-03-04 05:06:07.89",       // SQLite text
	} {
		got, err := parseLegacyTime(v)
		if err != nil || !got.Equal(want) {
			t.Errorf("%q = %v, %v; want %v", v, got, err, want)
		}
	}
	if _, err := parseLegacyTime("yesterday"); err == nil {
		t.Error("a value that is no time was read")
	}
	// Through the translator: the row leaves in RFC 3339 and with sqlb's
	// checksum of the frozen statements.
	s := &Store{dialect: nil}
	m := Migration{Name: "0001_x", Statements: []string{"CREATE TABLE x (a INTEGER)"}}
	ls := s.legacyFor(part{legacyOwner: CoreOwner, c: Contribution{Contribution: migrate.Contribution{Owner: MigrationOwner}, Numbered: []Migration{m}}})
	r, err := ls[1].Translate(migrate.LegacyRow{Owner: CoreOwner, Name: m.Name, Checksum: m.Checksum(), AppliedAt: "2025-03-04 05:06:07.890000"})
	if err != nil || r.Owner != MigrationOwner || r.AppliedAt != "2025-03-04T05:06:07.89Z" || r.Checksum != migrate.Checksum(m.script()) {
		t.Fatalf("translated = %+v, %v", r, err)
	}
	if _, err := ls[1].Translate(migrate.LegacyRow{Owner: CoreOwner, Name: m.Name, Checksum: "edited", AppliedAt: "2025-03-04 05:06:07"}); err == nil {
		t.Fatal("a changed checksum was translated")
	}
	if _, err := ls[1].Translate(migrate.LegacyRow{Owner: CoreOwner, Name: m.Name, Checksum: m.Checksum(), AppliedAt: "yesterday"}); err == nil {
		t.Fatal("a row whose time is no time was translated")
	}
	if other, err := ls[1].Translate(migrate.LegacyRow{Owner: "acl", Name: "0001_grants", Checksum: "c", AppliedAt: "t"}); err != nil || other.Owner != "acl" {
		t.Fatalf("another owner's row = %+v, %v; want it left for its own entry", other, err)
	}
}
