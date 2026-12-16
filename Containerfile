FROM quay.io/hummingbird/go:1.27.5-builder@sha256:b3b5ebf96aaff27df1c08269f2e56126f1ba01455b9a7e14b9d8961b054b3fc6 AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:c85a214bc9e87666d2b74960d3844135bdeb099b2cbf76b43157a1b2f7687f48

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
