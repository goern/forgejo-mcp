FROM quay.io/hummingbird/go:1.27.5-builder@sha256:adaf1f135ceca4d3355ed2d211449738efb5df7db4d45cb8a99bad831fadf19e AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:d646bd05ccbc3232c709ea4a72a143b0c8403af99a859c2ecba042b06ed5fcf2

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
