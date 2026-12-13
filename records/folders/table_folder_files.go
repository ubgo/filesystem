package folders

import "github.com/ubgo/filesystem/records"

// placesTable is fs_folder_files: one row places one file in one folder of
// its scope (a file is in at most one folder). Every column is NOT NULL.
// The first three are the shape numbered migration 0001 left;
// trashed_with came with generation 3.
func placesTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Places,
		Type:  "FsFolderFile",
		Columns: []records.ColumnSpec{
			records.Column(PlaceFileID, types.Key),
			records.Column(PlaceScope, types.Key),
			records.Column(PlaceFolderID, types.Key),
			records.Column(PlaceTrashedWith, types.Key).Default(""),
		},
		PrimaryKey: []records.IndexColumn{records.Key(PlaceFileID)},
		Indexes: []records.Index{
			// A folder's files.
			{Was: "fs_folder_files_folder", Columns: []records.IndexColumn{records.Key(PlaceScope), records.Key(PlaceFolderID)}},
			// The files a trashed folder took with it (RestoreFolder,
			// PurgeFolder, TrashedFiles).
			{Columns: []records.IndexColumn{records.Key(PlaceScope), records.Key(PlaceTrashedWith)}},
		},
	}
}
