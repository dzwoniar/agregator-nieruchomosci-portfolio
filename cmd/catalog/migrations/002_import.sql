ALTER TABLE catalog_properties
    ALTER COLUMN district DROP NOT NULL,
    ALTER COLUMN price_grosz DROP NOT NULL,
    ALTER COLUMN area_cm2 DROP NOT NULL,
    ALTER COLUMN rooms DROP NOT NULL,
    ADD COLUMN source_id text NOT NULL DEFAULT 'agency-a',
    ADD COLUMN external_id text,
    ADD COLUMN revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0),
    ADD COLUMN active boolean NOT NULL DEFAULT true,
    ADD COLUMN source_record jsonb,
    ADD CHECK (NOT active OR (district IS NOT NULL AND price_grosz IS NOT NULL
        AND area_cm2 IS NOT NULL AND rooms IS NOT NULL));

UPDATE catalog_properties
SET external_id = property_id,
    source_record = jsonb_build_object('op', 'upsert', 'external_id', property_id,
        'revision', revision, 'district', district, 'price_grosz', price_grosz,
        'area_cm2', area_cm2, 'rooms', rooms,
        'street_code', 'DEMO', 'building_id', '10', 'unit_id', '7');

ALTER TABLE catalog_properties
    ALTER COLUMN source_id DROP DEFAULT,
    ALTER COLUMN external_id SET NOT NULL,
    ALTER COLUMN source_record SET NOT NULL,
    ADD UNIQUE (source_id, external_id);

CREATE TABLE import_batches (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    source_id text NOT NULL,
    batch_id text NOT NULL,
    content_hash bytea NOT NULL,
    items jsonb NOT NULL CHECK (jsonb_typeof(items) = 'array'),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed')),
    attempts int NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 4),
    created_at timestamptz NOT NULL DEFAULT now(),
    lease_until timestamptz,
    finished_at timestamptz,
    error_code text,
    UNIQUE (source_id, batch_id),
    CHECK ((status = 'processing') = (lease_until IS NOT NULL))
);

CREATE INDEX import_unfinished ON import_batches (id) WHERE status IN ('pending', 'processing');
