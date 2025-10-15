ALTER TABLE "quota_occupy_records" RENAME COLUMN "instance_uuid" TO "object_uuid";
ALTER TABLE "quota_occupy_records" ADD COLUMN "object_type" varchar(255) NOT NULL DEFAULT '';
UPDATE "quota_occupy_records" SET "object_type" = 'instance';
ALTER TABLE "quota_occupy_records" ADD COLUMN "basis" text NOT NULL DEFAULT '';

COMMENT ON COLUMN "quota_occupy_records"."object_uuid" IS '对象uuid';
COMMENT ON COLUMN "quota_occupy_records"."object_type" IS '对象类型';
COMMENT ON COLUMN "quota_occupy_records"."basis" IS '扣除依据';

DROP INDEX quota_occupy_records_instance;
CREATE UNIQUE INDEX quota_occupy_records_object on "quota_occupy_records" ("object_type", "object_uuid");

INSERT INTO "storage_engines"(uuid, name, alias_name, scope, mode, storage_type, configuration, creator, is_enabled)
    VALUES ('916ebb5e-8b65-3014-b3db-289db625e773', 'open-webui', 'open-webui缓存', 'public', 'dynamic', 'nfs', '{"StorageClassName":"nfs-client","AccessModes":["ReadWriteMany"],"ReadOnly":false,"Size":"1Ti","NfsConfiguration":null,"JuicefsConfiguration":null,"LocalConfiguration":null}', 'admin', FALSE);
INSERT INTO "data_storages"(uuid, name, alias_name, path, scope, mode, storage_type, storage_engine_id, storage_engine_uuid, creator, workspace_name, namespace, is_enabled)
    SELECT '916ebb5e-8b65-3014-b3db-289db625e773', 'open-webui', 'open-webui缓存', '/app/backend/data', 'public', 'dynamic', storage_type, id, uuid, creator, '', '', FALSE FROM "storage_engines" WHERE uuid = '916ebb5e-8b65-3014-b3db-289db625e773';

ALTER TABLE cards ADD is_enabled bool DEFAULT true NOT NULL;
ALTER TABLE cards ADD node_mode varchar(255) NOT NULL DEFAULT '';

