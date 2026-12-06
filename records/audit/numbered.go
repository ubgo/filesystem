package audit

import "github.com/ubgo/filesystem/records"

// numbered is the plugin's numbered migrations, 0001 to 0004, as every release
// before auto mode ran them on engine, under the default table names:
// frozen history the Store checks its earlier ledgers against
// (records.Contribution.Numbered), never run again. Generated once from
// the last numbered release's migrations; never edit it.
func numbered(engine string) []records.Migration {
	switch engine {
	case records.EnginePostgres:
		return []records.Migration{
			{Name: "0001_audit", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_audit\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"at\" TIMESTAMPTZ NOT NULL, \"actor\" TEXT NOT NULL, \"kind\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"attachment_id\" TEXT NOT NULL, \"owner_type\" TEXT NOT NULL, \"owner_id\" TEXT NOT NULL, \"role\" TEXT NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_audit_scope\" ON \"fs_audit\" (\"scope\", \"at\", \"id\")",
				"CREATE INDEX IF NOT EXISTS \"fs_audit_file\" ON \"fs_audit\" (\"scope\", \"file_id\", \"at\", \"id\")",
				"CREATE INDEX IF NOT EXISTS \"fs_audit_actor\" ON \"fs_audit\" (\"scope\", \"actor\", \"at\", \"id\")",
			}},
			{Name: "0002_audit_subject_detail", Statements: []string{
				"ALTER TABLE \"fs_audit\" ADD COLUMN IF NOT EXISTS \"subject\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit\" ADD COLUMN IF NOT EXISTS \"detail\" TEXT NOT NULL DEFAULT ''",
			}},
			{Name: "0003_audit_chain", Statements: []string{
				"ALTER TABLE \"fs_audit\" ADD COLUMN IF NOT EXISTS \"seq\" BIGINT NOT NULL DEFAULT 0",
				"ALTER TABLE \"fs_audit\" ADD COLUMN IF NOT EXISTS \"prev_hash\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit\" ADD COLUMN IF NOT EXISTS \"hash\" TEXT NOT NULL DEFAULT ''",
				"CREATE INDEX IF NOT EXISTS \"fs_audit_seq\" ON \"fs_audit\" (\"scope\", \"seq\")",
				"CREATE TABLE IF NOT EXISTS \"fs_audit_chain\" (\"scope\" TEXT NOT NULL, \"seq\" BIGINT NOT NULL, \"head\" TEXT NOT NULL, \"anchor_seq\" BIGINT NOT NULL, \"anchor_hash\" TEXT NOT NULL, \"since\" TIMESTAMPTZ NOT NULL, \"anchor_at\" TIMESTAMPTZ NOT NULL, \"mac\" TEXT NOT NULL, PRIMARY KEY (\"scope\"))",
			}},
			{Name: "0004_audit_keys_source", Statements: []string{
				"ALTER TABLE \"fs_audit\" ADD COLUMN IF NOT EXISTS \"key_id\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit\" ADD COLUMN IF NOT EXISTS \"source_channel\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit\" ADD COLUMN IF NOT EXISTS \"source_client\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit\" ADD COLUMN IF NOT EXISTS \"source_ip\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit_chain\" ADD COLUMN IF NOT EXISTS \"key_id\" TEXT NOT NULL DEFAULT ''",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_audit", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_audit\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"at\" TIMESTAMP NOT NULL, \"actor\" TEXT NOT NULL, \"kind\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"attachment_id\" TEXT NOT NULL, \"owner_type\" TEXT NOT NULL, \"owner_id\" TEXT NOT NULL, \"role\" TEXT NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_audit_scope\" ON \"fs_audit\" (\"scope\", \"at\", \"id\")",
				"CREATE INDEX IF NOT EXISTS \"fs_audit_file\" ON \"fs_audit\" (\"scope\", \"file_id\", \"at\", \"id\")",
				"CREATE INDEX IF NOT EXISTS \"fs_audit_actor\" ON \"fs_audit\" (\"scope\", \"actor\", \"at\", \"id\")",
			}},
			{Name: "0002_audit_subject_detail", Statements: []string{
				"ALTER TABLE \"fs_audit\" ADD COLUMN \"subject\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit\" ADD COLUMN \"detail\" TEXT NOT NULL DEFAULT ''",
			}},
			{Name: "0003_audit_chain", Statements: []string{
				"ALTER TABLE \"fs_audit\" ADD COLUMN \"seq\" INTEGER NOT NULL DEFAULT 0",
				"ALTER TABLE \"fs_audit\" ADD COLUMN \"prev_hash\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit\" ADD COLUMN \"hash\" TEXT NOT NULL DEFAULT ''",
				"CREATE INDEX IF NOT EXISTS \"fs_audit_seq\" ON \"fs_audit\" (\"scope\", \"seq\")",
				"CREATE TABLE IF NOT EXISTS \"fs_audit_chain\" (\"scope\" TEXT NOT NULL, \"seq\" INTEGER NOT NULL, \"head\" TEXT NOT NULL, \"anchor_seq\" INTEGER NOT NULL, \"anchor_hash\" TEXT NOT NULL, \"since\" TIMESTAMP NOT NULL, \"anchor_at\" TIMESTAMP NOT NULL, \"mac\" TEXT NOT NULL, PRIMARY KEY (\"scope\"))",
			}},
			{Name: "0004_audit_keys_source", Statements: []string{
				"ALTER TABLE \"fs_audit\" ADD COLUMN \"key_id\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit\" ADD COLUMN \"source_channel\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit\" ADD COLUMN \"source_client\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit\" ADD COLUMN \"source_ip\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_audit_chain\" ADD COLUMN \"key_id\" TEXT NOT NULL DEFAULT ''",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_audit", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_audit` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `at` DATETIME(6) NOT NULL, `actor` VARCHAR(191) NOT NULL, `kind` VARCHAR(64) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `attachment_id` VARCHAR(191) NOT NULL, `owner_type` VARCHAR(64) NOT NULL, `owner_id` VARCHAR(191) NOT NULL, `role` VARCHAR(64) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_audit_scope` (`scope`, `at`, `id`), INDEX `fs_audit_file` (`scope`, `file_id`, `at`, `id`), INDEX `fs_audit_actor` (`scope`, `actor`, `at`, `id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_audit_subject_detail", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'subject'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `subject` VARCHAR(191) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'detail'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `detail` MEDIUMTEXT')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"UPDATE fs_audit SET detail = '' WHERE detail IS NULL",
				"ALTER TABLE `fs_audit` MODIFY COLUMN `detail` MEDIUMTEXT NOT NULL",
			}},
			{Name: "0003_audit_chain", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'seq'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `seq` BIGINT NOT NULL DEFAULT 0')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'prev_hash'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `prev_hash` VARCHAR(191) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'hash'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `hash` VARCHAR(191) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND index_name = 'fs_audit_seq'), 'DO 0', 'CREATE INDEX `fs_audit_seq` ON `fs_audit` (`scope`, `seq`)')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"CREATE TABLE IF NOT EXISTS `fs_audit_chain` (`scope` VARCHAR(191) NOT NULL, `seq` BIGINT NOT NULL, `head` VARCHAR(191) NOT NULL, `anchor_seq` BIGINT NOT NULL, `anchor_hash` VARCHAR(191) NOT NULL, `since` DATETIME(6) NOT NULL, `anchor_at` DATETIME(6) NOT NULL, `mac` VARCHAR(191) NOT NULL, PRIMARY KEY (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0004_audit_keys_source", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'key_id'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `key_id` VARCHAR(64) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'source_channel'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `source_channel` VARCHAR(64) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'source_client'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `source_client` VARCHAR(255) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'source_ip'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `source_ip` VARCHAR(64) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit_chain' AND column_name = 'key_id'), 'DO 0', 'ALTER TABLE `fs_audit_chain` ADD COLUMN `key_id` VARCHAR(64) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
		}
	}
}
