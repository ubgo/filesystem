-- fs_sqlb_migrations (the ledger Migrate reads)
CREATE TABLE IF NOT EXISTS "fs_sqlb_migrations" ("owner" TEXT NOT NULL, "name" TEXT NOT NULL, "checksum" TEXT NOT NULL, "applied_at" TEXT NOT NULL, PRIMARY KEY ("owner", "name"));

-- records 0001_files_and_attachments
CREATE TABLE IF NOT EXISTS "fs_files" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "disk" TEXT NOT NULL, "storage_key" TEXT NOT NULL, "filename" TEXT NOT NULL, "content_type" TEXT NOT NULL, "size" BIGINT NOT NULL, "sha256" TEXT NOT NULL, "visibility" TEXT NOT NULL, "metadata" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, "deleted_at" TIMESTAMPTZ, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_files_scope_created" ON "fs_files" ("scope", "created_at", "id");
CREATE INDEX IF NOT EXISTS "fs_files_scope_sha256" ON "fs_files" ("scope", "sha256");
CREATE TABLE IF NOT EXISTS "fs_attachments" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner_type" TEXT NOT NULL, "owner_id" TEXT NOT NULL, "role" TEXT NOT NULL, "position" BIGINT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "fs_attachments_owner" ON "fs_attachments" ("scope", "owner_type", "owner_id", "role", "file_id");
CREATE INDEX IF NOT EXISTS "fs_attachments_file" ON "fs_attachments" ("file_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0001_files_and_attachments', '08242b1a8629a091b40421ec40174cdf998d4c1c3e95caf49bcfe8dd6556af84', '2026-11-28T12:00:00Z');

-- records 0002_files_uploaded_by
ALTER TABLE "fs_files" ADD COLUMN IF NOT EXISTS "uploaded_by" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0002_files_uploaded_by', 'f8268bf6739e319384ac3f1d67c03c95bbb2c8bea03d7eaa7c741e15236877a6', '2026-11-28T12:00:00Z');

-- records 0003_files_status
ALTER TABLE "fs_files" ADD COLUMN IF NOT EXISTS "status" TEXT NOT NULL DEFAULT 'ready';
ALTER TABLE "fs_files" ADD COLUMN IF NOT EXISTS "status_detail" TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS "fs_files_scope_status" ON "fs_files" ("scope", "status");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0003_files_status', 'e914d0453f6e0d6d575903aa4626ca9dfe9cb7d25c7c3ba848968c5213c63758', '2026-11-28T12:00:00Z');

-- records 0004_files_object
CREATE INDEX IF NOT EXISTS "fs_files_object" ON "fs_files" ("disk", "storage_key");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0004_files_object', 'ca5f5ccacf02c1d82782ead4e9901fbeb4f8b3f078d4bd564d255179f79a536d', '2026-11-28T12:00:00Z');

-- records 0005_files_source
ALTER TABLE "fs_files" ADD COLUMN IF NOT EXISTS "source_channel" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_files" ADD COLUMN IF NOT EXISTS "source_client" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_files" ADD COLUMN IF NOT EXISTS "source_ip" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0005_files_source', 'bcd862d520e471a047754d2b745f2963cd938394989f4c2db5895e4c81a593ab', '2026-11-28T12:00:00Z');

-- records 0006_files_expiry
ALTER TABLE "fs_files" ADD COLUMN IF NOT EXISTS "expires_at" TIMESTAMPTZ;
ALTER TABLE "fs_files" ADD COLUMN IF NOT EXISTS "view_once" BIGINT NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS "fs_files_expires" ON "fs_files" ("expires_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0006_files_expiry', '8c1f0a199512300afd446cdcd0773a6a3b84ee73c1e87a6433a9cc3059e73da8', '2026-11-28T12:00:00Z');

-- records 0007_files_checksums
ALTER TABLE "fs_files" ADD COLUMN IF NOT EXISTS "checksums" TEXT;
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0007_files_checksums', 'a717518253eb7782f7040a03c717d46ea48ccbd78081372199961c0fd29a0389', '2026-11-28T12:00:00Z');

-- acl 0001_grants
CREATE TABLE IF NOT EXISTS "fs_acl_grants" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "subject" TEXT NOT NULL, "resource_kind" TEXT NOT NULL, "resource_id" TEXT NOT NULL, "level" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "fs_acl_grants_resource" ON "fs_acl_grants" ("scope", "resource_kind", "resource_id", "subject");
CREATE INDEX IF NOT EXISTS "fs_acl_grants_subject" ON "fs_acl_grants" ("scope", "subject");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0001_grants', 'd924dcebd33eecfe43f00001034aa5aad67b1e42b6ac46f8f405595cc5256b6b', '2026-11-28T12:00:00Z');

-- acl 0002_grants_expiry
ALTER TABLE "fs_acl_grants" ADD COLUMN IF NOT EXISTS "expires_at" TIMESTAMPTZ;
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0002_grants_expiry', '87f1955144f4e457e784a5ec4d29e7e8c393aa5956bc8b8bc1f7fb90d0f6929b', '2026-11-28T12:00:00Z');

-- acl 0003_grants_effect
ALTER TABLE "fs_acl_grants" ADD COLUMN IF NOT EXISTS "effect" TEXT NOT NULL DEFAULT 'allow';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0003_grants_effect', 'a641fb05d8fc60b4226f601ccdd87d195ecd930bbb564d9a2798be445ba462e7', '2026-11-28T12:00:00Z');

-- audit 0001_audit
CREATE TABLE IF NOT EXISTS "fs_audit" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "at" TIMESTAMPTZ NOT NULL, "actor" TEXT NOT NULL, "kind" TEXT NOT NULL, "file_id" TEXT NOT NULL, "attachment_id" TEXT NOT NULL, "owner_type" TEXT NOT NULL, "owner_id" TEXT NOT NULL, "role" TEXT NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_audit_scope" ON "fs_audit" ("scope", "at", "id");
CREATE INDEX IF NOT EXISTS "fs_audit_file" ON "fs_audit" ("scope", "file_id", "at", "id");
CREATE INDEX IF NOT EXISTS "fs_audit_actor" ON "fs_audit" ("scope", "actor", "at", "id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0001_audit', '911889cb09e4adddba3854ef4f744c14ed7572995ec589f0332f2c2fc3426fb8', '2026-11-28T12:00:00Z');

-- audit 0002_audit_subject_detail
ALTER TABLE "fs_audit" ADD COLUMN IF NOT EXISTS "subject" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit" ADD COLUMN IF NOT EXISTS "detail" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0002_audit_subject_detail', 'b33fa85d71436a6bf6e497f2ad0d72ed14a23edcf960f762e7acce02a46ce1c8', '2026-11-28T12:00:00Z');

-- audit 0003_audit_chain
ALTER TABLE "fs_audit" ADD COLUMN IF NOT EXISTS "seq" BIGINT NOT NULL DEFAULT 0;
ALTER TABLE "fs_audit" ADD COLUMN IF NOT EXISTS "prev_hash" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit" ADD COLUMN IF NOT EXISTS "hash" TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS "fs_audit_seq" ON "fs_audit" ("scope", "seq");
CREATE TABLE IF NOT EXISTS "fs_audit_chain" ("scope" TEXT NOT NULL, "seq" BIGINT NOT NULL, "head" TEXT NOT NULL, "anchor_seq" BIGINT NOT NULL, "anchor_hash" TEXT NOT NULL, "since" TIMESTAMPTZ NOT NULL, "anchor_at" TIMESTAMPTZ NOT NULL, "mac" TEXT NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0003_audit_chain', 'fb0549302c1c425acc7838d04097da38924f01bae18ae477876dba46970c3a0a', '2026-11-28T12:00:00Z');

-- audit 0004_audit_keys_source
ALTER TABLE "fs_audit" ADD COLUMN IF NOT EXISTS "key_id" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit" ADD COLUMN IF NOT EXISTS "source_channel" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit" ADD COLUMN IF NOT EXISTS "source_client" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit" ADD COLUMN IF NOT EXISTS "source_ip" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_audit_chain" ADD COLUMN IF NOT EXISTS "key_id" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0004_audit_keys_source', 'bce3002b2ac6767896fa325784f894e341fbb7b9a475a077573d0b35d4d4c909', '2026-11-28T12:00:00Z');

-- egress 0001_egress_daily
CREATE TABLE IF NOT EXISTS "fs_egress_daily" ("scope" TEXT NOT NULL, "day" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "requests" BIGINT NOT NULL, "reported_bytes" BIGINT NOT NULL, "reported_requests" BIGINT NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "day"));
CREATE INDEX IF NOT EXISTS "fs_egress_daily_day" ON "fs_egress_daily" ("day", "scope");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('egress', '0001_egress_daily', '860771ef66cae72803bfd2ccf30b03a1018cc303d60cb38de72ec71ce426a3c6', '2026-11-28T12:00:00Z');

-- egress 0002_egress_subjects
CREATE TABLE IF NOT EXISTS "fs_egress_subjects" ("scope" TEXT NOT NULL, "kind" TEXT NOT NULL, "subject" TEXT NOT NULL, "day" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "requests" BIGINT NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "kind", "subject", "day"));
CREATE INDEX IF NOT EXISTS "fs_egress_subjects_day" ON "fs_egress_subjects" ("day");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('egress', '0002_egress_subjects', 'e4daba31bf8f50c385740365cf72f3b8f6e773c4b6c63ea6cae697d8d5c75842', '2026-11-28T12:00:00Z');

-- folders 0001_folders
CREATE TABLE IF NOT EXISTS "fs_folders" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "parent_id" TEXT NOT NULL, "name" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "fs_folders_sibling" ON "fs_folders" ("scope", "parent_id", "name");
CREATE TABLE IF NOT EXISTS "fs_folder_files" ("file_id" TEXT NOT NULL, "scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, PRIMARY KEY ("file_id"));
CREATE INDEX IF NOT EXISTS "fs_folder_files_folder" ON "fs_folder_files" ("scope", "folder_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0001_folders', '6b9ad1fc6a317d0a23bf634dd76817b093e8f15403ec52db5e43566f15404734', '2026-11-28T12:00:00Z');

-- folders 0002_folder_locks
CREATE TABLE IF NOT EXISTS "fs_folder_locks" ("scope" TEXT NOT NULL, "version" BIGINT NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0002_folder_locks', '98c4155d12fd6d4f820988807905efbf7258e9d2c77b27d9155ca083fdac68df', '2026-11-28T12:00:00Z');

-- folders 0003_folder_shortcuts
CREATE TABLE IF NOT EXISTS "fs_folder_shortcuts" ("scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, "file_id" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "folder_id", "file_id"));
CREATE INDEX IF NOT EXISTS "fs_folder_shortcuts_file" ON "fs_folder_shortcuts" ("scope", "file_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0003_folder_shortcuts', 'c87d388697fe9175e282c7f8507b02fe68104ae7647dc08d35fb1413b9926700', '2026-11-28T12:00:00Z');

-- folders 0004_folder_folder_shortcuts
CREATE TABLE IF NOT EXISTS "fs_folder_folder_shortcuts" ("scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, "target_id" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "folder_id", "target_id"));
CREATE INDEX IF NOT EXISTS "fs_folder_folder_shortcuts_target" ON "fs_folder_folder_shortcuts" ("scope", "target_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0004_folder_folder_shortcuts', '038103839d8d20bc5f610746270e333e1d24556bf473f6344b4fea44df70ded0', '2026-11-28T12:00:00Z');

-- locks 0001_locks
CREATE TABLE IF NOT EXISTS "fs_locks" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner" TEXT NOT NULL, "expires_at" TIMESTAMPTZ NOT NULL, "locked_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "file_id"));
CREATE INDEX IF NOT EXISTS "fs_locks_expires" ON "fs_locks" ("expires_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0001_locks', 'b8ecceff26bc028c282d81e891200029d3ebb20c914bb67b84a8151a606e0233', '2026-11-28T12:00:00Z');

-- locks 0002_lock_tokens
ALTER TABLE "fs_locks" ADD COLUMN IF NOT EXISTS "token" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0002_lock_tokens', '77540f28de796b17cd48370a93611519bff6c7f2427e020f07b3ba02edf46871', '2026-11-28T12:00:00Z');

-- locks 0003_shared_locks
CREATE TABLE IF NOT EXISTS "fs_shared_locks" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner" TEXT NOT NULL, "expires_at" TIMESTAMPTZ NOT NULL, "locked_at" TIMESTAMPTZ NOT NULL, "token" TEXT NOT NULL, PRIMARY KEY ("scope", "file_id", "owner"));
CREATE INDEX IF NOT EXISTS "fs_shared_locks_expires" ON "fs_shared_locks" ("expires_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0003_shared_locks', '59335e7d35bea19653613ddf3c7aa58afd8f3bf5a6db9dbb04b403cc15cb47a6', '2026-11-28T12:00:00Z');

-- quota 0001_usage
CREATE TABLE IF NOT EXISTS "fs_quota_usage" ("scope" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "files" BIGINT NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0001_usage', 'c3f3e9c16160fdb87f6a62c1dfb56ec3cbb204f4fa3564874be60304864889cb', '2026-11-28T12:00:00Z');

-- quota 0002_uploader_usage
CREATE TABLE IF NOT EXISTS "fs_quota_uploader_usage" ("scope" TEXT NOT NULL, "uploader" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "files" BIGINT NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "uploader"));
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0002_uploader_usage', '6918c5d44dcb0213c52db3bc210911cbb89e736f4c8e6eacde3e40595bd04758', '2026-11-28T12:00:00Z');

-- quota 0003_reservations
ALTER TABLE "fs_quota_usage" ADD COLUMN IF NOT EXISTS "reserved" BIGINT NOT NULL DEFAULT 0;
CREATE TABLE IF NOT EXISTS "fs_quota_reservations" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "expires_at" TIMESTAMPTZ NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_quota_reservations_scope" ON "fs_quota_reservations" ("scope");
CREATE INDEX IF NOT EXISTS "fs_quota_reservations_expires" ON "fs_quota_reservations" ("expires_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0003_reservations', '96cf43c75ec37a52705342953133810869c3eb0cb6955a06784ae92c3f6f613e', '2026-11-28T12:00:00Z');

-- quota 0004_dimension_usage
CREATE TABLE IF NOT EXISTS "fs_quota_dimension_usage" ("dimension" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "files" BIGINT NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("dimension"));
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0004_dimension_usage', '442efe700f5b80191d3db7462795926254a291d81429fa34a5968aeff362ceff', '2026-11-28T12:00:00Z');

-- share 0001_shares
CREATE TABLE IF NOT EXISTS "fs_shares" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "token_hash" TEXT NOT NULL, "expires_at" TIMESTAMPTZ NOT NULL, "max_downloads" BIGINT NOT NULL, "downloads" BIGINT NOT NULL, "revoked_at" TIMESTAMPTZ, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "fs_shares_token" ON "fs_shares" ("token_hash");
CREATE INDEX IF NOT EXISTS "fs_shares_file" ON "fs_shares" ("file_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('share', '0001_shares', 'ee56cebd0cec5e74bd3ab2044434972cb0cda1361fc1604d36d6eb2a7cab7866', '2026-11-28T12:00:00Z');

-- share 0002_shares_access
ALTER TABLE "fs_shares" ADD COLUMN IF NOT EXISTS "password_hash" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_shares" ADD COLUMN IF NOT EXISTS "target_kind" TEXT NOT NULL DEFAULT 'file';
ALTER TABLE "fs_shares" ADD COLUMN IF NOT EXISTS "target_ref" TEXT NOT NULL DEFAULT '';
ALTER TABLE "fs_shares" ADD COLUMN IF NOT EXISTS "mode" TEXT NOT NULL DEFAULT 'download';
CREATE TABLE IF NOT EXISTS "fs_share_events" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "share_id" TEXT NOT NULL, "at" TIMESTAMPTZ NOT NULL, "viewer" TEXT NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_share_events_share" ON "fs_share_events" ("share_id", "at", "id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('share', '0002_shares_access', 'dc2d91dc9cde1a2b1b19e016977c8e06b2515e8452e80bb46b0550b6ae51f81c', '2026-11-28T12:00:00Z');

-- tags 0001_file_tags
CREATE TABLE IF NOT EXISTS "fs_file_tags" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "tag" TEXT NOT NULL, PRIMARY KEY ("file_id", "tag"));
CREATE INDEX IF NOT EXISTS "fs_file_tags_tag" ON "fs_file_tags" ("scope", "tag", "file_id");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('tags', '0001_file_tags', '35883887af3c5a0ca40b6bb9648dd3650e51dda7a439917e88bf69b6b6b44a9c', '2026-11-28T12:00:00Z');

-- uploadsessions 0001_upload_sessions
CREATE TABLE IF NOT EXISTS "fs_upload_sessions" ("id" TEXT NOT NULL, "secret_hash" TEXT NOT NULL, "storage_key" TEXT NOT NULL, "prefix" TEXT NOT NULL, "max_size" BIGINT NOT NULL, "allowed" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, "expires_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_upload_sessions_expires" ON "fs_upload_sessions" ("expires_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('uploadsessions', '0001_upload_sessions', '0d908b12d9f0f486c68104fb813cc8070832211422de537b9e32f6dec2590375', '2026-11-28T12:00:00Z');

-- versions 0001_file_versions
CREATE TABLE IF NOT EXISTS "fs_file_versions" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "number" BIGINT NOT NULL, "disk" TEXT NOT NULL, "object_key" TEXT NOT NULL, "filename" TEXT NOT NULL, "content_type" TEXT NOT NULL, "size" BIGINT NOT NULL, "sha256" TEXT NOT NULL, "replaced_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "fs_file_versions_number" ON "fs_file_versions" ("file_id", "number");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('versions', '0001_file_versions', 'ab97a9d4aff5990605a99b7de3f22b49d8b00786812eedcfaa7cc78aaaea500c', '2026-11-28T12:00:00Z');

-- versions 0002_file_versions_scope
CREATE INDEX IF NOT EXISTS "fs_file_versions_scope" ON "fs_file_versions" ("scope");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('versions', '0002_file_versions_scope', 'ba3a93f31b663e68ef57ccfecd136a10b1d880bebc22913b2be345b49b0a6813', '2026-11-28T12:00:00Z');

-- webhooks 0001_webhooks
CREATE TABLE IF NOT EXISTS "fs_webhook_endpoints" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "url" TEXT NOT NULL, "secret" TEXT NOT NULL, "kinds" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_webhook_endpoints_scope" ON "fs_webhook_endpoints" ("scope");
CREATE TABLE IF NOT EXISTS "fs_webhook_deliveries" ("id" TEXT NOT NULL, "endpoint_id" TEXT NOT NULL, "scope" TEXT NOT NULL, "event_id" TEXT NOT NULL, "kind" TEXT NOT NULL, "payload" TEXT NOT NULL, "state" TEXT NOT NULL, "attempts" BIGINT NOT NULL, "next_at" TIMESTAMPTZ NOT NULL, "last_error" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "fs_webhook_deliveries_due" ON "fs_webhook_deliveries" ("state", "next_at");
CREATE INDEX IF NOT EXISTS "fs_webhook_deliveries_endpoint" ON "fs_webhook_deliveries" ("endpoint_id", "created_at");
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0001_webhooks', 'a6204223aa05938689b78cb016ce40de06272fa7d9f4928d50e4d5ac54af8b61', '2026-11-28T12:00:00Z');

-- webhooks 0002_webhooks_global
ALTER TABLE "fs_webhook_endpoints" ADD COLUMN IF NOT EXISTS "is_global" BIGINT NOT NULL DEFAULT 0;
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0002_webhooks_global', 'dbebc147bfa4cd4e300cd3e0e21f43dd5f9dd6adb6f4b9054f5bbcafc7bbd2a9', '2026-11-28T12:00:00Z');

-- webhooks 0003_webhooks_headers
ALTER TABLE "fs_webhook_deliveries" ADD COLUMN IF NOT EXISTS "headers" TEXT NOT NULL DEFAULT '';
INSERT INTO "fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0003_webhooks_headers', '8af3273d167ec417b9ab32bbb76026b2ee73269df43bce1d4d8415fefce843f1', '2026-11-28T12:00:00Z');

