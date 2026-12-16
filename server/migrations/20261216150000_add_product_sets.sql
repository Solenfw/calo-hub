-- +goose Up
-- Product categories and their instrument sets, imported from the KLS Martin
-- set list (cmd/sets). Descriptions here are the spreadsheet's; reads prefer
-- the catalog (products) text when the code exists there.
CREATE TABLE product_categories (
    id       INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    position INT NOT NULL UNIQUE,
    label    TEXT NOT NULL,
    name_en  TEXT NOT NULL,
    name_vi  TEXT NOT NULL
);

CREATE TABLE product_sets (
    id          INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category_id INT NOT NULL REFERENCES product_categories(id) ON DELETE CASCADE,
    position    INT NOT NULL,
    label       TEXT NOT NULL,
    code        VARCHAR(20),
    name_en     TEXT NOT NULL,
    name_vi     TEXT NOT NULL,
    UNIQUE (category_id, position)
);

-- One row per code per set; codes are not required to exist in products.
CREATE TABLE product_set_items (
    set_id   INT NOT NULL REFERENCES product_sets(id) ON DELETE CASCADE,
    position INT NOT NULL,
    code     VARCHAR(20) NOT NULL,
    name_en  TEXT NOT NULL,
    name_vi  TEXT NOT NULL,
    quantity INT NOT NULL CHECK (quantity BETWEEN 1 AND 9),
    PRIMARY KEY (set_id, position),
    UNIQUE (set_id, code)
);

-- +goose Down
DROP TABLE IF EXISTS product_set_items;
DROP TABLE IF EXISTS product_sets;
DROP TABLE IF EXISTS product_categories;
