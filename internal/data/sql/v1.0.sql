-- CREATE DATABASE nova;
-- CREATE USER nova WITH PASSWORD 'novapwd';
-- ALTER DATABASE nova OWNER TO nova;
-- GRANT ALL PRIVILEGES ON DATABASE nova TO nova;

DROP TABLE IF EXISTS "instances";
DROP TABLE IF EXISTS "flavors";
DROP TABLE IF EXISTS "images";
DROP TABLE IF EXISTS "registries";
DROP TABLE IF EXISTS "repositories";
DROP TABLE IF EXISTS "data_storages";
DROP TABLE IF EXISTS "storage_engines";
DROP TABLE IF EXISTS "instance_data_storages";
DROP TABLE IF EXISTS "quotas";

CREATE TABLE "instances" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "task_name" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "status" varchar(255) NOT NULL DEFAULT '',
    "event_status" varchar(255) NOT NULL DEFAULT '',
    "flavor_uuid" varchar(255) NOT NULL DEFAULT '',
    "flavor_id" integer NOT NULL DEFAULT 0,
    "image_id" integer NOT NULL DEFAULT 0,
    "image_uuid" varchar(255) NOT NULL DEFAULT '',
    "creator" varchar(255) NOT NULL DEFAULT '',
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "namespace" varchar(255) NOT NULL DEFAULT '',
    "tags" text NOT NULL DEFAULT '',
    "values" text NOT NULL DEFAULT '',
    "is_synced" boolean NOT NULL DEFAULT FALSE,
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "instances"."id" IS 'id';
COMMENT ON COLUMN "instances"."task_name" IS '实例名称';
COMMENT ON COLUMN "instances"."name" IS '实例名称';
COMMENT ON COLUMN "instances"."uuid" IS '实例UUID';
COMMENT ON COLUMN "instances"."status" IS '状态';
COMMENT ON COLUMN "instances"."event_status" IS '事件状态';
COMMENT ON COLUMN "instances"."flavor_id" IS '规格ID';
COMMENT ON COLUMN "instances"."flavor_uuid" IS '规格UUID';
COMMENT ON COLUMN "instances"."image_id" IS '镜像ID';
COMMENT ON COLUMN "instances"."image_uuid" IS '镜像UUID';
COMMENT ON COLUMN "instances"."creator" IS '创建者用户名';
COMMENT ON COLUMN "instances"."workspace_name" IS '工作空间名称';
COMMENT ON COLUMN "instances"."namespace" IS 'namespace';
COMMENT ON COLUMN "instances"."tags" IS '标签';
COMMENT ON COLUMN "instances"."values" IS '实例的详情配置';
COMMENT ON COLUMN "instances"."is_synced" IS '是否已同步';
COMMENT ON COLUMN "instances"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "instances"."created_at" IS '创建时间';
COMMENT ON COLUMN "instances"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX instances_uuid on "instances" ("uuid");

CREATE TABLE "flavors" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "description" varchar(255) NOT NULL DEFAULT '',
    "vcpus" integer NOT NULL DEFAULT 0,
    "ram" integer NOT NULL DEFAULT 0,
    "disk" integer NOT NULL DEFAULT 0,
    "type" varchar(255) NOT NULL DEFAULT '',
    "arch" varchar(255) NOT NULL DEFAULT '',
    "card_manufacturer" varchar(255) NOT NULL DEFAULT '',
    "card_type" varchar(255) NOT NULL DEFAULT '',
    "gpu_flavor_name" varchar(255) NOT NULL DEFAULT '',
    "gpu_flavor_info" text NOT NULL DEFAULT '',
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "is_enabled" boolean NOT NULL DEFAULT TRUE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "flavors"."id" IS 'id';
COMMENT ON COLUMN "flavors"."uuid" IS 'uuid';
COMMENT ON COLUMN "flavors"."name" IS '名称';
COMMENT ON COLUMN "flavors"."description" IS '描述';
COMMENT ON COLUMN "flavors"."vcpus" IS 'vcpus';
COMMENT ON COLUMN "flavors"."ram" IS '内存';
COMMENT ON COLUMN "flavors"."disk" IS '磁盘';
COMMENT ON COLUMN "flavors"."type" IS '类型';
COMMENT ON COLUMN "flavors"."arch" IS '架构';
COMMENT ON COLUMN "flavors"."card_manufacturer" IS '显卡厂商';
COMMENT ON COLUMN "flavors"."card_type" IS '显卡类型';
COMMENT ON COLUMN "flavors"."gpu_flavor_name" IS 'GPU规格名称';
COMMENT ON COLUMN "flavors"."gpu_flavor_info" IS 'GPU规格描述';
COMMENT ON COLUMN "flavors"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "flavors"."is_enabled" IS '是否可用';
COMMENT ON COLUMN "flavors"."created_at" IS '创建时间';
COMMENT ON COLUMN "flavors"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX flavors_name on "flavors" ("uuid");

