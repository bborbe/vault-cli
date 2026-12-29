FROM golang:1.27.5 AS build
ARG BUILD_GIT_VERSION=dev
WORKDIR /workspace
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    --mount=type=bind,target=. \
    GOCACHE=/root/.cache/go-build \
    GOMODCACHE=/go/pkg/mod \
    CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags "-s -w -X github.com/bborbe/vault-cli/pkg/cli.version=${BUILD_GIT_VERSION}" \
    -installsuffix cgo \
    -o /vault-cli .

# The archive runner shells out to `git` (clone, fetch, log, push over ssh), so the
# runtime image carries git and the OpenSSH client beside the static binary.
FROM alpine:3.24
RUN apk --no-cache add ca-certificates git openssh-client
ARG BUILD_GIT_VERSION=dev
ARG BUILD_GIT_COMMIT=none
ARG BUILD_DATE=unknown

LABEL org.opencontainers.image.title="vault-cli"
LABEL org.opencontainers.image.description="Obsidian vault task management CLI"
LABEL org.opencontainers.image.vendor="Benjamin Borbe"
LABEL org.opencontainers.image.licenses="BSD-2-Clause"
LABEL org.opencontainers.image.source="https://github.com/bborbe/vault-cli"
LABEL org.opencontainers.image.documentation="https://github.com/bborbe/vault-cli"
LABEL org.opencontainers.image.version="${BUILD_GIT_VERSION}"
LABEL org.opencontainers.image.created="${BUILD_DATE}"
LABEL org.opencontainers.image.revision="${BUILD_GIT_COMMIT}"

COPY --from=build /vault-cli /vault-cli
ENV BUILD_GIT_VERSION=${BUILD_GIT_VERSION}
ENV BUILD_GIT_COMMIT=${BUILD_GIT_COMMIT}
ENV BUILD_DATE=${BUILD_DATE}
ENTRYPOINT ["/vault-cli"]
