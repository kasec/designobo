# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o /out/designobo ./cmd/server

FROM alpine:3.21
ARG VERSION=dev
LABEL org.opencontainers.image.source="https://github.com/kasec/designobo" \
      org.opencontainers.image.description="Designobo real-time AI prototype canvas & MCP server" \
      org.opencontainers.image.version="${VERSION}"
RUN apk add --no-cache ca-certificates su-exec wget \
    && addgroup -g 1000 designobo \
    && adduser -D -u 1000 -G designobo designobo \
    && mkdir -p /data
COPY --from=build /out/designobo /app/designobo
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod +x /usr/local/bin/docker-entrypoint.sh
ENV PORT=8080 \
    DESIGNOBO_DATA_DIR=/data
EXPOSE 8080
VOLUME ["/data"]
STOPSIGNAL SIGTERM
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- "http://127.0.0.1:${PORT}/health" >/dev/null || exit 1
ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
CMD ["/app/designobo"]
