# Build stage
FROM golang:1.23 AS builder

WORKDIR /app
COPY . .
RUN go build -o logging_server ./logging_server

# Final stage
FROM debian:trixie-slim

WORKDIR /app
COPY --from=builder /app/logging_server .

CMD ["./logging_server"]