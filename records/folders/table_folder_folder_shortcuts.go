package folders

import "github.com/ubgo/filesystem/records"

// folderShortcutsTable is fs_folder_folder_shortcuts: one row shows one
// folder (the target) inside one more folder of its scope besides its
// parent (WithFolderShortcuts). Every column is NOT NULL. The table exists
// whether or not the option is on. The shape is the one numbered migration
// 0004 created.
func folderShortcutsTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: FolderShortcuts,
		Type:  "FsFolderFolderShortcut",
		Columns: []records.ColumnSpec{
			records.Column(FolderShortcutScope, types.Key),
			records.Column(FolderShortcutFolderID, types.Key),
			records.Column(FolderShortcutTargetID, types.Key),
			records.Column(FolderShortcutCreatedAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(FolderShortcutScope), records.Key(FolderShortcutFolderID), records.Key(FolderShortcutTargetID)},
		Indexes: []records.Index{
			// The shortcuts to a folder, removed with it.
			{Was: "fs_folder_folder_shortcuts_target", Columns: []records.IndexColumn{records.Key(FolderShortcutScope), records.Key(FolderShortcutTargetID)}},
		},
	}
}
