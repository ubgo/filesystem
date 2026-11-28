-- app_fs_sqlb_migrations (the ledger Migrate reads)
CREATE TABLE IF NOT EXISTS "app_fs_sqlb_migrations" ("owner" TEXT NOT NULL, "name" TEXT NOT NULL, "checksum" TEXT NOT NULL, "applied_at" TEXT NOT NULL, PRIMARY KEY ("owner", "name"));

-- records 0001_files_and_attachments
CREATE TABLE IF NOT EXISTS "app_fs_files" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "disk" TEXT NOT NULL, "storage_key" TEXT NOT NULL, "filename" TEXT NOT NULL, "content_type" TEXT NOT NULL, "size" INTEGER NOT NULL, "sha256" TEXT NOT NULL, "visibility" TEXT NOT NULL, "metadata" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, "deleted_at" TIMESTAMP, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_files_scope_created" ON "app_fs_files" ("scope", "created_at", "id");
CREATE INDEX IF NOT EXISTS "app_fs_files_scope_sha256" ON "app_fs_files" ("scope", "sha256");
CREATE TABLE IF NOT EXISTS "app_fs_attachments" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner_type" TEXT NOT NULL, "owner_id" TEXT NOT NULL, "role" TEXT NOT NULL, "position" INTEGER NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "app_fs_attachments_owner" ON "app_fs_attachments" ("scope", "owner_type", "owner_id", "role", "file_id");
CREATE INDEX IF NOT EXISTS "app_fs_attachments_file" ON "app_fs_attachments" ("file_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0001_files_and_attachments', '76524f87d0c3d59fde9d7d9044ecee9a0ad5d6672e9c5c9a0d43a3d63e7623ec', '2026-11-28T12:00:00Z');

-- records 0002_files_uploaded_by
ALTER TABLE "app_fs_files" ADD COLUMN "uploaded_by" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0002_files_uploaded_by', 'dac872e4653f5cfbc26fc291f4c1299219d275bdaa97621f6c19594c501f009f', '2026-11-28T12:00:00Z');

-- records 0003_files_status
ALTER TABLE "app_fs_files" ADD COLUMN "status" TEXT NOT NULL DEFAULT 'ready';
ALTER TABLE "app_fs_files" ADD COLUMN "status_detail" TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS "app_fs_files_scope_status" ON "app_fs_files" ("scope", "status");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0003_files_status', 'ab51af06f70e07eff0e012fe376560c81ce6506fb392e47fd4d874c476deae80', '2026-11-28T12:00:00Z');

-- records 0004_files_object
CREATE INDEX IF NOT EXISTS "app_fs_files_object" ON "app_fs_files" ("disk", "storage_key");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0004_files_object', '11c297ba98e03ef0e9b0556ddbfc031dce11e3b0b1a004e9c3cdbd56cccee902', '2026-11-28T12:00:00Z');

-- records 0005_files_source
ALTER TABLE "app_fs_files" ADD COLUMN "source_channel" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_files" ADD COLUMN "source_client" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_files" ADD COLUMN "source_ip" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0005_files_source', 'ed305cd75ae6027e075a0268ea79ce515ee4e3f1edade0ceff041ccb90e14c0b', '2026-11-28T12:00:00Z');

-- records 0006_files_expiry
ALTER TABLE "app_fs_files" ADD COLUMN "expires_at" TIMESTAMP;
ALTER TABLE "app_fs_files" ADD COLUMN "view_once" INTEGER NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS "app_fs_files_expires" ON "app_fs_files" ("expires_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0006_files_expiry', '49d7fab1798c5a1c7e3149613dafc81bea4b66adf1aafd60344b81ddecad233b', '2026-11-28T12:00:00Z');

-- records 0007_files_checksums
ALTER TABLE "app_fs_files" ADD COLUMN "checksums" TEXT;
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('records', '0007_files_checksums', '96e546f03dcf30afdcf75b01c9b81c02ecc145f8fd9ed74ea94a203ee44feb9d', '2026-11-28T12:00:00Z');

-- acl 0001_grants
CREATE TABLE IF NOT EXISTS "app_fs_acl_grants" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "subject" TEXT NOT NULL, "resource_kind" TEXT NOT NULL, "resource_id" TEXT NOT NULL, "level" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "app_fs_acl_grants_resource" ON "app_fs_acl_grants" ("scope", "resource_kind", "resource_id", "subject");
CREATE INDEX IF NOT EXISTS "app_fs_acl_grants_subject" ON "app_fs_acl_grants" ("scope", "subject");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0001_grants', '24b45b3cef48fe06712ad5a728807eb3162e08162e79caccc3ae8a27ba66681a', '2026-11-28T12:00:00Z');

-- acl 0002_grants_expiry
ALTER TABLE "app_fs_acl_grants" ADD COLUMN "expires_at" TIMESTAMP;
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0002_grants_expiry', '87d4dcf0226549785a8ffaa1154a1bff3be265b6ebfdeb4a09155c9c16140d82', '2026-11-28T12:00:00Z');

-- acl 0003_grants_effect
ALTER TABLE "app_fs_acl_grants" ADD COLUMN "effect" TEXT NOT NULL DEFAULT 'allow';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('acl', '0003_grants_effect', '5db3a3279c22110f1b26a411e25cbf5f36b0aab14a1654845ea755889714f3b4', '2026-11-28T12:00:00Z');

-- audit 0001_audit
CREATE TABLE IF NOT EXISTS "app_fs_audit" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "at" TIMESTAMP NOT NULL, "actor" TEXT NOT NULL, "kind" TEXT NOT NULL, "file_id" TEXT NOT NULL, "attachment_id" TEXT NOT NULL, "owner_type" TEXT NOT NULL, "owner_id" TEXT NOT NULL, "role" TEXT NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_audit_scope" ON "app_fs_audit" ("scope", "at", "id");
CREATE INDEX IF NOT EXISTS "app_fs_audit_file" ON "app_fs_audit" ("scope", "file_id", "at", "id");
CREATE INDEX IF NOT EXISTS "app_fs_audit_actor" ON "app_fs_audit" ("scope", "actor", "at", "id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0001_audit', 'e83028ef56f9a626d9ad8c3bbb145a9c845e977e033b74b1724a0eff840aff1d', '2026-11-28T12:00:00Z');

-- audit 0002_audit_subject_detail
ALTER TABLE "app_fs_audit" ADD COLUMN "subject" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit" ADD COLUMN "detail" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0002_audit_subject_detail', '2266840e6924d8729815418ea11f3bb4d45f01a748b8b360cc7859163c3d4ec0', '2026-11-28T12:00:00Z');

-- audit 0003_audit_chain
ALTER TABLE "app_fs_audit" ADD COLUMN "seq" INTEGER NOT NULL DEFAULT 0;
ALTER TABLE "app_fs_audit" ADD COLUMN "prev_hash" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit" ADD COLUMN "hash" TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS "app_fs_audit_seq" ON "app_fs_audit" ("scope", "seq");
CREATE TABLE IF NOT EXISTS "app_fs_audit_chain" ("scope" TEXT NOT NULL, "seq" INTEGER NOT NULL, "head" TEXT NOT NULL, "anchor_seq" INTEGER NOT NULL, "anchor_hash" TEXT NOT NULL, "since" TIMESTAMP NOT NULL, "anchor_at" TIMESTAMP NOT NULL, "mac" TEXT NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0003_audit_chain', '4686316f37e5e44e74bbf43257852540b70da74f96e6c26878f9356df135d32c', '2026-11-28T12:00:00Z');

-- audit 0004_audit_keys_source
ALTER TABLE "app_fs_audit" ADD COLUMN "key_id" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit" ADD COLUMN "source_channel" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit" ADD COLUMN "source_client" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit" ADD COLUMN "source_ip" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_audit_chain" ADD COLUMN "key_id" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('audit', '0004_audit_keys_source', 'a8648913e40aac9596b755090c04def49b27ecc0e08c74e82256316ef63fbb7f', '2026-11-28T12:00:00Z');

-- egress 0001_egress_daily
CREATE TABLE IF NOT EXISTS "app_fs_egress_daily" ("scope" TEXT NOT NULL, "day" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "requests" INTEGER NOT NULL, "reported_bytes" INTEGER NOT NULL, "reported_requests" INTEGER NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "day"));
CREATE INDEX IF NOT EXISTS "app_fs_egress_daily_day" ON "app_fs_egress_daily" ("day", "scope");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('egress', '0001_egress_daily', '152ecf45de0296e766821e144d26188d75fb6ff3c90e4402676467346a36a0fe', '2026-11-28T12:00:00Z');

-- egress 0002_egress_subjects
CREATE TABLE IF NOT EXISTS "app_fs_egress_subjects" ("scope" TEXT NOT NULL, "kind" TEXT NOT NULL, "subject" TEXT NOT NULL, "day" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "requests" INTEGER NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "kind", "subject", "day"));
CREATE INDEX IF NOT EXISTS "app_fs_egress_subjects_day" ON "app_fs_egress_subjects" ("day");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('egress', '0002_egress_subjects', 'b1b1508874490d41dcf86084b34d45abe825a6a7761e5c97c52d5f6e10b2e8a6', '2026-11-28T12:00:00Z');

-- folders 0001_folders
CREATE TABLE IF NOT EXISTS "app_fs_folders" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "parent_id" TEXT NOT NULL, "name" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "app_fs_folders_sibling" ON "app_fs_folders" ("scope", "parent_id", "name");
CREATE TABLE IF NOT EXISTS "app_fs_folder_files" ("file_id" TEXT NOT NULL, "scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, PRIMARY KEY ("file_id"));
CREATE INDEX IF NOT EXISTS "app_fs_folder_files_folder" ON "app_fs_folder_files" ("scope", "folder_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0001_folders', 'e4af3cdb10e54194c05840cd467a552a3ef9d5d8cac2dcde801ea9e383afc3f3', '2026-11-28T12:00:00Z');

-- folders 0002_folder_locks
CREATE TABLE IF NOT EXISTS "app_fs_folder_locks" ("scope" TEXT NOT NULL, "version" INTEGER NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0002_folder_locks', 'bca74f759bd75b64443197de2efd8c03c1e82dec555b20f463ee6c66e64b599c', '2026-11-28T12:00:00Z');

-- folders 0003_folder_shortcuts
CREATE TABLE IF NOT EXISTS "app_fs_folder_shortcuts" ("scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, "file_id" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "folder_id", "file_id"));
CREATE INDEX IF NOT EXISTS "app_fs_folder_shortcuts_file" ON "app_fs_folder_shortcuts" ("scope", "file_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0003_folder_shortcuts', 'c88838c5e9e99ff41eea4060cd8e527701dd03ea2e97433245b803bad69a4991', '2026-11-28T12:00:00Z');

-- folders 0004_folder_folder_shortcuts
CREATE TABLE IF NOT EXISTS "app_fs_folder_folder_shortcuts" ("scope" TEXT NOT NULL, "folder_id" TEXT NOT NULL, "target_id" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "folder_id", "target_id"));
CREATE INDEX IF NOT EXISTS "app_fs_folder_folder_shortcuts_target" ON "app_fs_folder_folder_shortcuts" ("scope", "target_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('folders', '0004_folder_folder_shortcuts', 'bac667471316129af1144a7c9487c6da7296790940a43c6946260c6a5e7a7051', '2026-11-28T12:00:00Z');

-- locks 0001_locks
CREATE TABLE IF NOT EXISTS "app_fs_locks" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner" TEXT NOT NULL, "expires_at" TIMESTAMP NOT NULL, "locked_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "file_id"));
CREATE INDEX IF NOT EXISTS "app_fs_locks_expires" ON "app_fs_locks" ("expires_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0001_locks', '9aa63dd8a280c58befc27f2ed9be02a5d79971627a33946bd0c7b23ba174f724', '2026-11-28T12:00:00Z');

-- locks 0002_lock_tokens
ALTER TABLE "app_fs_locks" ADD COLUMN "token" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0002_lock_tokens', '4ce00fd3901a2a4aea7cf53e343dfae9661d691bfcb7cb5bb285a92e4a3914bd', '2026-11-28T12:00:00Z');

-- locks 0003_shared_locks
CREATE TABLE IF NOT EXISTS "app_fs_shared_locks" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "owner" TEXT NOT NULL, "expires_at" TIMESTAMP NOT NULL, "locked_at" TIMESTAMP NOT NULL, "token" TEXT NOT NULL, PRIMARY KEY ("scope", "file_id", "owner"));
CREATE INDEX IF NOT EXISTS "app_fs_shared_locks_expires" ON "app_fs_shared_locks" ("expires_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('locks', '0003_shared_locks', '5968d27fa082a19953730bdd9fb9fd69c017090be9f0b37f80b1bd252ea50840', '2026-11-28T12:00:00Z');

-- quota 0001_usage
CREATE TABLE IF NOT EXISTS "app_fs_quota_usage" ("scope" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "files" INTEGER NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope"));
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0001_usage', 'a32d4986150393de1f92651ed61786bf71e30530c2b2b4518049c9fa7360cb88', '2026-11-28T12:00:00Z');

-- quota 0002_uploader_usage
CREATE TABLE IF NOT EXISTS "app_fs_quota_uploader_usage" ("scope" TEXT NOT NULL, "uploader" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "files" INTEGER NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("scope", "uploader"));
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0002_uploader_usage', '4d557876c287678b2ced8e8adad640df9fb565499bf4321f1efc68b89236132f', '2026-11-28T12:00:00Z');

-- quota 0003_reservations
ALTER TABLE "app_fs_quota_usage" ADD COLUMN "reserved" INTEGER NOT NULL DEFAULT 0;
CREATE TABLE IF NOT EXISTS "app_fs_quota_reservations" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "expires_at" TIMESTAMP NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_quota_reservations_scope" ON "app_fs_quota_reservations" ("scope");
CREATE INDEX IF NOT EXISTS "app_fs_quota_reservations_expires" ON "app_fs_quota_reservations" ("expires_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0003_reservations', 'acea76313897a216f58d4e8da174a09937622e30b7ea3d501800cefff48e57af', '2026-11-28T12:00:00Z');

-- quota 0004_dimension_usage
CREATE TABLE IF NOT EXISTS "app_fs_quota_dimension_usage" ("dimension" TEXT NOT NULL, "bytes" INTEGER NOT NULL, "files" INTEGER NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("dimension"));
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('quota', '0004_dimension_usage', 'a06a23d7b62159aab321fff3ba1c6a339aa4acdbba13576f6bae97a7499926ee', '2026-11-28T12:00:00Z');

-- share 0001_shares
CREATE TABLE IF NOT EXISTS "app_fs_shares" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "token_hash" TEXT NOT NULL, "expires_at" TIMESTAMP NOT NULL, "max_downloads" INTEGER NOT NULL, "downloads" INTEGER NOT NULL, "revoked_at" TIMESTAMP, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "app_fs_shares_token" ON "app_fs_shares" ("token_hash");
CREATE INDEX IF NOT EXISTS "app_fs_shares_file" ON "app_fs_shares" ("file_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('share', '0001_shares', '4d1dfe2920e9d5945c4e76bff752d8803bc4b2e01dca53fb007aea5751d89895', '2026-11-28T12:00:00Z');

-- share 0002_shares_access
ALTER TABLE "app_fs_shares" ADD COLUMN "password_hash" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_shares" ADD COLUMN "target_kind" TEXT NOT NULL DEFAULT 'file';
ALTER TABLE "app_fs_shares" ADD COLUMN "target_ref" TEXT NOT NULL DEFAULT '';
ALTER TABLE "app_fs_shares" ADD COLUMN "mode" TEXT NOT NULL DEFAULT 'download';
CREATE TABLE IF NOT EXISTS "app_fs_share_events" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "share_id" TEXT NOT NULL, "at" TIMESTAMP NOT NULL, "viewer" TEXT NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_share_events_share" ON "app_fs_share_events" ("share_id", "at", "id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('share', '0002_shares_access', 'a6f216986d99d88c0c032e41b7fdd01723c92a54e71de556ce3f80dcc1c14e37', '2026-11-28T12:00:00Z');

-- tags 0001_file_tags
CREATE TABLE IF NOT EXISTS "app_fs_file_tags" ("scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "tag" TEXT NOT NULL, PRIMARY KEY ("file_id", "tag"));
CREATE INDEX IF NOT EXISTS "app_fs_file_tags_tag" ON "app_fs_file_tags" ("scope", "tag", "file_id");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('tags', '0001_file_tags', '2a93cf758c6543de809b05da8d7ff552d2ff2e012ab0c77bcce505a696c5eb0d', '2026-11-28T12:00:00Z');

-- uploadsessions 0001_upload_sessions
CREATE TABLE IF NOT EXISTS "app_fs_upload_sessions" ("id" TEXT NOT NULL, "secret_hash" TEXT NOT NULL, "storage_key" TEXT NOT NULL, "prefix" TEXT NOT NULL, "max_size" INTEGER NOT NULL, "allowed" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, "expires_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_upload_sessions_expires" ON "app_fs_upload_sessions" ("expires_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('uploadsessions', '0001_upload_sessions', 'b60e8f753f9b2d3c59dd5e3c96e7680e396bd37240ff997a483d86c36414e082', '2026-11-28T12:00:00Z');

-- versions 0001_file_versions
CREATE TABLE IF NOT EXISTS "app_fs_file_versions" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "file_id" TEXT NOT NULL, "number" INTEGER NOT NULL, "disk" TEXT NOT NULL, "object_key" TEXT NOT NULL, "filename" TEXT NOT NULL, "content_type" TEXT NOT NULL, "size" INTEGER NOT NULL, "sha256" TEXT NOT NULL, "replaced_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX IF NOT EXISTS "app_fs_file_versions_number" ON "app_fs_file_versions" ("file_id", "number");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('versions', '0001_file_versions', '2db572d51f9f34a7b9a91c3f802fe900d36182726a771d8a5f1f3c103ede0f8f', '2026-11-28T12:00:00Z');

-- versions 0002_file_versions_scope
CREATE INDEX IF NOT EXISTS "app_fs_file_versions_scope" ON "app_fs_file_versions" ("scope");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('versions', '0002_file_versions_scope', 'a5f57c472bf8b9d6947af182ae8f0008b527c54111be16181fb1a28315abd43e', '2026-11-28T12:00:00Z');

-- webhooks 0001_webhooks
CREATE TABLE IF NOT EXISTS "app_fs_webhook_endpoints" ("id" TEXT NOT NULL, "scope" TEXT NOT NULL, "url" TEXT NOT NULL, "secret" TEXT NOT NULL, "kinds" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_webhook_endpoints_scope" ON "app_fs_webhook_endpoints" ("scope");
CREATE TABLE IF NOT EXISTS "app_fs_webhook_deliveries" ("id" TEXT NOT NULL, "endpoint_id" TEXT NOT NULL, "scope" TEXT NOT NULL, "event_id" TEXT NOT NULL, "kind" TEXT NOT NULL, "payload" TEXT NOT NULL, "state" TEXT NOT NULL, "attempts" INTEGER NOT NULL, "next_at" TIMESTAMP NOT NULL, "last_error" TEXT NOT NULL, "created_at" TIMESTAMP NOT NULL, "updated_at" TIMESTAMP NOT NULL, PRIMARY KEY ("id"));
CREATE INDEX IF NOT EXISTS "app_fs_webhook_deliveries_due" ON "app_fs_webhook_deliveries" ("state", "next_at");
CREATE INDEX IF NOT EXISTS "app_fs_webhook_deliveries_endpoint" ON "app_fs_webhook_deliveries" ("endpoint_id", "created_at");
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0001_webhooks', '22b56ad3f7ed38407be01a77d4e43e20fc9277fbd9f5975e4c1babbe9b68dcf7', '2026-11-28T12:00:00Z');

-- webhooks 0002_webhooks_global
ALTER TABLE "app_fs_webhook_endpoints" ADD COLUMN "is_global" INTEGER NOT NULL DEFAULT 0;
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0002_webhooks_global', '87a86bef16b198bdfa1e3820019d36d03cf10f1bc369057417da2dd19d82f27b', '2026-11-28T12:00:00Z');

-- webhooks 0003_webhooks_headers
ALTER TABLE "app_fs_webhook_deliveries" ADD COLUMN "headers" TEXT NOT NULL DEFAULT '';
INSERT INTO "app_fs_sqlb_migrations" ("owner", "name", "checksum", "applied_at") VALUES ('webhooks', '0003_webhooks_headers', 'e5abb8800c8ef7db45b61836e48c7efbdef11c6c90989e32d93672a03f9d744f', '2026-11-28T12:00:00Z');

