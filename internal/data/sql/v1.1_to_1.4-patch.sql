ALTER TABLE "quotas" DROP COLUMN "workspace_name";
ALTER TABLE "quotas" DROP COLUMN "creator";
ALTER TABLE "quotas" DROP COLUMN "remaining_vcpus";
ALTER TABLE "quotas" DROP COLUMN "remaining_ram";
ALTER TABLE "quotas" ADD COLUMN "owner_type" varchar(255) NOT NULL DEFAULT '';
ALTER TABLE "quotas" ADD COLUMN "owner_name" varchar(255) NOT NULL DEFAULT '';
ALTER TABLE "quotas" ADD COLUMN "parent_id" integer NOT NULL DEFAULT 0;
ALTER TABLE "quotas" ADD COLUMN "used_vcpus" integer NOT NULL DEFAULT 0;
ALTER TABLE "quotas" ADD COLUMN "used_ram" integer NOT NULL DEFAULT 0;
CREATE UNIQUE INDEX quotas_owner_name_owner_type on "quotas" ("owner_name", "owner_type");

ALTER TABLE "volcano_configmaps" ADD COLUMN "version" varchar(255) NOT NULL DEFAULT '';
ALTER TABLE "volcano_configmaps" ADD COLUMN "template_id" integer NOT NULL DEFAULT 0;
ALTER TABLE "volcano_configmaps" ADD COLUMN "is_enabled" boolean NOT NULL DEFAULT FALSE;
ALTER TABLE "volcano_configmaps" ADD COLUMN "is_deleted" boolean NOT NULL DEFAULT FALSE;
COMMENT ON COLUMN "volcano_configmaps"."version" IS '版本';
COMMENT ON COLUMN "volcano_configmaps"."template_id" IS '模板ID';
COMMENT ON COLUMN "volcano_configmaps"."is_enabled" IS '是否启用';
COMMENT ON COLUMN "volcano_configmaps"."is_deleted" IS '是否删除';

INSERT INTO "volcano_configmaps" (uuid, name, namespace, config_key, actions, tiers, version)
VALUES
    ('cd304775-733a-463b-9df5-e3abad28a7a7', 'camp-scheduler-configmap', 'rise-vast-system', 'volcano-scheduler.conf', 'enqueue, allocate, preempt, reclaim, backfill', '[{"plugins": [{"name": "priority"}, {"name": "gang", "enablePreemptable": false}, {"name": "conformance"}]}, {"plugins": [{"name": "overcommit"}, {"name": "drf", "enablePreemptable": false}, {"name": "deviceshare"}, {"name": "predicates"}, {"name": "proportion"}, {"name": "nodeorder"}, {"name": "binpack", "arguments": {"binpack.weight": 10, "binpack.cpu": 1, "binpack.memory": 1, "binpack.resources": "nvidia.com/gpu", "binpack.resources.nvidia.com/gpu": 10}}]}]', '1.7'),
    ('c62d9de5-1ba7-409d-8baa-4944d8e88b1a', 'camp-scheduler-configmap', 'rise-vast-system', 'volcano-scheduler.conf', 'enqueue, allocate, preempt, reclaim, backfill', '[{"plugins": [{"name": "priority"}, {"name": "gang", "enablePreemptable": false}, {"name": "conformance"}]}, {"plugins": [{"name": "overcommit"}, {"name": "drf", "enablePreemptable": false}, {"name": "deviceshare"}, {"name": "predicates"}, {"name": "proportion"}, {"name": "nodeorder"}, {"name": "binpack", "arguments": {"binpack.weight": 10, "binpack.cpu": 1, "binpack.memory": 1, "binpack.resources": "nvidia.com/gpu", "binpack.resources.nvidia.com/gpu": 10}}]}]', '1.8'),
    ('ec27bee0-8e5c-4612-878a-81369942a23a', 'camp-scheduler-configmap', 'rise-vast-system', 'volcano-scheduler.conf', 'enqueue, allocate, preempt, reclaim, backfill', '[{"plugins": [{"name": "priority"}, {"name": "gang", "enablePreemptable": false}, {"name": "conformance"}]}, {"plugins": [{"name": "overcommit"}, {"name": "drf", "enablePreemptable": false}, {"name": "deviceshare"}, {"name": "predicates"}, {"name": "proportion"}, {"name": "nodeorder"}, {"name": "binpack", "arguments": {"binpack.weight": 10, "binpack.cpu": 1, "binpack.memory": 1, "binpack.resources": "nvidia.com/gpu", "binpack.resources.nvidia.com/gpu": 10}}]}]', '1.9'),
    ('1dc54a99-51d2-402a-ad78-ce0f95b3d532', 'camp-scheduler-configmap', 'rise-vast-system', 'volcano-scheduler.conf', 'enqueue, allocate, preempt, reclaim, backfill', '[{"plugins": [{"name": "priority"}, {"name": "gang", "enablePreemptable": false}, {"name": "conformance"}]}, {"plugins": [{"name": "overcommit"}, {"name": "drf", "enablePreemptable": false}, {"name": "deviceshare"}, {"name": "predicates"}, {"name": "capacity"}, {"name": "nodeorder"}, {"name": "binpack", "arguments": {"binpack.weight": 10, "binpack.cpu": 1, "binpack.memory": 1, "binpack.resources": "nvidia.com/gpu", "binpack.resources.nvidia.com/gpu": 10}}]}]', '1.10'),
    ('9020349b-475d-4afa-b852-09156179581a', 'camp-scheduler-configmap', 'rise-vast-system', 'volcano-scheduler.conf', 'enqueue, allocate, preempt, reclaim, backfill', '[{"plugins": [{"name": "priority"}, {"name": "gang", "enablePreemptable": false}, {"name": "conformance"}]}, {"plugins": [{"name": "overcommit"}, {"name": "drf", "enablePreemptable": false}, {"name": "deviceshare"}, {"name": "predicates"}, {"name": "proportion"}, {"name": "nodeorder"}, {"name": "binpack", "arguments": {"binpack.weight": 10, "binpack.cpu": 1, "binpack.memory": 1, "binpack.resources": "nvidia.com/gpu", "binpack.resources.nvidia.com/gpu": 10}}]}]', '1.11');

ALTER TABLE "flavors" ADD COLUMN "card_manufacturer" varchar(255) NOT NULL DEFAULT '';
ALTER TABLE "flavors" ADD COLUMN "card_type" varchar(255) NOT NULL DEFAULT '';
COMMENT ON COLUMN "flavors"."card_manufacturer" IS '显卡厂商';
COMMENT ON COLUMN "flavors"."card_type" IS '显卡类型';

ALTER TABLE "repositories" DROP COLUMN "username";
ALTER TABLE "repositories" DROP COLUMN "password";
ALTER TABLE "repositories" ADD COLUMN "secret_id" integer NOT NULL DEFAULT 0;
COMMENT ON COLUMN "repositories"."secret_id" IS '秘钥ID';
