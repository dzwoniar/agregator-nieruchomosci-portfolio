CREATE TABLE catalog_properties (
    property_id text PRIMARY KEY,
    district text NOT NULL,
    price_grosz bigint NOT NULL CHECK (price_grosz > 0),
    area_cm2 bigint NOT NULL CHECK (area_cm2 > 0 AND area_cm2 % 100 = 0),
    rooms smallint NOT NULL CHECK (rooms BETWEEN 1 AND 20)
);

-- Synthetic baseline for the local portfolio demo.
INSERT INTO catalog_properties (property_id, district, price_grosz, area_cm2, rooms)
VALUES ('A-101', 'Wola', 69000000, 500000, 2);
