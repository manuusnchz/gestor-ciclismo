FROM golang:alpine

WORKDIR /app/test

RUN adduser -D manu && mkdir /app/cache && chmod 777 /app/cache

ENV GOCACHE=/app/cache

USER manu

CMD ["make", "test"]
