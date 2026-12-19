# Two stages: Go builds one static binary, then a bare Alpine image runs it.
#
# Both base images track their newest release on purpose, and the build
# updates every Go module to its newest version before compiling.
# docker-compose.yml rebuilds without cache and pulls the base images on every
# deploy, so each redeploy picks up current Go, current Alpine security fixes
# and current dependencies. If an update ever breaks the build, the deploy
# fails and the running container is left alone.
FROM golang:alpine AS build

# go-sqlite3 is SQLite's own C code, so the build needs a C compiler.
RUN apk add --no-cache gcc musl-dev

WORKDIR /src
COPY go.mod go.sum ./
COPY assets.go ./
COPY cmd ./cmd
COPY internal ./internal
COPY templates ./templates
COPY static ./static

# Newest release of every dependency, then a static build. Templates and
# static files are embedded, so the binary is the whole app.
RUN go get -u ./... \
    && go mod tidy \
    && CGO_ENABLED=1 go build -trimpath \
        -tags 'sqlite_omit_load_extension osusergo netgo' \
        -ldflags '-s -w -linkmode external -extldflags "-static"' \
        -o /out/prss ./cmd/prss

FROM alpine:latest

# ca-certificates for HTTPS feeds and webhooks. Time zones are built into
# the binary.
RUN apk add --no-cache ca-certificates

COPY --from=build /out/prss /usr/local/bin/prss

ENV PRSS_DATA_DIR=/data \
    PUID=1000 \
    PGID=1000

VOLUME /data
EXPOSE 5000

# Healthy only while both the web UI and the scheduler are running.
HEALTHCHECK --interval=60s --timeout=5s --start-period=30s --retries=3 \
  CMD ["prss", "healthcheck"]

# Starts as root only long enough to hand /data to PUID:PGID, then drops to
# that user by itself. No shell script in between.
ENTRYPOINT ["prss"]
CMD ["serve"]
