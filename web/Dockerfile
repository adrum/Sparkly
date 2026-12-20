# syntax=docker/dockerfile:1

# Sparkly's web service: one image for the server, the queue worker and the
# scheduler. Configure it with environment variables, or a .env file mounted
# at /app/.env (variables set on the container win over the file):
#
#   docker run --env-file .env -p 8000:8000 ghcr.io/<owner>/sparkly            # server
#   docker run --env-file .env ghcr.io/<owner>/sparkly queue:work              # queue worker
#   docker run --env-file .env ghcr.io/<owner>/sparkly schedule:work           # scheduler
#   docker run --env-file .env ghcr.io/<owner>/sparkly migrate --force         # any command
#
# Set MIGRATE_ON_START=true to run migrations before the server starts.

# Assets and the binary build on the builder's own platform: the assets are
# the same for every architecture, Go cross-compiles, and emulating either
# step is slow and can crash the bundler's native code...
FROM --platform=$BUILDPLATFORM node:24-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY tsconfig.json vite.config.ts ./
COPY resources ./resources
COPY public ./public
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.22
# openssl signs device enrollment profiles; tzdata and certificates for the
# scheduler's clock and outbound https (S3, App Store Connect, web push, OIDC).
RUN apk add --no-cache ca-certificates tzdata openssl \
    && addgroup -S app && adduser -S -G app -h /app app
WORKDIR /app
COPY --from=binary /out/app ./app
COPY --from=assets /src/public ./public
COPY --chmod=755 docker-entrypoint.sh /usr/local/bin/docker-entrypoint
RUN mkdir -p storage/app/private storage/app/public storage/framework/sessions storage/logs \
    && chown -R app:app storage
USER app

ENV APP_ENV=production \
    APP_DEBUG=false \
    APP_BASE_PATH=/app \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    LOG_CHANNEL=stderr

EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s \
    CMD wget -q -O /dev/null "http://127.0.0.1:${SERVER_PORT}/up" || exit 1

ENTRYPOINT ["docker-entrypoint"]
