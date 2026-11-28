#!/bin/sh
# Download the source data at pinned commits into data/sources/ (not committed).
# To update, change the commit hashes below and run again.
set -eu

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
dest="$project_dir/data/sources"
mkdir -p "$dest"

# kcwiki/kancolle-data wiki/ship.json (English/Japanese names, remodel chain)
KCWIKI_COMMIT=5732c836c03b8431ac483de1724fc438da6742dd
# Tibowl/api_start2 start2.json (ship types, card order)
START2_COMMIT=0dc89640986d2d6eb1c91c5780063d37e98d541a

fetch() {
    printf 'fetch %s\n' "$1"
    curl -fsSL --retry 2 -o "$dest/$2" "$1"
}

fetch "https://raw.githubusercontent.com/kcwiki/kancolle-data/$KCWIKI_COMMIT/wiki/ship.json" ship.json
fetch "https://raw.githubusercontent.com/Tibowl/api_start2/$START2_COMMIT/start2.json" start2.json
