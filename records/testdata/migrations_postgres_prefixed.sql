-- app_fs_sqlb_migrations (the ledger Migrate reads)
CREATE TABLE IF NOT EXISTS "app_fs_sqlb_migrations" ("owner" TEXT NOT NULL, "name" TEXT NOT NULL, "checksum" TEXT NOT NULL, "applied_at" TEXT NOT NULL, PRIMARY KEY ("owner", "name"));

-- records 0001_files_and_attachments
CREATE TABLE IF NOT EXISTS "app_fs_files" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "disk" TEXT NOT NULL, "storage_key" TEXT NOT NULL, "filename" TEXT NOT NULL, "content_type" TEXT NOT NULL, "size" BIGINT NOT NULL, "sha256" TEXT NOT NULL, "visibility" TEXT NOT NULL, "metadata" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, "deleted_at" TIMESTAMPTZ, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_files_scope_created" ON "app_fs_files" ("scope", "created_at", "id");
CREATE INDEX IF NOT EXISTS "app_fs_files_scope_sha256" ON "app_fs_files" ("scope", "sha256");
CREATE TABLE IF NOT EXISTS "app_fs_attachments" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner_type" TEXT NOT NULL, "owner_id" TEXT NOT NULL, "role" TEXT NOT NULL, "position" BIGINT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "app_fs_attachments_owner" ON "app_fs_attachments" ("scope", "owner_type", "owner_id", "role", "file_id");
CREATE INDEX IF NOT EXISTS "app_fs_attachments_file" ON "app_fs_attachments" ("file_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0001_files_and_attachments', '54bfba67b74cef1cbfe8428e306391dac4b41bb0558df4446b3f820a1359ccc5', '2026-11-28T12:00:00Z');

-- records 0002_files_uploaded_by
ALTER TABLE "app_fs_files" ADD COLUMN IF NOT EXISTS "uploaded_by" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0002_files_uploaded_by', 'a93a93d160147c0e0155a7a7386598af9ef242473c808cc2236ca0a5c19483e5', '2026-11-28T12:00:00Z');

-- records 0003_files_status
ALTER TABLE "app_fs_files" ADD COLUMN IF NOT EXISTS "status" TEXT NOT NULL DEFAULT 'ready';
ALTER TABLE "app_fs_files" ADD COLUMN IF NOT EXISTS "status_detail" TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS "app_fs_files_scope_status" ON "app_fs_files" ("scope", "status");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0003_files_status', '2d164a554bcb0c521e3bc0e16f28685d62c929dc322c0e83fe33718d0339a707', '2026-11-28T12:00:00Z');

-- records 0004_files_object
CREATE INDEX IF NOT EXISTS "app_fs_files_object" ON "app_fs_files" ("disk", "storage_key");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0004_files_object', '11c297ba98e03ef0e9b0556ddbfc031dce11e3b0b1a004e9c3cdbd56cccee902', '2026-11-28T12:00:00Z');

-- records 0005_files_source
ALTER TABLE "app_fs_files" ADD COLUMN IF NOT EXISTS "source_channel" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_files" ADD COLUMN IF NOT EXISTS "source_client" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_files" ADD COLUMN IF NOT EXISTS "source_ip" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0005_files_source', 'ebaa459eac4e360615e6a8cd2d9c0199726d108a83d30f15f610dbee1af27c9f', '2026-11-28T12:00:00Z');

-- records 0006_files_expiry
ALTER TABLE "app_fs_files" ADD COLUMN IF NOT EXISTS "expires_at" TIMESTAMPTZ;
ALTER TABLE "app_fs_files" ADD COLUMN IF NOT EXISTS "view_once" BIGINT NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS "app_fs_files_expires" ON "app_fs_files" ("expires_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0006_files_expiry', 'dede3dcd46d00710561eaae2d0eb5ea7889d73588e37362ff2a7637ff76ead9f', '2026-11-28T12:00:00Z');

-- records 0007_files_checksums
ALTER TABLE "app_fs_files" ADD COLUMN IF NOT EXISTS "checksums" TEXT;
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0007_files_checksums', 'ab2919526c499417895cc791f1974d1e2b251eca04bf5795aa28381342ee46ee', '2026-11-28T12:00:00Z');

-- acl 0001_grants
CREATE TABLE IF NOT EXISTS "app_fs_acl_grants" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "subject" TEXT NOT NULL, "resource_kind" TEXT NOT NULL, "resource_id" TEXT NOT NULL, "level" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "app_fs_acl_grants_resource" ON "app_fs_acl_grants" ("scope", "resource_kind", "resource_id", "subject");
CREATE INDEX IF NOT EXISTS "app_fs_acl_grants_subject" ON "app_fs_acl_grants" ("scope", "subject");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0001_grants', '71cbd9d1179e18cd56ad4e37021997881835d05064bfdb8619a34be6d06ff2a1', '2026-11-28T12:00:00Z');

-- acl 0002_grants_expiry
ALTER TABLE "app_fs_acl_grants" ADD COLUMN IF NOT EXISTS "expires_at" TIMESTAMPTZ;
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0002_grants_expiry', '065396c5b2e59a29910d202da05e5e9e3b75d10f1f54c82aedc6530f51fada7e', '2026-11-28T12:00:00Z');

-- acl 0003_grants_effect
ALTER TABLE "app_fs_acl_grants" ADD COLUMN IF NOT EXISTS "effect" TEXT NOT NULL DEFAULT 'allow';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0003_grants_effect', 'f41cedb428f1a05828916d19299d338e124d2ea521c8d072cc78e8f430106d17', '2026-11-28T12:00:00Z');

-- audit 0001_audit
CREATE TABLE IF NOT EXISTS "app_fs_audit" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "at" TIMESTAMPTZ NOT NULL, "actor" TEXT NOT NULL, "kind" TEXT NOT NULL, "file_id" TEXT NOT NULL, "attachment_id" TEXT NOT NULL, "owner_type" TEXT NOT NULL, "owner_id" TEXT NOT NULL, "role" TEXT NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_audit_scope" ON "app_fs_audit" ("scope", "at", "id");
CREATE INDEX IF NOT EXISTS "app_fs_audit_file" ON "app_fs_audit" ("scope", "file_id", "at", "id");
CREATE INDEX IF NOT EXISTS "app_fs_audit_actor" ON "app_fs_audit" ("scope", "actor", "at", "id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0001_audit', '5a06c5f579684be65c21151f5f641a234242ccf1969b4d94f69883effcb6ed50', '2026-11-28T12:00:00Z');

-- audit 0002_audit_subject_detail
ALTER TABLE "app_fs_audit" ADD COLUMN IF NOT EXISTS "subject" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit" ADD COLUMN IF NOT EXISTS "detail" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0002_audit_subject_detail', '39006523104859a955df43ab8a9c2a81cffca8b2c0e5cd1501ace7cfa2819939', '2026-11-28T12:00:00Z');

-- audit 0003_audit_chain
ALTER TABLE "app_fs_audit" ADD COLUMN IF NOT EXISTS "seq" BIGINT NOT NULL DEFAULT 0;
ALTER TABLE "app_fs_audit" ADD COLUMN IF NOT EXISTS "prev_hash" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit" ADD COLUMN IF NOT EXISTS "hash" TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS "app_fs_audit_seq" ON "app_fs_audit" ("scope", "seq");
CREATE TABLE IF NOT EXISTS "app_fs_audit_chain" ("scope" TEXT NOT NULL, "seq" BIGINT NOT NULL, "head" TEXT NOT NULL, "anchor_seq" BIGINT NOT NULL, "anchor_hash" TEXT NOT NULL, "since" TIMESTAMPTZ NOT NULL, "anchor_at" TIMESTAMPTZ NOT NULL, "mac" TEXT NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0003_audit_chain', '50cb782924f359e84e0473a9464e4bfd0af17bfd23209f723f52dc505b7faaf2', '2026-11-28T12:00:00Z');

-- audit 0004_audit_keys_source
ALTER TABLE "app_fs_audit" ADD COLUMN IF NOT EXISTS "key_id" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit" ADD COLUMN IF NOT EXISTS "source_channel" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit" ADD COLUMN IF NOT EXISTS "source_client" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit" ADD COLUMN IF NOT EXISTS "source_ip" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit_chain" ADD COLUMN IF NOT EXISTS "key_id" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0004_audit_keys_source', 'acd87b48470e3aa64d4aaa6496964f19c95ea0bcf6897555c6c58c47259282ef', '2026-11-28T12:00:00Z');

-- egress 0001_egress_daily
CREATE TABLE IF NOT EXISTS "app_fs_egress_daily" ("scope" TEXT NOT NULL, "day" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "requests" BIGINT NOT NULL, "reported_bytes" BIGINT NOT NULL, "reported_requests" BIGINT NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "day"));
CREATE INDEX IF NOT EXISTS "app_fs_egress_daily_day" ON "app_fs_egress_daily" ("day", "scope");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('egress', '0001_egress_daily', 'ac3815039d2faa0cd2ad17962a74740e02fbb9fcec2a01254e682abab5a6511c', '2026-11-28T12:00:00Z');

-- egress 0002_egress_subjects
CREATE TABLE IF NOT EXISTS "app_fs_egress_subjects" ("scope" TEXT NOT NULL, "kind" TEXT NOT NULL, "subject" TEXT NOT NULL, "day" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "requests" BIGINT NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "kind", "subject", "day"));
CREATE INDEX IF NOT EXISTS "app_fs_egress_subjects_day" ON "app_fs_egress_subjects" ("day");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('egress', '0002_egress_subjects', '6a525c7461c2ec1abf94c8ba6afd3a7f345f398b9c6bf0f33ca19de727863727', '2026-11-28T12:00:00Z');

-- folders 0001_folders
CREATE TABLE IF NOT EXISTS "app_fs_folders" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "parent_id" TEXT NOT NULL, "name" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "app_fs_folders_sibling" ON "app_fs_folders" ("scope", "parent_id", "name");
CREATE TABLE IF NOT EXISTS "app_fs_folder_files" ("file_id" TEXT NOT NULL, "scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, PRIMARY KEY ("file_id"));
CREATE INDEX IF NOT EXISTS "app_fs_folder_files_folder" ON "app_fs_folder_files" ("scope", "folder_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0001_folders', 'cc6fe00afbeab47ca00bd0732b084a04144dba5bd4d077e6ed40ff26fb9e2523', '2026-11-28T12:00:00Z');

-- folders 0002_folder_locks
CREATE TABLE IF NOT EXISTS "app_fs_folder_locks" ("scope" TEXT NOT NULL, "version" BIGINT NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0002_folder_locks', '79d036e4cf66923dcd065ecab49e432e1ce39a3359dcd6ecb2881709086cc0e4', '2026-11-28T12:00:00Z');

-- folders 0003_folder_shortcuts
CREATE TABLE IF NOT EXISTS "app_fs_folder_shortcuts" ("scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, "file_id" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "folder_id", "file_id"));
CREATE INDEX IF NOT EXISTS "app_fs_folder_shortcuts_file" ON "app_fs_folder_shortcuts" ("scope", "file_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0003_folder_shortcuts', '441cf9e220610248be3e83a493f7ffc9d533f81b66eea4d6bf32e66c4794621b', '2026-11-28T12:00:00Z');

-- folders 0004_folder_folder_shortcuts
CREATE TABLE IF NOT EXISTS "app_fs_folder_folder_shortcuts" ("scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, "target_id" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "folder_id", "target_id"));
CREATE INDEX IF NOT EXISTS "app_fs_folder_folder_shortcuts_target" ON "app_fs_folder_folder_shortcuts" ("scope", "target_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0004_folder_folder_shortcuts', '6a218ca758569f948f4a239d7737de26fdceda7a7bb3d9bcb0fec7cfb3b295da', '2026-11-28T12:00:00Z');

-- locks 0001_locks
CREATE TABLE IF NOT EXISTS "app_fs_locks" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner" TEXT NOT NULL, "expires_at" TIMESTAMPTZ NOT NULL, "locked_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "file_id"));
CREATE INDEX IF NOT EXISTS "app_fs_locks_expires" ON "app_fs_locks" ("expires_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0001_locks', '267d49d302b56bff7457719a3c8cbeae39ba0d13a3a23caa8693356c18a4eaf9', '2026-11-28T12:00:00Z');

-- locks 0002_lock_tokens
ALTER TABLE "app_fs_locks" ADD COLUMN IF NOT EXISTS "token" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0002_lock_tokens', '6f5fc9b10e778e86c0bd8c2bdbdfe80c8c4fa4b631643b932ca4c21e9e73730c', '2026-11-28T12:00:00Z');

-- locks 0003_shared_locks
CREATE TABLE IF NOT EXISTS "app_fs_shared_locks" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner" TEXT NOT NULL, "expires_at" TIMESTAMPTZ NOT NULL, "locked_at" TIMESTAMPTZ NOT NULL, "token" TEXT NOT NULL, PRIMARY KEY ("scope", "file_id", "owner"));
CREATE INDEX IF NOT EXISTS "app_fs_shared_locks_expires" ON "app_fs_shared_locks" ("expires_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0003_shared_locks', 'ac499ffb6094882780ca2b388c9b4659b45f4e70eee5acaa55766315c726a967', '2026-11-28T12:00:00Z');

-- quota 0001_usage
CREATE TABLE IF NOT EXISTS "app_fs_quota_usage" ("scope" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "files" BIGINT NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0001_usage', '813e22ca1f42e6aa2c8d5bbf64c3a9141a5ae3150a4e615b53bf2561f8a42055', '2026-11-28T12:00:00Z');

-- quota 0002_uploader_usage
CREATE TABLE IF NOT EXISTS "app_fs_quota_uploader_usage" ("scope" TEXT NOT NULL, "uploader" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "files" BIGINT NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("scope", "uploader"));
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0002_uploader_usage', 'aa619df7e277a96c120d1ca6d9f712d0ad9fe5ef5390420715d163fe62808b98', '2026-11-28T12:00:00Z');

-- quota 0003_reservations
ALTER TABLE "app_fs_quota_usage" ADD COLUMN IF NOT EXISTS "reserved" BIGINT NOT NULL DEFAULT 0;
CREATE TABLE IF NOT EXISTS "app_fs_quota_reservations" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "expires_at" TIMESTAMPTZ NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_quota_reservations_scope" ON "app_fs_quota_reservations" ("scope");
CREATE INDEX IF NOT EXISTS "app_fs_quota_reservations_expires" ON "app_fs_quota_reservations" ("expires_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0003_reservations', '80604682ea937486805b4216fc289d9d76cb7c84fa2969ff659533f8510af6a2', '2026-11-28T12:00:00Z');

-- quota 0004_dimension_usage
CREATE TABLE IF NOT EXISTS "app_fs_quota_dimension_usage" ("dimension" TEXT NOT NULL, "bytes" BIGINT NOT NULL, "files" BIGINT NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("dimension"));
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0004_dimension_usage', 'fde1696e5c7efdc0dd3fba9285c3b08fa322ec9eb49ae61e2525a6558978e6bb', '2026-11-28T12:00:00Z');

-- share 0001_shares
CREATE TABLE IF NOT EXISTS "app_fs_shares" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "token_hash" TEXT NOT NULL, "expires_at" TIMESTAMPTZ NOT NULL, "max_downloads" BIGINT NOT NULL, "downloads" BIGINT NOT NULL, "revoked_at" TIMESTAMPTZ, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "app_fs_shares_token" ON "app_fs_shares" ("token_hash");
CREATE INDEX IF NOT EXISTS "app_fs_shares_file" ON "app_fs_shares" ("file_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('share', '0001_shares', '6d29c0efc18995163d8ee67b957a79ad5902221b1be0ab82d62d392b33cd3463', '2026-11-28T12:00:00Z');

-- share 0002_shares_access
ALTER TABLE "app_fs_shares" ADD COLUMN IF NOT EXISTS "password_hash" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_shares" ADD COLUMN IF NOT EXISTS "target_kind" TEXT NOT NULL DEFAULT 'file';
ALTER TABLE "app_fs_shares" ADD COLUMN IF NOT EXISTS "target_ref" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_shares" ADD COLUMN IF NOT EXISTS "mode" TEXT NOT NULL DEFAULT 'download';
CREATE TABLE IF NOT EXISTS "app_fs_share_events" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "share_id" TEXT NOT NULL, "at" TIMESTAMPTZ NOT NULL, "viewer" TEXT NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_share_events_share" ON "app_fs_share_events" ("share_id", "at", "id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('share', '0002_shares_access', '522dd5fd866a94aa749eeb91248004bc7142b32d20be65d5630b66510d936c3f', '2026-11-28T12:00:00Z');

-- tags 0001_file_tags
CREATE TABLE IF NOT EXISTS "app_fs_file_tags" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "tag" TEXT NOT NULL, PRIMARY KEY ("file_id", "tag"));
CREATE INDEX IF NOT EXISTS "app_fs_file_tags_tag" ON "app_fs_file_tags" ("scope", "tag", "file_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('tags', '0001_file_tags', '2a93cf758c6543de809b05da8d7ff552d2ff2e012ab0c77bcce505a696c5eb0d', '2026-11-28T12:00:00Z');

-- uploadsessions 0001_upload_sessions
CREATE TABLE IF NOT EXISTS "app_fs_upload_sessions" ("id" TEXT NOT NULL, "secret_hash" TEXT NOT NULL, "storage_key" TEXT NOT NULL, "prefix" TEXT NOT NULL, "max_size" BIGINT NOT NULL, "allowed" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, "expires_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_upload_sessions_expires" ON "app_fs_upload_sessions" ("expires_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('uploadsessions', '0001_upload_sessions', 'ca87ab2b4dcb1edf9991d992fa16dfb6be136d1f840110ee9b8491a13ff478b9', '2026-11-28T12:00:00Z');

-- versions 0001_file_versions
CREATE TABLE IF NOT EXISTS "app_fs_file_versions" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "number" BIGINT NOT NULL, "disk" TEXT NOT NULL, "object_key" TEXT NOT NULL, "filename" TEXT NOT NULL, "content_type" TEXT NOT NULL, "size" BIGINT NOT NULL, "sha256" TEXT NOT NULL, "replaced_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "app_fs_file_versions_number" ON "app_fs_file_versions" ("file_id", "number");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('versions', '0001_file_versions', '2a70bf4304eca830c17292f22aa23bdb77eed2078220138715815f2cb23469c8', '2026-11-28T12:00:00Z');

-- versions 0002_file_versions_scope
CREATE INDEX IF NOT EXISTS "app_fs_file_versions_scope" ON "app_fs_file_versions" ("scope");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('versions', '0002_file_versions_scope', 'a5f57c472bf8b9d6947af182ae8f0008b527c54111be16181fb1a28315abd43e', '2026-11-28T12:00:00Z');

-- webhooks 0001_webhooks
CREATE TABLE IF NOT EXISTS "app_fs_webhook_endpoints" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "url" TEXT NOT NULL, "secret" TEXT NOT NULL, "kinds" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_webhook_endpoints_scope" ON "app_fs_webhook_endpoints" ("scope");
CREATE TABLE IF NOT EXISTS "app_fs_webhook_deliveries" ("id" TEXT NOT NULL, "endpoint_id" TEXT NOT NULL, "scope" TEXT NOT NULL, "event_id" TEXT NOT NULL, "kind" TEXT NOT NULL, "payload" TEXT NOT NULL, "state" TEXT NOT NULL, "attempts" BIGINT NOT NULL, "next_at" TIMESTAMPTZ NOT NULL, "last_error" TEXT NOT NULL, "created_at" TIMESTAMPTZ NOT NULL, "updated_at" TIMESTAMPTZ NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_webhook_deliveries_due" ON "app_fs_webhook_deliveries" ("state", "next_at");
CREATE INDEX IF NOT EXISTS "app_fs_webhook_deliveries_endpoint" ON "app_fs_webhook_deliveries" ("endpoint_id", "created_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0001_webhooks', '37cf70d21ba2c1d1f43c233a7cb23fa28a7979ccf374c65398e43fac15e019bc', '2026-11-28T12:00:00Z');

-- webhooks 0002_webhooks_global
ALTER TABLE "app_fs_webhook_endpoints" ADD COLUMN IF NOT EXISTS "is_global" BIGINT NOT NULL DEFAULT 0;
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0002_webhooks_global', '484f58809fe456b6ab89df5669f81534134bfd295963821b5128809c927d2ec9', '2026-11-28T12:00:00Z');

-- webhooks 0003_webhooks_headers
ALTER TABLE "app_fs_webhook_deliveries" ADD COLUMN IF NOT EXISTS "headers" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0003_webhooks_headers', '452dc31e19a8caac33fb45a9b825b8b84d8c0419d46ceb1b5f3179998f897cf9', '2026-11-28T12:00:00Z');

