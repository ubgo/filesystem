package quota

import "github.com/ubgo/filesystem/records"

// dimensionTable is fs_quota_dimension_usages: one row per dimension key
// (WithDimensions), the bytes and files it holds across every scope. It
// exists whether or not the option is on, and is filled only with it.
// Every column is NOT NULL. The shape is the one numbered migration 0004
// created.
func dimensionTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: DimensionTable,
		Type:  "FsQuotaDimensionUsage",
		Was:   "fs_quota_dimension_usage",
		Columns: []records.ColumnSpec{
			records.Column(DimensionKey, types.Key),
			records.Column(DimensionBytes, types.Int),
			records.Column(DimensionFiles, types.Int),
			records.Column(DimensionUpdatedAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(DimensionKey)},
	}
}
