package webhooks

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
			{Name: "0001_webhooks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_webhook_endpoints\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"url\" TEXT NOT NULL, \"secret\" TEXT NOT NULL, \"kinds\" TEXT NOT NULL, \"created_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_webhook_endpoints_scope\" ON \"fs_webhook_endpoints\" (\"scope\")",
				"CREATE TABLE IF NOT EXISTS \"fs_webhook_deliveries\" (\"id\" TEXT NOT NULL, \"endpoint_id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"event_id\" TEXT NOT NULL, \"kind\" TEXT NOT NULL, \"payload\" TEXT NOT NULL, \"state\" TEXT NOT NULL, \"attempts\" BIGINT NOT NULL, \"next_at\" TIMESTAMPTZ NOT NULL, \"last_error\" TEXT NOT NULL, \"created_at\" TIMESTAMPTZ NOT NULL, \"updated_at\" TIMESTAMPTZ NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_webhook_deliveries_due\" ON \"fs_webhook_deliveries\" (\"state\", \"next_at\")",
				"CREATE INDEX IF NOT EXISTS \"fs_webhook_deliveries_endpoint\" ON \"fs_webhook_deliveries\" (\"endpoint_id\", \"created_at\")",
			}},
			{Name: "0002_webhooks_global", Statements: []string{
				"ALTER TABLE \"fs_webhook_endpoints\" ADD COLUMN IF NOT EXISTS \"is_global\" BIGINT NOT NULL DEFAULT 0",
			}},
			{Name: "0003_webhooks_headers", Statements: []string{
				"ALTER TABLE \"fs_webhook_deliveries\" ADD COLUMN IF NOT EXISTS \"headers\" TEXT NOT NULL DEFAULT ''",
			}},
		}
	case records.EngineSQLite:
		return []records.Migration{
			{Name: "0001_webhooks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS \"fs_webhook_endpoints\" (\"id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"url\" TEXT NOT NULL, \"secret\" TEXT NOT NULL, \"kinds\" TEXT NOT NULL, \"created_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_webhook_endpoints_scope\" ON \"fs_webhook_endpoints\" (\"scope\")",
				"CREATE TABLE IF NOT EXISTS \"fs_webhook_deliveries\" (\"id\" TEXT NOT NULL, \"endpoint_id\" TEXT NOT NULL, \"scope\" TEXT NOT NULL, \"event_id\" TEXT NOT NULL, \"kind\" TEXT NOT NULL, \"payload\" TEXT NOT NULL, \"state\" TEXT NOT NULL, \"attempts\" INTEGER NOT NULL, \"next_at\" TIMESTAMP NOT NULL, \"last_error\" TEXT NOT NULL, \"created_at\" TIMESTAMP NOT NULL, \"updated_at\" TIMESTAMP NOT NULL, PRIMARY KEY (\"id\"))",
				"CREATE INDEX IF NOT EXISTS \"fs_webhook_deliveries_due\" ON \"fs_webhook_deliveries\" (\"state\", \"next_at\")",
				"CREATE INDEX IF NOT EXISTS \"fs_webhook_deliveries_endpoint\" ON \"fs_webhook_deliveries\" (\"endpoint_id\", \"created_at\")",
			}},
			{Name: "0002_webhooks_global", Statements: []string{
				"ALTER TABLE \"fs_webhook_endpoints\" ADD COLUMN \"is_global\" INTEGER NOT NULL DEFAULT 0",
			}},
			{Name: "0003_webhooks_headers", Statements: []string{
				"ALTER TABLE \"fs_webhook_deliveries\" ADD COLUMN \"headers\" TEXT NOT NULL DEFAULT ''",
			}},
		}
	default: // EngineMySQL; records.New refuses every other engine
		return []records.Migration{
			{Name: "0001_webhooks", Statements: []string{
				"CREATE TABLE IF NOT EXISTS `fs_webhook_endpoints` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `url` VARCHAR(1024) NOT NULL, `secret` MEDIUMTEXT NOT NULL, `kinds` MEDIUMTEXT NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_webhook_endpoints_scope` (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
				"CREATE TABLE IF NOT EXISTS `fs_webhook_deliveries` (`id` VARCHAR(191) NOT NULL, `endpoint_id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `event_id` VARCHAR(191) NOT NULL, `kind` VARCHAR(64) NOT NULL, `payload` MEDIUMTEXT NOT NULL, `state` VARCHAR(64) NOT NULL, `attempts` BIGINT NOT NULL, `next_at` DATETIME(6) NOT NULL, `last_error` VARCHAR(255) NOT NULL, `created_at` DATETIME(6) NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_webhook_deliveries_due` (`state`, `next_at`), INDEX `fs_webhook_deliveries_endpoint` (`endpoint_id`, `created_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`",
			}},
			{Name: "0002_webhooks_global", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_webhook_endpoints' AND column_name = 'is_global'), 'DO 0', 'ALTER TABLE `fs_webhook_endpoints` ADD COLUMN `is_global` BIGINT NOT NULL DEFAULT 0')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
			}},
			{Name: "0003_webhooks_headers", Statements: []string{
				"SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_webhook_deliveries' AND column_name = 'headers'), 'DO 0', 'ALTER TABLE `fs_webhook_deliveries` ADD COLUMN `headers` MEDIUMTEXT')",
				"PREPARE fs_ddl FROM @fs_ddl",
				"EXECUTE fs_ddl",
				"DEALLOCATE PREPARE fs_ddl",
				"UPDATE fs_webhook_deliveries SET headers = '' WHERE headers IS NULL",
				"ALTER TABLE `fs_webhook_deliveries` MODIFY COLUMN `headers` MEDIUMTEXT NOT NULL",
			}},
		}
	}
}
