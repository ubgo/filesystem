package quota

import "github.com/ubgo/filesystem/records"

// usageTable is fs_quota_usages: one row per scope, the bytes and files it
// holds and the bytes its open reservations hold. Every column is NOT
// NULL; a default is written on its line. The shape is the one numbered
// migrations 0001 and 0003 left.
func usageTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Table,
		Type:  "FsQuotaUsage",
		Was:   "fs_quota_usage",
		Columns: []records.ColumnSpec{
			records.Column(Scope, types.Key),
			records.Column(Bytes, types.Int),
			records.Column(Files, types.Int),
			records.Column(UpdatedAt, types.Timestamp),
			records.Column(Reserved, types.Int).Default(0),
		},
		PrimaryKey: []records.IndexColumn{records.Key(Scope)},
	}
}
