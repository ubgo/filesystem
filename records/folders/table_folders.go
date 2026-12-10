package folders

import "github.com/ubgo/filesystem/records"

// foldersTable is fs_folders: one row is one folder of a scope, its parent
// (RootID at the top level) and its name. Every column is NOT NULL. The
// shape is the one numbered migration 0001 left.
func foldersTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Folders,
		Type:  "FsFolder",
		Columns: []records.ColumnSpec{
			records.Column(ID, types.Key),
			records.Column(Scope, types.Key),
			records.Column(ParentID, types.Key),
			records.Column(Name, types.Text),
			records.Column(CreatedAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(ID)},
		Indexes: []records.Index{
			// Siblings have distinct names; the leading columns list a
			// folder's children.
			{Was: "fs_folders_sibling", Unique: true, Columns: []records.IndexColumn{records.Key(Scope), records.Key(ParentID), records.Key(Name)}},
		},
	}
}
