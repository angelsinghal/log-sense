# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS builder

RUN apk add --no-cache ca-certificates git

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -trimpath \
    -o /out/logsense \
    ./cmd/server

FROM alpine:3.21 AS runtime

RUN apk add --no-cache ca-certificates curl \
    && addgroup -S logsense \
    && adduser -S -G logsense logsense

WORKDIR /app

COPY --from=builder /out/logsense /app/logsense

USER logsense

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD curl -fsS http://127.0.0.1:8080/health/live || exit 1

ENTRYPOINT ["/app/logsense"]
