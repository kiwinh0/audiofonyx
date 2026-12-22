# syntax=docker/dockerfile:1
#
# Multi-stage build for the single Audiofonyx server binary and its embedded
# Svelte admin interface. The media toolchain (yt-dlp, JS runtime) is not wired
# yet; ffmpeg/ffprobe are included because the media layer will need them.

ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown

# --- Web build -------------------------------------------------------------
FROM node:26-bookworm-slim AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# --- Go build --------------------------------------------------------------
FROM golang:1.27.5-bookworm AS server
WORKDIR /src
ENV CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/build ./internal/webui/dist

ARG VERSION
ARG COMMIT
ARG BUILD_DATE
RUN go build -trimpath \
	-ldflags="-s -w -X github.com/kiwinho/audiofonyx/internal/buildinfo.Version=${VERSION} -X github.com/kiwinho/audiofonyx/internal/buildinfo.Commit=${COMMIT} -X github.com/kiwinho/audiofonyx/internal/buildinfo.Date=${BUILD_DATE}" \
	-o /out/audiofonyx ./cmd/audiofonyx

# --- Runtime ---------------------------------------------------------------
FROM debian:trixie-slim AS runtime

RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates curl ffmpeg \
	&& rm -rf /var/lib/apt/lists/*

RUN groupadd --system --gid 10001 audiofonyx \
	&& useradd --system --uid 10001 --gid audiofonyx --home-dir /data --shell /usr/sbin/nologin audiofonyx \
	&& mkdir -p /data \
	&& chown audiofonyx:audiofonyx /data

COPY --from=server /out/audiofonyx /usr/local/bin/audiofonyx

USER audiofonyx
ENV AUDIOFONYX_HTTP_ADDR=0.0.0.0:8080 \
	AUDIOFONYX_DATA_DIR=/data \
	AUDIOFONYX_UPDATE_MODE=notice \
	AUDIOFONYX_UPDATE_PUBLIC_KEY=96a80cc35e609f380883b21d74432a100eb9426e53962abfd01ec159902e46f7 \
	AUDIOFONYX_LOG_LEVEL=info

VOLUME ["/data"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
	CMD curl -fsS http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["/usr/local/bin/audiofonyx"]