CREATE TABLE "images" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "category" varchar(255) NOT NULL DEFAULT '',
    "registry_id" integer NOT NULL DEFAULT 0,
    "repository_id" integer NOT NULL DEFAULT 0,
    "artifact" varchar(255) NOT NULL DEFAULT '',
    "type" varchar(255) NOT NULL DEFAULT '',
    "arch" varchar(255) NOT NULL DEFAULT '',
    "size" bigint NOT NULL DEFAULT 0,
    "creator" varchar(255) NOT NULL DEFAULT '',
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "namespace" varchar(255) NOT NULL DEFAULT '',
    "detail" text NOT NULL DEFAULT '',
    "train_enabled" boolean NOT NULL DEFAULT FALSE,
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "is_enabled" boolean NOT NULL DEFAULT TRUE,
    "is_synced" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "synced_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "images"."id" IS 'ID';
COMMENT ON COLUMN "images"."uuid" IS '标识';
COMMENT ON COLUMN "images"."name" IS '名称';
COMMENT ON COLUMN "images"."category" IS '分类';
COMMENT ON COLUMN "images"."registry_id" IS '注册源ID';
COMMENT ON COLUMN "images"."repository_id" IS '仓库ID';
COMMENT ON COLUMN "images"."artifact" IS '制品全路径';
COMMENT ON COLUMN "images"."type" IS '类型';
COMMENT ON COLUMN "images"."arch" IS '架构';
COMMENT ON COLUMN "images"."size" IS '大小';
COMMENT ON COLUMN "images"."creator" IS '创建者名称';
COMMENT ON COLUMN "images"."workspace_name" IS '工作空间名称';
COMMENT ON COLUMN "images"."namespace" IS 'namespace';
COMMENT ON COLUMN "images"."detail" IS '详情';
COMMENT ON COLUMN "images"."train_enabled" IS '是否支持训练';
COMMENT ON COLUMN "images"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "images"."is_enabled" IS '是否启用';
COMMENT ON COLUMN "images"."is_synced" IS '上传完成';
COMMENT ON COLUMN "images"."created_at" IS '创建时间';
COMMENT ON COLUMN "images"."updated_at" IS '更新时间';
COMMENT ON COLUMN "images"."synced_at" IS '同步时间';
CREATE UNIQUE INDEX images_uuid on "images" ("uuid");

CREATE TABLE "repositories" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "alias_name" varchar(255) NOT NULL DEFAULT '',
    "category" varchar(255) NOT NULL DEFAULT '',
    "registry_id" integer NOT NULL DEFAULT 0,
    "secret_id" integer NOT NULL DEFAULT 0,
    "description" varchar(255) NOT NULL DEFAULT '',
    "type" varchar(255) NOT NULL DEFAULT '',
    "creator" varchar(255) NOT NULL DEFAULT '',
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "namespace" varchar(255) NOT NULL DEFAULT '',
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "is_synced" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "synced_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "repositories"."id" IS 'ID';
COMMENT ON COLUMN "repositories"."uuid" IS '标识';
COMMENT ON COLUMN "repositories"."name" IS '名称';
COMMENT ON COLUMN "repositories"."alias_name" IS '别名';
COMMENT ON COLUMN "repositories"."category" IS '分类';
COMMENT ON COLUMN "repositories"."registry_id" IS '注册源ID';
COMMENT ON COLUMN "repositories"."secret_id" IS '秘钥ID';
COMMENT ON COLUMN "repositories"."description" IS '描述';
COMMENT ON COLUMN "repositories"."type" IS '类型';
COMMENT ON COLUMN "repositories"."creator" IS '创建者名称';
COMMENT ON COLUMN "repositories"."workspace_name" IS '工作空间名称';
COMMENT ON COLUMN "repositories"."namespace" IS 'namespace';
COMMENT ON COLUMN "repositories"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "repositories"."is_synced" IS '上传完成';
COMMENT ON COLUMN "repositories"."created_at" IS '创建时间';
COMMENT ON COLUMN "repositories"."updated_at" IS '更新时间';
COMMENT ON COLUMN "repositories"."synced_at" IS '同步时间';
CREATE UNIQUE INDEX repositories_uuid on "repositories" ("uuid");

