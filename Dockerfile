FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/mamak ./cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /bin/mamak /app/

EXPOSE 4000

CMD /app/mamak -p 4000