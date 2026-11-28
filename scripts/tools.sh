#!/bin/sh
# Development tools, run in the container (same layout as nightreign-relic's scripts/tools.sh).
set -eu
# Go sources live only in cmd/ and internal/ (the module cache is under .cache/).

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$project_dir"

# Files created in the bind mount should belong to the host user (see compose.yaml).
UID=$(id -u)
GID=$(id -g)
export UID GID

usage() {
    cat <<'USAGE'
Usage: sh scripts/tools.sh <command>

  build       Build the Go development image and its pinned tools
  fmt         Rewrite Go files: goimports, then gofumpt
  fmt-check   Report formatting differences without changing files
  lint        Run go vet and Staticcheck (no automatic fixes)
  vuln        Check known vulnerabilities with govulncheck
  test        Run go test
  check       fmt-check, lint and test
  migrate     Start the database and apply db/migrations
  import-ships  Upsert ships from data/sources (run scripts/fetch-sources.sh first)
  import-seasonal  Upsert seasonal graphics from the wiki's Seasonal page
  fetch-images  Download the images of the seasonal graphics into data/images
  make-thumbs   Make WebP thumbnails of the downloaded images (cwebp)
  same-images   Find remodel stages with the same picture (shown as one card)
  serve         Start the API server (http://127.0.0.1:8081) and the front end (http://127.0.0.1:5173)
  web           Run a pnpm command in web/, e.g. sh scripts/tools.sh web test
  help        Show this help
USAGE
}

run_tool() {
    docker compose run --rm --no-deps -T app "$@"
}

fmt_check() {
    imports=$(run_tool goimports -l cmd internal)
    formatting=$(run_tool gofumpt -l cmd internal)
    if [ -n "$imports" ]; then
        printf 'goimports would change:\n%s\n' "$imports"
    fi
    if [ -n "$formatting" ]; then
        printf 'gofumpt would change:\n%s\n' "$formatting"
    fi
    if [ -n "$imports$formatting" ]; then
        exit 1
    fi
    printf 'Formatting is up to date.\n'
}

lint() {
    run_tool go vet ./...
    run_tool staticcheck ./...
}

if [ "$#" -gt 1 ] && [ "$1" != web ]; then
    usage >&2
    exit 2
fi

case "${1:-help}" in
    build)
        docker compose build app
        ;;
    fmt)
        run_tool goimports -w cmd internal
        run_tool gofumpt -w cmd internal
        ;;
    fmt-check)
        fmt_check
        ;;
    lint)
        lint
        ;;
    vuln)
        run_tool govulncheck ./...
        ;;
    test)
        run_tool go test ./...
        ;;
    migrate)
        docker compose up -d db
        docker compose run --rm -T app go run ./cmd/migrate
        ;;
    import-ships)
        docker compose run --rm -T app go run ./cmd/import-ships
        ;;
    import-seasonal)
        docker compose run --rm -T app go run ./cmd/import-seasonal
        ;;
    fetch-images)
        docker compose run --rm -T app go run ./cmd/fetch-images
        ;;
    make-thumbs)
        docker compose run --rm -T app go run ./cmd/make-thumbs
        ;;
    same-images)
        docker compose run --rm -T app go run ./cmd/same-images
        ;;
    serve)
        docker compose up server web
        ;;
    web)
        shift
        docker compose run --rm --no-deps -T web corepack pnpm "$@"
        ;;
    check)
        fmt_check
        lint
        run_tool go test ./...
        ;;
    help|-h|--help)
        usage
        ;;
    *)
        printf 'Unknown command: %s\n' "$1" >&2
        usage >&2
        exit 2
        ;;
esac
