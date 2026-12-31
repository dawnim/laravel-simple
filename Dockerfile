# syntax=docker/dockerfile:1
FROM node:24-alpine AS web
WORKDIR /src
COPY --parents package.json package-lock.json* pnpm-lock.yaml* .tealisle*/*.tgz ./
RUN --mount=type=cache,target=/root/.npm --mount=type=cache,target=/pnpm/store \
    if [ -f package-lock.json ]; then npm ci --no-audit --no-fund; \
    else npm install -g pnpm@10.28.0 && pnpm install --frozen-lockfile --store-dir=/pnpm/store; fi
COPY --parents admin/ resources/ lang*/*.json public/ ./
RUN NODE_OPTIONS=--max-old-space-size=1536 node --run build && test -s public/build/manifest.json

FROM golang:1.27-alpine AS server
WORKDIR /src
RUN --mount=type=bind,target=/src \
    --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -tags timetzdata -ldflags='-s -w' -o /server .

FROM alpine:3.25
WORKDIR /app
RUN addgroup -g 65532 app && adduser -D -H -u 65532 -G app -h /app app \
    && mkdir -p storage/app/private storage/app/public storage/framework storage/logs \
    && chown -R app:app storage && ln -s storage/.env .env
COPY --from=server /server ./server
COPY --from=web /src/public/ ./public/
COPY .env.example ./
USER 65532:65532
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 REVERB_SERVER_HOST=0.0.0.0
EXPOSE 8000 8080
ENTRYPOINT ["/app/server"]
CMD ["admin:start"]
