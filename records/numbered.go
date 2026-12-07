package records

// numbered is the core's numbered migrations, 0001 to 0007, as every
// release from v0.1.0 to v0.1.5 ran them on engine, under the default
// table names: frozen history the legacy ledgers are checked against
// (Store.LegacyLedgers), never run again. Generated once from the last
// numbered release's migrations; never edit it.
func numbered(engine string) []Migration {
	switch engine {
	case EnginePostgres:
		return []Migration{
			{Name: "0001_files_and_attachments", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_files\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"disk\" TEXT NOT NULL, \"storage_key\" TEXT NOT NULL, \"filename\" TEXT NOT NULL, \"content_type\" TEXT NOT NULL, \"size\" BIGINT NOT NULL, \"sha256\" TEXT NOT NULL, \"visibility\" TEXT NOT NULL, \"metadata\" TEXT NOT NULL, \"created_at\" TIMESTAMPTZ NOT NULL, \"deleted_at\" TIMESTAMPTZ, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_files_scope_created\" ON \"fs_files\" (\"scope\", \"created_at\", \"id\")",
				"CREATE INDEX IF NOT EXISTS \"fs_files_scope_sha256\" ON \"fs_files\" (\"scope\", \"sha256\")",
				"CREATE TABLE IF NOT EXISTS \"fs_attachments\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"owner_type\" TEXT NOT NULL, \"owner_id\" TEXT NOT NULL, \"role\" TEXT NOT NULL, \"position\" BIGINT NOT NULL, \"created_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_attachments_owner\" ON \"fs_attachments\" (\"scope\", \"owner_type\", \"owner_id\", \"role\", \"file_id\")",
				"CREATE INDEX IF NOT EXISTS \"fs_attachments_file\" ON \"fs_attachments\" (\"file_id\")",
			}},
			{Name: "0002_files_uploaded_by", Statements: []string{
				"ALTER TABLE \"fs_files\" ADD COLUMN IF NOT EXISTS \"uploaded_by\" TEXT NOT NULL DEFAULT ''",
			}},
			{Name: "0003_files_status", Statements: []string{
				"ALTER TABLE \"fs_files\" ADD COLUMN IF NOT EXISTS \"status\" TEXT NOT NULL DEFAULT 'ready'",
				"ALTER TABLE \"fs_files\" ADD COLUMN IF NOT EXISTS \"status_detail\" TEXT NOT NULL DEFAULT ''",
				"CREATE INDEX IF NOT EXISTS \"fs_files_scope_status\" ON \"fs_files\" (\"scope\", \"status\")",
			}},
			{Name: "0004_files_object", Statements: []string{
				"CREATE INDEX IF NOT EXISTS \"fs_files_object\" ON \"fs_files\" (\"disk\", \"storage_key\")",
			}},
			{Name: "0005_files_source", Statements: []string{
				"ALTER TABLE \"fs_files\" ADD COLUMN IF NOT EXISTS \"source_channel\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_files\" ADD COLUMN IF NOT EXISTS \"source_client\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_files\" ADD COLUMN IF NOT EXISTS \"source_ip\" TEXT NOT NULL DEFAULT ''",
			}},
			{Name: "0006_files_expiry", Statements: []string{
				"ALTER TABLE \"fs_files\" ADD COLUMN IF NOT EXISTS \"expires_at\" TIMESTAMPTZ",
				"ALTER TABLE \"fs_files\" ADD COLUMN IF NOT EXISTS \"view_once\" BIGINT NOT NULL DEFAULT 0",
				"CREATE INDEX IF NOT EXISTS \"fs_files_expires\" ON \"fs_files\" (\"expires_at\")",
			}},
			{Name: "0007_files_checksums", Statements: []string{
				"ALTER TABLE \"fs_files\" ADD COLUMN IF NOT EXISTS \"checksums\" TEXT",
			}},
		}
	case EngineSQLite:
		return []Migration{
			{Name: "0001_files_and_attachments", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_files\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"disk\" TEXT NOT NULL, \"storage_key\" TEXT NOT NULL, \"filename\" TEXT NOT NULL, \"content_type\" TEXT NOT NULL, \"size\" INTEGER NOT NULL, \"sha256\" TEXT NOT NULL, \"visibility\" TEXT NOT NULL, \"metadata\" TEXT NOT NULL, \"created_at\" TIMESTAMP NOT NULL, \"deleted_at\" TIMESTAMP, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_files_scope_created\" ON \"fs_files\" (\"scope\", \"created_at\", \"id\")",
				"CREATE INDEX IF NOT EXISTS \"fs_files_scope_sha256\" ON \"fs_files\" (\"scope\", \"sha256\")",
				"CREATE TABLE IF NOT EXISTS \"fs_attachments\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"owner_type\" TEXT NOT NULL, \"owner_id\" TEXT NOT NULL, \"role\" TEXT NOT NULL, \"position\" INTEGER NOT NULL, \"created_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_attachments_owner\" ON \"fs_attachments\" (\"scope\", \"owner_type\", \"owner_id\", \"role\", \"file_id\")",
				"CREATE INDEX IF NOT EXISTS \"fs_attachments_file\" ON \"fs_attachments\" (\"file_id\")",
			}},
			{Name: "0002_files_uploaded_by", Statements: []string{
				"ALTER TABLE \"fs_files\" ADD COLUMN \"uploaded_by\" TEXT NOT NULL DEFAULT ''",
			}},
			{Name: "0003_files_status", Statements: []string{
				"ALTER TABLE \"fs_files\" ADD COLUMN \"status\" TEXT NOT NULL DEFAULT 'ready'",
				"ALTER TABLE \"fs_files\" ADD COLUMN \"status_detail\" TEXT NOT NULL DEFAULT ''",
				"CREATE INDEX IF NOT EXISTS \"fs_files_scope_status\" ON \"fs_files\" (\"scope\", \"status\")",
			}},
			{Name: "0004_files_object", Statements: []string{
				"CREATE INDEX IF NOT EXISTS \"fs_files_object\" ON \"fs_files\" (\"disk\", \"storage_key\")",
			}},
			{Name: "0005_files_source", Statements: []string{
				"ALTER TABLE \"fs_files\" ADD COLUMN \"source_channel\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_files\" ADD COLUMN \"source_client\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_files\" ADD COLUMN \"source_ip\" TEXT NOT NULL DEFAULT ''",
			}},
			{Name: "0006_files_expiry", Statements: []string{
				"ALTER TABLE \"fs_files\" ADD COLUMN \"expires_at\" TIMESTAMP",
				"ALTER TABLE \"fs_files\" ADD COLUMN \"view_once\" INTEGER NOT NULL DEFAULT 0",
				"CREATE INDEX IF NOT EXISTS \"fs_files_expires\" ON \"fs_files\" (\"expires_at\")",
			}},
			{Name: "0007_files_checksums", Statements: []string{
				"ALTER TABLE \"fs_files\" ADD COLUMN \"checksums\" TEXT",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []Migration{
			{Name: "0001_files_and_attachments", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_files` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `disk` VARCHAR(64) NOT NULL, `storage_key` VARCHAR(1024) NOT NULL, `filename` VARCHAR(255) NOT NULL, `content_type` VARCHAR(255) NOT NULL, `size` BIGINT NOT NULL, `sha256` VARCHAR(64) NOT NULL, `visibility` VARCHAR(64) NOT NULL, `metadata` MEDIUMTEXT NOT NULL, `created_at` DATETIME(6) NOT NULL, `deleted_at` DATETIME(6), PRIMARY KEY (`id`), INDEX `fs_files_scope_created` (`scope`, `created_at`, `id`), INDEX `fs_files_scope_sha256` (`scope`, `sha256`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
				"CREATE TABLE IF NOT EXISTS `fs_attachments` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `owner_type` VARCHAR(64) NOT NULL, `owner_id` VARCHAR(191) NOT NULL, `role` VARCHAR(64) NOT NULL, `position` BIGINT NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `fs_attachments_owner` UNIQUE (`scope`, `owner_type`, `owner_id`, `role`, `file_id`), INDEX `fs_attachments_file` (`file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_files_uploaded_by", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'uploaded_by'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `uploaded_by` VARCHAR(191) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
			{Name: "0003_files_status", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'status'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `status` VARCHAR(64) NOT NULL DEFAULT ''ready''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'status_detail'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `status_detail` VARCHAR(255) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND index_name = 'fs_files_scope_status'), 'DO 0', 'CREATE INDEX `fs_files_scope_status` ON `fs_files` (`scope`, `status`)')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
			{Name: "0004_files_object", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND index_name = 'fs_files_object'), 'DO 0', 'CREATE INDEX `fs_files_object` ON `fs_files` (`disk`, `storage_key`(255))')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
			{Name: "0005_files_source", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'source_channel'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `source_channel` VARCHAR(64) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'source_client'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `source_client` VARCHAR(255) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'source_ip'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `source_ip` VARCHAR(64) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
			{Name: "0006_files_expiry", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'expires_at'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `expires_at` DATETIME(6)')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'view_once'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `view_once` BIGINT NOT NULL DEFAULT 0')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND index_name = 'fs_files_expires'), 'DO 0', 'CREATE INDEX `fs_files_expires` ON `fs_files` (`expires_at`)')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
			{Name: "0007_files_checksums", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'checksums'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `checksums` MEDIUMTEXT')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
		}
	}
}
