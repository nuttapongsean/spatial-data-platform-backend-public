# --- Build stage ---
FROM golang:1.24-alpine AS builder

WORKDIR /app

# cache deps
COPY go.mod go.sum ./

RUN go mod tidy
RUN go mod download

# copy source
COPY . .

# build binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./cmd/main.go

# --- Run stage ---
FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/app .

EXPOSE 3000

CMD ["./app"]