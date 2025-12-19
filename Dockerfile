FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git make

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o dist/api ./cmd/api/main.go
RUN go build -o dist/worker ./cmd/worker/main.go

FROM alpine:latest

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/dist/api .
COPY --from=builder /app/dist/worker .

COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./api"]