FROM quay.io/hummingbird/go:1.27.4-builder@sha256:17a736b97aaaf034ab18fdd0041d02a9e9188ed61bf6d4ff6b61593e98b6c657 AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:c1ca8c954cfe5e9474018d0611d8dc09cf9bf2e4b4a88d7045d94208fa286353

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