CREATE TABLE "registries" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "domain" varchar(255) NOT NULL DEFAULT '',
    "type" varchar(255) NOT NULL DEFAULT '',
    "secret_info" text NOT NULL DEFAULT '',
    "insecure_skip_verify" boolean NOT NULL DEFAULT FALSE,
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "is_enabled" boolean NOT NULL DEFAULT TRUE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "registries"."id" IS 'ID';
COMMENT ON COLUMN "registries"."uuid" IS 'uuid';
COMMENT ON COLUMN "registries"."name" IS '名称';
COMMENT ON COLUMN "registries"."domain" IS '域名';
COMMENT ON COLUMN "registries"."type" IS '类型';
COMMENT ON COLUMN "registries"."secret_info" IS '秘密信息';
COMMENT ON COLUMN "registries"."insecure_skip_verify" IS '是否跳过TLS认证';
COMMENT ON COLUMN "registries"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "registries"."is_enabled" IS '是否启用';
COMMENT ON COLUMN "registries"."created_at" IS '创建时间';
COMMENT ON COLUMN "registries"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX registries_uuid on "registries" ("uuid");

CREATE TABLE "data_storages" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "alias_name" varchar(255) NOT NULL DEFAULT '',
    "path" varchar(255) NOT NULL DEFAULT '',
    "scope" varchar(255) NOT NULL DEFAULT '',
    "mode" varchar(255) NOT NULL DEFAULT '',
    "storage_type" varchar(255) NOT NULL DEFAULT '',
    "storage_engine_id" integer NOT NULL DEFAULT 0,
    "storage_engine_uuid" VARCHAR(255) NOT NULL DEFAULT '',
    "creator" varchar(255) NOT NULL DEFAULT '',
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "namespace" varchar(255) NOT NULL DEFAULT '',
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "is_enabled" boolean NOT NULL DEFAULT TRUE,
    "is_system" boolean NOT NULL DEFAULT FALSE,
    "subpath" varchar(255) NOT NULL DEFAULT '',
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "data_storages"."id" IS 'ID';
COMMENT ON COLUMN "data_storages"."uuid" IS 'uuid';
COMMENT ON COLUMN "data_storages"."name" IS '名称';
COMMENT ON COLUMN "data_storages"."alias_name" IS '别名';
COMMENT ON COLUMN "data_storages"."path" IS '路径';
COMMENT ON COLUMN "data_storages"."scope" IS '作用域';
COMMENT ON COLUMN "data_storages"."mode" IS '模式';
COMMENT ON COLUMN "data_storages"."storage_type" IS '存储类型';
COMMENT ON COLUMN "data_storages"."storage_engine_id" IS '存储引擎ID';
COMMENT ON COLUMN "data_storages"."storage_engine_uuid" IS '存储引擎UUID';
COMMENT ON COLUMN "data_storages"."creator" IS '创建者';
COMMENT ON COLUMN "data_storages"."workspace_name" IS '工作空间';
COMMENT ON COLUMN "data_storages"."namespace" IS 'namespace';
COMMENT ON COLUMN "data_storages"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "data_storages"."is_enabled" IS '是否启用';
COMMENT ON COLUMN "data_storages"."is_system" IS '是否系统';
COMMENT ON COLUMN "data_storages"."subpath" IS '子路径挂载';
COMMENT ON COLUMN "data_storages"."created_at" IS '创建时间';
COMMENT ON COLUMN "data_storages"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX data_storages_name on "data_storages" ("uuid");

CREATE TABLE "instance_data_storages" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "instance_id" integer NOT NULL DEFAULT 0,
    "data_storage_id" integer NOT NULL DEFAULT 0,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "instance_data_storages"."id" IS 'id';
