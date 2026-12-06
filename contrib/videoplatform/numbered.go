package videoplatform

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
			{Name: "0001_video_assets", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_video_assets\" (\"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"platform\" TEXT NOT NULL, \"asset_id\" TEXT NOT NULL, \"status\" TEXT NOT NULL, \"playback_id\" TEXT NOT NULL, \"hls_url\" TEXT NOT NULL, \"thumbnail_url\" TEXT NOT NULL, \"duration_ms\" BIGINT NOT NULL, \"detail\" TEXT NOT NULL, PRIMARY KEY (\"scope\", \"file_id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_video_assets_asset\" ON \"fs_video_assets\" (\"platform\", \"asset_id\")",
			}},
			{Name: "0002_video_assets_state_at", Statements: []string{
				"ALTER TABLE \"fs_video_assets\" ADD COLUMN IF NOT EXISTS \"state_at_ms\" BIGINT NOT NULL DEFAULT 0",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_video_assets", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_video_assets\" (\"scope\" TEXT NOT NULL, \"file_id\" TEXT NOT NULL, \"platform\" TEXT NOT NULL, \"asset_id\" TEXT NOT NULL, \"status\" TEXT NOT NULL, \"playback_id\" TEXT NOT NULL, \"hls_url\" TEXT NOT NULL, \"thumbnail_url\" TEXT NOT NULL, \"duration_ms\" INTEGER NOT NULL, \"detail\" TEXT NOT NULL, PRIMARY KEY (\"scope\", \"file_id\"))",
				"CREATE UNIQUE INDEX IF NOT EXISTS \"fs_video_assets_asset\" ON \"fs_video_assets\" (\"platform\", \"asset_id\")",
			}},
			{Name: "0002_video_assets_state_at", Statements: []string{
				"ALTER TABLE \"fs_video_assets\" ADD COLUMN \"state_at_ms\" INTEGER NOT NULL DEFAULT 0",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_video_assets", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_video_assets` (`scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `platform` VARCHAR(64) NOT NULL, `asset_id` VARCHAR(191) NOT NULL, `status` VARCHAR(64) NOT NULL, `playback_id` VARCHAR(255) NOT NULL, `hls_url` VARCHAR(1024) NOT NULL, `thumbnail_url` VARCHAR(1024) NOT NULL, `duration_ms` BIGINT NOT NULL, `detail` VARCHAR(255) NOT NULL, PRIMARY KEY (`scope`, `file_id`), CONSTRAINT `fs_video_assets_asset` UNIQUE (`platform`, `asset_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_video_assets_state_at", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_video_assets' AND column_name = 'state_at_ms'), 'DO 0', 'ALTER TABLE `fs_video_assets` ADD COLUMN `state_at_ms` BIGINT NOT NULL DEFAULT 0')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
		}
	}
}
