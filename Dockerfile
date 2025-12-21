# Build stage
FROM golang:alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
WORKDIR /app/auth/cmd
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/messenger .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/messenger .

# Copy frontend files to proper location relative to where binary runs
COPY --from=builder /app/frontend /app/frontend

# Expose port
EXPOSE 8080

# Run the application
CMD ["./messenger"]