COMMENT ON COLUMN "instance_data_storages"."instance_id" IS '实例ID';
COMMENT ON COLUMN "instance_data_storages"."data_storage_id" IS '数据存储ID';
COMMENT ON COLUMN "instance_data_storages"."created_at" IS '创建时间';
COMMENT ON COLUMN "instance_data_storages"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX instance_data_storages_uniq on "instance_data_storages" ("instance_id", "data_storage_id");

CREATE TABLE "quotas" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "vcpus" integer NOT NULL DEFAULT 0,
    "ram" integer NOT NULL DEFAULT 0,
    "gpu" text NOT NULL DEFAULT '[]',
    "creator" varchar(255) NOT NULL DEFAULT '',
	"owner_type" varchar(255) NOT NULL DEFAULT '',
    "owner_name" varchar(255) NOT NULL DEFAULT '',
    "used_vcpus" int8 NOT NULL DEFAULT 0,
    "used_ram" int8 NOT NULL DEFAULT 0,
    "parent_id" int4 NOT NULL DEFAULT 0,
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "quotas"."id" IS 'ID';
COMMENT ON COLUMN "quotas"."uuid" IS 'uuid';
COMMENT ON COLUMN "quotas"."vcpus" IS 'vcpus';
COMMENT ON COLUMN "quotas"."ram" IS '内存';
COMMENT ON COLUMN "quotas"."gpu" IS 'gpu';
COMMENT ON COLUMN "quotas"."creator" IS '创建者';
COMMENT ON COLUMN "quotas"."owner_type" IS 'owner_type';
COMMENT ON COLUMN "quotas"."owner_name" IS 'owner_name';
COMMENT ON COLUMN "quotas"."used_vcpus" IS 'used_vcpus';
COMMENT ON COLUMN "quotas"."used_ram" IS 'used_ram';
COMMENT ON COLUMN "quotas"."parent_id" IS 'parent_id';
COMMENT ON COLUMN "quotas"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "quotas"."created_at" IS '创建时间';
COMMENT ON COLUMN "quotas"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX quotas_name on "quotas" ("uuid");

CREATE TABLE "storage_engines" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "alias_name" varchar(255) NOT NULL DEFAULT '',
    "scope" varchar(255) NOT NULL DEFAULT '',
    "mode" varchar(255) NOT NULL DEFAULT '',
    "storage_type" varchar(255) NOT NULL DEFAULT '',
    "configuration" text NOT NULL DEFAULT '',
    "creator" varchar(255) NOT NULL DEFAULT '',
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "namespace" varchar(255) NOT NULL DEFAULT '',
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "is_enabled" boolean NOT NULL DEFAULT TRUE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "storage_engines"."id" IS 'ID';
COMMENT ON COLUMN "storage_engines"."uuid" IS 'uuid';
COMMENT ON COLUMN "storage_engines"."name" IS '名称';
COMMENT ON COLUMN "storage_engines"."alias_name" IS '中文名';
COMMENT ON COLUMN "storage_engines"."scope" IS '作用域';
COMMENT ON COLUMN "storage_engines"."mode" IS '模式';
COMMENT ON COLUMN "storage_engines"."storage_type" IS '存储类型';
COMMENT ON COLUMN "storage_engines"."configuration" IS '配置';
COMMENT ON COLUMN "storage_engines"."creator" IS '创建者';
COMMENT ON COLUMN "storage_engines"."workspace_name" IS '工作空间';
COMMENT ON COLUMN "storage_engines"."namespace" IS 'namespace';
COMMENT ON COLUMN "storage_engines"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "storage_engines"."is_enabled" IS '是否启用';
COMMENT ON COLUMN "storage_engines"."created_at" IS '创建时间';
COMMENT ON COLUMN "storage_engines"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX storage_engines_name on "storage_engines" ("uuid");

-- INSERT INTO "storage_engines"(uuid, name, alias_name, scope, mode, storage_type, configuration, creator)
--     ('d92c1c03-af77-3e21-b5fa-e00bb40ea9d6', 'tensorboard-logs', 'tensorboard共有日志', 'public', 'static', 'nfs', '{"StorageClassName":"nfs-client","AccessModes":["ReadWriteMany"],"ReadOnly":false,"Size":"1Ti","NfsConfiguration":{"server":"10.100.121.67","path":"/mnt/public"},"JuicefsConfiguration":null,"LocalConfiguration":null}', 'admin');

