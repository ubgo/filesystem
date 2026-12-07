package folders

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
			{Name: "0001_folders", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_folders\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"parent_id\" TEXT NOT NULL, \"name\" TEXT NOT NULL, \"created_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_folders_sibling\" ON \"fs_folders\" (\"scope\", \"parent_id\", \"name\")",
				"CREATE TABLE IF NOT EXISTS \"fs_folder_files\" (\"file_id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"folder_id\" TEXT NOT NULL, PRIMARY KEY (\"file_id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_folder_files_folder\" ON \"fs_folder_files\" (\"scope\", \"folder_id\")",
			}},
			{Name: "0002_folder_locks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_folder_locks\" (\"scope\" TEXT NOT NULL, \"version\" BIGINT NOT NULL, PRIMARY KEY (\"scope\"))",
			}},
			{Name: "0003_folder_shortcuts", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_folder_shortcuts\" (\"scope\" TEXT NOT NULL, \"folder_id\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"created_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"scope\", \"folder_id\", \"file_id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_folder_shortcuts_file\" ON \"fs_folder_shortcuts\" (\"scope\", \"file_id\")",
			}},
			{Name: "0004_folder_folder_shortcuts", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_folder_folder_shortcuts\" (\"scope\" TEXT NOT NULL, \"folder_id\" TEXT NOT NULL, \"target_id\" TEXT NOT NULL, \"created_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"scope\", \"folder_id\", \"target_id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_folder_folder_shortcuts_target\" ON \"fs_folder_folder_shortcuts\" (\"scope\", \"target_id\")",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_folders", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_folders\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"parent_id\" TEXT NOT NULL, \"name\" TEXT NOT NULL, \"created_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_folders_sibling\" ON \"fs_folders\" (\"scope\", \"parent_id\", \"name\")",
				"CREATE TABLE IF NOT EXISTS \"fs_folder_files\" (\"file_id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"folder_id\" TEXT NOT NULL, PRIMARY KEY (\"file_id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_folder_files_folder\" ON \"fs_folder_files\" (\"scope\", \"folder_id\")",
			}},
			{Name: "0002_folder_locks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_folder_locks\" (\"scope\" TEXT NOT NULL, \"version\" INTEGER NOT NULL, PRIMARY KEY (\"scope\"))",
			}},
			{Name: "0003_folder_shortcuts", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_folder_shortcuts\" (\"scope\" TEXT NOT NULL, \"folder_id\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"created_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"scope\", \"folder_id\", \"file_id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_folder_shortcuts_file\" ON \"fs_folder_shortcuts\" (\"scope\", \"file_id\")",
			}},
			{Name: "0004_folder_folder_shortcuts", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_folder_folder_shortcuts\" (\"scope\" TEXT NOT NULL, \"folder_id\" TEXT NOT NULL, \"target_id\" TEXT NOT NULL, \"created_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"scope\", \"folder_id\", \"target_id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_folder_folder_shortcuts_target\" ON \"fs_folder_folder_shortcuts\" (\"scope\", \"target_id\")",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_folders", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_folders` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `parent_id` VARCHAR(191) NOT NULL, `name` VARCHAR(255) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `fs_folders_sibling` UNIQUE (`scope`, `parent_id`, `name`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
				"CREATE TABLE IF NOT EXISTS `fs_folder_files` (`file_id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `folder_id` VARCHAR(191) NOT NULL, PRIMARY KEY (`file_id`), INDEX `fs_folder_files_folder` (`scope`, `folder_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_folder_locks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_folder_locks` (`scope` VARCHAR(191) NOT NULL, `version` BIGINT NOT NULL, PRIMARY KEY (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0003_folder_shortcuts", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_folder_shortcuts` (`scope` VARCHAR(191) NOT NULL, `folder_id` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `folder_id`, `file_id`), INDEX `fs_folder_shortcuts_file` (`scope`, `file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0004_folder_folder_shortcuts", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_folder_folder_shortcuts` (`scope` VARCHAR(191) NOT NULL, `folder_id` VARCHAR(191) NOT NULL, `target_id` VARCHAR(191) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `folder_id`, `target_id`), INDEX `fs_folder_folder_shortcuts_target` (`scope`, `target_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
		}
	}
}
