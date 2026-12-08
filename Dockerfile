FROM golang:latest

WORKDIR /app/test

RUN useradd -m manu

USER manu

CMD ["make", "test"]
