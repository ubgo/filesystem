-- fs_sqlb_migrations (the ledger Migrate reads)
CREATE TABLE IF NOT EXISTS "fs_sqlb_migrations" ("owner" TEXT NOT NULL, "name" TEXT NOT NULL, "checksum" TEXT NOT NULL, "applied_at" TEXT NOT NULL, PRIMARY KEY ("owner", "name"));

-- records 0001_files_and_attachments
CREATE TABLE IF NOT EXISTS "fs_files" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "disk" TEXT NOT NULL, "storage_key" TEXT NOT NULL, "filename" TEXT NOT NULL, "content_type" TEXT NOT NULL, "size" INTEGER NOT NULL, "sha256" TEXT NOT NULL, "visibility" TEXT NOT NULL, "metadata" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, "deleted_at" TIMESTAMP, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_files_scope_created" ON "fs_files" ("scope", "created_at", "id");
CREATE INDEX IF NOT EXISTS "fs_files_scope_sha256" ON "fs_files" ("scope", "sha256");
CREATE TABLE IF NOT EXISTS "fs_attachments" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner_type" TEXT NOT NULL, "owner_id" TEXT NOT NULL, "role" TEXT NOT NULL, "position" INTEGER NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "fs_attachments_owner" ON "fs_attachments" ("scope", "owner_type", "owner_id", "role", "file_id");
CREATE INDEX IF NOT EXISTS "fs_attachments_file" ON "fs_attachments" ("file_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0001_files_and_attachments', 'de1458f2dbe99f5344237a60b654de726868122f20d8633b89793373bf28dff0', '2026-11-28T12:00:00Z');

-- records 0002_files_uploaded_by
ALTER TABLE "fs_files" ADD COLUMN "uploaded_by" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0002_files_uploaded_by', '33603704ffd923c2b34c4f87c9def905762b70ce67ab1e79178bf0892fc5f751', '2026-11-28T12:00:00Z');

-- records 0003_files_status
ALTER TABLE "fs_files" ADD COLUMN "status" TEXT NOT NULL DEFAULT 'ready';
ALTER TABLE "fs_files" ADD COLUMN "status_detail" TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS "fs_files_scope_status" ON "fs_files" ("scope", "status");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0003_files_status', '6e3fea7f3882a034905f010e6e7cf6278f745951d1e634e65bd95f256495d225', '2026-11-28T12:00:00Z');

-- records 0004_files_object
CREATE INDEX IF NOT EXISTS "fs_files_object" ON "fs_files" ("disk", "storage_key");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0004_files_object', 'ca5f5ccacf02c1d82782ead4e9901fbeb4f8b3f078d4bd564d255179f79a536d', '2026-11-28T12:00:00Z');

-- records 0005_files_source
ALTER TABLE "fs_files" ADD COLUMN "source_channel" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_files" ADD COLUMN "source_client" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_files" ADD COLUMN "source_ip" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0005_files_source', '6c8e2d09c7ce38299bad802b2afe1606133a917cd63a45269e7722e52994fcb8', '2026-11-28T12:00:00Z');

-- records 0006_files_expiry
ALTER TABLE "fs_files" ADD COLUMN "expires_at" TIMESTAMP;
ALTER TABLE "fs_files" ADD COLUMN "view_once" INTEGER NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS "fs_files_expires" ON "fs_files" ("expires_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0006_files_expiry', '134553b1d5b2c20a101ff2480670b8067c7522cca06b4436ae2f239cee058770', '2026-11-28T12:00:00Z');

-- records 0007_files_checksums
ALTER TABLE "fs_files" ADD COLUMN "checksums" TEXT;
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0007_files_checksums', '95c8582fa36906bbfa977a4237703fb0101d8f28c37760a04d392a59e3820d55', '2026-11-28T12:00:00Z');

-- acl 0001_grants
CREATE TABLE IF NOT EXISTS "fs_acl_grants" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "subject" TEXT NOT NULL, "resource_kind" TEXT NOT NULL, "resource_id" TEXT NOT NULL, "level" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "fs_acl_grants_resource" ON "fs_acl_grants" ("scope", "resource_kind", "resource_id", "subject");
CREATE INDEX IF NOT EXISTS "fs_acl_grants_subject" ON "fs_acl_grants" ("scope", "subject");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0001_grants', '928c5ad7c270be8fa5a7880e8474467b84687c6d936c35577376553335e8646d', '2026-11-28T12:00:00Z');

-- acl 0002_grants_expiry
ALTER TABLE "fs_acl_grants" ADD COLUMN "expires_at" TIMESTAMP;
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0002_grants_expiry', 'f35622b4b24c758d2f202d8448b6b9875e1e6453abfc9caec2805e79a78ddb13', '2026-11-28T12:00:00Z');

-- acl 0003_grants_effect
ALTER TABLE "fs_acl_grants" ADD COLUMN "effect" TEXT NOT NULL DEFAULT 'allow';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0003_grants_effect', 'e17d6ba1a964378e4a1949ecc66e73172345e3d1390b6c0acbbe2191a157ed2f', '2026-11-28T12:00:00Z');

-- audit 0001_audit
CREATE TABLE IF NOT EXISTS "fs_audit" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "at" TIMESTAMP NOT NULL, "actor" TEXT NOT NULL, "kind" TEXT NOT NULL, "file_id" TEXT NOT NULL, "attachment_id" TEXT NOT NULL, "owner_type" TEXT NOT NULL, "owner_id" TEXT NOT NULL, "role" TEXT NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_audit_scope" ON "fs_audit" ("scope", "at", "id");
CREATE INDEX IF NOT EXISTS "fs_audit_file" ON "fs_audit" ("scope", "file_id", "at", "id");
CREATE INDEX IF NOT EXISTS "fs_audit_actor" ON "fs_audit" ("scope", "actor", "at", "id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0001_audit', '2615377cbf2e94ee4f75ddceea3e4ffd98720529640052ce9fe2cf18744fc159', '2026-11-28T12:00:00Z');

-- audit 0002_audit_subject_detail
ALTER TABLE "fs_audit" ADD COLUMN "subject" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit" ADD COLUMN "detail" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0002_audit_subject_detail', '5245ce11e21ec0c37f15dc2cb3aad95eaafbb4efadfeda6e8691137e01656690', '2026-11-28T12:00:00Z');

-- audit 0003_audit_chain
ALTER TABLE "fs_audit" ADD COLUMN "seq" INTEGER NOT NULL DEFAULT 0;
ALTER TABLE "fs_audit" ADD COLUMN "prev_hash" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit" ADD COLUMN "hash" TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS "fs_audit_seq" ON "fs_audit" ("scope", "seq");
CREATE TABLE IF NOT EXISTS "fs_audit_chain" ("scope" TEXT NOT NULL, "seq" INTEGER NOT NULL, "head" TEXT NOT NULL, "anchor_seq" INTEGER NOT NULL, "anchor_hash" TEXT NOT NULL, "since" TIMESTAMP NOT NULL, "anchor_at" TIMESTAMP NOT NULL, "mac" TEXT NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0003_audit_chain', '12af2b5ab888aeaceb2399add06959718dbe52b4b2f4a3ae4204842987efb811', '2026-11-28T12:00:00Z');

-- audit 0004_audit_keys_source
ALTER TABLE "fs_audit" ADD COLUMN "key_id" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit" ADD COLUMN "source_channel" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit" ADD COLUMN "source_client" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit" ADD COLUMN "source_ip" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit_chain" ADD COLUMN "key_id" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0004_audit_keys_source', '9bfc4e8e0ea91721ba27b7bebbf4fb4c2f58ac75dac40dde1678ae82a7748260', '2026-11-28T12:00:00Z');

-- egress 0001_egress_daily
CREATE TABLE IF NOT EXISTS "fs_egress_daily" ("scope" TEXT NOT NULL, "day" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "requests" INTEGER NOT NULL, "reported_bytes" INTEGER NOT NULL, "reported_requests" INTEGER NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "day"));
CREATE INDEX IF NOT EXISTS "fs_egress_daily_day" ON "fs_egress_daily" ("day", "scope");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('egress', '0001_egress_daily', '75517ff44931b1eeb62b282615bf355f895654f3da5650f9eaba51c3d4e18ada', '2026-11-28T12:00:00Z');

-- egress 0002_egress_subjects
CREATE TABLE IF NOT EXISTS "fs_egress_subjects" ("scope" TEXT NOT NULL, "kind" TEXT NOT NULL, "subject" TEXT NOT NULL, "day" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "requests" INTEGER NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "kind", "subject", "day"));
CREATE INDEX IF NOT EXISTS "fs_egress_subjects_day" ON "fs_egress_subjects" ("day");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('egress', '0002_egress_subjects', '31e2203065356a77912c441555379e07e073f4a2851bb9b14f081c825e405121', '2026-11-28T12:00:00Z');

-- folders 0001_folders
CREATE TABLE IF NOT EXISTS "fs_folders" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "parent_id" TEXT NOT NULL, "name" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "fs_folders_sibling" ON "fs_folders" ("scope", "parent_id", "name");
CREATE TABLE IF NOT EXISTS "fs_folder_files" ("file_id" TEXT NOT NULL, "scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, PRIMARY KEY ("file_id"));
CREATE INDEX IF NOT EXISTS "fs_folder_files_folder" ON "fs_folder_files" ("scope", "folder_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0001_folders', '8565ce5106fce3a42cce945fd1f76fa66558c0b7b675393669d8cde8536324ca', '2026-11-28T12:00:00Z');

-- folders 0002_folder_locks
CREATE TABLE IF NOT EXISTS "fs_folder_locks" ("scope" TEXT NOT NULL, "version" INTEGER NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0002_folder_locks', '0c2d07281557a3735f900a40c9a93ddb1b78cca02ad598b8f0c53aa8dcd4fe62', '2026-11-28T12:00:00Z');

-- folders 0003_folder_shortcuts
CREATE TABLE IF NOT EXISTS "fs_folder_shortcuts" ("scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, "file_id" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "folder_id", "file_id"));
CREATE INDEX IF NOT EXISTS "fs_folder_shortcuts_file" ON "fs_folder_shortcuts" ("scope", "file_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0003_folder_shortcuts', 'c1f95e8bc590d005c5106de94cc510b063f05f9cb0b04971cae85ce8cedf13e8', '2026-11-28T12:00:00Z');

-- folders 0004_folder_folder_shortcuts
CREATE TABLE IF NOT EXISTS "fs_folder_folder_shortcuts" ("scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, "target_id" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "folder_id", "target_id"));
CREATE INDEX IF NOT EXISTS "fs_folder_folder_shortcuts_target" ON "fs_folder_folder_shortcuts" ("scope", "target_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0004_folder_folder_shortcuts', 'd1b0c4e376401965effb9e87dd3743b0aa592c533de18dd61952188dee006ba2', '2026-11-28T12:00:00Z');

-- locks 0001_locks
CREATE TABLE IF NOT EXISTS "fs_locks" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner" TEXT NOT NULL, "expires_at" TIMESTAMP NOT NULL, "locked_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "file_id"));
CREATE INDEX IF NOT EXISTS "fs_locks_expires" ON "fs_locks" ("expires_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0001_locks', 'a0c507420a2e34d7afc731b70316df46cce7a2d39e0dc824f324104448240c82', '2026-11-28T12:00:00Z');

-- locks 0002_lock_tokens
ALTER TABLE "fs_locks" ADD COLUMN "token" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0002_lock_tokens', '12f2bd95910218b8c5c2778b7afb23e3f0ce1547414cdd8ce6d137826107abce', '2026-11-28T12:00:00Z');

-- locks 0003_shared_locks
CREATE TABLE IF NOT EXISTS "fs_shared_locks" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner" TEXT NOT NULL, "expires_at" TIMESTAMP NOT NULL, "locked_at" TIMESTAMP NOT NULL, "token" TEXT NOT NULL, PRIMARY KEY ("scope", "file_id", "owner"));
CREATE INDEX IF NOT EXISTS "fs_shared_locks_expires" ON "fs_shared_locks" ("expires_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0003_shared_locks', '74a4400288c54d052df1ab06a3f3321da63c88df26160a320882b5e12f950a83', '2026-11-28T12:00:00Z');

-- quota 0001_usage
CREATE TABLE IF NOT EXISTS "fs_quota_usage" ("scope" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "files" INTEGER NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0001_usage', 'deeb41b6cc157e11ca80d8bf8bbb6e69fcf285ce2e1a794974878f7d4fad4f39', '2026-11-28T12:00:00Z');

-- quota 0002_uploader_usage
CREATE TABLE IF NOT EXISTS "fs_quota_uploader_usage" ("scope" TEXT NOT NULL, "uploader" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "files" INTEGER NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "uploader"));
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0002_uploader_usage', '9de1d57888d1c497c7749fdc1abe63841b4db5d76ac130ebbddfbcbe9f2f8ac8', '2026-11-28T12:00:00Z');

-- quota 0003_reservations
ALTER TABLE "fs_quota_usage" ADD COLUMN "reserved" INTEGER NOT NULL DEFAULT 0;
CREATE TABLE IF NOT EXISTS "fs_quota_reservations" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "expires_at" TIMESTAMP NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_quota_reservations_scope" ON "fs_quota_reservations" ("scope");
CREATE INDEX IF NOT EXISTS "fs_quota_reservations_expires" ON "fs_quota_reservations" ("expires_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0003_reservations', '22e7da0acc7a10850e25c7ecd8dfe36a6d919462ee12c483b377fe58018beab2', '2026-11-28T12:00:00Z');

-- quota 0004_dimension_usage
CREATE TABLE IF NOT EXISTS "fs_quota_dimension_usage" ("dimension" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "files" INTEGER NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("dimension"));
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0004_dimension_usage', 'ae38ed5fe8b505081774816be1a9a708364cc4a60e4ab8c6a572543b57341509', '2026-11-28T12:00:00Z');

-- share 0001_shares
CREATE TABLE IF NOT EXISTS "fs_shares" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "token_hash" TEXT NOT NULL, "expires_at" TIMESTAMP NOT NULL, "max_downloads" INTEGER NOT NULL, "downloads" INTEGER NOT NULL, "revoked_at" TIMESTAMP, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "fs_shares_token" ON "fs_shares" ("token_hash");
CREATE INDEX IF NOT EXISTS "fs_shares_file" ON "fs_shares" ("file_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('share', '0001_shares', '0601fb7e1629b1dc5352fe89481fe8125ed679af9d52410d4696829beab122ac', '2026-11-28T12:00:00Z');

-- share 0002_shares_access
ALTER TABLE "fs_shares" ADD COLUMN "password_hash" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_shares" ADD COLUMN "target_kind" TEXT NOT NULL DEFAULT 'file';
ALTER TABLE "fs_shares" ADD COLUMN "target_ref" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_shares" ADD COLUMN "mode" TEXT NOT NULL DEFAULT 'download';
CREATE TABLE IF NOT EXISTS "fs_share_events" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "share_id" TEXT NOT NULL, "at" TIMESTAMP NOT NULL, "viewer" TEXT NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_share_events_share" ON "fs_share_events" ("share_id", "at", "id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('share', '0002_shares_access', '8f9c0fdc046978a31c2aa4ca13218730296d6cf09f6ad9229816492264dca5ad', '2026-11-28T12:00:00Z');

-- tags 0001_file_tags
CREATE TABLE IF NOT EXISTS "fs_file_tags" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "tag" TEXT NOT NULL, PRIMARY KEY ("file_id", "tag"));
CREATE INDEX IF NOT EXISTS "fs_file_tags_tag" ON "fs_file_tags" ("scope", "tag", "file_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('tags', '0001_file_tags', '35883887af3c5a0ca40b6bb9648dd3650e51dda7a439917e88bf69b6b6b44a9c', '2026-11-28T12:00:00Z');

-- uploadsessions 0001_upload_sessions
CREATE TABLE IF NOT EXISTS "fs_upload_sessions" ("id" TEXT NOT NULL, "secret_hash" TEXT NOT NULL, "storage_key" TEXT NOT NULL, "prefix" TEXT NOT NULL, "max_size" INTEGER NOT NULL, "allowed" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, "expires_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_upload_sessions_expires" ON "fs_upload_sessions" ("expires_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('uploadsessions', '0001_upload_sessions', '1cccd1ea9863fceda7fccbc0e18044eb5c3ac27761bbf0e4a6128a16f593590f', '2026-11-28T12:00:00Z');

-- versions 0001_file_versions
CREATE TABLE IF NOT EXISTS "fs_file_versions" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "number" INTEGER NOT NULL, "disk" TEXT NOT NULL, "object_key" TEXT NOT NULL, "filename" TEXT NOT NULL, "content_type" TEXT NOT NULL, "size" INTEGER NOT NULL, "sha256" TEXT NOT NULL, "replaced_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "fs_file_versions_number" ON "fs_file_versions" ("file_id", "number");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('versions', '0001_file_versions', '99faeda52e1d0966226318335e605207e2da0c765b2391d6562731f6cc0ed113', '2026-11-28T12:00:00Z');

-- versions 0002_file_versions_scope
CREATE INDEX IF NOT EXISTS "fs_file_versions_scope" ON "fs_file_versions" ("scope");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('versions', '0002_file_versions_scope', 'ba3a93f31b663e68ef57ccfecd136a10b1d880bebc22913b2be345b49b0a6813', '2026-11-28T12:00:00Z');

-- webhooks 0001_webhooks
CREATE TABLE IF NOT EXISTS "fs_webhook_endpoints" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "url" TEXT NOT NULL, "secret" TEXT NOT NULL, "kinds" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_webhook_endpoints_scope" ON "fs_webhook_endpoints" ("scope");
CREATE TABLE IF NOT EXISTS "fs_webhook_deliveries" ("id" TEXT NOT NULL, "endpoint_id" TEXT NOT NULL, "scope" TEXT NOT NULL, "event_id" TEXT NOT NULL, "kind" TEXT NOT NULL, "payload" TEXT NOT NULL, "state" TEXT NOT NULL, "attempts" INTEGER NOT NULL, "next_at" TIMESTAMP NOT NULL, "last_error" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_webhook_deliveries_due" ON "fs_webhook_deliveries" ("state", "next_at");
CREATE INDEX IF NOT EXISTS "fs_webhook_deliveries_endpoint" ON "fs_webhook_deliveries" ("endpoint_id", "created_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0001_webhooks', 'd77ff4b9b5b3a15bf0c22759f6f2265d19615002e42e93220071af1392350e81', '2026-11-28T12:00:00Z');

-- webhooks 0002_webhooks_global
ALTER TABLE "fs_webhook_endpoints" ADD COLUMN "is_global" INTEGER NOT NULL DEFAULT 0;
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0002_webhooks_global', '19ddd58e3f3d50c8c13e4c5d94790f963148951c1a9cba2d6fffa554e31d625a', '2026-11-28T12:00:00Z');

-- webhooks 0003_webhooks_headers
ALTER TABLE "fs_webhook_deliveries" ADD COLUMN "headers" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0003_webhooks_headers', '5a435acc5cf0871607a90a263c7a5823c48b15d682010d681307078965b97339', '2026-11-28T12:00:00Z');

