# One image: the Go server with the generated static front end inside.
FROM oven/bun:1.4-alpine AS web
WORKDIR /src/web
# postinstall runs "nuxt prepare", which needs the sources, so copy before installing
COPY web/ ./
RUN bun install --frozen-lockfile
ARG NUXT_PUBLIC_SITE_NAME="Úloskop"
ARG NUXT_PUBLIC_REPO_URL="https://github.com/uloskop/uloskop"
ARG NUXT_PUBLIC_OPERATOR_NAME=""
ARG NUXT_PUBLIC_OPERATOR_EMAIL=""
ARG NUXT_PUBLIC_UMAMI_URL=""
ENV NUXT_PUBLIC_SITE_NAME=$NUXT_PUBLIC_SITE_NAME NUXT_PUBLIC_REPO_URL=$NUXT_PUBLIC_REPO_URL \
    NUXT_PUBLIC_OPERATOR_NAME=$NUXT_PUBLIC_OPERATOR_NAME NUXT_PUBLIC_OPERATOR_EMAIL=$NUXT_PUBLIC_OPERATOR_EMAIL \
    NUXT_PUBLIC_UMAMI_URL=$NUXT_PUBLIC_UMAMI_URL
RUN bun run generate

FROM golang:1.27-alpine AS api
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server .

FROM alpine:3.25
RUN apk add --no-cache tzdata ca-certificates wget && adduser -D -u 10001 app && mkdir /data && chown app /data
COPY --from=api /server /server
COPY --from=web /src/web/.output/public /web
USER app
ENV ADDR=:8000 DB_PATH=/data/uloskop.db WEB_DIR=/web TRUST_PROXY=1
EXPOSE 8000
VOLUME /data
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8000/healthz || exit 1
CMD ["/server"]
