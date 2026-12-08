FROM golang:latest

WORKDIR /app/test

CMD ["make", "test"]
