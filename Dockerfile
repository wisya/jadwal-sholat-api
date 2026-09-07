# --- Stage 1: Build ---
FROM golang:alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o jadwal-sholat-api .

# --- Stage 2: Run ---
FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/jadwal-sholat-api /jadwal-sholat-api
EXPOSE 8080
ENTRYPOINT ["/jadwal-sholat-api"]
