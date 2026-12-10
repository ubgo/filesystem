package locks

import "github.com/ubgo/filesystem/records"

// locksTable is fs_locks: one row is one file of a scope checked out to one
// owner (an exclusive lock) until it expires, with the token that proves
// the lock. Every column is NOT NULL; a default is written on its line. The
// shape is the one numbered migrations 0001 and 0002 left.
func locksTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Table,
		Type:  "FsLock",
		Columns: []records.ColumnSpec{
			records.Column(Scope, types.Key),
			records.Column(FileID, types.Key),
			records.Column(Owner, types.Key),
			records.Column(ExpiresAt, types.Timestamp),
			records.Column(LockedAt, types.Timestamp),
			records.Column(Token, types.Key).Default(""),
		},
		PrimaryKey: []records.IndexColumn{records.Key(Scope), records.Key(FileID)},
		Indexes: []records.Index{
			// Sweep deletes expired locks across every scope.
			{Was: "fs_locks_expires", Columns: []records.IndexColumn{records.Key(ExpiresAt)}},
		},
	}
}
