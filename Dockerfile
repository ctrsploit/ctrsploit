# syntax=docker/dockerfile:1
#
# Runtime image with ctrsploit built in (multi-arch: linux/amd64, linux/arm64).
#
# usage:
# > docker buildx bake release-image
# or
# > make release-image
# or plain docker:
# > docker build -t ctrsploit .

ARG GO_VERSION=1.24
ARG BASE_DEBIAN_DISTRO="bookworm"
ARG GOLANG_IMAGE="golang:${GO_VERSION}-${BASE_DEBIAN_DISTRO}"

FROM ${GOLANG_IMAGE} AS build
ARG GOPROXY
ARG SLIM_LDFLAGS="-s -w"
ARG TARGETARCH
WORKDIR /root/app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/root/.cache/go-build,id=ctrsploit-build \
    --mount=type=cache,target=/go/pkg/mod,id=ctrsploit-mod \
    if [ -n "${GOPROXY:-}" ]; then export GOPROXY; fi; \
    go mod download
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build,id=ctrsploit-build \
    --mount=type=cache,target=/go/pkg/mod,id=ctrsploit-mod \
    set -eux; \
    git config --global --add safe.directory /root/app; \
    VERSION="$(./script/version.sh)"; \
    GIT_COMMIT="$(git rev-parse --short HEAD)"; \
    BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)"; \
    if [ -n "${GOPROXY:-}" ]; then export GOPROXY; fi; \
    CGO_ENABLED=0 GOOS=linux GOARCH="${TARGETARCH}" \
    go build -o /ctrsploit \
    -ldflags "${SLIM_LDFLAGS} -X github.com/ctrsploit/sploit-spec/pkg/version.ProductName=ctrsploit -X github.com/ctrsploit/sploit-spec/pkg/version.Version=${VERSION} -X github.com/ctrsploit/sploit-spec/pkg/version.GitCommit=${GIT_COMMIT} -X github.com/ctrsploit/sploit-spec/pkg/version.BuildTime=${BUILD_TIME}" \
    github.com/ctrsploit/ctrsploit/cmd/ctrsploit

FROM alpine:3.22
ARG APK_MIRROR
RUN sed -ri "s|dl-cdn.alpinelinux.org|${APK_MIRROR:-dl-cdn.alpinelinux.org}|g" /etc/apk/repositories \
 && apk add --no-cache ca-certificates
COPY --from=build /ctrsploit /usr/local/bin/ctrsploit
ENTRYPOINT ["/usr/local/bin/ctrsploit"]
