FROM node:26-alpine@sha256:86e5f875d14818ce8131f24a3e8936c20694140045b8f03b645e60534852424e AS ui
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci --no-fund --no-audit
COPY web ./
COPY internal/handlers/assets/messages.json /src/internal/handlers/assets/messages.json
RUN npm run build

# ==============================================================================
# Build Stage
# ==============================================================================
FROM golang:1.27.5-alpine@sha256:cf40e1b34de12ac6ed54971f02603801f1ae6071e4cf469d34af8b5f7ac5be3b AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY --from=ui /src/internal/handlers/assets/ui/app.js ./internal/handlers/assets/ui/app.js

ARG TARGETARCH
# The release in VERSION; the image action passes it, a local build says "dev".
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build \
    -trimpath \
    -ldflags="-s -w -X github.com/Ulzuhan/statusdrop/internal/buildinfo.Version=${VERSION}" \
    -o /out/statusdrop ./cmd/statusdrop

# ==============================================================================
# Production Runtime Stage (Hardened, Non-Root uid 10001, Minimal)
# ==============================================================================
FROM alpine:3.25@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc AS runtime

LABEL org.opencontainers.image.title="StatusDrop" \
      org.opencontainers.image.description="Self-hosted status page with a public view and an OIDC-protected admin" \
      org.opencontainers.image.source="https://github.com/Ulzuhan/statusdrop" \
      org.opencontainers.image.licenses="MIT"

# Upgrade Alpine packages after the base tag and preserve uid 10001 for /data.
RUN apk -U upgrade --no-cache \
 && apk add --no-cache ca-certificates tzdata \
 && addgroup -g 10001 -S statusdrop \
 && adduser -u 10001 -S statusdrop -G statusdrop \
 && mkdir -p /data \
 && chown -R statusdrop:statusdrop /data \
 && chmod 700 /data

COPY --from=build /out/statusdrop /usr/local/bin/statusdrop

USER statusdrop:statusdrop

VOLUME ["/data"]

EXPOSE 3468

ENV STATUSDROP_PORT=3468 \
    STATUSDROP_HOST=0.0.0.0 \
    STATUSDROP_DB_PATH=/data/statusdrop.db

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["statusdrop", "health"]

ENTRYPOINT ["/usr/local/bin/statusdrop"]
