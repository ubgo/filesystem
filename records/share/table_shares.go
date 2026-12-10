package share

import "github.com/ubgo/filesystem/records"

// sharesTable is fs_shares: one row is one share link (its token's hash) to
// a file, a folder or an upload target of a scope, with its limits
// (expiry, downloads, password) and its mode. Every column is NOT NULL
// unless it says NULL; a default is written on its line. The shape is the
// one numbered migrations 0001 and 0002 left.
// ds:def id=plugin-contribution-anb3vku9
func sharesTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: Table,
		Type:  "FsShare",
		Columns: []records.ColumnSpec{
			records.Column(ID, types.Key),
			records.Column(Scope, types.Key),
			records.Column(FileID, types.Key),
			records.Column(TokenHash, types.Short),
			records.Column(ExpiresAt, types.Timestamp),
			records.Column(MaxDownloads, types.Int),
			records.Column(Downloads, types.Int),
			records.Column(RevokedAt, types.Timestamp), // NULL: a link not revoked
			records.Column(CreatedAt, types.Timestamp),
			records.Column(PasswordHash, types.Text).Default(""),
			records.Column(TargetKind, types.Short).Default(KindFile),
			records.Column(TargetRef, types.Key).Default(""),
			records.Column(Mode, types.Short).Default(ModeDownload),
		},
		PrimaryKey: []records.IndexColumn{records.Key(ID)},
		Indexes: []records.Index{
			// A request finds its link by the token's hash, which is
			// unique.
			{Was: "fs_shares_token", Unique: true, Columns: []records.IndexColumn{records.Key(TokenHash)}},
			// A file's links (listing them, removing them with the file).
			{Was: "fs_shares_file", Columns: []records.IndexColumn{records.Key(FileID)}},
		},
	}
}
