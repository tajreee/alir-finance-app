# Debian, not Alpine: Solace recommends against newer Go versions on Alpine.
FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
# The Solace library contains C code, so cgo must be on.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=1 go build -tags solace -trimpath -o /user-service ./cmd/user-service

FROM debian:bookworm-slim
COPY --from=build /user-service /user-service
USER nobody
EXPOSE 8001
ENTRYPOINT ["/user-service"]
