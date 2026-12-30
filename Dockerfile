# syntax=docker/dockerfile:1
FROM node:24-alpine AS web
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/root/.npm \
    if [ -f package-lock.json ]; then npm ci --no-audit --no-fund; \
    else npm install -g pnpm@10.28.0 && pnpm install --frozen-lockfile; fi \
    && node --run build

FROM golang:1.27-alpine AS server
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -tags timetzdata -ldflags='-s -w' -o /app/server . \
    && mkdir -p /runtime/tmp /runtime/app/storage/app/private /runtime/app/storage/app/public /runtime/app/storage/framework /runtime/app/storage/logs \
    && ln -s storage/.env /runtime/app/.env

FROM scratch
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=server --chown=65532:65532 /runtime/ /
COPY --from=server /app/server /app/server
COPY --from=web /src/public/ /app/public/
COPY .env.example /app/.env.example
WORKDIR /app
USER 65532:65532
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 REVERB_SERVER_HOST=0.0.0.0
EXPOSE 8000 8080
ENTRYPOINT ["/app/server"]
CMD ["admin:start"]
