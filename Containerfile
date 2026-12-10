FROM quay.io/hummingbird/go:1.27.5-builder@sha256:f51e550f5266d9829042124c47c78ff09d69dbe84cfc80a5f8e64969e9fe7634 AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:6e1c9f97d37fb61fd571a1dcabd27812c4c0a010ae17b288d57d42b3fd1681c0

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
