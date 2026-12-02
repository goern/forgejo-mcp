FROM quay.io/hummingbird/go:1.27.4-builder@sha256:82bf3a9d257bb6ab145a80e849f5362dea86e6eda2a11ff9bc0cb28a0aca74b0 AS build

# Version is injected at build time; the container has no usable .git to derive
# it from (see `make container`). Defaults to "dev" for plain `podman build`.
ARG VERSION=dev

RUN dnf install -y make git && dnf clean all

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux make build VERSION="${VERSION}"

FROM quay.io/hummingbird/core-runtime:2.43@sha256:082e60c5828d38e56118fc8ccad50bd3544c81985308256aaae3076e41ebada0

WORKDIR /app

COPY --from=build /app/forgejo-mcp .

ENTRYPOINT ["/app/forgejo-mcp"]
