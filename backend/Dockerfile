FROM golang:1.23-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum* ./
RUN go mod download || true

COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o racoon-server ./cmd/server

FROM alpine:3.20

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata wget && \
    addgroup -S appgroup && \
    adduser -S appuser -G appgroup

COPY --from=builder /app/racoon-server /app/racoon-server

USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/racoon-server"]
