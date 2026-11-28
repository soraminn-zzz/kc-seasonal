-- 2026-11-28: graphics are now sorted the way the Japanese wiki
-- (wikiwiki.jp/kancolle "艦娘カード一覧(期間限定グラフィック)") sorts them.
-- Each graphic belongs to exactly one section there, so the many-to-many
-- event table is replaced by a section on the graphic. The English wiki
-- event names are kept on the graphic for reference.
-- The graphics are re-created by import-seasonal, so they are cleared here.
TRUNCATE seasonal_graphics CASCADE;
DROP TABLE graphic_events;
DROP TABLE events;

CREATE TABLE sections (
    id         serial  PRIMARY KEY,
    name_ja    text    NOT NULL UNIQUE,         -- e.g. 夏季, なか卯コラボ
    group_ja   text    NOT NULL DEFAULT '',     -- 期間限定グラフィック / イベント・コラボ限定グラフィック
    category   text    NOT NULL
        CHECK (category IN ('spring', 'summer', 'autumn', 'winter', 'other')),
    sort_order integer NOT NULL DEFAULT 0
);

ALTER TABLE seasonal_graphics
    ADD COLUMN section_id      integer NOT NULL REFERENCES sections (id),
    ADD COLUMN mode_ja         text,                          -- e.g. 水着mode; NULL when not on the Japanese wiki
    ADD COLUMN wiki_events     text[]  NOT NULL DEFAULT '{}', -- English wiki events, e.g. {Swimsuit Mode}
    ADD COLUMN ship_decided_by text;                          -- file / caption / override / wikiwiki; NULL for NPCs
CREATE INDEX seasonal_graphics_section_id ON seasonal_graphics (section_id);
