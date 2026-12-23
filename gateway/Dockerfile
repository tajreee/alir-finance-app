FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -o /gateway ./cmd/gateway

FROM debian:bookworm-slim
COPY --from=build /gateway /gateway
USER nobody
EXPOSE 8000
ENTRYPOINT ["/gateway"]
