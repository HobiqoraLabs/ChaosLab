# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27.1

FROM golang:${GO_VERSION}-alpine AS build

WORKDIR /src
RUN apk add --no-cache ca-certificates

# Cache module downloads separately from application source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/chaos ./cmd/chaos

FROM alpine:3.22

RUN apk add --no-cache ca-certificates
COPY --from=build /out/chaos /usr/local/bin/chaos

# Compose can override this with the host user's numeric UID and GID so files
# created in a mounted project directory remain editable on the host.
USER 1000:1000
WORKDIR /workspace

ENTRYPOINT ["chaos"]
