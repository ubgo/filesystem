package folders

import "github.com/ubgo/filesystem/records"

// locksTable is fs_folder_locks: one row per scope whose tree changed, the
// row each change of the tree's shape locks first (lockScope), so those
// changes of one scope run one at a time. Every column is NOT NULL. The
// shape is the one numbered migration 0002 created.
func locksTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Locks,
		Type:  "FsFolderLock",
		Columns: []records.ColumnSpec{
			records.Column(LockScope, types.Key),
			records.Column(LockVersion, types.Int),
		},
		PrimaryKey: []records.IndexColumn{records.Key(LockScope)},
	}
}
