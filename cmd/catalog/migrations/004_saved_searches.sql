CREATE TABLE demo_sessions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    last_seen_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX demo_sessions_by_activity ON demo_sessions (last_seen_at);

CREATE TABLE saved_searches (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    session_id bigint NOT NULL REFERENCES demo_sessions(id) ON DELETE CASCADE,
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    district text NOT NULL DEFAULT '',
    max_price_grosz bigint NOT NULL DEFAULT 0 CHECK (max_price_grosz >= 0),
    rooms smallint NOT NULL DEFAULT 0 CHECK (rooms BETWEEN 0 AND 20)
);
CREATE INDEX saved_searches_by_session ON saved_searches (session_id, id);

CREATE VIEW active_property_cards AS
SELECT DISTINCT ON (l.canonical_id) l.canonical_id, c.created_at first_seen_at,
    l.district, l.price_grosz, l.area_cm2, l.rooms,
    count(*) OVER (PARTITION BY l.canonical_id) AS sources
FROM listings AS l
JOIN canonical_properties AS c ON c.id = l.canonical_id
WHERE l.active
ORDER BY l.canonical_id, l.price_grosz, l.source_id, l.external_id;
