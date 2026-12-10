package folders

import "github.com/ubgo/filesystem/records"

// shortcutsTable is fs_folder_shortcuts: one row shows one file inside one
// more folder of its scope besides its own (WithShortcuts). Every column is
// NOT NULL. The table exists whether or not the option is on. The shape is
// the one numbered migration 0003 created.
func shortcutsTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Shortcuts,
		Type:  "FsFolderShortcut",
		Columns: []records.ColumnSpec{
			records.Column(ShortcutScope, types.Key),
			records.Column(ShortcutFolderID, types.Key),
			records.Column(ShortcutFileID, types.Key),
			records.Column(ShortcutCreatedAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(ShortcutScope), records.Key(ShortcutFolderID), records.Key(ShortcutFileID)},
		Indexes: []records.Index{
			// A file's shortcuts, removed with the file.
			{Was: "fs_folder_shortcuts_file", Columns: []records.IndexColumn{records.Key(ShortcutScope), records.Key(ShortcutFileID)}},
		},
	}
}
