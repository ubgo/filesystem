package egress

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
			{Name: "0001_egress_daily", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_egress_daily\" (\"scope\" TEXT NOT NULL, \"day\" TEXT NOT NULL, \"bytes\" BIGINT NOT NULL, \"requests\" BIGINT NOT NULL, \"reported_bytes\" BIGINT NOT NULL, \"reported_requests\" BIGINT NOT NULL, \"updated_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"scope\", \"day\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_egress_daily_day\" ON \"fs_egress_daily\" (\"day\", \"scope\")",
			}},
			{Name: "0002_egress_subjects", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_egress_subjects\" (\"scope\" TEXT NOT NULL, \"kind\" TEXT NOT NULL, \"subject\" TEXT NOT NULL, \"day\" TEXT NOT NULL, \"bytes\" BIGINT NOT NULL, \"requests\" BIGINT NOT NULL, \"updated_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"scope\", \"kind\", \"subject\", \"day\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_egress_subjects_day\" ON \"fs_egress_subjects\" (\"day\")",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_egress_daily", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_egress_daily\" (\"scope\" TEXT NOT NULL, \"day\" TEXT NOT NULL, \"bytes\" INTEGER NOT NULL, \"requests\" INTEGER NOT NULL, \"reported_bytes\" INTEGER NOT NULL, \"reported_requests\" INTEGER NOT NULL, \"updated_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"scope\", \"day\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_egress_daily_day\" ON \"fs_egress_daily\" (\"day\", \"scope\")",
			}},
			{Name: "0002_egress_subjects", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_egress_subjects\" (\"scope\" TEXT NOT NULL, \"kind\" TEXT NOT NULL, \"subject\" TEXT NOT NULL, \"day\" TEXT NOT NULL, \"bytes\" INTEGER NOT NULL, \"requests\" INTEGER NOT NULL, \"updated_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"scope\", \"kind\", \"subject\", \"day\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_egress_subjects_day\" ON \"fs_egress_subjects\" (\"day\")",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_egress_daily", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_egress_daily` (`scope` VARCHAR(191) NOT NULL, `day` VARCHAR(64) NOT NULL, `bytes` BIGINT NOT NULL, `requests` BIGINT NOT NULL, `reported_bytes` BIGINT NOT NULL, `reported_requests` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `day`), INDEX `fs_egress_daily_day` (`day`, `scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_egress_subjects", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_egress_subjects` (`scope` VARCHAR(191) NOT NULL, `kind` VARCHAR(64) NOT NULL, `subject` VARCHAR(191) NOT NULL, `day` VARCHAR(64) NOT NULL, `bytes` BIGINT NOT NULL, `requests` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `kind`, `subject`, `day`), INDEX `fs_egress_subjects_day` (`day`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
		}
	}
}
