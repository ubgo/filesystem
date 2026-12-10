package audit

import "github.com/ubgo/filesystem/records"

// auditTable is fs_audits: one row is one entry of a scope's audit log, a
// file or attachment event with who did it, when and from where, and its
// place in the scope's hash chain (WithHashChain). Every column is NOT
// NULL; a default is written on its line. Every column exists whether or
// not an option that fills it is on, so turning one on later needs no
// change. The shape is the one numbered migrations 0001 to 0004 left.
func auditTable(types records.SQLTypes, engine string) records.Table {
	// detail is NOT NULL DEFAULT '', except on MySQL, which gives a TEXT
	// column no literal default, so there it has none (0002 added it
	// nullable, filled it with "" and made it NOT NULL); every row holds ""
	// or a JSON object.
	detail := records.Column(Detail, types.Doc).Default("")
	if engine == records.EngineMySQL {
		detail = records.Column(Detail, types.Doc)
	}
	return records.Table{
		Table: Table,
		Type:  "FsAudit",
		Was:   "fs_audit",
		Columns: []records.ColumnSpec{
			records.Column(ID, types.Key),
			records.Column(Scope, types.Key),
			records.Column(At, types.Timestamp),
			records.Column(Actor, types.Key),
			records.Column(Kind, types.Short),
			records.Column(FileID, types.Key),
			records.Column(AttachmentID, types.Key),
			records.Column(OwnerType, types.Short),
			records.Column(OwnerID, types.Key),
			records.Column(Role, types.Short),
			// 0002: the subject and detail plugin events fill
			// (records.Event.Subject and Detail).
			records.Column(Subject, types.Key).Default(""),
			detail, // Doc, DEFAULT '' (none on MySQL), see above
			// 0003: the hash chain (WithHashChain).
			records.Column(Seq, types.Int).Default(0),
			records.Column(PrevHash, types.Key).Default(""),
			records.Column(Hash, types.Key).Default(""),
			// 0004: the keyring's key id and the source (WithSource).
			records.Column(KeyID, types.Short).Default(""),
			records.Column(SourceChannel, types.Short).Default(""),
			records.Column(SourceClient, types.Text).Default(""),
			records.Column(SourceIP, types.Short).Default(""),
		},
		PrimaryKey: []records.IndexColumn{records.Key(ID)},
		Indexes: []records.Index{
			// A scope's log, newest first, paged by (at, id).
			{Was: "fs_audit_scope", Columns: []records.IndexColumn{records.Key(Scope), records.Key(At), records.Key(ID)}},
			// One file's history in a scope.
			{Was: "fs_audit_file", Columns: []records.IndexColumn{records.Key(Scope), records.Key(FileID), records.Key(At), records.Key(ID)}},
			// One actor's history in a scope.
			{Was: "fs_audit_actor", Columns: []records.IndexColumn{records.Key(Scope), records.Key(Actor), records.Key(At), records.Key(ID)}},
			// The hash chain in commit order: Verify, Changes and pruning.
			{Was: "fs_audit_seq", Columns: []records.IndexColumn{records.Key(Scope), records.Key(Seq)}},
		},
	}
}
