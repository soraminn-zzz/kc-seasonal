#!/bin/sh
# Upload site/ (made by scripts/build-site.sh) to Cloudflare Pages with
# wrangler. Needs in .env (never committed):
#   CLOUDFLARE_API_TOKEN   an API token with "Cloudflare Pages: Edit"
#   CLOUDFLARE_ACCOUNT_ID  the account ID
#   PAGES_PROJECT          the Pages project name (e.g. kc-seasonal)
# Unchanged files are not uploaded again (wrangler compares hashes).
set -eu

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$project_dir"
[ -d site ] || { echo "site/ is missing; run scripts/build-site.sh first" >&2; exit 1; }
set -a
. ./.env
set +a
: "${CLOUDFLARE_API_TOKEN:?Set CLOUDFLARE_API_TOKEN in .env}"
: "${CLOUDFLARE_ACCOUNT_ID:?Set CLOUDFLARE_ACCOUNT_ID in .env}"
: "${PAGES_PROJECT:?Set PAGES_PROJECT in .env}"

UID=$(id -u)
GID=$(id -g)
export UID GID
docker compose run --rm --no-deps -T \
    -e CLOUDFLARE_API_TOKEN -e CLOUDFLARE_ACCOUNT_ID \
    -w /app web corepack pnpm dlx wrangler@4.169.0 pages deploy site \
    --project-name "$PAGES_PROJECT" --branch main --commit-dirty=true
