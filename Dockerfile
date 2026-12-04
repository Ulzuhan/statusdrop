# ==============================================================================
# Build Stage
# ==============================================================================
FROM golang:1.27-alpine AS builder

WORKDIR /build

RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build \
    -ldflags="-s -w -extldflags '-static'" \
    -trimpath \
    -o /build/bin/statusdrop ./cmd/statusdrop

# ==============================================================================
# Production Runtime Stage (Hardened, Non-Root, Minimal)
# ==============================================================================
FROM alpine:3.21

RUN addgroup -g 10001 -S statusdrop && \
    adduser -u 10001 -S statusdrop -G statusdrop && \
    mkdir -p /data && \
    chown -R statusdrop:statusdrop /data && \
    chmod 700 /data

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /build/bin/statusdrop /usr/local/bin/statusdrop

USER statusdrop:statusdrop

VOLUME ["/data"]

EXPOSE 3468

ENV STATUSDROP_PORT=3468 \
    STATUSDROP_HOST=0.0.0.0 \
    STATUSDROP_DB_PATH=/data/statusdrop.db

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["wget", "--no-verbose", "--tries=1", "--spider", "http://127.0.0.1:3468/healthz"]

ENTRYPOINT ["/usr/local/bin/statusdrop"]
