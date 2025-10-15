DROP TABLE IF EXISTS "inferences";
DROP TABLE IF EXISTS "inference_versions";
DROP TABLE IF EXISTS "inference_version_data_storages";
DROP TABLE IF EXISTS "models";
DROP TABLE IF EXISTS "model_labels";
DROP TABLE IF EXISTS "model_billings";

CREATE TABLE "inferences" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "task_name" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "status" varchar(255) NOT NULL DEFAULT '',
    "creator" varchar(255) NOT NULL DEFAULT '',
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "namespace" varchar(255) NOT NULL DEFAULT '',
    "current_inference_version_id" integer NOT NULL DEFAULT 0,
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "inferences"."id" IS 'id';
COMMENT ON COLUMN "inferences"."task_name" IS '推理服务名称';
COMMENT ON COLUMN "inferences"."name" IS '推理服务名称';
COMMENT ON COLUMN "inferences"."uuid" IS '推理服务UUID';
COMMENT ON COLUMN "inferences"."status" IS '状态';
COMMENT ON COLUMN "inferences"."creator" IS '创建者用户名';
COMMENT ON COLUMN "inferences"."workspace_name" IS '工作空间名称';
COMMENT ON COLUMN "inferences"."namespace" IS 'namespace';
COMMENT ON COLUMN "inferences"."current_inference_version_id" IS '当前推理服务版本ID';
COMMENT ON COLUMN "inferences"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "inferences"."created_at" IS '创建时间';
COMMENT ON COLUMN "inferences"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX inferences_uuid on "inferences" ("uuid");

CREATE TABLE "inference_versions" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "version" integer NOT NULL DEFAULT 0,
    "inference_id" integer NOT NULL DEFAULT 0,
    "values" text NOT NULL DEFAULT '',
    "tags" text NOT NULL DEFAULT '',
    "flavor_uuid" varchar(255) NOT NULL DEFAULT '',
    "flavor_id" integer NOT NULL DEFAULT 0,
    "image_id" integer NOT NULL DEFAULT 0,
    "image_uuid" varchar(255) NOT NULL DEFAULT '',
    "model_id" integer NOT NULL DEFAULT 0,
    "model_uuid" varchar(255) NOT NULL DEFAULT '',
    "auth_scope" varchar(255) NOT NULL DEFAULT '',
    "auth_workspace_users" text NOT NULL DEFAULT '',
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "inference_versions"."id" IS 'id';
COMMENT ON COLUMN "inference_versions"."uuid" IS '推理服务版本UUID';
COMMENT ON COLUMN "inference_versions"."version" IS '版本号';
COMMENT ON COLUMN "inference_versions"."inference_id" IS '推理服务ID';
COMMENT ON COLUMN "inference_versions"."values" IS '推理服务的详情配置';
COMMENT ON COLUMN "inference_versions"."tags" IS '标签';
COMMENT ON COLUMN "inference_versions"."flavor_id" IS '规格ID';
COMMENT ON COLUMN "inference_versions"."flavor_uuid" IS '规格UUID';
COMMENT ON COLUMN "inference_versions"."image_id" IS '镜像ID';
COMMENT ON COLUMN "inference_versions"."image_uuid" IS '镜像UUID';
COMMENT ON COLUMN "inference_versions"."model_id" IS '模型ID';
COMMENT ON COLUMN "inference_versions"."model_uuid" IS '模型UUID';
COMMENT ON COLUMN "inference_versions"."auth_scope" IS '授权范围';
COMMENT ON COLUMN "inference_versions"."auth_workspace_users" IS '授权工作空间用户';
COMMENT ON COLUMN "inference_versions"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "inference_versions"."created_at" IS '创建时间';
COMMENT ON COLUMN "inference_versions"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX inference_versions_uuid on "inference_versions" ("uuid");

