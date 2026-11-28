-- The wiki survey (2026-11-28) showed that a ship can have several graphics
-- in one season (e.g. "bis" second outfits) and that one image can be listed
-- under several events. So a graphic is now one wiki image file, linked to
-- events many-to-many, and the event+year table is dropped.
-- These tables held no data yet.
DROP TABLE graphic_images;
DROP TABLE seasonal_graphics;
DROP TABLE seasons;

ALTER TABLE events ADD COLUMN sort_order integer NOT NULL DEFAULT 0;

CREATE TABLE seasonal_graphics (
    id                serial  PRIMARY KEY,
    kind              text    NOT NULL CHECK (kind IN ('ship', 'npc')),
    ship_id           integer REFERENCES ships (id),
    npc_name          text,
    year              integer NOT NULL,
    wiki_file_normal  text    NOT NULL UNIQUE,
    wiki_file_damaged text    UNIQUE,
    caption           text    NOT NULL DEFAULT '',
    season_page       text,                       -- wiki update page, e.g. "Seasonal/Summer_2024"
    CHECK ((kind = 'ship' AND ship_id IS NOT NULL AND npc_name IS NULL)
        OR (kind = 'npc' AND ship_id IS NULL AND npc_name IS NOT NULL))
);
CREATE INDEX seasonal_graphics_ship_id ON seasonal_graphics (ship_id);
CREATE INDEX seasonal_graphics_year ON seasonal_graphics (year);

CREATE TABLE graphic_events (
    graphic_id integer NOT NULL REFERENCES seasonal_graphics (id) ON DELETE CASCADE,
    event_id   integer NOT NULL REFERENCES events (id),
    PRIMARY KEY (graphic_id, event_id)
);
CREATE INDEX graphic_events_event_id ON graphic_events (event_id);

CREATE TABLE graphic_images (
    id          serial  PRIMARY KEY,
    graphic_id  integer NOT NULL REFERENCES seasonal_graphics (id) ON DELETE CASCADE,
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
