# syntax=docker/dockerfile:1

###############################################################################
# Runtime image selection
#
# Lightweight and secure runtime image alternatives
# (override with: docker build --build-arg RUNTIME_IMAGE=<image>):
#
#   gcr.io/distroless/static-debian12:nonroot   RECOMMENDED (default).
#       ~2 MB, no shell, no package manager, non-root user, CA certs included.
#       Hardest to attack and the smallest real-world choice.
#
#   scratch
#       The absolute minimum (empty image). Requires copying the CA cert bundle
#       (done below) and a numeric USER. No shell, nothing to debug with.
#
#   alpine:3.20
#       Adds a shell and apk (~5 MB). Easiest to debug (apk add curl, etc.).
#       Slightly larger attack surface because it has a shell and package manager.
###############################################################################
ARG RUNTIME_IMAGE=gcr.io/distroless/static-debian12:nonroot

###############################################################################
# Build stage
###############################################################################
FROM golang:1.26-alpine AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src

# CA certificates (needed for go mod download and copied to the runtime image)
RUN apk add --no-cache ca-certificates

# Cache module downloads
COPY go.mod go.sum ./
RUN go mod download

# Build a static binary for the target platform
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -trimpath \
    -buildvcs=false \
    -ldflags="-s -w" \
    -o /out/firefly-mcp \
    ./cmd/firefly-mcp

###############################################################################
# Runtime stage
###############################################################################
FROM ${RUNTIME_IMAGE} AS runtime

# CA certificates so the server can reach Firefly III over HTTPS
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

COPY --from=builder /out/firefly-mcp /usr/local/bin/firefly-mcp

# Run as an unprivileged user. The numeric uid works on all runtime images
# (65532 is the standard "nobody"/nonroot uid).
USER 65532:65532

# Sensible container defaults; override with -transport/-addr/-path flags
# or FIREFLY_* environment variables (flags win over env vars).
ENV FIREFLY_TRANSPORT=http \
    FIREFLY_HTTP_ADDR=:8443 \
    FIREFLY_HTTP_PATH=/mcp

EXPOSE 8443

ENTRYPOINT ["/usr/local/bin/firefly-mcp"]
