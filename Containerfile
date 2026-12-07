FROM quay.io/hummingbird/go:1.27.4-builder@sha256:e68c670bb87fd1527b739e029582f9c16bb0b10d7d31fbb6ef23f9996b51963d AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:6e28c6b2a47f5198d1c53f0f0b20b6fd17cfa086e93644d76aeeb68fb06473e0

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
