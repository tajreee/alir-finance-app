# Debian, not Alpine: Solace recommends against newer Go versions on Alpine.
FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
# The Solace library contains C code, so cgo must be on.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=1 go build -tags solace -trimpath -o /budget-service ./cmd/budget-service

FROM debian:bookworm-slim
COPY --from=build /budget-service /budget-service
USER nobody
EXPOSE 8003
ENTRYPOINT ["/budget-service"]
