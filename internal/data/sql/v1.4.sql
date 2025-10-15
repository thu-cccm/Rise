DROP TABLE IF EXISTS "secrets";
DROP TABLE IF EXISTS "instance_secrets";
DROP TABLE IF EXISTS "resource_pools";
DROP TABLE IF EXISTS "cards";
DROP TABLE IF EXISTS "labels";
DROP TABLE IF EXISTS "quota_occupy_records";
DROP TABLE IF EXISTS "settings";
DROP TABLE IF EXISTS "billings";
DROP TABLE IF EXISTS "bill_records";

CREATE TABLE "resource_pools" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "gpu_allocation_mode" varchar(255) NOT NULL DEFAULT '',
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "resource_pools"."id" IS 'ID';
COMMENT ON COLUMN "resource_pools"."uuid" IS 'uuid';
COMMENT ON COLUMN "resource_pools"."name" IS '名称';
COMMENT ON COLUMN "resource_pools"."workspace_name" IS '工作空间名称';
COMMENT ON COLUMN "resource_pools"."gpu_allocation_mode" IS 'gpu分配模式';
COMMENT ON COLUMN "resource_pools"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "resource_pools"."created_at" IS '创建时间';
COMMENT ON COLUMN "resource_pools"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX resource_pools_uuid on "resource_pools" ("uuid");
CREATE UNIQUE INDEX resource_pools_workspace on "resource_pools" ("workspace_name", "gpu_allocation_mode");

CREATE TABLE "cards" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "gpu_id" varchar(255) NOT NULL DEFAULT '',
    "alias" varchar(255) NOT NULL DEFAULT '',
    "manufacturer" varchar(255) NOT NULL DEFAULT '',
    "model" varchar(255) NOT NULL DEFAULT '',
    "memory" integer NOT NULL DEFAULT 0,
    "node_name" varchar(255) NOT NULL DEFAULT '',
    "node_ip" varchar(255) NOT NULL DEFAULT '',
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "resource_pool_id" integer NOT NULL DEFAULT 0,
    "gpu_allocation_mode" varchar(255) NOT NULL DEFAULT '',
    "template_name" varchar(255) NOT NULL DEFAULT '',
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "cards"."id" IS 'ID';
COMMENT ON COLUMN "cards"."uuid" IS 'uuid';
COMMENT ON COLUMN "cards"."gpu_id" IS 'gpu id';
COMMENT ON COLUMN "cards"."alias" IS '别名';
COMMENT ON COLUMN "cards"."manufacturer" IS '厂商';
COMMENT ON COLUMN "cards"."model" IS '型号';
COMMENT ON COLUMN "cards"."memory" IS '显存';
COMMENT ON COLUMN "cards"."node_name" IS '节点名称';
COMMENT ON COLUMN "cards"."node_ip" IS '节点ip';
COMMENT ON COLUMN "cards"."workspace_name" IS '工作空间名称';
COMMENT ON COLUMN "cards"."resource_pool_id" IS '资源池id';
COMMENT ON COLUMN "cards"."gpu_allocation_mode" IS 'gpu分配模式';
COMMENT ON COLUMN "cards"."template_name" IS '超配比模板名称';
COMMENT ON COLUMN "cards"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "cards"."created_at" IS '创建时间';
COMMENT ON COLUMN "cards"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX cards_uuid on "cards" ("uuid");
CREATE UNIQUE INDEX cards_alias on "cards" ("alias");

CREATE TABLE "labels" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "category" varchar(255) NOT NULL DEFAULT '',
    "is_enabled" boolean NOT NULL DEFAULT TRUE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "labels"."id" IS 'ID';
COMMENT ON COLUMN "labels"."uuid" IS 'uuid';
COMMENT ON COLUMN "labels"."name" IS '标签名称';
COMMENT ON COLUMN "labels"."category" IS '标签分类';
COMMENT ON COLUMN "labels"."is_enabled" IS '是否启用';
COMMENT ON COLUMN "labels"."created_at" IS '创建时间';
COMMENT ON COLUMN "labels"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX labels_name on "labels" ("uuid");

CREATE TABLE "image_labels" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "image_id" integer NOT NULL,
    "label_id" integer NOT NULL,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "image_labels"."id" IS 'ID';
COMMENT ON COLUMN "image_labels"."image_id" IS '镜像ID';
COMMENT ON COLUMN "image_labels"."label_id" IS '标签ID';
COMMENT ON COLUMN "image_labels"."created_at" IS '创建时间';
COMMENT ON COLUMN "image_labels"."updated_at" IS '更新时间';


