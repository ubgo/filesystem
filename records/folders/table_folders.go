package folders

import "github.com/ubgo/filesystem/records"

// foldersTable is fs_folders: one row is one folder of a scope, its parent
// (RootID at the top level), its name and its trash state. The first five
// columns are the shape numbered migration 0001 left; the trash columns
// came with generation 3 and are NULL on a live folder.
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
			records.Column(TrashedAt, types.Timestamp), // NULL: a live folder
			records.Column(TrashedFrom, types.Key),     // NULL but on the folder TrashFolder trashed
			records.Column(TrashedPath, types.Doc),     // NULL but on the folder TrashFolder trashed
		},
		PrimaryKey: []records.IndexColumn{records.Key(ID)},
		Indexes: []records.Index{
			// Siblings have distinct names; the leading columns list a
			// folder's children.
			{Was: "fs_folders_sibling", Unique: true, Columns: []records.IndexColumn{records.Key(Scope), records.Key(ParentID), records.Key(Name)}},
		},
	}
}
