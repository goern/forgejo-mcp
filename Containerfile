FROM quay.io/hummingbird/go:1.27.4-builder@sha256:c9efaab4989f2d98eb235638c90e914c1b78670085a5702d0a862f4e9ac14f43 AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:6e28c6b2a47f5198d1c53f0f0b20b6fd17cfa086e93644d76aeeb68fb06473e0

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
