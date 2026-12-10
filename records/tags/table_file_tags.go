package tags

import "github.com/ubgo/filesystem/records"

// tagsTable is fs_file_tags: one row puts one tag on one file of a scope.
// Every column is NOT NULL. The shape is the one numbered migration 0001
// left.
func tagsTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Table,
		Type:  "FsFileTag",
		Columns: []records.ColumnSpec{
			records.Column(Scope, types.Key),
			records.Column(FileID, types.Key),
			records.Column(Tag, types.Short),
		},
		PrimaryKey: []records.IndexColumn{records.Key(FileID), records.Key(Tag)},
		Indexes: []records.Index{
			// A scope's files with a tag.
			{Was: "fs_file_tags_tag", Columns: []records.IndexColumn{records.Key(Scope), records.Key(Tag), records.Key(FileID)}},
		},
	}
}
