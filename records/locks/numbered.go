package locks

import "github.com/ubgo/filesystem/records"

// numbered is the plugin's numbered migrations, 0001 to 0003, as every release
// before auto mode ran them on engine, under the default table names:
// frozen history the Store checks its earlier ledgers against
// (records.Contribution.Numbered), never run again. Generated once from
// the last numbered release's migrations; never edit it.
func numbered(engine string) []records.Migration {
	switch engine {
	case records.EnginePostgres:
		return []records.Migration{
			{Name: "0001_locks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_locks\" (\"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"owner\" TEXT NOT NULL, \"expires_at\" TIMESTAMPTZ NOT NULL, \"locked_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"scope\", \"file_id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_locks_expires\" ON \"fs_locks\" (\"expires_at\")",
			}},
			{Name: "0002_lock_tokens", Statements: []string{
				"ALTER TABLE \"fs_locks\" ADD COLUMN IF NOT EXISTS \"token\" TEXT NOT NULL DEFAULT ''",
			}},
			{Name: "0003_shared_locks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_shared_locks\" (\"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"owner\" TEXT NOT NULL, \"expires_at\" TIMESTAMPTZ NOT NULL, \"locked_at\" TIMESTAMPTZ NOT NULL, \"token\" TEXT NOT NULL, PRIMARY KEY (\"scope\", \"file_id\", \"owner\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_shared_locks_expires\" ON \"fs_shared_locks\" (\"expires_at\")",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_locks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_locks\" (\"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"owner\" TEXT NOT NULL, \"expires_at\" TIMESTAMP NOT NULL, \"locked_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"scope\", \"file_id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_locks_expires\" ON \"fs_locks\" (\"expires_at\")",
			}},
			{Name: "0002_lock_tokens", Statements: []string{
				"ALTER TABLE \"fs_locks\" ADD COLUMN \"token\" TEXT NOT NULL DEFAULT ''",
			}},
			{Name: "0003_shared_locks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_shared_locks\" (\"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"owner\" TEXT NOT NULL, \"expires_at\" TIMESTAMP NOT NULL, \"locked_at\" TIMESTAMP NOT NULL, \"token\" TEXT NOT NULL, PRIMARY KEY (\"scope\", \"file_id\", \"owner\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_shared_locks_expires\" ON \"fs_shared_locks\" (\"expires_at\")",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_locks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_locks` (`scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `owner` VARCHAR(191) NOT NULL, `expires_at` DATETIME(6) NOT NULL, `locked_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `file_id`), INDEX `fs_locks_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_lock_tokens", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_locks' AND column_name = 'token'), 'DO 0', 'ALTER TABLE `fs_locks` ADD COLUMN `token` VARCHAR(191) NOT NULL DEFAULT ''''')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
			{Name: "0003_shared_locks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_shared_locks` (`scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `owner` VARCHAR(191) NOT NULL, `expires_at` DATETIME(6) NOT NULL, `locked_at` DATETIME(6) NOT NULL, `token` VARCHAR(191) NOT NULL, PRIMARY KEY (`scope`, `file_id`, `owner`), INDEX `fs_shared_locks_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
		}
	}
}
