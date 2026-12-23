FROM quay.io/hummingbird/go:1.27.5-builder@sha256:a0cf60a27087634da7d717cd9dcceecd1ff9700cf6d68e4b29daf8084733ef91 AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:0f784c962efe617084b41960851e6b897c07579e87234e4580954fc48da591a9

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
