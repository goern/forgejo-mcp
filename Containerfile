FROM quay.io/hummingbird/go:1.27.5-builder@sha256:62c8ee96c569f0b45131f30e324df4f6ef9a4559851fd894b8799dd3aebd19c6 AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:59793dda8756c3fd9b327a16f179f17b4b5cdb063a21a1c3ec72b20d2a565c95

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
