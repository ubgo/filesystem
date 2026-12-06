package tags

import "github.com/ubgo/filesystem/records"

// numbered is the plugin's numbered migrations, 0001, as every release
// before auto mode ran them on engine, under the default table names:
// frozen history the Store checks its earlier ledgers against
// (records.Contribution.Numbered), never run again. Generated once from
// the last numbered release's migrations; never edit it.
func numbered(engine string) []records.Migration {
	switch engine {
	case records.EnginePostgres:
		return []records.Migration{
			{Name: "0001_file_tags", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_file_tags\" (\"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"tag\" TEXT NOT NULL, PRIMARY KEY (\"file_id\", \"tag\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_file_tags_tag\" ON \"fs_file_tags\" (\"scope\", \"tag\", \"file_id\")",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_file_tags", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_file_tags\" (\"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"tag\" TEXT NOT NULL, PRIMARY KEY (\"file_id\", \"tag\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_file_tags_tag\" ON \"fs_file_tags\" (\"scope\", \"tag\", \"file_id\")",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_file_tags", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_file_tags` (`scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `tag` VARCHAR(64) NOT NULL, PRIMARY KEY (`file_id`, `tag`), INDEX `fs_file_tags_tag` (`scope`, `tag`, `file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
		}
	}
}
