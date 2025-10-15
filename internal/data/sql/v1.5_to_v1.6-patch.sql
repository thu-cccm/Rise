-- 新增版本记录表
CREATE TABLE IF NOT EXISTS "versions" (
    "id" integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    "version_number" varchar(255) NOT NULL DEFAULT '',
	"script_type" varchar(255) NOT NULL DEFAULT '',
    "is_executed" boolean NOT NULL DEFAULT TRUE,
    "is_deleted" boolean NOT NULL DEFAULT FALSE,
    "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- sql控制只执行一次 
DO $$
BEGIN
    -- 检查是否已经执行过这个版本的SQL脚本
    IF (SELECT COUNT(*) FROM versions WHERE script_type = 'sql' AND is_executed = true) < 1 THEN

ALTER TABLE "models" ADD COLUMN "envs" text NOT NULL DEFAULT '';
ALTER TABLE "models" ADD COLUMN "infer_engine_and_args_list" text NOT NULL DEFAULT '';
ALTER TABLE "models" ADD COLUMN "port" integer NOT NULL DEFAULT 8000;
ALTER TABLE "models" ADD COLUMN "deployed_change_enabled" boolean NOT NULL DEFAULT true;
ALTER TABLE "models" ADD COLUMN "parameters" bigint NOT NULL DEFAULT 0;
ALTER TABLE "models" ADD COLUMN "data_type" varchar(32) NOT NULL DEFAULT '';
ALTER TABLE "models" ADD COLUMN "configuration" text NOT NULL DEFAULT '';

-- 存储相关
ALTER TABLE "storage_engines" ADD COLUMN "remote_server" varchar(255) NOT NULL DEFAULT '';
ALTER TABLE "storage_engines" ADD COLUMN "storage_class_name" varchar(255) NOT NULL DEFAULT '';
COMMENT ON COLUMN "storage_engines"."remote_server" IS '远程存储服务';
COMMENT ON COLUMN "storage_engines"."storage_class_name" IS 'storageClass名称';

-- 数据迁移：从storage_engines.configuration中提取server值到remote_server字段
-- nfs类型
UPDATE storage_engines 
SET remote_server = (
    CASE 
				WHEN configuration::json->'NfsConfiguration' IS NOT NULL THEN 
            configuration::json->'NfsConfiguration'->>'server'
        ELSE ''
    END
)
WHERE storage_type = 'nfs' 
	AND configuration IS NOT NULL 
  AND configuration != '' 
  AND configuration::json IS NOT NULL; 
	
-- juicefs类型
UPDATE storage_engines 
SET remote_server = (
    CASE 
				WHEN configuration::json->'JuicefsConfiguration' IS NOT NULL THEN 
            configuration::json->'JuicefsConfiguration'->>'metaURL'
        ELSE ''
    END
)
WHERE storage_type = 'juicefs' 
	AND configuration IS NOT NULL 
  AND configuration != '' 
  AND configuration::json IS NOT NULL; 



-- 数据迁移：从storage_engines.configuration中提取StorageClassName值到storage_class_name字段
UPDATE storage_engines 
SET storage_class_name = COALESCE(configuration::json->>'StorageClassName', '')
WHERE configuration IS NOT NULL AND configuration != '';


ALTER TABLE "data_storages" ADD COLUMN "storage_class_name" varchar(255) NOT NULL DEFAULT '';
ALTER TABLE "data_storages" ADD COLUMN "access_modes" varchar(255) NOT NULL DEFAULT '';
ALTER TABLE "data_storages" ADD COLUMN "read_only" bool DEFAULT false NOT NULL;
ALTER TABLE "data_storages" ADD COLUMN "remote_path" varchar(255) NOT NULL DEFAULT '';
ALTER TABLE "data_storages" ADD COLUMN "size" varchar(255) NOT NULL DEFAULT '';
ALTER TABLE "data_storages" ADD COLUMN "match_labels" text NOT NULL DEFAULT '';

COMMENT ON COLUMN "data_storages"."storage_class_name" IS '存储类名称';
COMMENT ON COLUMN "data_storages"."access_modes" IS '访问模式';
COMMENT ON COLUMN "data_storages"."read_only" IS '是否只读';
COMMENT ON COLUMN "data_storages"."remote_path" IS '远程存储路径';
COMMENT ON COLUMN "data_storages"."size" IS '容量';
COMMENT ON COLUMN "data_storages"."match_labels" IS '节点选择器';

-- 数据迁移：从storage_engines.configuration同步到data_storages对应字段

UPDATE data_storages 
SET 
    storage_class_name = (
        SELECT configuration::json->>'StorageClassName' 
        FROM storage_engines 
        WHERE storage_engines.id = data_storages.storage_engine_id
    ),
    access_modes = (
        SELECT configuration::json->'AccessModes' 
        FROM storage_engines 
        WHERE storage_engines.id = data_storages.storage_engine_id
    ),
    read_only = (
        SELECT COALESCE((configuration::json->>'ReadOnly')::boolean, false)
        FROM storage_engines 
        WHERE storage_engines.id = data_storages.storage_engine_id
    ),
    size = (
        SELECT COALESCE(configuration::json->>'Size', '1Ti')
        FROM storage_engines 
        WHERE storage_engines.id = data_storages.storage_engine_id
    )
WHERE storage_engine_id IS NOT NULL;


-- nfs类型修改remote_path数据
UPDATE data_storages 
SET 
    remote_path = (
        SELECT 
            CASE 
                WHEN configuration::json->'NfsConfiguration' IS NOT NULL THEN 
                    configuration::json->'NfsConfiguration'->>'path'
                ELSE ''
            END
        FROM storage_engines 
        WHERE storage_engines.id = data_storages.storage_engine_id
    )
WHERE storage_type = 'nfs' and storage_engine_id IS NOT NULL;

-- local类型修改match_labels数据
UPDATE data_storages 
SET 
    match_labels = (
        SELECT 
            CASE 
                WHEN configuration::json->'LocalConfiguration' IS NOT NULL THEN 
                    configuration::json->'LocalConfiguration'->>'matchLabels'
                ELSE ''
            END
        FROM storage_engines 
        WHERE storage_engines.id = data_storages.storage_engine_id
    )
WHERE storage_type = 'local' and storage_engine_id IS NOT NULL;


-- --------------------------------修改单位相关的sql start--------------------------------
-- 修改data_storages.size的 带单位的Gi 为 不带单位的Mi
UPDATE data_storages 
SET size = CAST(CAST(REPLACE(size, 'Gi', '') AS INTEGER) * 1024 AS VARCHAR)
WHERE size LIKE '%Gi';

-- 修改flavors.disk的 不带单位的Gi 为 不带单位的Mi
UPDATE flavors 
SET disk = disk * 1024 
WHERE disk > 0;

-- 修改flavors.gpu_flavor_info的MemoryPerVGpu的单位 不带单位Gi 为 不带单位Mi
UPDATE flavors 
SET gpu_flavor_info = jsonb_set(
    gpu_flavor_info::jsonb, 
    '{MemoryPerVGpu}', 
    to_jsonb((gpu_flavor_info::json->>'MemoryPerVGpu')::int * 1024)
)::text
WHERE gpu_flavor_info IS NOT NULL 
    AND gpu_flavor_info != 'null' 
    AND gpu_flavor_info != '{}'
    AND gpu_flavor_info::json->>'MemoryPerVGpu' IS NOT NULL;

-- --------------------------------修改单位相关的sql end--------------------------------

-- 记录到版本记录里
        INSERT INTO versions (version_number, script_type, is_executed) VALUES ('v1.6.0', 'sql', true);

    END IF;
END $$;