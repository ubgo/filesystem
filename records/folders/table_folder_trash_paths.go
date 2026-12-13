package folders

import "github.com/ubgo/filesystem/records"

// trashPathsTable is fs_folder_trash_paths: one row remembers the folder
// a trashed file was in when that folder was deleted (WithRestorePaths),
// as the folder names from the top level down joined with "/", so
// restoring the file recreates the path and puts it back there. Every
// column is NOT NULL. It came with generation 3.
func trashPathsTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: TrashPaths,
		Type:  "FsFolderTrashPath",
		Columns: []records.ColumnSpec{
			records.Column(TrashPathFileID, types.Key),
			records.Column(TrashPathScope, types.Key),
			records.Column(TrashPathNames, types.Doc),
		},
		PrimaryKey: []records.IndexColumn{records.Key(TrashPathFileID)},
	}
}
