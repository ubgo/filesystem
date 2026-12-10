package versions

import "github.com/ubgo/filesystem/records"

// versionsTable is fs_file_versions: one row is one earlier version of a
// file, numbered from 1, the object it kept (disk and key) and what it
// held, from when a replacement moved it aside. Every column is NOT NULL.
// The shape is the one numbered migrations 0001 and 0002 left.
func versionsTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Table,
		Type:  "FsFileVersion",
		Columns: []records.ColumnSpec{
			records.Column(ID, types.Key),
			records.Column(Scope, types.Key),
			records.Column(FileID, types.Key),
			records.Column(Number, types.Int),
			records.Column(Disk, types.Short),
			records.Column(Key, types.Long),
			records.Column(Filename, types.Text),
			records.Column(ContentType, types.Text),
			records.Column(Size, types.Int),
			records.Column(SHA256, types.Short),
			records.Column(ReplacedAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(ID)},
		Indexes: []records.Index{
			// A file's versions by number, each number once.
			{Was: "fs_file_versions_number", Unique: true, Columns: []records.IndexColumn{records.Key(FileID), records.Key(Number)}},
			// HeldBytes totals a scope's versions.
			{Was: indexByScope, Columns: []records.IndexColumn{records.Key(Scope)}},
		},
	}
}

// indexByScope is the earlier name of the index HeldBytes reads by
// (fsfileversion_scope since the naming convention).
const indexByScope = "fs_file_versions_scope"
