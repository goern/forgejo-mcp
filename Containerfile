FROM quay.io/hummingbird/go:1.27.5-builder@sha256:06cf886e77035ea9cb0e0a917f1d38d1028e56fa692a6e896563aa16e805a388 AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:22d804af6579787bb2274a61acf56d6197c2e1c125a3028d2be69744ff89dedb

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
