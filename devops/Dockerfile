# syntax=docker/dockerfile:1.7
# One image, two apps: CMD starts gw-mcp; the gw-controller Deployment
# overrides it with args ["/app/gw-controller"].

ARG GO_VERSION=1.27
ARG RUNTIME_IMAGE=alpine:3

FROM golang:${GO_VERSION}-alpine AS builder
WORKDIR /src
RUN apk add --no-cache ca-certificates git tzdata
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/gw-controller ./cmd/gw-mcp

FROM ${RUNTIME_IMAGE} AS runtime
RUN addgroup -S app && adduser -S -u 10001 -G app app
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /out/gw-controller /out/gw-mcp /app/
USER app
EXPOSE 8080
CMD ["/app/gw-mcp"]
