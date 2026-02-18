FROM golang:1.25-alpine AS go-builder

WORKDIR /app/whatsapp-go

RUN apk add --no-cache git

COPY whatsapp-go/go.mod whatsapp-go/go.sum ./
RUN go mod download

COPY whatsapp-go/ .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/bin/whatsapp-go ./cmd/server


FROM node:22-alpine

WORKDIR /app

COPY whatsapp-node/backend/package.json whatsapp-node/backend/package-lock.json* ./whatsapp-node/backend/
RUN cd whatsapp-node/backend && npm install --omit=dev

COPY whatsapp-node ./whatsapp-node

COPY --from=go-builder /app/bin/whatsapp-go /usr/local/bin/whatsapp-go

ENV PORT=3000

ENV GRPC_HOST="localhost:9000"

EXPOSE 3000

CMD ["sh", "-c", "whatsapp-go & node whatsapp-node/backend/server.js"]

