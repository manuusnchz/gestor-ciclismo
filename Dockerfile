FROM  webhippie/golang:latest

WORKDIR /app/test

RUN useradd -m manu && mkdir /app/cache && chmod 777 /app/cache

ENV GOCACHE=/app/cache

USER manu

CMD ["make", "test"]
