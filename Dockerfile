# ==============================================================================
# Build Stage
# ==============================================================================
FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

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
FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf AS runtime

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
