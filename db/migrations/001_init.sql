-- Ships, one row per remodel stage (e.g. Akagi and Akagi Kai are separate rows).
CREATE TABLE ships (
    id              integer PRIMARY KEY,           -- game ship ID (api_id)
    name_ja         text    NOT NULL,
    name_en         text    NOT NULL UNIQUE,       -- English wiki name, e.g. "Akagi Kai Ni"
    reading         text    NOT NULL DEFAULT '',
    ship_type_id    integer NOT NULL,              -- api_stype
    ship_type_name  text    NOT NULL,              -- e.g. 正規空母
    remodel_from_id integer REFERENCES ships (id) DEFERRABLE INITIALLY DEFERRED,
    sort_no         integer NOT NULL DEFAULT 0     -- api_sortno (card number order)
);

-- Seasonal events, e.g. "Saury Festival".
CREATE TABLE events (
    id       serial PRIMARY KEY,
    name_en  text NOT NULL UNIQUE,
    name_ja  text,
    category text NOT NULL DEFAULT 'other'
        CHECK (category IN ('spring', 'summer', 'autumn', 'winter', 'other'))
);

-- An event in a given year, e.g. "Saury Festival 2025".
CREATE TABLE seasons (
    id        serial PRIMARY KEY,
    event_id  integer NOT NULL REFERENCES events (id),
    year      integer NOT NULL,
    wiki_page text,
    UNIQUE (event_id, year)
);

-- One seasonal graphic: a ship (remodel stage) in a season.
CREATE TABLE seasonal_graphics (
    id                serial PRIMARY KEY,
    season_id         integer NOT NULL REFERENCES seasons (id),
    ship_id           integer NOT NULL REFERENCES ships (id),
    wiki_file_normal  text    NOT NULL,
    wiki_file_damaged text,
    UNIQUE (season_id, ship_id)
);

-- Stored image files. The bytes live in storage, not in the database.
CREATE TABLE graphic_images (
    id          serial PRIMARY KEY,
    graphic_id  integer NOT NULL REFERENCES seasonal_graphics (id),
    variant     text    NOT NULL CHECK (variant IN ('normal', 'damaged')),
    size        text    NOT NULL CHECK (size IN ('full', 'thumb')),
    source_url  text    NOT NULL,
    storage_key text    NOT NULL UNIQUE,
    width       integer NOT NULL,
    height      integer NOT NULL,
    sha1        text    NOT NULL,
    fetched_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (graphic_id, variant, size)
);
