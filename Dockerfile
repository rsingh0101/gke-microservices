FROM golang:latest

WORKDIR /app
RUN go build -o /app/goapp
