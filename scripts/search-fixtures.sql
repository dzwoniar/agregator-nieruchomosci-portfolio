BEGIN;

INSERT INTO canonical_properties (session_id, id)
SELECT current_setting('catalog.test_session')::bigint, id
FROM (SELECT 'test:page-' || n AS id FROM generate_series(1, 23) AS n
      UNION ALL SELECT 'test:boundary' UNION ALL SELECT 'test:three-rooms') AS ids;

INSERT INTO listings (session_id, property_id, source_id, external_id, district, price_grosz, area_cm2, rooms, source_record, canonical_id)
SELECT session_id, id, 'test-search', id,
       CASE WHEN id LIKE 'test:page-%' THEN 'Mokotów' ELSE 'Wola' END,
       CASE id WHEN 'test:boundary' THEN 70000000 WHEN 'test:three-rooms' THEN 60000000 ELSE 65000000 END,
       500000, CASE WHEN id = 'test:three-rooms' THEN 3 ELSE 2 END, '{}', id
FROM canonical_properties WHERE session_id = current_setting('catalog.test_session')::bigint AND id LIKE 'test:%';

COMMIT;
