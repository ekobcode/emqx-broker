FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o simulator

FROM alpine:latest

WORKDIR /root/
COPY --from=builder /app/simulator .

CMD ["./simulator"]