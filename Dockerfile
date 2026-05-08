# syntax=docker/dockerfile:1.7

# Multi-stage build that produces a small, non-root, distroless image.
# Stage 1 builds the static binary; stage 2 ships only the binary plus CA roots.

ARG GO_VERSION=1.26.3

FROM golang:${GO_VERSION}-alpine AS build
WORKDIR /src

# Cache module downloads.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
ARG COMMIT=dev
ARG DATE=unknown
ENV CGO_ENABLED=0

RUN go build -trimpath \
    -ldflags "-s -w \
              -X github.com/supesu/discord-bot/infrastructure/buildinfo.Version=${VERSION} \
              -X github.com/supesu/discord-bot/infrastructure/buildinfo.Commit=${COMMIT} \
              -X github.com/supesu/discord-bot/infrastructure/buildinfo.Date=${DATE}" \
    -o /out/bot ./cmd/bot

# Smallest possible runtime: distroless static-debian (no shell, no apt).
FROM gcr.io/distroless/static-debian12:nonroot AS runtime
COPY --from=build /out/bot /usr/local/bin/bot
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/bot"]
