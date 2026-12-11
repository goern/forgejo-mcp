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

FROM quay.io/hummingbird/core-runtime:2.43@sha256:b7819af70cb01a916d11ef82eacc435cfafeb567a074f2f6b2daa996672bcb68

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
