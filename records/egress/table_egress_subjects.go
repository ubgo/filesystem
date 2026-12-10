package egress

import "github.com/ubgo/filesystem/records"

// subjectTable is fs_egress_subjects: one row is one subject's reads (a
// share link, an uploader; WithPerSubject) in one bucket of a scope, bytes
// and requests served. Every column is NOT NULL. The shape is the one
// numbered migration 0002 created.
func subjectTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: SubjectTable,
		Type:  "FsEgressSubject",
		Columns: []records.ColumnSpec{
			records.Column(SubjectScope, types.Key),
			records.Column(SubjectKind, types.Short),
			records.Column(SubjectID, types.Key),
			records.Column(SubjectDay, types.Short),
			records.Column(SubjectBytes, types.Int),
			records.Column(SubjectRequests, types.Int),
			records.Column(SubjectUpdatedAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(SubjectScope), records.Key(SubjectKind), records.Key(SubjectID), records.Key(SubjectDay)},
		Indexes: []records.Index{
			// Prune deletes the buckets before a day, across scopes.
			{Was: "fs_egress_subjects_day", Columns: []records.IndexColumn{records.Key(SubjectDay)}},
		},
	}
}
