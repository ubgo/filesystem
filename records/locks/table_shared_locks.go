package locks

import "github.com/ubgo/filesystem/records"

// sharedTable is fs_shared_locks: one row is one owner's shared lock on one
// file of a scope until it expires, with its token; several owners may
// hold one file at once. Every column is NOT NULL. The shape is the one
// numbered migration 0003 created.
func sharedTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: SharedTable,
		Type:  "FsSharedLock",
		Columns: []records.ColumnSpec{
			records.Column(SharedScope, types.Key),
			records.Column(SharedFileID, types.Key),
			records.Column(SharedOwner, types.Key),
			records.Column(SharedExpiresAt, types.Timestamp),
			records.Column(SharedLockedAt, types.Timestamp),
			records.Column(SharedToken, types.Key),
		},
		PrimaryKey: []records.IndexColumn{records.Key(SharedScope), records.Key(SharedFileID), records.Key(SharedOwner)},
		Indexes: []records.Index{
			// Sweep deletes expired shared locks across every scope.
			{Was: "fs_shared_locks_expires", Columns: []records.IndexColumn{records.Key(SharedExpiresAt)}},
		},
	}
}
