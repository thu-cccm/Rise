DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 
        FROM information_schema.columns 
        WHERE table_name = 'data_storages' 
        AND column_name = 'subpath'
        AND table_schema = 'public'
    ) THEN
        ALTER TABLE public.data_storages 
        ADD COLUMN subpath varchar(255) DEFAULT '' NOT NULL;
    END IF;
END $$;

COMMENT ON COLUMN public.data_storages.subpath IS '子路径挂载';

INSERT INTO public.labels
("uuid", "name", category, is_enabled, created_at, updated_at)
VALUES('3d3f1d0e-e8fa-3ff3-922b-52530f6ec106', 'vscode', 'developmentTool', true, '2025-07-18 12:00:41.307', '2025-07-18 12:00:41.307');
INSERT INTO public.labels
("uuid", "name", category, is_enabled, created_at, updated_at)
VALUES('c813cb76-1066-371b-b7d0-2cdbac919e49', 'jupyter', 'developmentTool', true, '2025-07-18 12:01:02.836', '2025-07-18 12:01:02.836');
INSERT INTO public.labels
("uuid", "name", category, is_enabled, created_at, updated_at)
VALUES('c418c242-6c69-3ff3-8bac-378b7645e17c', 'ssh', 'developmentTool', true, '2025-07-18 12:01:17.738', '2025-07-18 12:01:17.738');