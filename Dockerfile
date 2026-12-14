# -----------------------------------------------
# ✅ Active: Multi-stage Production Build
# -----------------------------------------------

FROM golang:1.25-bookworm AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o app .

# -----------------------------------------------
# ✅ Final Minimal Image
# -----------------------------------------------

FROM debian:bookworm-slim
WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl && \
    rm -rf /var/lib/apt/lists/*

# Copy binary and static files
COPY --from=builder /app/app .
COPY --from=builder /app/static ./static

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD curl -fsS "http://localhost:${PORT:-8080}/ping" || exit 1

ENTRYPOINT ["/app/app"]

# -----------------------------------------------
# ✅ Alternative: Dev Mode (Uncomment to use)
# -----------------------------------------------

# FROM golang:1.25-bookworm
# WORKDIR /app
#
# COPY go.mod go.sum ./
# RUN go mod download
#
# COPY . .
#
# RUN go build -o app .
# EXPOSE 8080
# CMD ["./app"]
