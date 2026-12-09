FROM quay.io/hummingbird/go:1.27.5-builder@sha256:c384b676ded54ce62fb391c5fc3587ab5b94a13f7fba94d56e8d4f529514dac7 AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:9886d01388bed8403de717dceeb1deedcbab60f736c5f2547949231036284f60

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
