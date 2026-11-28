-- 2026-11-29: graphics whose images are not on the English wiki are added
-- from local files (data/manual-images/, taken from kc-ko.com at the user's
-- request). source tells where the image files come from; for 'manual' the
-- wiki_file_* columns hold "manual/<file name>" keys.
ALTER TABLE seasonal_graphics
    ADD COLUMN source text NOT NULL DEFAULT 'enwiki' CHECK (source IN ('enwiki', 'manual'));
