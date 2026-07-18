FROM golang:1.21-alpine

WORKDIR /app

RUN apk add --no-cache git gcc musl-dev

COPY go.mod go.sum* ./
RUN go mod download

COPY src/ ./src/

RUN go build -o main ./src/main.go

EXPOSE 8080

CMD ["./main"]