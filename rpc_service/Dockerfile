FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git gcc musl-dev sqlite-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

WORKDIR /app/rpc_service
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o rpc_service .

FROM alpine:latest

RUN apk --no-cache add ca-certificates sqlite

WORKDIR /app

COPY --from=builder /app/rpc_service/rpc_service .
COPY --from=builder /app/database.db .

EXPOSE 50051

CMD ["./rpc_service"]