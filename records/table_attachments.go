package records

// attachmentsTable is fs_attachments: one row attaches one file to one
// owner (an application row: its type and ID) under a role, at a position
// among that owner's files of the role. Every column is NOT NULL. The shape
// is the one numbered migration 0001 left.
func attachmentsTable(types SQLTypes) Table {
	return Table{
		Table: TableAttachments,
		Type:  "FsAttachment",
		Columns: []ColumnSpec{
			Column(AttachmentID, types.Key),
			Column(AttachmentScope, types.Key),
			Column(AttachmentFileID, types.Key),
			Column(AttachmentOwnerType, types.Short),
			Column(AttachmentOwnerID, types.Key),
			Column(AttachmentRole, types.Short),
			Column(AttachmentPosition, types.Int),
			Column(AttachmentCreatedAt, types.Timestamp),
		},
		PrimaryKey: []IndexColumn{Key(AttachmentID)},
		Indexes: []Index{
			// A file is attached to an owner under a role once; the
			// leading columns list an owner's files of a role.
			{Was: "fs_attachments_owner", Unique: true, Columns: []IndexColumn{
				Key(AttachmentScope),
				Key(AttachmentOwnerType),
				Key(AttachmentOwnerID),
				Key(AttachmentRole),
				Key(AttachmentFileID),
			}},
			// A file's attachments (its owners, Usage, purging a file).
			{Was: "fs_attachments_file", Columns: []IndexColumn{Key(AttachmentFileID)}},
		},
	}
}
