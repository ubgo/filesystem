package uploadsessions

import "github.com/ubgo/filesystem/records"

// sessionsTable is fs_upload_sessions: one row is one upload session (an
// upload.SessionStore entry): its secret's hash, the key or prefix it may
// write, its size and type limits, and when it expires. Every column is
// NOT NULL. The shape is the one numbered migration 0001 left.
func sessionsTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Table,
		Type:  "FsUploadSession",
		Columns: []records.ColumnSpec{
			records.Column(ID, types.Key),
			records.Column(SecretHash, types.Short),
			records.Column(Key, types.Long),
			records.Column(Prefix, types.Long),
			records.Column(MaxSize, types.Int),
			records.Column(Allowed, types.Doc),
			records.Column(CreatedAt, types.Timestamp),
			records.Column(ExpiresAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(ID)},
		Indexes: []records.Index{
			// Sweep deletes by expiry.
			{Was: "fs_upload_sessions_expires", Columns: []records.IndexColumn{records.Key(ExpiresAt)}},
		},
	}
}
