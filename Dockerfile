FROM golang:1.27.4 AS go-base

FROM go-base AS dev-tools

# Pin development tools separately from the application's go.mod
# (same tools and versions as KcProg and nightreign-relic).
RUN GOTOOLCHAIN=local go install golang.org/x/tools/cmd/goimports@v0.52.0
RUN GOTOOLCHAIN=local go install mvdan.cc/gofumpt@v0.12.0
RUN GOTOOLCHAIN=local go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
RUN GOTOOLCHAIN=local go install golang.org/x/vuln/cmd/govulncheck@v1.9.0

FROM go-base AS development

# cwebp makes the WebP thumbnails (cmd/make-thumbs).
RUN apt-get update \
    && apt-get install -y --no-install-recommends webp \
    && rm -rf /var/lib/apt/lists/*

COPY --from=dev-tools /go/bin/ /go/bin/

WORKDIR /app

# Run commands explicitly, e.g.: docker compose run --rm app go test ./...
CMD ["go", "version"]
