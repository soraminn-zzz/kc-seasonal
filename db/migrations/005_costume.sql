-- 2026-11-29: the site's top buttons sort graphics by costume (a group of
-- mode names, data/costumes.json) instead of by Japanese wiki section, so
-- that one costume (e.g. 巫女mode) is not split across sections.
ALTER TABLE seasonal_graphics ADD COLUMN costume text NOT NULL DEFAULT 'その他';
ALTER TABLE seasonal_graphics ADD COLUMN costume_order integer NOT NULL DEFAULT 0;
CREATE INDEX seasonal_graphics_costume ON seasonal_graphics (costume);