CREATE TABLE "inference_version_data_storages" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "inference_version_id" integer NOT NULL DEFAULT 0,
    "data_storage_id" integer NOT NULL DEFAULT 0,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "inference_version_data_storages"."id" IS 'id';
COMMENT ON COLUMN "inference_version_data_storages"."inference_version_id" IS '推理服务ID';
COMMENT ON COLUMN "inference_version_data_storages"."data_storage_id" IS '数据存储ID';
COMMENT ON COLUMN "inference_version_data_storages"."created_at" IS '创建时间';
COMMENT ON COLUMN "inference_version_data_storages"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX inference_version_data_storages_uniq on "inference_version_data_storages" ("inference_version_id", "data_storage_id");

CREATE TABLE "models" (
    "id" integer NOT NULL,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "alias_name" varchar(255) NOT NULL DEFAULT '',
    "description" text NOT NULL DEFAULT '',
    "manufacturer" varchar(255) NOT NULL DEFAULT '',
    "release_time" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "context_length" integer NOT NULL DEFAULT 0,
    "max_output_tokens" integer NOT NULL DEFAULT 0,
    "path" varchar(512) NOT NULL DEFAULT '',
    "type" varchar(255) NOT NULL DEFAULT '',
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "project_name" varchar(255) NOT NULL DEFAULT '',
    "level" integer NOT NULL DEFAULT 0,
    "is_enabled" boolean NOT NULL DEFAULT TRUE,
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "envs" text NOT NULL DEFAULT '',
    "infer_engine_and_args_list" text NOT NULL DEFAULT '',
    "port" integer NOT NULL DEFAULT 8000,
    "deployed_change_enabled" boolean NOT NULL DEFAULT TRUE,
    "parameters" bigint NOT NULL DEFAULT 0,
    "data_type" varchar(32) NOT NULL DEFAULT '',
    "configuration" text NOT NULL DEFAULT '',
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "models"."id" IS 'id';
COMMENT ON COLUMN "models"."uuid" IS '模型UUID';
COMMENT ON COLUMN "models"."name" IS '模型名称';
COMMENT ON COLUMN "models"."alias_name" IS '模型别名';
COMMENT ON COLUMN "models"."description" IS '模型描述';
COMMENT ON COLUMN "models"."manufacturer" IS '厂商';
COMMENT ON COLUMN "models"."release_time" IS '发布时间';
COMMENT ON COLUMN "models"."context_length" IS '上下文长度';
COMMENT ON COLUMN "models"."max_output_tokens" IS '最大输出长度';
COMMENT ON COLUMN "models"."path" IS '模型路径';
COMMENT ON COLUMN "models"."type" IS '模型类型';
COMMENT ON COLUMN "models"."workspace_name" IS '工作空间名称';
COMMENT ON COLUMN "models"."project_name" IS '项目名称';
COMMENT ON COLUMN "models"."path" IS '模型路径';
COMMENT ON COLUMN "models"."type" IS '模型类型';
COMMENT ON COLUMN "models"."workspace_name" IS '工作空间名称';
COMMENT ON COLUMN "models"."project_name" IS '项目名称';
COMMENT ON COLUMN "models"."level" IS '排序';
COMMENT ON COLUMN "models"."is_enabled" IS '是否启用';
COMMENT ON COLUMN "models"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "models"."created_at" IS '创建时间';
COMMENT ON COLUMN "models"."updated_at" IS '更新时间';
COMMENT ON COLUMN "models"."envs" IS '环境变量';
COMMENT ON COLUMN "models"."infer_engine_and_args_list" IS '推理引擎和参数';
COMMENT ON COLUMN "models"."port" IS '端口';
COMMENT ON COLUMN "models"."deployed_change_enabled" IS '是否启用部署变更';
COMMENT ON COLUMN "models"."parameters" IS '参数';
COMMENT ON COLUMN "models"."data_type" IS '数据类型';
COMMENT ON COLUMN "models"."configuration" IS '配置';
CREATE UNIQUE INDEX models_uuid on "models" ("uuid");
CREATE UNIQUE INDEX models_name on "models" ("name", "workspace_name", "project_name");

CREATE TABLE "model_labels" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "model_id" integer NOT NULL,
    "label_id" integer NOT NULL,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "model_labels"."id" IS 'ID';
COMMENT ON COLUMN "model_labels"."model_id" IS '模型ID';
COMMENT ON COLUMN "model_labels"."label_id" IS '标签ID';
COMMENT ON COLUMN "model_labels"."created_at" IS '创建时间';
COMMENT ON COLUMN "model_labels"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX model_labels_uniq on "model_labels" ("model_id", "label_id");

CREATE TABLE "model_billings" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "log_id" integer NOT NULL DEFAULT 0,
    "username" varchar(255) NOT NULL DEFAULT '',
    "log_type" integer NOT NULL DEFAULT 0,
    "content" varchar(255) NOT NULL DEFAULT '',
    "token_name" varchar(255) NOT NULL DEFAULT '',
    "model_name" varchar(255) NOT NULL DEFAULT '',
    "quota" integer NOT NULL DEFAULT 0,
    "prompt_tokens" integer NOT NULL DEFAULT 0,
    "completion_tokens" integer NOT NULL DEFAULT 0,
    "total_tokens" integer NOT NULL DEFAULT 0,
    "amount" integer NOT NULL DEFAULT 0,
    "channel" integer NOT NULL DEFAULT 0,
    "request_id" varchar(512) NOT NULL DEFAULT '',
    "elapsed_time" integer NOT NULL DEFAULT 0,
    "is_stream" boolean NOT NULL DEFAULT TRUE,
    "system_prompt_reset" boolean NOT NULL DEFAULT FALSE,
    "log_created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "log_day" varchar(512) NOT NULL DEFAULT '',
    "log_month" varchar(512) NOT NULL DEFAULT '',
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "model_billings"."id" IS 'id';
COMMENT ON COLUMN "model_billings"."uuid" IS 'UUID';
COMMENT ON COLUMN "model_billings"."log_id" IS '计量log的ID';
COMMENT ON COLUMN "model_billings"."username" IS '用户名';
COMMENT ON COLUMN "model_billings"."log_type" IS '类型';
COMMENT ON COLUMN "model_billings"."content" IS '详情';
COMMENT ON COLUMN "model_billings"."token_name" IS '令牌名称';
COMMENT ON COLUMN "model_billings"."model_name" IS '模型名称';
COMMENT ON COLUMN "model_billings"."quota" IS '额度';
COMMENT ON COLUMN "model_billings"."prompt_tokens" IS '提示词消耗';
COMMENT ON COLUMN "model_billings"."completion_tokens" IS '补全消耗';
COMMENT ON COLUMN "model_billings"."total_tokens" IS 'token合计';
COMMENT ON COLUMN "model_billings"."amount" IS '费用合计';
COMMENT ON COLUMN "model_billings"."channel" IS '渠道';
COMMENT ON COLUMN "model_billings"."request_id" IS '请求ID';
COMMENT ON COLUMN "model_billings"."elapsed_time" IS '耗时';
COMMENT ON COLUMN "model_billings"."is_stream" IS '是否是stream';
COMMENT ON COLUMN "model_billings"."system_prompt_reset" IS '是否重置系统';
COMMENT ON COLUMN "model_billings"."log_created_at" IS 'log创建时间';
COMMENT ON COLUMN "model_billings"."log_day" IS 'log日期';
COMMENT ON COLUMN "model_billings"."log_month" IS 'log月份';
COMMENT ON COLUMN "model_billings"."created_at" IS '创建时间';
COMMENT ON COLUMN "model_billings"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX model_billings_uuid on "model_billings" ("uuid");
CREATE INDEX model_billings_log_day on "model_billings" ("log_day");
CREATE INDEX model_billings_log_month on "model_billings" ("log_month");