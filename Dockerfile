FROM golang:1.24.3-alpine

WORKDIR /app

COPY go.mod ./
COPY cmd/ ./cmd/

RUN go build -o tetris-optimizer ./cmd

CMD ["./tetris-optimizer", "cmd/sample.txt"]
