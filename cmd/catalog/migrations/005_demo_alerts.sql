SELECT pg_advisory_xact_lock(8254613502);
DROP VIEW active_property_cards;

-- Scope zero keeps the existing local CLI catalog separate from all browser sessions.
INSERT INTO demo_sessions (id, token_hash) OVERRIDING SYSTEM VALUE
VALUES (0, decode(repeat('00', 32), 'hex'));
ALTER TABLE demo_sessions ADD COLUMN next_step smallint NOT NULL DEFAULT 0 CHECK (next_step >= 0);

ALTER TABLE listings DROP CONSTRAINT listings_canonical_id_fkey;
ALTER TABLE listing_prices DROP CONSTRAINT listing_prices_listing_id_fkey;

ALTER TABLE canonical_properties ADD COLUMN session_id bigint NOT NULL DEFAULT 0
    REFERENCES demo_sessions(id) ON DELETE CASCADE;
ALTER TABLE canonical_properties DROP CONSTRAINT canonical_properties_pkey,
    ADD PRIMARY KEY (session_id, id);

ALTER TABLE listings ADD COLUMN session_id bigint NOT NULL DEFAULT 0
    REFERENCES demo_sessions(id) ON DELETE CASCADE;
ALTER TABLE listings DROP CONSTRAINT catalog_properties_pkey,
    DROP CONSTRAINT catalog_properties_source_id_external_id_key,
    ADD PRIMARY KEY (session_id, property_id),
    ADD UNIQUE (session_id, source_id, external_id),
    ADD FOREIGN KEY (session_id, canonical_id) REFERENCES canonical_properties(session_id, id)
        ON DELETE CASCADE;
DROP INDEX listings_by_card;
DROP INDEX listings_by_identity;
CREATE INDEX listings_by_card ON listings (session_id, canonical_id);
CREATE INDEX listings_by_identity ON listings (session_id, identity_key) WHERE identity_key IS NOT NULL;

ALTER TABLE listing_prices ADD COLUMN session_id bigint NOT NULL DEFAULT 0;
ALTER TABLE listing_prices DROP CONSTRAINT listing_prices_pkey,
    ADD PRIMARY KEY (session_id, listing_id, revision),
    ADD FOREIGN KEY (session_id, listing_id) REFERENCES listings(session_id, property_id) ON DELETE CASCADE;

ALTER TABLE import_batches ADD COLUMN session_id bigint NOT NULL DEFAULT 0
    REFERENCES demo_sessions(id) ON DELETE CASCADE,
    ADD COLUMN demo_step smallint CHECK (demo_step >= 0),
    ADD COLUMN lease_token uuid;
UPDATE import_batches SET lease_token = gen_random_uuid() WHERE status = 'processing';
ALTER TABLE import_batches DROP CONSTRAINT import_batches_source_id_batch_id_key,
    ADD UNIQUE (session_id, source_id, batch_id),
    ADD UNIQUE (session_id, demo_step),
    ADD CHECK ((status = 'processing') = (lease_token IS NOT NULL));

CREATE TABLE notifications (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    session_id bigint NOT NULL REFERENCES demo_sessions(id) ON DELETE CASCADE,
    property_id text NOT NULL,
    search_names text[] NOT NULL CHECK (cardinality(search_names) > 0),
    price_grosz bigint NOT NULL CHECK (price_grosz > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    read_at timestamptz,
    UNIQUE (session_id, property_id),
    FOREIGN KEY (session_id, property_id) REFERENCES canonical_properties(session_id, id) ON DELETE CASCADE
);
CREATE INDEX notifications_by_session ON notifications (session_id, id DESC);

CREATE VIEW active_property_cards AS
SELECT DISTINCT ON (l.session_id, l.canonical_id) l.session_id, l.canonical_id,
    c.created_at first_seen_at, l.district, l.price_grosz, l.area_cm2, l.rooms,
    count(*) OVER (PARTITION BY l.session_id, l.canonical_id) AS sources
FROM listings AS l
JOIN canonical_properties AS c ON c.session_id = l.session_id AND c.id = l.canonical_id
WHERE l.active
ORDER BY l.session_id, l.canonical_id, l.price_grosz, l.source_id, l.external_id;

CREATE FUNCTION seed_demo_catalog(target_session bigint) RETURNS void LANGUAGE sql AS $$
    WITH card AS (
        INSERT INTO canonical_properties (session_id, id) VALUES (target_session, 'A-101') RETURNING id
    ), listing AS (
        INSERT INTO listings (session_id, property_id, source_id, external_id, canonical_id,
            district, price_grosz, area_cm2, rooms, source_record, identity_key, match_reason)
        SELECT target_session, 'A-101', 'agency-a', 'A-101', id, 'Wola', 69000000, 500000, 2,
            '{"op":"upsert","external_id":"A-101","revision":1,"district":"Wola","price_grosz":69000000,
              "area_cm2":500000,"rooms":2,"street_code":"DEMO","building_id":"10","unit_id":"7"}'::jsonb,
            ARRAY['Warszawa', 'DEMO', '10', '7'], 'distinct'
        FROM card RETURNING property_id
    )
    INSERT INTO listing_prices (session_id, listing_id, revision, price_grosz)
    SELECT target_session, property_id, 1, 69000000 FROM listing;
$$;

SELECT seed_demo_catalog(id) FROM demo_sessions WHERE id > 0;
