package records

// filesTable is fs_files: one row is one stored file of a scope, its object
// (disk and storage key), what it holds, and where it stands (trashed,
// processing, expiring, view-once). Every column is NOT NULL unless it says
// NULL (a pointer column); a default is written on its line. The shape is
// the one numbered migrations 0001 to 0007 left.
func filesTable(types SQLTypes) Table {
	return Table{
		Table: TableFiles,
		Type:  "FsFile",
		Columns: []ColumnSpec{
			Column(FileID, types.Key),
			Column(FileScope, types.Key),
			Column(FileDisk, types.Short),
			Column(FileKey, types.Long),
			Column(FileFilename, types.Text),
			Column(FileContentType, types.Text),
			Column(FileSize, types.Int),
			Column(FileSHA256, types.Short),
			Column(FileVisibility, types.Short),
			Column(FileMetadata, types.Doc),
			Column(FileCreatedAt, types.Timestamp),
			Column(FileDeletedAt, types.Timestamp), // NULL: set while the file is in the trash
			Column(FileUploadedBy, types.Key).Default(""),
			Column(FileStatus, types.Short).Default(StatusReady),
			Column(FileStatusDetail, types.Text).Default(""),
			Column(FileSourceChannel, types.Short).Default(""),
			Column(FileSourceClient, types.Text).Default(""),
			Column(FileSourceIP, types.Short).Default(""),
			Column(FileExpiresAt, types.Timestamp), // NULL: a file that never expires
			Column(FileViewOnce, types.Int).Default(0),
			// Extra digests (upload.Policy.Checksums): nullable, so files
			// stored before them, and files without any, read nil.
			Column(FileChecksums, types.Doc), // NULL
		},
		PrimaryKey: []IndexColumn{Key(FileID)},
		Indexes: []Index{
			// Files lists a scope newest first, paged by (created_at, id).
			{Was: "fs_files_scope_created", Columns: []IndexColumn{Key(FileScope), Key(FileCreatedAt), Key(FileID)}},
			// Content reuse (cas.go) and the lookup by digest find a scope's
			// file by its SHA-256.
			{Was: "fs_files_scope_sha256", Columns: []IndexColumn{Key(FileScope), Key(FileSHA256)}},
			// A retry job or an admin page lists one status of a large
			// scope ("every failed file of this tenant").
			{Was: "fs_files_scope_status", Columns: []IndexColumn{Key(FileScope), Key(FileStatus)}},
			// Shared objects (blobs.go): every deletion asks whether
			// another file still names the object, by disk and key.
			// MySQL caps an index key at 3072 bytes, so it indexes the
			// first objectKeyPrefix characters.
			{Was: "fs_files_object", Columns: []IndexColumn{Key(FileDisk), KeyPrefix(FileKey, objectKeyPrefix)}},
			// SweepExpired reads by expires_at across every scope.
			{Was: "fs_files_expires", Columns: []IndexColumn{Key(FileExpiresAt)}},
		},
	}
}

// objectKeyPrefix is how many characters of storage_key MySQL indexes in
// fsfile_disk_storage_key: 255 utf8mb4 characters are 1020 bytes, which with the
// disk (256 bytes) stays under MySQL's 3072-byte key limit.
const objectKeyPrefix = 255
