FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o urlshortener ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/urlshortener .
COPY --from=builder /app/ui ./ui
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./urlshortener"]
