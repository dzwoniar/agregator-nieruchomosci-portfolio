CREATE INDEX canonical_properties_by_recency
    ON canonical_properties (session_id, created_at DESC, id DESC);

CREATE INDEX listings_by_active_price
    ON listings (session_id, canonical_id, price_grosz, source_id, external_id)
    WHERE active;

-- Rank only the sources of the current card. A filtered, limited page can
-- walk the session's recency index without ranking every listing in a window.
CREATE OR REPLACE VIEW active_property_cards AS
SELECT c.session_id, c.id AS canonical_id, c.created_at AS first_seen_at,
    offer.district, offer.price_grosz, offer.area_cm2, offer.rooms, offer.sources
FROM canonical_properties AS c
JOIN LATERAL (
    SELECT l.district, l.price_grosz, l.area_cm2, l.rooms, count(*) OVER () AS sources
    FROM listings AS l
    WHERE l.session_id = c.session_id AND l.canonical_id = c.id AND l.active
    ORDER BY l.price_grosz, l.source_id, l.external_id
    LIMIT 1
) AS offer ON true;
