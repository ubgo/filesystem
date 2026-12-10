package quota

import "github.com/ubgo/filesystem/records"

// uploaderTable is fs_quota_uploader_usages: one row per scope and uploader
// (records.File.UploadedBy), the bytes and files that uploader holds there
// (WithUploaderLimits). Every column is NOT NULL. The shape is the one
// numbered migration 0002 created.
func uploaderTable(types records.SQLTypes) records.Table {
	return records.Table{
		Table: UploaderTable,
		Type:  "FsQuotaUploaderUsage",
		Was:   "fs_quota_uploader_usage",
		Columns: []records.ColumnSpec{
			records.Column(UploaderScope, types.Key),
			records.Column(Uploader, types.Key),
			records.Column(UploaderBytes, types.Int),
			records.Column(UploaderFiles, types.Int),
			records.Column(UploaderUpdatedAt, types.Timestamp),
		},
		PrimaryKey: []records.IndexColumn{records.Key(UploaderScope), records.Key(Uploader)},
	}
}
