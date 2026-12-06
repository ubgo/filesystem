package uploadsessions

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
			{Name: "0001_upload_sessions", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_upload_sessions\" (\"id\" TEXT NOT NULL, \"secret_hash\" TEXT NOT NULL, \"storage_key\" TEXT NOT NULL, \"prefix\" TEXT NOT NULL, \"max_size\" BIGINT NOT NULL, \"allowed\" TEXT NOT NULL, \"created_at\" TIMESTAMPTZ NOT NULL, \"expires_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_upload_sessions_expires\" ON \"fs_upload_sessions\" (\"expires_at\")",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_upload_sessions", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_upload_sessions\" (\"id\" TEXT NOT NULL, \"secret_hash\" TEXT NOT NULL, \"storage_key\" TEXT NOT NULL, \"prefix\" TEXT NOT NULL, \"max_size\" INTEGER NOT NULL, \"allowed\" TEXT NOT NULL, \"created_at\" TIMESTAMP NOT NULL, \"expires_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_upload_sessions_expires\" ON \"fs_upload_sessions\" (\"expires_at\")",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_upload_sessions", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_upload_sessions` (`id` VARCHAR(191) NOT NULL, `secret_hash` VARCHAR(64) NOT NULL, `storage_key` VARCHAR(1024) NOT NULL, `prefix` VARCHAR(1024) NOT NULL, `max_size` BIGINT NOT NULL, `allowed` MEDIUMTEXT NOT NULL, `created_at` DATETIME(6) NOT NULL, `expires_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_upload_sessions_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
		}
	}
}
