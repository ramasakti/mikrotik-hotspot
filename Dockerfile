FROM oven/bun:1-debian AS frontend

WORKDIR /app

COPY package.json bun.lock ./
RUN bun install --frozen-lockfile

COPY resources ./resources
COPY vite.config.ts tsconfig.json ./

RUN bun run build


FROM golang:1.27-bookworm AS build

WORKDIR /src

ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}

COPY go.mod go.sum ./
RUN for i in 1 2 3; do \
        go mod download && break; \
        if [ "$i" -eq 3 ]; then exit 1; fi; \
        echo "go mod download gagal (percobaan $i), mencoba lagi..."; \
        sleep 3; \
    done

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app .


FROM debian:bookworm-slim AS runtime

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --uid 10001 --create-home --shell /usr/sbin/nologin app

WORKDIR /app

COPY --from=build /out/app ./app
COPY --from=frontend /app/public/build ./public/build
COPY public/favicon.ico ./public/favicon.ico
COPY docker/entrypoint.sh /usr/local/bin/entrypoint.sh

RUN mkdir -p \
        storage/app/private \
        storage/app/public \
        storage/framework/cache \
        storage/framework/sessions \
        storage/framework/views \
        storage/logs \
    && chmod +x /usr/local/bin/entrypoint.sh \
    && chown -R app:app /app

USER app

ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

EXPOSE 8000

HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD curl -fsS "http://127.0.0.1:${SERVER_PORT:-8000}/up" || exit 1

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
