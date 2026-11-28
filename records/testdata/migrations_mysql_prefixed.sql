-- app_fs_sqlb_migrations (the ledger Migrate reads)
CREATE TABLE IF NOT EXISTS `app_fs_sqlb_migrations` (`owner` VARCHAR(255) NOT NULL, `name` VARCHAR(255) NOT NULL, `checksum` VARCHAR(255) NOT NULL, `applied_at` VARCHAR(255) NOT NULL, PRIMARY KEY (`owner`, `name`));

-- records 0001_files_and_attachments
CREATE TABLE IF NOT EXISTS `app_fs_files` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `disk` VARCHAR(64) NOT NULL, `storage_key` VARCHAR(1024) NOT NULL, `filename` VARCHAR(255) NOT NULL, `content_type` VARCHAR(255) NOT NULL, `size` BIGINT NOT NULL, `sha256` VARCHAR(64) NOT NULL, `visibility` VARCHAR(64) NOT NULL, `metadata` MEDIUMTEXT NOT NULL, `created_at` DATETIME(6) NOT NULL, `deleted_at` DATETIME(6), PRIMARY KEY (`id`), INDEX `app_fs_files_scope_created` (`scope`, `created_at`, `id`), INDEX `app_fs_files_scope_sha256` (`scope`, `sha256`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
CREATE TABLE IF NOT EXISTS `app_fs_attachments` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `owner_type` VARCHAR(64) NOT NULL, `owner_id` VARCHAR(191) NOT NULL, `role` VARCHAR(64) NOT NULL, `position` BIGINT NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `app_fs_attachments_owner` UNIQUE (`scope`, `owner_type`, `owner_id`, `role`, `file_id`), INDEX `app_fs_attachments_file` (`file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0001_files_and_attachments', '2292e2927ed40de10030e4f83d65fa64046c7675c478a586cde68f87ed8f8f8c', '2026-11-28T12:00:00Z');

-- records 0002_files_uploaded_by
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND column_name = 'uploaded_by'), 'DO 0', 'ALTER TABLE `app_fs_files` ADD COLUMN `uploaded_by` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0002_files_uploaded_by', 'b96e2761027c896576f3cc1e67593d97ee5795e0cc60d6150fda16950c913a5c', '2026-11-28T12:00:00Z');

-- records 0003_files_status
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND column_name = 'status'), 'DO 0', 'ALTER TABLE `app_fs_files` ADD COLUMN `status` VARCHAR(64) NOT NULL DEFAULT ''ready''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND column_name = 'status_detail'), 'DO 0', 'ALTER TABLE `app_fs_files` ADD COLUMN `status_detail` VARCHAR(255) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND index_name = 'app_fs_files_scope_status'), 'DO 0', 'CREATE INDEX `app_fs_files_scope_status` ON `app_fs_files` (`scope`, `status`)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0003_files_status', '9889f1393e08fd963adb0e27a90bc5ebaf6dd8783857fdd1f8cc2cb4a7bfc537', '2026-11-28T12:00:00Z');

-- records 0004_files_object
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND index_name = 'app_fs_files_object'), 'DO 0', 'CREATE INDEX `app_fs_files_object` ON `app_fs_files` (`disk`, `storage_key`(255))');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0004_files_object', '2c6c08f1765962ae601c632db3c167b78f6768da1d19089901f50bab3ed55cc9', '2026-11-28T12:00:00Z');

-- records 0005_files_source
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND column_name = 'source_channel'), 'DO 0', 'ALTER TABLE `app_fs_files` ADD COLUMN `source_channel` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND column_name = 'source_client'), 'DO 0', 'ALTER TABLE `app_fs_files` ADD COLUMN `source_client` VARCHAR(255) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND column_name = 'source_ip'), 'DO 0', 'ALTER TABLE `app_fs_files` ADD COLUMN `source_ip` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0005_files_source', '6ccd352efdc04560c5031af6cbcc44fed9fb0357ed60786283c55922529afcbf', '2026-11-28T12:00:00Z');

-- records 0006_files_expiry
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND column_name = 'expires_at'), 'DO 0', 'ALTER TABLE `app_fs_files` ADD COLUMN `expires_at` DATETIME(6)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND column_name = 'view_once'), 'DO 0', 'ALTER TABLE `app_fs_files` ADD COLUMN `view_once` BIGINT NOT NULL DEFAULT 0');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND index_name = 'app_fs_files_expires'), 'DO 0', 'CREATE INDEX `app_fs_files_expires` ON `app_fs_files` (`expires_at`)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0006_files_expiry', 'f4e0ec2700aa34609847be570911df0ac7fb62e4a000838b69df6ed941bbc04b', '2026-11-28T12:00:00Z');

-- records 0007_files_checksums
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_files' AND column_name = 'checksums'), 'DO 0', 'ALTER TABLE `app_fs_files` ADD COLUMN `checksums` MEDIUMTEXT');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('records', '0007_files_checksums', 'b8339d0d846fa3ecf636e7d5ea28836f4c747b93af10a9ef8a88e3fa6bbb071e', '2026-11-28T12:00:00Z');

-- acl 0001_grants
CREATE TABLE IF NOT EXISTS `app_fs_acl_grants` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `subject` VARCHAR(191) NOT NULL, `resource_kind` VARCHAR(64) NOT NULL, `resource_id` VARCHAR(191) NOT NULL, `level` VARCHAR(64) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `app_fs_acl_grants_resource` UNIQUE (`scope`, `resource_kind`, `resource_id`, `subject`), INDEX `app_fs_acl_grants_subject` (`scope`, `subject`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('acl', '0001_grants', 'bda16ac71789a48c233ce7b77c735deb8c2f87e0f00f2f3f0daa51371b9629c3', '2026-11-28T12:00:00Z');

-- acl 0002_grants_expiry
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_acl_grants' AND column_name = 'expires_at'), 'DO 0', 'ALTER TABLE `app_fs_acl_grants` ADD COLUMN `expires_at` DATETIME(6)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('acl', '0002_grants_expiry', '04b74fe80e60ee025d01f3f73898ff2c7859c7be9352c68ea2231f7470f5fa8a', '2026-11-28T12:00:00Z');

-- acl 0003_grants_effect
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_acl_grants' AND column_name = 'effect'), 'DO 0', 'ALTER TABLE `app_fs_acl_grants` ADD COLUMN `effect` VARCHAR(64) NOT NULL DEFAULT ''allow''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('acl', '0003_grants_effect', '97fd992bb25b0f3551e0d9c6612041438b159c066f7e1137c2770fb679c1c082', '2026-11-28T12:00:00Z');

-- audit 0001_audit
CREATE TABLE IF NOT EXISTS `app_fs_audit` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `at` DATETIME(6) NOT NULL, `actor` VARCHAR(191) NOT NULL, `kind` VARCHAR(64) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `attachment_id` VARCHAR(191) NOT NULL, `owner_type` VARCHAR(64) NOT NULL, `owner_id` VARCHAR(191) NOT NULL, `role` VARCHAR(64) NOT NULL, PRIMARY KEY (`id`), INDEX `app_fs_audit_scope` (`scope`, `at`, `id`), INDEX `app_fs_audit_file` (`scope`, `file_id`, `at`, `id`), INDEX `app_fs_audit_actor` (`scope`, `actor`, `at`, `id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('audit', '0001_audit', '5cba9a1851cca48eb30033c6f3fcdd9d92763f60477749d10e89b8b40ee3036f', '2026-11-28T12:00:00Z');

-- audit 0002_audit_subject_detail
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_audit' AND column_name = 'subject'), 'DO 0', 'ALTER TABLE `app_fs_audit` ADD COLUMN `subject` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_audit' AND column_name = 'detail'), 'DO 0', 'ALTER TABLE `app_fs_audit` ADD COLUMN `detail` MEDIUMTEXT');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
UPDATE app_fs_audit SET detail = '' WHERE detail IS NULL;
ALTER TABLE `app_fs_audit` MODIFY COLUMN `detail` MEDIUMTEXT NOT NULL;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('audit', '0002_audit_subject_detail', 'c70e7bdb459156d52ef2bcdfc64eb5e909eb28eaa32db6af93a7c7b8988f9c13', '2026-11-28T12:00:00Z');

-- audit 0003_audit_chain
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_audit' AND column_name = 'seq'), 'DO 0', 'ALTER TABLE `app_fs_audit` ADD COLUMN `seq` BIGINT NOT NULL DEFAULT 0');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_audit' AND column_name = 'prev_hash'), 'DO 0', 'ALTER TABLE `app_fs_audit` ADD COLUMN `prev_hash` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_audit' AND column_name = 'hash'), 'DO 0', 'ALTER TABLE `app_fs_audit` ADD COLUMN `hash` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'app_fs_audit' AND index_name = 'app_fs_audit_seq'), 'DO 0', 'CREATE INDEX `app_fs_audit_seq` ON `app_fs_audit` (`scope`, `seq`)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
CREATE TABLE IF NOT EXISTS `app_fs_audit_chain` (`scope` VARCHAR(191) NOT NULL, `seq` BIGINT NOT NULL, `head` VARCHAR(191) NOT NULL, `anchor_seq` BIGINT NOT NULL, `anchor_hash` VARCHAR(191) NOT NULL, `since` DATETIME(6) NOT NULL, `anchor_at` DATETIME(6) NOT NULL, `mac` VARCHAR(191) NOT NULL, PRIMARY KEY (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('audit', '0003_audit_chain', '30d797d29cf6cdc25856b2fb2bb6a2cf29e0226967c43c050c6c383d5b6f04be', '2026-11-28T12:00:00Z');

-- audit 0004_audit_keys_source
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_audit' AND column_name = 'key_id'), 'DO 0', 'ALTER TABLE `app_fs_audit` ADD COLUMN `key_id` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_audit' AND column_name = 'source_channel'), 'DO 0', 'ALTER TABLE `app_fs_audit` ADD COLUMN `source_channel` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_audit' AND column_name = 'source_client'), 'DO 0', 'ALTER TABLE `app_fs_audit` ADD COLUMN `source_client` VARCHAR(255) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_audit' AND column_name = 'source_ip'), 'DO 0', 'ALTER TABLE `app_fs_audit` ADD COLUMN `source_ip` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_audit_chain' AND column_name = 'key_id'), 'DO 0', 'ALTER TABLE `app_fs_audit_chain` ADD COLUMN `key_id` VARCHAR(64) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('audit', '0004_audit_keys_source', '00269807d7a632a0d2022f48c40c01aa70982a66afa69784fffc7c6bd1408301', '2026-11-28T12:00:00Z');

-- egress 0001_egress_daily
CREATE TABLE IF NOT EXISTS `app_fs_egress_daily` (`scope` VARCHAR(191) NOT NULL, `day` VARCHAR(64) NOT NULL, `bytes` BIGINT NOT NULL, `requests` BIGINT NOT NULL, `reported_bytes` BIGINT NOT NULL, `reported_requests` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `day`), INDEX `app_fs_egress_daily_day` (`day`, `scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('egress', '0001_egress_daily', '4f1a1d5b57c203a09a2762d9f5357f8200b7fd253f65eea83314de5328e40a14', '2026-11-28T12:00:00Z');

-- egress 0002_egress_subjects
CREATE TABLE IF NOT EXISTS `app_fs_egress_subjects` (`scope` VARCHAR(191) NOT NULL, `kind` VARCHAR(64) NOT NULL, `subject` VARCHAR(191) NOT NULL, `day` VARCHAR(64) NOT NULL, `bytes` BIGINT NOT NULL, `requests` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `kind`, `subject`, `day`), INDEX `app_fs_egress_subjects_day` (`day`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('egress', '0002_egress_subjects', '1b330c03258fceb01c6df744989ee612c1ea828a94a25425fc41227a6bf61225', '2026-11-28T12:00:00Z');

-- folders 0001_folders
CREATE TABLE IF NOT EXISTS `app_fs_folders` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `parent_id` VARCHAR(191) NOT NULL, `name` VARCHAR(255) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `app_fs_folders_sibling` UNIQUE (`scope`, `parent_id`, `name`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
CREATE TABLE IF NOT EXISTS `app_fs_folder_files` (`file_id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `folder_id` VARCHAR(191) NOT NULL, PRIMARY KEY (`file_id`), INDEX `app_fs_folder_files_folder` (`scope`, `folder_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('folders', '0001_folders', '6c734fbe2949b1e32a9186696296a07a61033ea52c83f194ddc78927d44d66bc', '2026-11-28T12:00:00Z');

-- folders 0002_folder_locks
CREATE TABLE IF NOT EXISTS `app_fs_folder_locks` (`scope` VARCHAR(191) NOT NULL, `version` BIGINT NOT NULL, PRIMARY KEY (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('folders', '0002_folder_locks', 'bba0a1b34f1139b1982909860c9896cbf22a7cb0b5fbf67c1b065780ab7b9b4e', '2026-11-28T12:00:00Z');

-- folders 0003_folder_shortcuts
CREATE TABLE IF NOT EXISTS `app_fs_folder_shortcuts` (`scope` VARCHAR(191) NOT NULL, `folder_id` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `folder_id`, `file_id`), INDEX `app_fs_folder_shortcuts_file` (`scope`, `file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('folders', '0003_folder_shortcuts', 'cd58da774c350da64fc8aa381a058663dd848cb7200182324f7fb3381baf668a', '2026-11-28T12:00:00Z');

-- folders 0004_folder_folder_shortcuts
CREATE TABLE IF NOT EXISTS `app_fs_folder_folder_shortcuts` (`scope` VARCHAR(191) NOT NULL, `folder_id` VARCHAR(191) NOT NULL, `target_id` VARCHAR(191) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `folder_id`, `target_id`), INDEX `app_fs_folder_folder_shortcuts_target` (`scope`, `target_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('folders', '0004_folder_folder_shortcuts', '9fe35f8a020d0863215cbaa4de5c889f9454455a025179336cf02c53d975e85b', '2026-11-28T12:00:00Z');

-- locks 0001_locks
CREATE TABLE IF NOT EXISTS `app_fs_locks` (`scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `owner` VARCHAR(191) NOT NULL, `expires_at` DATETIME(6) NOT NULL, `locked_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `file_id`), INDEX `app_fs_locks_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('locks', '0001_locks', 'f56570f2c6a6fb2686a5942b37bb6d30811de06cef18cfee130eca6a0cd40c05', '2026-11-28T12:00:00Z');

-- locks 0002_lock_tokens
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_locks' AND column_name = 'token'), 'DO 0', 'ALTER TABLE `app_fs_locks` ADD COLUMN `token` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('locks', '0002_lock_tokens', '3acebe7dd3fab8ae52403b976f89afca7ce3dc19802184bb2aba2abb132cc18b', '2026-11-28T12:00:00Z');

-- locks 0003_shared_locks
CREATE TABLE IF NOT EXISTS `app_fs_shared_locks` (`scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `owner` VARCHAR(191) NOT NULL, `expires_at` DATETIME(6) NOT NULL, `locked_at` DATETIME(6) NOT NULL, `token` VARCHAR(191) NOT NULL, PRIMARY KEY (`scope`, `file_id`, `owner`), INDEX `app_fs_shared_locks_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('locks', '0003_shared_locks', '33339db38d06a796c4898f62f93d306fac5fb55ba91ef9401013131b503d839d', '2026-11-28T12:00:00Z');

-- quota 0001_usage
CREATE TABLE IF NOT EXISTS `app_fs_quota_usage` (`scope` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `files` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('quota', '0001_usage', 'ead3de2907b65388e9952aa32b739205d900d4037ad5cd3ed8d2a623a5e5cde3', '2026-11-28T12:00:00Z');

-- quota 0002_uploader_usage
CREATE TABLE IF NOT EXISTS `app_fs_quota_uploader_usage` (`scope` VARCHAR(191) NOT NULL, `uploader` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `files` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`scope`, `uploader`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('quota', '0002_uploader_usage', 'e19b8b063f2149508c7598990cb92812ec252c4a8dcd41bbf6735710e09de96a', '2026-11-28T12:00:00Z');

-- quota 0003_reservations
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_quota_usage' AND column_name = 'reserved'), 'DO 0', 'ALTER TABLE `app_fs_quota_usage` ADD COLUMN `reserved` BIGINT NOT NULL DEFAULT 0');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
CREATE TABLE IF NOT EXISTS `app_fs_quota_reservations` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `expires_at` DATETIME(6) NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `app_fs_quota_reservations_scope` (`scope`), INDEX `app_fs_quota_reservations_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('quota', '0003_reservations', '6d7d0a04c1c0a1064064cbf67a4d92936331124fadb9bd47971e320fa39f52a6', '2026-11-28T12:00:00Z');

-- quota 0004_dimension_usage
CREATE TABLE IF NOT EXISTS `app_fs_quota_dimension_usage` (`dimension` VARCHAR(191) NOT NULL, `bytes` BIGINT NOT NULL, `files` BIGINT NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`dimension`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('quota', '0004_dimension_usage', '42dc3535bb5a7ff62f651b412a606938bbd4288a55e186eee482ded710f9920f', '2026-11-28T12:00:00Z');

-- share 0001_shares
CREATE TABLE IF NOT EXISTS `app_fs_shares` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `token_hash` VARCHAR(64) NOT NULL, `expires_at` DATETIME(6) NOT NULL, `max_downloads` BIGINT NOT NULL, `downloads` BIGINT NOT NULL, `revoked_at` DATETIME(6), `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `app_fs_shares_token` UNIQUE (`token_hash`), INDEX `app_fs_shares_file` (`file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('share', '0001_shares', 'bb7edd4faec438d72d6a77a7eb22ef4d2f07a29a4225ec773050e95ec6ae8dea', '2026-11-28T12:00:00Z');

-- share 0002_shares_access
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_shares' AND column_name = 'password_hash'), 'DO 0', 'ALTER TABLE `app_fs_shares` ADD COLUMN `password_hash` VARCHAR(255) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_shares' AND column_name = 'target_kind'), 'DO 0', 'ALTER TABLE `app_fs_shares` ADD COLUMN `target_kind` VARCHAR(64) NOT NULL DEFAULT ''file''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_shares' AND column_name = 'target_ref'), 'DO 0', 'ALTER TABLE `app_fs_shares` ADD COLUMN `target_ref` VARCHAR(191) NOT NULL DEFAULT ''''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_shares' AND column_name = 'mode'), 'DO 0', 'ALTER TABLE `app_fs_shares` ADD COLUMN `mode` VARCHAR(64) NOT NULL DEFAULT ''download''');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
CREATE TABLE IF NOT EXISTS `app_fs_share_events` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `share_id` VARCHAR(191) NOT NULL, `at` DATETIME(6) NOT NULL, `viewer` VARCHAR(191) NOT NULL, PRIMARY KEY (`id`), INDEX `app_fs_share_events_share` (`share_id`, `at`, `id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('share', '0002_shares_access', 'e257a5ca04f53724ed0370f1e7a30b3aa371a61bf0ab6e67da35a1dfeb2804ea', '2026-11-28T12:00:00Z');

-- tags 0001_file_tags
CREATE TABLE IF NOT EXISTS `app_fs_file_tags` (`scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `tag` VARCHAR(64) NOT NULL, PRIMARY KEY (`file_id`, `tag`), INDEX `app_fs_file_tags_tag` (`scope`, `tag`, `file_id`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('tags', '0001_file_tags', '44a04d905a3b7f82504e82209510502565a7d4b651d08881338c970f751d23c9', '2026-11-28T12:00:00Z');

-- uploadsessions 0001_upload_sessions
CREATE TABLE IF NOT EXISTS `app_fs_upload_sessions` (`id` VARCHAR(191) NOT NULL, `secret_hash` VARCHAR(64) NOT NULL, `storage_key` VARCHAR(1024) NOT NULL, `prefix` VARCHAR(1024) NOT NULL, `max_size` BIGINT NOT NULL, `allowed` MEDIUMTEXT NOT NULL, `created_at` DATETIME(6) NOT NULL, `expires_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `app_fs_upload_sessions_expires` (`expires_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('uploadsessions', '0001_upload_sessions', '2febc9136646f9af209f7be6880565972593231aecded2e8185afbf2beb212a1', '2026-11-28T12:00:00Z');

-- versions 0001_file_versions
CREATE TABLE IF NOT EXISTS `app_fs_file_versions` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `file_id` VARCHAR(191) NOT NULL, `number` BIGINT NOT NULL, `disk` VARCHAR(64) NOT NULL, `object_key` VARCHAR(1024) NOT NULL, `filename` VARCHAR(255) NOT NULL, `content_type` VARCHAR(255) NOT NULL, `size` BIGINT NOT NULL, `sha256` VARCHAR(64) NOT NULL, `replaced_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `app_fs_file_versions_number` UNIQUE (`file_id`, `number`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('versions', '0001_file_versions', '0a7fc9842101ef2bd5c01173af90959decc3c874593bec3b1d5843a375854403', '2026-11-28T12:00:00Z');

-- versions 0002_file_versions_scope
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'app_fs_file_versions' AND index_name = 'app_fs_file_versions_scope'), 'DO 0', 'CREATE INDEX `app_fs_file_versions_scope` ON `app_fs_file_versions` (`scope`)');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('versions', '0002_file_versions_scope', 'b05af0b4273205062dcdbd543fc36e93e02088554687877e425607303f2921b2', '2026-11-28T12:00:00Z');

-- webhooks 0001_webhooks
CREATE TABLE IF NOT EXISTS `app_fs_webhook_endpoints` (`id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `url` VARCHAR(1024) NOT NULL, `secret` MEDIUMTEXT NOT NULL, `kinds` MEDIUMTEXT NOT NULL, `created_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `app_fs_webhook_endpoints_scope` (`scope`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
CREATE TABLE IF NOT EXISTS `app_fs_webhook_deliveries` (`id` VARCHAR(191) NOT NULL, `endpoint_id` VARCHAR(191) NOT NULL, `scope` VARCHAR(191) NOT NULL, `event_id` VARCHAR(191) NOT NULL, `kind` VARCHAR(64) NOT NULL, `payload` MEDIUMTEXT NOT NULL, `state` VARCHAR(64) NOT NULL, `attempts` BIGINT NOT NULL, `next_at` DATETIME(6) NOT NULL, `last_error` VARCHAR(255) NOT NULL, `created_at` DATETIME(6) NOT NULL, `updated_at` DATETIME(6) NOT NULL, PRIMARY KEY (`id`), INDEX `app_fs_webhook_deliveries_due` (`state`, `next_at`), INDEX `app_fs_webhook_deliveries_endpoint` (`endpoint_id`, `created_at`)) ENGINE = InnoDB DEFAULT CHARSET = `utf8mb4` COLLATE = `utf8mb4_bin`;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('webhooks', '0001_webhooks', 'ebbde697a731bf1effbbb2fae83bbad16b236530ffa3946630deb024c06e0d26', '2026-11-28T12:00:00Z');

-- webhooks 0002_webhooks_global
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_webhook_endpoints' AND column_name = 'is_global'), 'DO 0', 'ALTER TABLE `app_fs_webhook_endpoints` ADD COLUMN `is_global` BIGINT NOT NULL DEFAULT 0');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('webhooks', '0002_webhooks_global', 'eff7ebc71553fae8bee338edfe2d2056067b63c8088f0d7a7ae36ae245547e3d', '2026-11-28T12:00:00Z');

-- webhooks 0003_webhooks_headers
SET @fs_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'app_fs_webhook_deliveries' AND column_name = 'headers'), 'DO 0', 'ALTER TABLE `app_fs_webhook_deliveries` ADD COLUMN `headers` MEDIUMTEXT');
PREPARE fs_ddl FROM @fs_ddl;
EXECUTE fs_ddl;
DEALLOCATE PREPARE fs_ddl;
UPDATE app_fs_webhook_deliveries SET headers = '' WHERE headers IS NULL;
ALTER TABLE `app_fs_webhook_deliveries` MODIFY COLUMN `headers` MEDIUMTEXT NOT NULL;
INSERT INTO `app_fs_sqlb_migrations` (`owner`, `name`, `checksum`, `applied_at`) VALUES ('webhooks', '0003_webhooks_headers', '3a586d8ebcd17d6a07f51787cc9012ce791efde57cf6d83c2f6a6a00693833a6', '2026-11-28T12:00:00Z');

