FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o whatsapp-go ./cmd/server

FROM alpine:3.20

WORKDIR /app

ENV API_URL="https://api.green-api.com"

COPY --from=builder /app/whatsapp-go /app/whatsapp-go

EXPOSE 9000

CMD ["/app/whatsapp-go"]

