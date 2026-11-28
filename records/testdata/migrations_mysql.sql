-- fs_sqlb_migrations (the ledger Migrate reads)
CREATE TABLE IF NOT EXISTS `fs_sqlb_migrations` (`owner` VARCHAR(255) NOT NULL, `name` VARCHAR(255) NOT NULL, `checksum` VARCHAR(255) NOT NULL, `applied_at` VARCHAR(255) NOT NULL, PRIMARY KEY (`owner`, `name`));

-- records 0001_files_and_attachments
CREATE TABLE IF NOT EXISTS `fs_files` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `disk` VARCHAR(64) NOT NULL, `storage_key` VARCHAR(1024) NOT NULL, `filename` VARCHAR(255) NOT NULL, `content_type` VARCHAR(255) NOT NULL, `size` BIGINT NOT NULL, `sha256` VARCHAR(64) NOT NULL, `visibility` VARCHAR(64) NOT NULL, `metadata` MEDIUMTEXT NOT NULL, `created_at` DATETIME(6) NOT NULL, `deleted_at` DATETIME(6), PRIMARY KEY (`id`), INDEX `fs_files_scope_created` (`scope`, `created_at`, `id`), INDEX `fs_files_scope_sha256` (`scope`, `sha256`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
CREATE TABLE IF NOT EXISTS `fs_attachments` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `owner_type` VARCHAR(64) NOT NULL, `owner_id` VARCHAR(191) NOT NULL, `role` VARCHAR(64) NOT NULL, `position` BIGINT NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `fs_attachments_owner` UNIQUE (`scope`, `owner_type`, `owner_id`, `role`, `file_id`), INDEX `fs_attachments_file` (`file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0001_files_and_attachments', 'f6defbaaba18cbef10d99cc0214642ad0677807371401ccc5fa696e8f44318b6', '2026-11-28T12:00:00Z');

-- records 0002_files_uploaded_by
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'uploaded_by'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `uploaded_by` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0002_files_uploaded_by', 'ae5df45e9ea5c2eef08460cf9feb674afed5579c5bef565c1d8116f09be4f13a', '2026-11-28T12:00:00Z');

-- records 0003_files_status
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'status'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `status` VARCHAR(64) NOT NULL DEFAULT ''ready''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'status_detail'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `status_detail` VARCHAR(255) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND index_name = 'fs_files_scope_status'), 'DO 0', 'CREATE INDEX `fs_files_scope_status` ON `fs_files` (`scope`, `status`)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0003_files_status', 'd07e88e8354df2bef2763aa9bf5cb869be1bf74e68b20970719e4ac234e95970', '2026-11-28T12:00:00Z');

-- records 0004_files_object
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND index_name = 'fs_files_object'), 'DO 0', 'CREATE INDEX `fs_files_object` ON `fs_files` (`disk`, `storage_key`(255))');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0004_files_object', 'dc0952cc83924110315bf734656210d2f3ea5c9bc39fbcc5f89b16e55173764b', '2026-11-28T12:00:00Z');

-- records 0005_files_source
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'source_channel'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `source_channel` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'source_client'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `source_client` VARCHAR(255) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'source_ip'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `source_ip` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0005_files_source', '974e60e7b21f2111bb736c1910891d5f35c439837432d7e63110788a5505ca2d', '2026-11-28T12:00:00Z');

-- records 0006_files_expiry
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'expires_at'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `expires_at` DATETIME(6)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'view_once'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `view_once` BIGINT NOT NULL DEFAULT 0');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND index_name = 'fs_files_expires'), 'DO 0', 'CREATE INDEX `fs_files_expires` ON `fs_files` (`expires_at`)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0006_files_expiry', '0ab32d0bd4ed53f80824c0a14a1f026b9fa8d2efca2e3066e5a34ac09f0163d5', '2026-11-28T12:00:00Z');

-- records 0007_files_checksums
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_files' AND column_name = 'checksums'), 'DO 0', 'ALTER TABLE `fs_files` ADD COLUMN `checksums` MEDIUMTEXT');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0007_files_checksums', 'd83759aba5918262da94a41d5d335f471801b444a57597426bd7aa6be226911a', '2026-11-28T12:00:00Z');

-- acl 0001_grants
CREATE TABLE IF NOT EXISTS `fs_acl_grants` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `subject` VARCHAR(191) NOT NULL, `resource_kind` VARCHAR(64) NOT NULL, `resource_id` VARCHAR(191) NOT NULL, `level` VARCHAR(64) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `fs_acl_grants_resource` UNIQUE (`scope`, `resource_kind`, `resource_id`, `subject`), INDEX `fs_acl_grants_subject` (`scope`, `subject`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('acl', '0001_grants', '4656e4219de8d3eab7e798337273727020faab368922290b5f3feb52b3723081', '2026-11-28T12:00:00Z');

-- acl 0002_grants_expiry
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_acl_grants' AND column_name = 'expires_at'), 'DO 0', 'ALTER TABLE `fs_acl_grants` ADD COLUMN `expires_at` DATETIME(6)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('acl', '0002_grants_expiry', 'e80649aa4473cd09c5b203b487a9b6d191972a92d31ab7c08cd07318bf6dffc3', '2026-11-28T12:00:00Z');

-- acl 0003_grants_effect
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_acl_grants' AND column_name = 'effect'), 'DO 0', 'ALTER TABLE `fs_acl_grants` ADD COLUMN `effect` VARCHAR(64) NOT NULL DEFAULT ''allow''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('acl', '0003_grants_effect', 'f0e6e3acf3fe17430becf490b083eebe6d711c8e904ac7e15a4939b69b857ca9', '2026-11-28T12:00:00Z');

-- audit 0001_audit
CREATE TABLE IF NOT EXISTS `fs_audit` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `at` DATETIME(6) NOT NULL, `actor` VARCHAR(191) NOT NULL, `kind` VARCHAR(64) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `attachment_id` VARCHAR(191) NOT NULL, `owner_type` VARCHAR(64) NOT NULL, `owner_id` VARCHAR(191) NOT NULL, `role` VARCHAR(64) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_audit_scope` (`scope`, `at`, `id`), INDEX `fs_audit_file` (`scope`, `file_id`, `at`, `id`), INDEX `fs_audit_actor` (`scope`, `actor`, `at`, `id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('audit', '0001_audit', '0a8c02168c41b90a9351bb88a44a8e71ed56b557192aa0b386fc057a1bac0ba4', '2026-11-28T12:00:00Z');

-- audit 0002_audit_subject_detail
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'subject'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `subject` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'detail'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `detail` MEDIUMTEXT');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
UPDATE fs_audit SET detail = '' WHERE detail IS NULL;
ALTER TABLE `fs_audit` MODIFY COLUMN `detail` MEDIUMTEXT NOT NULL;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('audit', '0002_audit_subject_detail', 'e32c329315acfb302574194ce1f0e4b06c277b9bfb1c135c18e70b967a1efd4b', '2026-11-28T12:00:00Z');

-- audit 0003_audit_chain
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'seq'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `seq` BIGINT NOT NULL DEFAULT 0');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'prev_hash'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `prev_hash` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'hash'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `hash` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND index_name = 'fs_audit_seq'), 'DO 0', 'CREATE INDEX `fs_audit_seq` ON `fs_audit` (`scope`, `seq`)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
CREATE TABLE IF NOT EXISTS `fs_audit_chain` (`scope` VARCHAR(191) NOT NULL, `seq` BIGINT NOT NULL, `head` VARCHAR(191) NOT NULL, `anchor_seq` BIGINT NOT NULL, `anchor_hash` VARCHAR(191) NOT NULL, `since` DATETIME(6) NOT NULL, `anchor_at` DATETIME(6) NOT NULL, `mac` VARCHAR(191) NOT NULL, PRIMARY KEY (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('audit', '0003_audit_chain', 'b84e6483e6e16e62418c6058dd7b2468c4f01e81a79750d1b636d68be33e7f02', '2026-11-28T12:00:00Z');

-- audit 0004_audit_keys_source
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'key_id'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `key_id` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'source_channel'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `source_channel` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'source_client'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `source_client` VARCHAR(255) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit' AND column_name = 'source_ip'), 'DO 0', 'ALTER TABLE `fs_audit` ADD COLUMN `source_ip` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_audit_chain' AND column_name = 'key_id'), 'DO 0', 'ALTER TABLE `fs_audit_chain` ADD COLUMN `key_id` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('audit', '0004_audit_keys_source', '60ceef6a0a74611c9ed190096d2f48fc7cf0992038581d518592cbd986a33dbe', '2026-11-28T12:00:00Z');

-- egress 0001_egress_daily
CREATE TABLE IF NOT EXISTS `fs_egress_daily` (`scope` VARCHAR(191) NOT NULL, `day` VARCHAR(64) NOT NULL, `bytes` BIGINT NOT NULL, `requests` BIGINT NOT NULL, `reported_bytes` BIGINT NOT NULL, `reported_requests` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `day`), INDEX `fs_egress_daily_day` (`day`, `scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('egress', '0001_egress_daily', '7e1cfcb371487b00fdb3a166fdb1098ca1e3c1a7ddae9ef9d143961d64465a0c', '2026-11-28T12:00:00Z');

-- egress 0002_egress_subjects
CREATE TABLE IF NOT EXISTS `fs_egress_subjects` (`scope` VARCHAR(191) NOT NULL, `kind` VARCHAR(64) NOT NULL, `subject` VARCHAR(191) NOT NULL, `day` VARCHAR(64) NOT NULL, `bytes` BIGINT NOT NULL, `requests` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `kind`, `subject`, `day`), INDEX `fs_egress_subjects_day` (`day`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('egress', '0002_egress_subjects', '22b6eddac5382926b7af41142f65e9932e5f1e1bc2c73ac8237ef4d29c5c6cd3', '2026-11-28T12:00:00Z');

-- folders 0001_folders
CREATE TABLE IF NOT EXISTS `fs_folders` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `parent_id` VARCHAR(191) NOT NULL, `name` VARCHAR(255) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `fs_folders_sibling` UNIQUE (`scope`, `parent_id`, `name`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
CREATE TABLE IF NOT EXISTS `fs_folder_files` (`file_id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `folder_id` VARCHAR(191) NOT NULL, PRIMARY KEY (`file_id`), INDEX `fs_folder_files_folder` (`scope`, `folder_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('folders', '0001_folders', 'eaa0427aab638b690277154f57134c2c030a367e4d51644fe55c9e9625d32115', '2026-11-28T12:00:00Z');

-- folders 0002_folder_locks
CREATE TABLE IF NOT EXISTS `fs_folder_locks` (`scope` VARCHAR(191) NOT NULL, `version` BIGINT NOT NULL, PRIMARY KEY (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('folders', '0002_folder_locks', '04323667215efac6c9cee00f032d30c050955fb4cddda5e997127bedc4ceae95', '2026-11-28T12:00:00Z');

-- folders 0003_folder_shortcuts
CREATE TABLE IF NOT EXISTS `fs_folder_shortcuts` (`scope` VARCHAR(191) NOT NULL, `folder_id` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `folder_id`, `file_id`), INDEX `fs_folder_shortcuts_file` (`scope`, `file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('folders', '0003_folder_shortcuts', 'c909d7336a2d4748bbd096e09a755d0c199dd6a9f201c582044adb09f543d370', '2026-11-28T12:00:00Z');

-- folders 0004_folder_folder_shortcuts
CREATE TABLE IF NOT EXISTS `fs_folder_folder_shortcuts` (`scope` VARCHAR(191) NOT NULL, `folder_id` VARCHAR(191) NOT NULL, `target_id` VARCHAR(191) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `folder_id`, `target_id`), INDEX `fs_folder_folder_shortcuts_target` (`scope`, `target_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('folders', '0004_folder_folder_shortcuts', 'bdd6328cbce28cac4ae3e6b213c3bbe8736a87691489d92e972b69e1a5c52e98', '2026-11-28T12:00:00Z');

-- locks 0001_locks
CREATE TABLE IF NOT EXISTS `fs_locks` (`scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `owner` VARCHAR(191) NOT NULL, `expires_at` DATETIME(6) NOT NULL, `locked_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `file_id`), INDEX `fs_locks_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('locks', '0001_locks', 'd40350def8332b5911bd362cc6975bc16783926257926c677b73432a5334408b', '2026-11-28T12:00:00Z');

-- locks 0002_lock_tokens
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_locks' AND column_name = 'token'), 'DO 0', 'ALTER TABLE `fs_locks` ADD COLUMN `token` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('locks', '0002_lock_tokens', '4fad945a9089cfe6220a9a18d9f536e4d30068f9c28d51ff0d547c039b27cbc9', '2026-11-28T12:00:00Z');

-- locks 0003_shared_locks
CREATE TABLE IF NOT EXISTS `fs_shared_locks` (`scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `owner` VARCHAR(191) NOT NULL, `expires_at` DATETIME(6) NOT NULL, `locked_at` DATETIME(6) NOT NULL, `token` VARCHAR(191) NOT NULL, PRIMARY KEY (`scope`, `file_id`, `owner`), INDEX `fs_shared_locks_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('locks', '0003_shared_locks', '11ca94922d1d510c9f4c668678ba06061bb8257222ff7a472d27406e2c9bd962', '2026-11-28T12:00:00Z');

-- quota 0001_usage
CREATE TABLE IF NOT EXISTS `fs_quota_usage` (`scope` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `files` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('quota', '0001_usage', '649c2a8a006cbe1db2703da5e981ec88d241af76c6e9870017eb1d0c7dbd64cd', '2026-11-28T12:00:00Z');

-- quota 0002_uploader_usage
CREATE TABLE IF NOT EXISTS `fs_quota_uploader_usage` (`scope` VARCHAR(191) NOT NULL, `uploader` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `files` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `uploader`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('quota', '0002_uploader_usage', '3f787b439635f88645a65db8ed8ec45dbf7b9b401936e698f995bf89e3200c79', '2026-11-28T12:00:00Z');

-- quota 0003_reservations
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_quota_usage' AND column_name = 'reserved'), 'DO 0', 'ALTER TABLE `fs_quota_usage` ADD COLUMN `reserved` BIGINT NOT NULL DEFAULT 0');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
CREATE TABLE IF NOT EXISTS `fs_quota_reservations` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `expires_at` DATETIME(6) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_quota_reservations_scope` (`scope`), INDEX `fs_quota_reservations_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('quota', '0003_reservations', '8db868649368dca754671bab05dff2dd9da377c739844e5947eb850b89c42f00', '2026-11-28T12:00:00Z');

-- quota 0004_dimension_usage
CREATE TABLE IF NOT EXISTS `fs_quota_dimension_usage` (`dimension` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `files` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`dimension`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('quota', '0004_dimension_usage', '38c34dca52157e40bcce8c9bde96c62629990d3301498f409f46017f1b20472b', '2026-11-28T12:00:00Z');

-- share 0001_shares
CREATE TABLE IF NOT EXISTS `fs_shares` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `token_hash` VARCHAR(64) NOT NULL, `expires_at` DATETIME(6) NOT NULL, `max_downloads` BIGINT NOT NULL, `downloads` BIGINT NOT NULL, `revoked_at` DATETIME(6), `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `fs_shares_token` UNIQUE (`token_hash`), INDEX `fs_shares_file` (`file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('share', '0001_shares', '718d263d54b1c2fcb721ad9bac3b10fd45600b4c282c7b6dad7e394c4b543608', '2026-11-28T12:00:00Z');

-- share 0002_shares_access
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_shares' AND column_name = 'password_hash'), 'DO 0', 'ALTER TABLE `fs_shares` ADD COLUMN `password_hash` VARCHAR(255) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_shares' AND column_name = 'target_kind'), 'DO 0', 'ALTER TABLE `fs_shares` ADD COLUMN `target_kind` VARCHAR(64) NOT NULL DEFAULT ''file''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_shares' AND column_name = 'target_ref'), 'DO 0', 'ALTER TABLE `fs_shares` ADD COLUMN `target_ref` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_shares' AND column_name = 'mode'), 'DO 0', 'ALTER TABLE `fs_shares` ADD COLUMN `mode` VARCHAR(64) NOT NULL DEFAULT ''download''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
CREATE TABLE IF NOT EXISTS `fs_share_events` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `share_id` VARCHAR(191) NOT NULL, `at` DATETIME(6) NOT NULL, `viewer` VARCHAR(191) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_share_events_share` (`share_id`, `at`, `id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('share', '0002_shares_access', '784b8eaf49239c9d113ab900503f60ae6fa499dbf44b7ccd3533a36512cf2f99', '2026-11-28T12:00:00Z');

-- tags 0001_file_tags
CREATE TABLE IF NOT EXISTS `fs_file_tags` (`scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `tag` VARCHAR(64) NOT NULL, PRIMARY KEY (`file_id`, `tag`), INDEX `fs_file_tags_tag` (`scope`, `tag`, `file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('tags', '0001_file_tags', '4e55774719f16c68c3831416138feb3b437677893161e7312f9aba4c963785ee', '2026-11-28T12:00:00Z');

-- uploadsessions 0001_upload_sessions
CREATE TABLE IF NOT EXISTS `fs_upload_sessions` (`id` VARCHAR(191) NOT NULL, `secret_hash` VARCHAR(64) NOT NULL, `storage_key` VARCHAR(1024) NOT NULL, `prefix` VARCHAR(1024) NOT NULL, `max_size` BIGINT NOT NULL, `allowed` MEDIUMTEXT NOT NULL, `created_at` DATETIME(6) NOT NULL, `expires_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_upload_sessions_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('uploadsessions', '0001_upload_sessions', 'f38798202084f8f491f182203fa0234fab628fe4c19af2190d7f5a000bc96c9d', '2026-11-28T12:00:00Z');

-- versions 0001_file_versions
CREATE TABLE IF NOT EXISTS `fs_file_versions` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `number` BIGINT NOT NULL, `disk` VARCHAR(64) NOT NULL, `object_key` VARCHAR(1024) NOT NULL, `filename` VARCHAR(255) NOT NULL, `content_type` VARCHAR(255) NOT NULL, `size` BIGINT NOT NULL, `sha256` VARCHAR(64) NOT NULL, `replaced_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `fs_file_versions_number` UNIQUE (`file_id`, `number`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('versions', '0001_file_versions', '4ab628650917ae2bf102f3118dcde9ac48b1ce7357d187eb3d30c3f255abd769', '2026-11-28T12:00:00Z');

-- versions 0002_file_versions_scope
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'fs_file_versions' AND index_name = 'fs_file_versions_scope'), 'DO 0', 'CREATE INDEX `fs_file_versions_scope` ON `fs_file_versions` (`scope`)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('versions', '0002_file_versions_scope', 'a3626f9be991bae23d787f71cfcde28348f66a9697263d9108ee3e1d7df1f89a', '2026-11-28T12:00:00Z');

-- webhooks 0001_webhooks
CREATE TABLE IF NOT EXISTS `fs_webhook_endpoints` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `url` VARCHAR(1024) NOT NULL, `secret` MEDIUMTEXT NOT NULL, `kinds` MEDIUMTEXT NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_webhook_endpoints_scope` (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
CREATE TABLE IF NOT EXISTS `fs_webhook_deliveries` (`id` VARCHAR(191) NOT NULL, `endpoint_id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `event_id` VARCHAR(191) NOT NULL, `kind` VARCHAR(64) NOT NULL, `payload` MEDIUMTEXT NOT NULL, `state` VARCHAR(64) NOT NULL, `attempts` BIGINT NOT NULL, `next_at` DATETIME(6) NOT NULL, `last_error` VARCHAR(255) NOT NULL, `created_at` DATETIME(6) NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `fs_webhook_deliveries_due` (`state`, `next_at`), INDEX `fs_webhook_deliveries_endpoint` (`endpoint_id`, `created_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('webhooks', '0001_webhooks', 'bba9c7a081734a4ec43a41913ef6d4efad8f9d3273fb939ccc52f61c68e81fae', '2026-11-28T12:00:00Z');

-- webhooks 0002_webhooks_global
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_webhook_endpoints' AND column_name = 'is_global'), 'DO 0', 'ALTER TABLE `fs_webhook_endpoints` ADD COLUMN `is_global` BIGINT NOT NULL DEFAULT 0');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('webhooks', '0002_webhooks_global', '890897769c70dec2400f8a2b29f1b516c2de499558bca2fe84463d2a0b82478b', '2026-11-28T12:00:00Z');

-- webhooks 0003_webhooks_headers
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'fs_webhook_deliveries' AND column_name = 'headers'), 'DO 0', 'ALTER TABLE `fs_webhook_deliveries` ADD COLUMN `headers` MEDIUMTEXT');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
UPDATE fs_webhook_deliveries SET headers = '' WHERE headers IS NULL;
ALTER TABLE `fs_webhook_deliveries` MODIFY COLUMN `headers` MEDIUMTEXT NOT NULL;
INSERT INTO `fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('webhooks', '0003_webhooks_headers', '7fe40f8cdaa0642e0d18e14a03f0870dfabaf137fe81fc3fc61140055e847984', '2026-11-28T12:00:00Z');

