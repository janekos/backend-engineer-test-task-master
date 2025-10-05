FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git gcc musl-dev sqlite-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

WORKDIR /app/job_service
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o job_service .

FROM alpine:latest

RUN apk --no-cache add ca-certificates sqlite

WORKDIR /app

COPY --from=builder /app/job_service/job_service .
COPY --from=builder /app/database.db .

CMD ["./job_service"]