package egress

import "github.com/ubgo/filesystem/records"

// dailyTable is fs_egress_dailies: one row is one scope's reads in one
// bucket (a UTC day, or a WithBucket bucket): bytes and requests served,
// and how much of them Report has reported. Every column is NOT NULL. The
// shape is the one numbered migration 0001 left.
func dailyTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Table,
		Type:  "FsEgressDaily",
		Was:   "fs_egress_daily",
		Columns: []records.ColumnSpec{
			records.Column(Scope, types.Key),
			records.Column(Day, types.Short),
			records.Column(Bytes, types.Int),
			records.Column(Requests, types.Int),
			records.Column(ReportedBytes, types.Int),
			records.Column(ReportedRequests, types.Int),
			records.Column(UpdatedAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(Scope), records.Key(Day)},
		Indexes: []records.Index{
			// Report and Prune read every scope's buckets of a day, or
			// before one.
			{Was: "fs_egress_daily_day", Columns: []records.IndexColumn{records.Key(Day), records.Key(Scope)}},
		},
	}
}
