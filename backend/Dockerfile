FROM golang:1.24-alpine AS builder
WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM alpine:3.22
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata && addgroup -S app && adduser -S app -G app
COPY --from=builder /out/api /app/api
COPY --from=builder /out/migrate /app/migrate
COPY backend/migrations /app/migrations
RUN mkdir -p /app/uploads && chown -R app:app /app
USER app
ENV APP_ENV=production HTTP_ADDR=:8080 MIGRATIONS_DIR=/app/migrations UPLOAD_DIR=/app/uploads
EXPOSE 8080
CMD ["/app/api"]
