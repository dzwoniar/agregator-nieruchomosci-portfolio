SELECT pg_advisory_xact_lock(8254613502);

CREATE TABLE canonical_properties (
    id text PRIMARY KEY,
    created_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE catalog_properties RENAME TO listings;
ALTER TABLE listings
    ADD COLUMN canonical_id text REFERENCES canonical_properties(id),
    ADD COLUMN identity_key text[],
    ADD COLUMN match_reason text;

UPDATE listings
SET identity_key = ARRAY['Warszawa', source_record->>'street_code',
    source_record->>'building_id', source_record->>'unit_id']
WHERE COALESCE(source_record->>'street_code', '') <> ''
  AND COALESCE(source_record->>'building_id', '') <> ''
  AND COALESCE(source_record->>'unit_id', '') <> '';

-- Import v1 stored publications independently. Group only unambiguous legacy
-- keys and keep the original baseline ID as the first card's URL.
CREATE TEMP TABLE property_backfill ON COMMIT DROP AS
WITH keyed AS (
    SELECT property_id, identity_key,
        min(property_id COLLATE "C") OVER same_unit AS first_id,
        min(rooms) OVER same_unit = max(rooms) OVER same_unit
            AND max(area_cm2) OVER same_unit - min(area_cm2) OVER same_unit <= 10000
            AS compatible,
        count(*) OVER same_unit AS matches
    FROM listings
    WHERE price_grosz IS NOT NULL
    WINDOW same_unit AS (PARTITION BY identity_key)
)
SELECT property_id,
    replace(CASE WHEN identity_key IS NOT NULL AND compatible THEN first_id ELSE property_id END, '/', ':') AS canonical_id,
    CASE WHEN identity_key IS NULL THEN 'missing_identity'
         WHEN NOT compatible THEN 'conflicting_attributes'
         WHEN matches > 1 THEN 'verified_identity'
         ELSE 'distinct' END AS match_reason
FROM keyed;

INSERT INTO canonical_properties (id)
SELECT DISTINCT canonical_id FROM property_backfill;

UPDATE listings
SET canonical_id = backfill.canonical_id, match_reason = backfill.match_reason
FROM property_backfill AS backfill
WHERE listings.property_id = backfill.property_id;

ALTER TABLE listings ADD CHECK (NOT active OR canonical_id IS NOT NULL);
ALTER TABLE listings ADD CHECK (canonical_id IS NULL OR
    (district IS NOT NULL AND price_grosz IS NOT NULL AND area_cm2 IS NOT NULL AND rooms IS NOT NULL));
CREATE INDEX listings_by_card ON listings (canonical_id);
CREATE INDEX listings_by_identity ON listings (identity_key) WHERE identity_key IS NOT NULL;

CREATE TABLE listing_prices (
    listing_id text NOT NULL REFERENCES listings(property_id),
    revision bigint NOT NULL,
    price_grosz bigint NOT NULL CHECK (price_grosz > 0),
    previous_price_grosz bigint CHECK (previous_price_grosz > 0),
    recorded_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (listing_id, revision)
);

INSERT INTO listing_prices (listing_id, revision, price_grosz)
SELECT property_id, revision, price_grosz FROM listings WHERE price_grosz IS NOT NULL;
