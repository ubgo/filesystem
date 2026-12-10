package variants

import "github.com/ubgo/filesystem/records"

// variantsTable is fs_variants: one row is one rendered variant of a file
// (a named transform at a digest of its settings), the object it is stored
// in (disk and key) and its size and dimensions. Every column is NOT NULL.
// The shape is the one numbered migrations 0001 and 0002 left.
func variantsTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Table,
		Type:  "FsVariant",
		Columns: []records.ColumnSpec{
			records.Column(ID, types.Key),
			records.Column(Scope, types.Key),
			records.Column(FileID, types.Key),
			records.Column(Name, types.Short),
			records.Column(Digest, types.Short),
			records.Column(Disk, types.Short),
			records.Column(Key, types.Long),
			records.Column(ContentType, types.Text),
			records.Column(Size, types.Int),
			records.Column(Width, types.Int),
			records.Column(Height, types.Int),
			records.Column(CreatedAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(ID)},
		Indexes: []records.Index{
			// A file has one variant per name and settings digest; the
			// leading column lists a file's variants.
			{Was: indexFileNameDigest, Unique: true, Columns: []records.IndexColumn{records.Key(FileID), records.Key(Name), records.Key(Digest)}},
			// HeldBytes totals a scope's variants.
			{Was: indexByScope, Columns: []records.IndexColumn{records.Key(Scope)}},
		},
	}
}
