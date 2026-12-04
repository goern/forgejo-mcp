FROM quay.io/hummingbird/go:1.27.4-builder@sha256:3012987df7ecd0bc1faed2637c80f8f7a0e62384b4a158cb6ddc3e51f4624685 AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:25c0df4f76fe6ad501d8bce78038b4f61edfe92f5de612c63a52e3aab9f0f770

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
