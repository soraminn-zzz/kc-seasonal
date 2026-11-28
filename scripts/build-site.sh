#!/bin/sh
# Build the static site into site/ for Cloudflare Pages:
#   site/index.html, site/assets/  … the front end (web/, built with the static data mode)
#   site/data/*.json                … the API responses (cmd/export)
#   site/images/{full,thumb}/       … the images (data/images)
#   site/_headers                   … cache rules
# Run after import-seasonal, fetch-images, make-thumbs and same-images.
set -eu

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$project_dir"
UID=$(id -u)
GID=$(id -g)
export UID GID

rm -rf site
mkdir -p site

docker compose run --rm --no-deps -T -e VITE_STATIC_DATA=1 web corepack pnpm build
cp -R web/dist/. site/

docker compose run --rm -T app go run ./cmd/export -out site -image-base /images

mkdir -p site/images
cp -R data/images/full data/images/thumb site/images/

cat > site/_headers <<'HEADERS'
/images/*
  Cache-Control: public, max-age=604800
/data/*
  Cache-Control: public, no-cache
/assets/*
  Cache-Control: public, max-age=31536000, immutable
HEADERS

files=$(find site -type f | wc -l)
size=$(du -sh site | cut -f1)
largest=$(find site -type f -printf '%s %p\n' | sort -n | tail -1)
printf 'site/: %s files, %s; largest: %s\n' "$files" "$size" "$largest"
