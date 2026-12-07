package quota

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
			{Name: "0001_usage", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_quota_usage\" (\"scope\" TEXT NOT NULL, \"bytes\" BIGINT NOT NULL, \"files\" BIGINT NOT NULL, \"updated_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"scope\"))",
			}},
			{Name: "0002_uploader_usage", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_quota_uploader_usage\" (\"scope\" TEXT NOT NULL, \"uploader\" TEXT NOT NULL, \"bytes\" BIGINT NOT NULL, \"files\" BIGINT NOT NULL, \"updated_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"scope\", \"uploader\"))",
			}},
			{Name: "0003_reservations", Statements: []string{
				"ALTER TABLE \"fs_quota_usage\" ADD COLUMN IF NOT EXISTS \"reserved\" BIGINT NOT NULL DEFAULT 0",
				"CREATE TABLE IF NOT EXISTS \"fs_quota_reservations\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"bytes\" BIGINT NOT NULL, \"expires_at\" TIMESTAMPTZ NOT NULL, \"created_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_quota_reservations_scope\" ON \"fs_quota_reservations\" (\"scope\")",
				"CREATE INDEX IF NOT EXISTS \"fs_quota_reservations_expires\" ON \"fs_quota_reservations\" (\"expires_at\")",
			}},
			{Name: "0004_dimension_usage", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_quota_dimension_usage\" (\"dimension\" TEXT NOT NULL, \"bytes\" BIGINT NOT NULL, \"files\" BIGINT NOT NULL, \"updated_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"dimension\"))",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_usage", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_quota_usage\" (\"scope\" TEXT NOT NULL, \"bytes\" INTEGER NOT NULL, \"files\" INTEGER NOT NULL, \"updated_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"scope\"))",
			}},
			{Name: "0002_uploader_usage", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_quota_uploader_usage\" (\"scope\" TEXT NOT NULL, \"uploader\" TEXT NOT NULL, \"bytes\" INTEGER NOT NULL, \"files\" INTEGER NOT NULL, \"updated_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"scope\", \"uploader\"))",
			}},
			{Name: "0003_reservations", Statements: []string{
				"ALTER TABLE \"fs_quota_usage\" ADD COLUMN \"reserved\" INTEGER NOT NULL DEFAULT 0",
				"CREATE TABLE IF NOT EXISTS \"fs_quota_reservations\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"bytes\" INTEGER NOT NULL, \"expires_at\" TIMESTAMP NOT NULL, \"created_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_quota_reservations_scope\" ON \"fs_quota_reservations\" (\"scope\")",
				"CREATE INDEX IF NOT EXISTS \"fs_quota_reservations_expires\" ON \"fs_quota_reservations\" (\"expires_at\")",
			}},
			{Name: "0004_dimension_usage", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_quota_dimension_usage\" (\"dimension\" TEXT NOT NULL, \"bytes\" INTEGER NOT NULL, \"files\" INTEGER NOT NULL, \"updated_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"dimension\"))",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_usage", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_quota_usage` (`scope` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `files` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_uploader_usage", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_quota_uploader_usage` (`scope` VARCHAR(191) NOT NULL, `uploader` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `files` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `uploader`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0003_reservations", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_quota_usage' AND column_name = 'reserved'), 'DO 0', 'ALTER TABLE `fs_quota_usage` ADD COLUMN `reserved` BIGINT NOT NULL DEFAULT 0')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"CREATE TABLE IF NOT EXISTS `fs_quota_reservations` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `expires_at` DATETIME(6) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_quota_reservations_scope` (`scope`), INDEX `fs_quota_reservations_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0004_dimension_usage", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_quota_dimension_usage` (`dimension` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `files` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`dimension`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
		}
	}
}
