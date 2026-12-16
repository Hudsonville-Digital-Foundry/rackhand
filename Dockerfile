# syntax=docker/dockerfile:1

# Base images. CI points these at a GHCR copy so builds avoid Docker Hub's pull limits.
ARG NODE_IMAGE=node:24-bookworm-slim
ARG GO_IMAGE=golang:1.27-bookworm
ARG RUNTIME_IMAGE=debian:bookworm-slim

FROM ${NODE_IMAGE} AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY . .
RUN npm run build

# One static binary with every migration, seeder, and view compiled in.
FROM ${GO_IMAGE} AS server
WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /usr/local/bin/rackhand .

FROM ${RUNTIME_IMAGE}
WORKDIR /app
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=server /usr/local/bin/rackhand /usr/local/bin/rackhand
COPY --from=assets /app/public ./public
COPY .env.example ./.env.example
COPY docker/entrypoint.sh /usr/local/bin/entrypoint
# Runs as an unprivileged user that owns only the storage volume and .env.
RUN groupadd --system --gid 10001 rackhand \
    && useradd --system --uid 10001 --gid rackhand --home-dir /app --no-create-home rackhand \
    && mkdir -p storage/app storage/logs \
    && cp .env.example .env \
    && chown -R rackhand:rackhand storage .env \
    && chmod +x /usr/local/bin/entrypoint
USER 10001:10001

# SQLite in the storage volume unless DATABASE_URL says otherwise.
ENV APP_NAME="Rackhand" \
    APP_ENV=production \
    APP_DEBUG=false \
    LOG_CHANNEL=stderr \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    DATABASE_URL=sqlite:storage/app/rackhand.sqlite

VOLUME /app/storage
EXPOSE 8000
HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=30 \
    CMD ["bash", "-c", "exec 3<>/dev/tcp/127.0.0.1/8000 && printf 'GET /up HTTP/1.0\\r\\n\\r\\n' >&3 && head -1 <&3 | grep -q ' 200 '"]
ENTRYPOINT ["entrypoint"]
CMD ["serve"]
