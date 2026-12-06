package variants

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
			{Name: "0001_variants", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_variants\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"name\" TEXT NOT NULL, \"digest\" TEXT NOT NULL, \"disk\" TEXT NOT NULL, \"storage_key\" TEXT NOT NULL, \"content_type\" TEXT NOT NULL, \"size\" BIGINT NOT NULL, \"width\" BIGINT NOT NULL, \"height\" BIGINT NOT NULL, \"created_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_variants_file_name_digest\" ON \"fs_variants\" (\"file_id\", \"name\", \"digest\")",
			}},
			{Name: "0002_variants_scope", Statements: []string{
				"CREATE INDEX IF NOT EXISTS \"fs_variants_scope\" ON \"fs_variants\" (\"scope\")",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_variants", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_variants\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"name\" TEXT NOT NULL, \"digest\" TEXT NOT NULL, \"disk\" TEXT NOT NULL, \"storage_key\" TEXT NOT NULL, \"content_type\" TEXT NOT NULL, \"size\" INTEGER NOT NULL, \"width\" INTEGER NOT NULL, \"height\" INTEGER NOT NULL, \"created_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_variants_file_name_digest\" ON \"fs_variants\" (\"file_id\", \"name\", \"digest\")",
			}},
			{Name: "0002_variants_scope", Statements: []string{
				"CREATE INDEX IF NOT EXISTS \"fs_variants_scope\" ON \"fs_variants\" (\"scope\")",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_variants", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_variants` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `name` VARCHAR(64) NOT NULL, `digest` VARCHAR(64) NOT NULL, `disk` VARCHAR(64) NOT NULL, `storage_key` VARCHAR(1024) NOT NULL, `content_type` VARCHAR(255) NOT NULL, `size` BIGINT NOT NULL, `width` BIGINT NOT NULL, `height` BIGINT NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `fs_variants_file_name_digest` UNIQUE (`file_id`, `name`, `digest`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_variants_scope", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_variants' AND index_name = 'fs_variants_scope'), 'DO 0', 'CREATE INDEX `fs_variants_scope` ON `fs_variants` (`scope`)')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
		}
	}
}
