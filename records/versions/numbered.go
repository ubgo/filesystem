package versions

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
			{Name: "0001_file_versions", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_file_versions\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"number\" BIGINT NOT NULL, \"disk\" TEXT NOT NULL, \"object_key\" TEXT NOT NULL, \"filename\" TEXT NOT NULL, \"content_type\" TEXT NOT NULL, \"size\" BIGINT NOT NULL, \"sha256\" TEXT NOT NULL, \"replaced_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_file_versions_number\" ON \"fs_file_versions\" (\"file_id\", \"number\")",
			}},
			{Name: "0002_file_versions_scope", Statements: []string{
				"CREATE INDEX IF NOT EXISTS \"fs_file_versions_scope\" ON \"fs_file_versions\" (\"scope\")",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_file_versions", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_file_versions\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"number\" INTEGER NOT NULL, \"disk\" TEXT NOT NULL, \"object_key\" TEXT NOT NULL, \"filename\" TEXT NOT NULL, \"content_type\" TEXT NOT NULL, \"size\" INTEGER NOT NULL, \"sha256\" TEXT NOT NULL, \"replaced_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_file_versions_number\" ON \"fs_file_versions\" (\"file_id\", \"number\")",
			}},
			{Name: "0002_file_versions_scope", Statements: []string{
				"CREATE INDEX IF NOT EXISTS \"fs_file_versions_scope\" ON \"fs_file_versions\" (\"scope\")",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_file_versions", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_file_versions` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `number` BIGINT NOT NULL, `disk` VARCHAR(64) NOT NULL, `object_key` VARCHAR(1024) NOT NULL, `filename` VARCHAR(255) NOT NULL, `content_type` VARCHAR(255) NOT NULL, `size` BIGINT NOT NULL, `sha256` VARCHAR(64) NOT NULL, `replaced_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `fs_file_versions_number` UNIQUE (`file_id`, `number`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_file_versions_scope", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_file_versions' AND index_name = 'fs_file_versions_scope'), 'DO 0', 'CREATE INDEX `fs_file_versions_scope` ON `fs_file_versions` (`scope`)')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
		}
	}
}
