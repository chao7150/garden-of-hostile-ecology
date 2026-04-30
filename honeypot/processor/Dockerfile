# Multi-stage build for the HoneyPot Processor
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy the source code
COPY . .

# Build the application
RUN go build -o processor ./cmd/processor/main.go

# Run stage
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/processor .

# Run the processor
CMD ["./processor"]
