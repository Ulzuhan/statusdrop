# ==============================================================================
# Build Stage
# ==============================================================================
FROM golang:1.27.4-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/statusdrop ./cmd/statusdrop

# ==============================================================================
# Production Runtime Stage (Hardened, Non-Root uid 10001, Minimal)
# ==============================================================================
FROM alpine:3.24 AS runtime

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
