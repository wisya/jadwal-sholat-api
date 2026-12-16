FROM golang:1.26.5-alpine AS builder
WORKDIR /app
COPY go.mod main.go ./
COPY internal/ internal/
COPY docs/embed.go docs/openapi.json docs/
COPY data/ data/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api .

FROM scratch
COPY --from=builder /api /api
ENV PORT=8080
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/api"]
