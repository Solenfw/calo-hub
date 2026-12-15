-- +goose Up
-- Brands are registered here; products.brand must reference one. The UI lists
-- brands from this table, so adding a brand needs no code change.
CREATE TABLE brands (
    code VARCHAR(20) PRIMARY KEY,
    name TEXT NOT NULL
);

INSERT INTO brands (code, name)
SELECT DISTINCT brand, brand FROM products;

UPDATE brands SET name = 'Aesculap (B. Braun)' WHERE code = 'BBraun';

ALTER TABLE products
    ADD CONSTRAINT products_brand_fkey FOREIGN KEY (brand) REFERENCES brands(code);

-- Directed equivalences: converting source_code gives target_code. Mappings are
-- not symmetric (many Martin codes map to one Aesculap code, which maps back to
-- only one of them), so each direction is its own row. The target's brand comes
-- from products.brand.
CREATE TABLE code_conversions (
    source_code VARCHAR(20) NOT NULL REFERENCES products(code) ON DELETE CASCADE,
    target_code VARCHAR(20) NOT NULL REFERENCES products(code) ON DELETE CASCADE,
    PRIMARY KEY (source_code, target_code)
);

CREATE INDEX code_conversions_target_idx ON code_conversions (target_code);

-- Backfill from products.alternative, skipping placeholders (99-999-99-99, ...)
-- and codes that are not in the catalog.
INSERT INTO code_conversions (source_code, target_code)
SELECT p.code, t.code
FROM products p
JOIN products t ON t.code = p.alternative AND t.brand <> p.brand;

-- +goose Down
DROP TABLE IF EXISTS code_conversions;
ALTER TABLE products DROP CONSTRAINT IF EXISTS products_brand_fkey;
DROP TABLE IF EXISTS brands;
