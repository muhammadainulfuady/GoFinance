# Stage 1: Build 1 single static Go binary (with embedded SQL migrations + tzdata)
FROM golang:alpine AS builder

WORKDIR /src

# Allow Go to automatically match the version declared in go.mod
ENV GOTOOLCHAIN=auto

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Compile into 1 lean static Linux binary without debug symbols
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gofinance ./cmd/api

# Stage 2: Minimal production runtime image (~20 MB)
FROM alpine:3.21

# ca-certificates is REQUIRED for TLS connections to TiDB Cloud Serverless
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /out/gofinance /app/gofinance

RUN mkdir -p /app/uploads/avatars

# Auto-run embedded SQL migrations on startup and store avatars in /app/uploads/avatars
ENV APP_ENV=production \
    AUTO_MIGRATE=true \
    UPLOAD_DIR=/app/uploads/avatars \
    DEFAULT_TIMEZONE=Asia/Jakarta

EXPOSE 8080

ENTRYPOINT ["/app/gofinance"]
