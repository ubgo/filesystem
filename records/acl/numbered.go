package acl

import "github.com/ubgo/filesystem/records"

// numbered is the plugin's numbered migrations, 0001 to 0004 (0004 under WithLevelsPerSubject), as every release
// before auto mode ran them on engine, under the default table names:
// frozen history the Store checks its earlier ledgers against
// (records.Contribution.Numbered), never run again. Generated once from
// the last numbered release's migrations; never edit it.
func numbered(engine string) []records.Migration {
	switch engine {
	case records.EnginePostgres:
		return []records.Migration{
			{Name: "0001_grants", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_acl_grants\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"subject\" TEXT NOT NULL, \"resource_kind\" TEXT NOT NULL, \"resource_id\" TEXT NOT NULL, \"level\" TEXT NOT NULL, \"created_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_acl_grants_resource\" ON \"fs_acl_grants\" (\"scope\", \"resource_kind\", \"resource_id\", \"subject\")",
				"CREATE INDEX IF NOT EXISTS \"fs_acl_grants_subject\" ON \"fs_acl_grants\" (\"scope\", \"subject\")",
			}},
			{Name: "0002_grants_expiry", Statements: []string{
				"ALTER TABLE \"fs_acl_grants\" ADD COLUMN IF NOT EXISTS \"expires_at\" TIMESTAMPTZ",
			}},
			{Name: "0003_grants_effect", Statements: []string{
				"ALTER TABLE \"fs_acl_grants\" ADD COLUMN IF NOT EXISTS \"effect\" TEXT NOT NULL DEFAULT 'allow'",
			}},
			{Name: "0004_grants_level_key", Statements: []string{
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_acl_grants_resource_level\" ON \"fs_acl_grants\" (\"scope\", \"resource_kind\", \"resource_id\", \"subject\", \"level\")",
				"DROP INDEX IF EXISTS \"fs_acl_grants_resource\"",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_grants", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_acl_grants\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"subject\" TEXT NOT NULL, \"resource_kind\" TEXT NOT NULL, \"resource_id\" TEXT NOT NULL, \"level\" TEXT NOT NULL, \"created_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_acl_grants_resource\" ON \"fs_acl_grants\" (\"scope\", \"resource_kind\", \"resource_id\", \"subject\")",
				"CREATE INDEX IF NOT EXISTS \"fs_acl_grants_subject\" ON \"fs_acl_grants\" (\"scope\", \"subject\")",
			}},
			{Name: "0002_grants_expiry", Statements: []string{
				"ALTER TABLE \"fs_acl_grants\" ADD COLUMN \"expires_at\" TIMESTAMP",
			}},
			{Name: "0003_grants_effect", Statements: []string{
				"ALTER TABLE \"fs_acl_grants\" ADD COLUMN \"effect\" TEXT NOT NULL DEFAULT 'allow'",
			}},
			{Name: "0004_grants_level_key", Statements: []string{
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_acl_grants_resource_level\" ON \"fs_acl_grants\" (\"scope\", \"resource_kind\", \"resource_id\", \"subject\", \"level\")",
				"DROP INDEX IF EXISTS \"fs_acl_grants_resource\"",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_grants", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_acl_grants` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `subject` VARCHAR(191) NOT NULL, `resource_kind` VARCHAR(64) NOT NULL, `resource_id` VARCHAR(191) NOT NULL, `level` VARCHAR(64) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `fs_acl_grants_resource` UNIQUE (`scope`, `resource_kind`, `resource_id`, `subject`), INDEX `fs_acl_grants_subject` (`scope`, `subject`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_grants_expiry", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_acl_grants' AND column_name = 'expires_at'), 'DO 0', 'ALTER TABLE `fs_acl_grants` ADD COLUMN `expires_at` DATETIME(6)')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
			{Name: "0003_grants_effect", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_acl_grants' AND column_name = 'effect'), 'DO 0', 'ALTER TABLE `fs_acl_grants` ADD COLUMN `effect` VARCHAR(64) NOT NULL DEFAULT ''allow''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
			{Name: "0004_grants_level_key", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_acl_grants' AND index_name = 'fs_acl_grants_resource_level'), 'DO 0', 'CREATE UNIQUE INDEX `fs_acl_grants_resource_level` ON `fs_acl_grants` (`scope`, `resource_kind`, `resource_id`, `subject`, `level`)')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_acl_grants' AND index_name = 'fs_acl_grants_resource')), 'DO 0', 'DROP INDEX `fs_acl_grants_resource` ON `fs_acl_grants`')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
		}
	}
}
