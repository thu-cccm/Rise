DROP TABLE IF EXISTS "training_jobs";
DROP TABLE IF EXISTS "training_job_data_storages";
DROP TABLE IF EXISTS "volcano_configmaps";
DROP TABLE IF EXISTS "volcano_queues";
DROP TABLE IF EXISTS "volcano_queues_workspaces";
DROP TABLE IF EXISTS "events";
DROP TABLE IF EXISTS "status_conditions";

CREATE TABLE "training_jobs" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "task_name" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "framework" varchar(255) NOT NULL DEFAULT '',
    "status" varchar(255) NOT NULL DEFAULT '',
    "flavor_id" integer NOT NULL DEFAULT 0,
    "image_id" integer NOT NULL DEFAULT 0,
    "creator" varchar(255) NOT NULL DEFAULT '',
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "namespace" varchar(255) NOT NULL DEFAULT '',
    "tags" text NOT NULL DEFAULT '',
    "queue_id" integer NOT NULL DEFAULT 0,
    "queue_name" varchar(255) NOT NULL DEFAULT '',
    "priority_class_name" varchar(255) NOT NULL DEFAULT '',
    "values" text NOT NULL DEFAULT '',
    "is_synced" boolean NOT NULL DEFAULT FALSE,
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "first_running_at" timestamp,
    "finished_at" timestamp,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "training_jobs"."id" IS 'id';
COMMENT ON COLUMN "training_jobs"."uuid" IS '任务UUID';
COMMENT ON COLUMN "training_jobs"."task_name" IS '任务名称';
COMMENT ON COLUMN "training_jobs"."name" IS '任务名称';
COMMENT ON COLUMN "training_jobs"."framework" IS '训练任务框架';
COMMENT ON COLUMN "training_jobs"."status" IS '状态';
COMMENT ON COLUMN "training_jobs"."flavor_id" IS '规格ID';
COMMENT ON COLUMN "training_jobs"."image_id" IS '镜像ID';
COMMENT ON COLUMN "training_jobs"."creator" IS '创建者用户名';
COMMENT ON COLUMN "training_jobs"."workspace_name" IS '工作空间名称';
COMMENT ON COLUMN "training_jobs"."namespace" IS 'namespace';
COMMENT ON COLUMN "training_jobs"."tags" IS '标签';
COMMENT ON COLUMN "training_jobs"."queue_id" IS '队列ID';
COMMENT ON COLUMN "training_jobs"."queue_name" IS '队列名称';
COMMENT ON COLUMN "training_jobs"."priority_class_name" IS '优先级';
COMMENT ON COLUMN "training_jobs"."values" IS '任务的详情配置';
COMMENT ON COLUMN "training_jobs"."is_synced" IS '是否已同步';
COMMENT ON COLUMN "training_jobs"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "training_jobs"."first_running_at" IS '第一次运行时间';
COMMENT ON COLUMN "training_jobs"."finished_at" IS '完成时间';
COMMENT ON COLUMN "training_jobs"."created_at" IS '创建时间';
COMMENT ON COLUMN "training_jobs"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX training_jobs_uuid on "training_jobs" ("uuid");

CREATE TABLE "training_job_data_storages" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "training_job_id" integer NOT NULL DEFAULT 0,
    "data_storage_id" integer NOT NULL DEFAULT 0,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "training_job_data_storages"."id" IS 'id';
COMMENT ON COLUMN "training_job_data_storages"."training_job_id" IS '任务ID';
COMMENT ON COLUMN "training_job_data_storages"."data_storage_id" IS '数据存储ID';
COMMENT ON COLUMN "training_job_data_storages"."created_at" IS '创建时间';
COMMENT ON COLUMN "training_job_data_storages"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX training_job_data_storages_uniq on "training_job_data_storages" ("training_job_id", "data_storage_id");

CREATE TABLE "volcano_configmaps" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "namespace" varchar(255) NOT NULL DEFAULT '',
    "config_key" varchar(255) NOT NULL DEFAULT '',
    "actions" varchar(255) NOT NULL DEFAULT '',
    "tiers" text NOT NULL DEFAULT '',
    "version" varchar(255) NOT NULL DEFAULT '',
    "template_id" integer NOT NULL DEFAULT 0,
    "is_enabled" boolean NOT NULL DEFAULT FALSE,
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "volcano_configmaps"."id" IS 'ID';
COMMENT ON COLUMN "volcano_configmaps"."uuid" IS 'uuid';
COMMENT ON COLUMN "volcano_configmaps"."name" IS '名称';
COMMENT ON COLUMN "volcano_configmaps"."namespace" IS 'namespace';
COMMENT ON COLUMN "volcano_configmaps"."config_key" IS '配置key';
COMMENT ON COLUMN "volcano_configmaps"."actions" IS 'actions';
COMMENT ON COLUMN "volcano_configmaps"."tiers" IS 'tiers';
COMMENT ON COLUMN "volcano_configmaps"."version" IS '版本';
COMMENT ON COLUMN "volcano_configmaps"."template_id" IS '模板ID';
COMMENT ON COLUMN "volcano_configmaps"."is_enabled" IS '是否启用';
COMMENT ON COLUMN "volcano_configmaps"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "volcano_configmaps"."created_at" IS '创建时间';
COMMENT ON COLUMN "volcano_configmaps"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX volcano_configmaps_name on "volcano_configmaps" ("uuid");

