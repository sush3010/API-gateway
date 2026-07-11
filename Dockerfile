FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build server
RUN CGO_ENABLED=0 GOOS=linux go build -o api-gateway-server cmd/server/main.go

# Build CLI
RUN CGO_ENABLED=0 GOOS=linux go build -o api-gateway-cli cmd/cli/main.go

# Final stage
FROM alpine:3.18

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/api-gateway-server .
COPY --from=builder /app/api-gateway-cli .

# Copy web build if it exists
COPY web/build ./web/build || true

EXPOSE 8000

CMD ["./api-gateway-server"]
