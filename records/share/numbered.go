package share

import "github.com/ubgo/filesystem/records"

// numbered is the plugin's numbered migrations, 0001 and 0002, as every release
// before auto mode ran them on engine, under the default table names:
// frozen history the Store checks its earlier ledgers against
// (records.Contribution.Numbered), never run again. Generated once from
// the last numbered release's migrations; never edit it.
func numbered(engine string) []records.Migration {
	switch engine {
	case records.EnginePostgres:
		return []records.Migration{
			{Name: "0001_shares", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_shares\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"token_hash\" TEXT NOT NULL, \"expires_at\" TIMESTAMPTZ NOT NULL, \"max_downloads\" BIGINT NOT NULL, \"downloads\" BIGINT NOT NULL, \"revoked_at\" TIMESTAMPTZ, \"created_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_shares_token\" ON \"fs_shares\" (\"token_hash\")",
				"CREATE INDEX IF NOT EXISTS \"fs_shares_file\" ON \"fs_shares\" (\"file_id\")",
			}},
			{Name: "0002_shares_access", Statements: []string{
				"ALTER TABLE \"fs_shares\" ADD COLUMN IF NOT EXISTS \"password_hash\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_shares\" ADD COLUMN IF NOT EXISTS \"target_kind\" TEXT NOT NULL DEFAULT 'file'",
				"ALTER TABLE \"fs_shares\" ADD COLUMN IF NOT EXISTS \"target_ref\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_shares\" ADD COLUMN IF NOT EXISTS \"mode\" TEXT NOT NULL DEFAULT 'download'",
				"CREATE TABLE IF NOT EXISTS \"fs_share_events\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"share_id\" TEXT NOT NULL, \"at\" TIMESTAMPTZ NOT NULL, \"viewer\" TEXT NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_share_events_share\" ON \"fs_share_events\" (\"share_id\", \"at\", \"id\")",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_shares", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_shares\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"token_hash\" TEXT NOT NULL, \"expires_at\" TIMESTAMP NOT NULL, \"max_downloads\" INTEGER NOT NULL, \"downloads\" INTEGER NOT NULL, \"revoked_at\" TIMESTAMP, \"created_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_shares_token\" ON \"fs_shares\" (\"token_hash\")",
				"CREATE INDEX IF NOT EXISTS \"fs_shares_file\" ON \"fs_shares\" (\"file_id\")",
			}},
			{Name: "0002_shares_access", Statements: []string{
				"ALTER TABLE \"fs_shares\" ADD COLUMN \"password_hash\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_shares\" ADD COLUMN \"target_kind\" TEXT NOT NULL DEFAULT 'file'",
				"ALTER TABLE \"fs_shares\" ADD COLUMN \"target_ref\" TEXT NOT NULL DEFAULT ''",
				"ALTER TABLE \"fs_shares\" ADD COLUMN \"mode\" TEXT NOT NULL DEFAULT 'download'",
				"CREATE TABLE IF NOT EXISTS \"fs_share_events\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"share_id\" TEXT NOT NULL, \"at\" TIMESTAMP NOT NULL, \"viewer\" TEXT NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_share_events_share\" ON \"fs_share_events\" (\"share_id\", \"at\", \"id\")",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_shares", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_shares` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `token_hash` VARCHAR(64) NOT NULL, `expires_at` DATETIME(6) NOT NULL, `max_downloads` BIGINT NOT NULL, `downloads` BIGINT NOT NULL, `revoked_at` DATETIME(6), `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `fs_shares_token` UNIQUE (`token_hash`), INDEX `fs_shares_file` (`file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_shares_access", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_shares' AND column_name = 'password_hash'), 'DO 0', 'ALTER TABLE `fs_shares` ADD COLUMN `password_hash` VARCHAR(255) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_shares' AND column_name = 'target_kind'), 'DO 0', 'ALTER TABLE `fs_shares` ADD COLUMN `target_kind` VARCHAR(64) NOT NULL DEFAULT ''file''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_shares' AND column_name = 'target_ref'), 'DO 0', 'ALTER TABLE `fs_shares` ADD COLUMN `target_ref` VARCHAR(191) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_shares' AND column_name = 'mode'), 'DO 0', 'ALTER TABLE `fs_shares` ADD COLUMN `mode` VARCHAR(64) NOT NULL DEFAULT ''download''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"CREATE TABLE IF NOT EXISTS `fs_share_events` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `share_id` VARCHAR(191) NOT NULL, `at` DATETIME(6) NOT NULL, `viewer` VARCHAR(191) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_share_events_share` (`share_id`, `at`, `id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
		}
	}
}
