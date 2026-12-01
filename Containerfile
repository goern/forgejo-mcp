FROM quay.io/hummingbird/go:1.27.4-builder@sha256:e908fdb8120d6c479f00125dc63cce2bb4d9246f31e5ff16a53a897bb47f651f AS build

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
