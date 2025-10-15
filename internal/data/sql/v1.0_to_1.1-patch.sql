ALTER TABLE "registries" ADD COLUMN "type" varchar(255) NOT NULL DEFAULT '';
ALTER TABLE "registries" ADD COLUMN "secret_info" text NOT NULL DEFAULT '';
COMMENT ON COLUMN "registries"."type" IS '类型';
COMMENT ON COLUMN "registries"."secret_info" IS '秘密信息';

ALTER TABLE "images" ADD COLUMN "train_enabled" boolean NOT NULL DEFAULT FALSE;
COMMENT ON COLUMN "images"."train_enabled" IS '是否支持训练';

ALTER TABLE "data_storages" ADD COLUMN "is_enabled" boolean NOT NULL DEFAULT TRUE;
ALTER TABLE "storage_engines" ADD COLUMN "is_enabled" boolean NOT NULL DEFAULT TRUE;

INSERT INTO "storage_engines"(uuid, name, alias_name, scope, mode, storage_type, configuration, creator, is_enabled)
    ('d92c1c03-af77-3e21-b5fa-e00bb40ea9d6', 'tensorboard-logs', 'tensorboard共有日志', 'public', 'static', 'nfs', '{"StorageClassName":"nfs-client","AccessModes":["ReadWriteMany"],"ReadOnly":false,"Size":"1Ti","NfsConfiguration":{"server":"10.100.121.67","path":"/mnt/public"},"JuicefsConfiguration":null,"LocalConfiguration":null}', 'admin', FALSE);
INSERT INTO "data_storages"(uuid, name, alias_name, path, scope, mode, storage_type, storage_engine_id, storage_engine_uuid, creator, workspace_name, namespace, is_enabled)
    SELECT 'd92c1c03-af77-3e21-b5fa-e00bb40ea9d6', 'tensorboard-logs', 'tensorboard共有日志', '/tensorboard_logs', 'public', 'static', storage_type, id, uuid, creator, '', '', FALSE FROM "storage_engines" WHERE uuid = 'd92c1c03-af77-3e21-b5fa-e00bb40ea9d6';

ALTER TABLE "instances" ADD COLUMN "event_status" varchar(255) NOT NULL DEFAULT '';
COMMENT ON COLUMN "instances"."event_status" IS '事件状态';

ALTER TABLE "registries" DROP COLUMN "secret_info";

