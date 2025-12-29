FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY serial-com/ ./serial-com/

WORKDIR /app/serial-com
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/serial-com-service .

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/serial-com-service .

EXPOSE 8081

CMD ["./serial-com-service"]

