-- 2026-11-29: remodel stages whose seasonal graphics are the same picture
-- are shown as one card. same_image_as is the first graphic of such a group
-- (set by cmd/same-images), NULL when the graphic is not in a group.
ALTER TABLE seasonal_graphics ADD COLUMN same_image_as integer REFERENCES seasonal_graphics (id) ON DELETE SET NULL;
