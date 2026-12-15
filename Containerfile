FROM quay.io/hummingbird/go:1.27.5-builder@sha256:71ae6de64b9f055719f457ce4b5ed05673908eb5f8a1e7bfedd4eef01ef2c715 AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:d3dc553c953284301f88a7bbb87e8facfa194933efa0af538fe81a2c3ce605ac

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