CREATE TABLE "volcano_queues" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "alias_name" varchar(255) NOT NULL DEFAULT '',
    "reclaimable" boolean NOT NULL DEFAULT FALSE,
    "weight" integer NOT NULL DEFAULT 0,
    "status" text NOT NULL DEFAULT '',
    "creator" varchar(255) NOT NULL DEFAULT '',
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "synced_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "volcano_queues"."id" IS 'ID';
COMMENT ON COLUMN "volcano_queues"."uuid" IS 'uuid';
COMMENT ON COLUMN "volcano_queues"."name" IS '名称';
COMMENT ON COLUMN "volcano_queues"."alias_name" IS '别名';
COMMENT ON COLUMN "volcano_queues"."reclaimable" IS 'reclaimable';
COMMENT ON COLUMN "volcano_queues"."weight" IS 'weight';
COMMENT ON COLUMN "volcano_queues"."status" IS 'status';
COMMENT ON COLUMN "volcano_queues"."creator" IS '创建者';
COMMENT ON COLUMN "volcano_queues"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "volcano_queues"."created_at" IS '创建时间';
COMMENT ON COLUMN "volcano_queues"."updated_at" IS '更新时间';
COMMENT ON COLUMN "volcano_queues"."synced_at" IS '同步时间';
CREATE UNIQUE INDEX volcano_queues_name on "volcano_queues" ("uuid");

CREATE TABLE "volcano_queues_workspaces" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "volcano_queue_id" integer NOT NULL DEFAULT 0,
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "volcano_queues_workspaces"."id" IS 'ID';
COMMENT ON COLUMN "volcano_queues_workspaces"."uuid" IS 'uuid';
COMMENT ON COLUMN "volcano_queues_workspaces"."volcano_queue_id" IS '队列ID';
COMMENT ON COLUMN "volcano_queues_workspaces"."workspace_name" IS '工作空间名称';
COMMENT ON COLUMN "volcano_queues_workspaces"."created_at" IS '创建时间';
CREATE UNIQUE INDEX volcano_queues_workspaces_name on "volcano_queues_workspaces" ("uuid");

CREATE TABLE "events" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "owner_type" varchar(255) NOT NULL DEFAULT '',
    "owner_uuid" varchar(255) NOT NULL DEFAULT '',
    "object_kind" varchar(255) NOT NULL DEFAULT '',
    "object_name" varchar(255) NOT NULL DEFAULT '',
    "count" integer NOT NULL DEFAULT 0,
    "first_timestamp" timestamp NOT NULL,
    "last_timestamp" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "type" varchar(255) NOT NULL DEFAULT '',
    "reason" varchar(255) NOT NULL DEFAULT '',
    "message" varchar(255) NOT NULL DEFAULT '',
    "source_component" varchar(255) NOT NULL DEFAULT '',
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "events"."id" IS 'id';
COMMENT ON COLUMN "events"."uuid" IS '事件uuid';
COMMENT ON COLUMN "events"."owner_type" IS '任务类型';
COMMENT ON COLUMN "events"."owner_uuid" IS '任务uuid';
COMMENT ON COLUMN "events"."object_kind" IS '对象类型';
COMMENT ON COLUMN "events"."object_name" IS '对象名称';
COMMENT ON COLUMN "events"."count" IS '事件重复发生次数';
COMMENT ON COLUMN "events"."first_timestamp" IS '首次发生时间';
COMMENT ON COLUMN "events"."last_timestamp" IS '最近一次发生时间';
COMMENT ON COLUMN "events"."type" IS '事件类型';
COMMENT ON COLUMN "events"."reason" IS '事件原因';
COMMENT ON COLUMN "events"."message" IS '事件描述';
COMMENT ON COLUMN "events"."source_component" IS '事件来源组件';
COMMENT ON COLUMN "events"."created_at" IS '创建时间';
COMMENT ON COLUMN "events"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX events_uuid on "events" ("uuid");
CREATE INDEX events_owner_type_owner_uuid on "events" ("owner_type", "owner_uuid");
CREATE INDEX events_object_kind_object_name on "events" ("object_kind", "object_name");

CREATE TABLE "status_conditions" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "owner_type" varchar(255) NOT NULL DEFAULT '',
    "owner_uuid" varchar(255) NOT NULL DEFAULT '',
    "status" varchar(255) NOT NULL DEFAULT '',
    "status_text" varchar(255) NOT NULL DEFAULT '',
    "message" varchar(255) NOT NULL DEFAULT '',
    "last_transition_time" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "status_conditions"."id" IS 'id';
COMMENT ON COLUMN "status_conditions"."owner_type" IS '任务类型';
COMMENT ON COLUMN "status_conditions"."owner_uuid" IS '任务uuid';
COMMENT ON COLUMN "status_conditions"."status" IS '状态';
COMMENT ON COLUMN "status_conditions"."status_text" IS '状态文本';
COMMENT ON COLUMN "status_conditions"."message" IS '描述';
COMMENT ON COLUMN "status_conditions"."last_transition_time" IS '状态变更时间';
COMMENT ON COLUMN "status_conditions"."created_at" IS '创建时间';
COMMENT ON COLUMN "status_conditions"."updated_at" IS '更新时间';
CREATE INDEX status_conditions_owner_type_owner_uuid on "status_conditions" ("owner_type", "owner_uuid");