CREATE TABLE "secrets" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "name" varchar(255) NOT NULL DEFAULT '',
    "description" varchar(255) NOT NULL DEFAULT '',
    "scope" varchar(255) NOT NULL DEFAULT '',
    "type" varchar(255) NOT NULL DEFAULT '',
    "data" text NOT NULL DEFAULT '',
    "creator" varchar(255) NOT NULL DEFAULT '',
    "workspace_name" varchar(255) NOT NULL DEFAULT '',
    "namespace" varchar(255) NOT NULL DEFAULT '',
    "is_enabled" boolean NOT NULL DEFAULT TRUE,
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "secrets"."id" IS 'ID';
COMMENT ON COLUMN "secrets"."uuid" IS 'uuid';
COMMENT ON COLUMN "secrets"."name" IS '名称';
COMMENT ON COLUMN "secrets"."description" IS '描述';
COMMENT ON COLUMN "secrets"."scope" IS '作用域';
COMMENT ON COLUMN "secrets"."type" IS '类型';
COMMENT ON COLUMN "secrets"."data" IS 'ID';
COMMENT ON COLUMN "secrets"."creator" IS '创建者';
COMMENT ON COLUMN "secrets"."workspace_name" IS '工作空间';
COMMENT ON COLUMN "secrets"."namespace" IS 'namespace';
COMMENT ON COLUMN "secrets"."is_enabled" IS '是否启用';
COMMENT ON COLUMN "secrets"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "secrets"."created_at" IS '创建时间';
COMMENT ON COLUMN "secrets"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX secrets_name on "secrets" ("uuid");

CREATE TABLE "instance_secrets" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "instance_id" integer NOT NULL DEFAULT 0,
    "secret_id" integer NOT NULL DEFAULT 0,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
     "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);
COMMENT ON COLUMN "instance_secrets"."id" IS 'ID';
COMMENT ON COLUMN "instance_secrets"."instance_id" IS 'instance id';
COMMENT ON COLUMN "instance_secrets"."secret_id" IS 'secret id';
COMMENT ON COLUMN "instance_secrets"."created_at" IS '创建时间';
COMMENT ON COLUMN "instance_secrets"."updated_at" IS '更新时间';

CREATE TABLE "quota_occupy_records" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "object_type" varchar(255) NOT NULL DEFAULT '',
    "object_uuid" varchar(255) NOT NULL DEFAULT '',
    "basis" text NOT NULL DEFAULT '',
    "quota_id" integer NOT NULL DEFAULT 0,
    "project_name" varchar(255) NOT NULL DEFAULT '',
    "status" varchar(255) NOT NULL DEFAULT '',
    "reasons" text NOT NULL DEFAULT '',
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "quota_occupy_records"."id" IS 'ID';
COMMENT ON COLUMN "quota_occupy_records"."uuid" IS 'uuid';
COMMENT ON COLUMN "quota_occupy_records"."object_type" IS '对象类型';
COMMENT ON COLUMN "quota_occupy_records"."object_uuid" IS '对象uuid';
COMMENT ON COLUMN "quota_occupy_records"."basis" IS '扣除依据';
COMMENT ON COLUMN "quota_occupy_records"."project_name" IS '项目名称';
COMMENT ON COLUMN "quota_occupy_records"."quota_id" IS '配额id';
COMMENT ON COLUMN "quota_occupy_records"."status" IS '状态';
COMMENT ON COLUMN "quota_occupy_records"."reasons" IS '原因';
COMMENT ON COLUMN "quota_occupy_records"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "quota_occupy_records"."created_at" IS '创建时间';
COMMENT ON COLUMN "quota_occupy_records"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX quota_occupy_records_uuid on "quota_occupy_records" ("uuid");
CREATE UNIQUE INDEX quota_occupy_records_object on "quota_occupy_records" ("object_type", "object_uuid");

CREATE TABLE "settings" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    "uuid" varchar(255) NOT NULL DEFAULT '',
    "owner_type" varchar(255) NOT NULL DEFAULT '',
    "owner_name" varchar(255) NOT NULL DEFAULT '',
    "key" varchar(255) NOT NULL DEFAULT '',
    "value" varchar(255) NOT NULL DEFAULT '',
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "settings"."id" IS 'ID';
COMMENT ON COLUMN "settings"."uuid" IS 'uuid';
COMMENT ON COLUMN "settings"."owner_type" IS '所属对象类型';
COMMENT ON COLUMN "settings"."owner_name" IS '所属对象名称';
COMMENT ON COLUMN "settings"."key" IS '键';
COMMENT ON COLUMN "settings"."value" IS '值';
COMMENT ON COLUMN "settings"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "settings"."created_at" IS '创建时间';
COMMENT ON COLUMN "settings"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX settings_uuid on "settings" ("uuid");
CREATE UNIQUE INDEX settings_key on "settings" ("owner_type", "owner_name", "key");

CREATE TABLE "billings" (
  "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  "uuid" varchar(255) NOT NULL,
  "level" varchar(255) NOT NULL,
  "resource" varchar(255) NOT NULL,
  "name" varchar(255) NOT NULL DEFAULT '',
  "workspace_name" varchar(255) NOT NULL DEFAULT '',
  "description" varchar(255) NOT NULL DEFAULT '',
  "data" text NOT NULL DEFAULT '',
  "cost" bigint NOT NULL DEFAULT 0,
  "period" bigint NOT NULL,
  "is_deleted" boolean NOT NULL DEFAULT false,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON COLUMN "billings"."id" IS 'ID';
COMMENT ON COLUMN "billings"."uuid" IS 'uuid';
COMMENT ON COLUMN "billings"."level" IS '层级';
COMMENT ON COLUMN "billings"."resource" IS '资源类型';
COMMENT ON COLUMN "billings"."name" IS '名称';
COMMENT ON COLUMN "billings"."workspace_name" IS '工作空间';
COMMENT ON COLUMN "billings"."description" IS '描述';
COMMENT ON COLUMN "billings"."data" IS '详细信息';
COMMENT ON COLUMN "billings"."cost" IS '计费价格';
COMMENT ON COLUMN "billings"."period" IS '计费周期';
COMMENT ON COLUMN "billings"."is_deleted" IS '是否删除';
COMMENT ON COLUMN "billings"."created_at" IS '创建时间';
COMMENT ON COLUMN "billings"."updated_at" IS '更新时间';
CREATE UNIQUE INDEX "billings_uuid_key" ON "billings" ("uuid");

CREATE TABLE "bill_records" (
  "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  "uuid" varchar(255) NOT NULL,
  "object_type" varchar(255) NOT NULL,
  "object_name" varchar(255) NOT NULL DEFAULT '',
  "object_task_name" varchar(255) NOT NULL DEFAULT '',
  "object_uuid" varchar(255) NOT NULL,
  "cpu_amount" bigint NOT NULL DEFAULT 0,
  "allocated_cpu" bigint NOT NULL DEFAULT 0,
  "memory_amount" bigint NOT NULL DEFAULT 0,
  "allocated_memory" bigint NOT NULL DEFAULT 0,
  "gpu_amount" bigint NOT NULL DEFAULT 0,
  "allocated_gpu_card_manufacturer" varchar(255) NOT NULL DEFAULT '',
  "allocated_gpu_card_type" varchar(255) NOT NULL DEFAULT '',
  "allocated_gpu_cores" bigint NOT NULL DEFAULT 0,
  "allocated_gpu_memory" bigint NOT NULL DEFAULT 0,
  "allocated_gpu_count" bigint NOT NULL DEFAULT 0,
  "total_amount" bigint NOT NULL DEFAULT 0,
  "workspace_name" varchar(255) NOT NULL,
  "namespace" varchar(255) NOT NULL,
  "creator" varchar(255) NOT NULL,
  "statis_date" varchar(255) NOT NULL,
  "statis_month" varchar(255) NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "flavor_id" bigint NOT NULL
);

COMMENT ON COLUMN "bill_records"."id" IS 'ID';
COMMENT ON COLUMN "bill_records"."uuid" IS 'uuid';
COMMENT ON COLUMN "bill_records"."object_type" IS '对象类型';
COMMENT ON COLUMN "bill_records"."object_name" IS '对象名称';
COMMENT ON COLUMN "bill_records"."object_task_name" IS '对象任务名称';
COMMENT ON COLUMN "bill_records"."object_uuid" IS '对象uuid';
COMMENT ON COLUMN "bill_records"."cpu_amount" IS 'cpu成本';
COMMENT ON COLUMN "bill_records"."allocated_cpu" IS '已分配cpu数量';
COMMENT ON COLUMN "bill_records"."memory_amount" IS '内存成本';
COMMENT ON COLUMN "bill_records"."allocated_memory" IS '已分配内存数量';
COMMENT ON COLUMN "bill_records"."gpu_amount" IS 'gpu成本';
COMMENT ON COLUMN "bill_records"."allocated_gpu_card_manufacturer" IS '已分配gpu厂商';
COMMENT ON COLUMN "bill_records"."allocated_gpu_card_type" IS '已分配gpu型号';
COMMENT ON COLUMN "bill_records"."allocated_gpu_cores" IS '已分配gpu核数';
COMMENT ON COLUMN "bill_records"."allocated_gpu_memory" IS '已分配gpu内存';
COMMENT ON COLUMN "bill_records"."allocated_gpu_count" IS '已分配gpu数量';
COMMENT ON COLUMN "bill_records"."total_amount" IS '总成本';
COMMENT ON COLUMN "bill_records"."workspace_name" IS '工作空间';
COMMENT ON COLUMN "bill_records"."namespace" IS 'namespace';
COMMENT ON COLUMN "bill_records"."creator" IS '创建者';
COMMENT ON COLUMN "bill_records"."statis_date" IS '统计日期';
COMMENT ON COLUMN "bill_records"."statis_month" IS '统计月份';
COMMENT ON COLUMN "bill_records"."created_at" IS '创建时间';
COMMENT ON COLUMN "bill_records"."updated_at" IS '更新时间';
COMMENT ON COLUMN "bill_records"."flavor_id" IS '规格id';
CREATE UNIQUE INDEX "bill_records_uuid_key" ON "bill_records" ("uuid");
