FROM debian:latest

WORKDIR /app/test

RUN useradd -m manu && mkdir /app/cache && chmod 777 /app/cache && apt-get update && apt-get install -y --no-install-recommends make curl ca-certificates
ENV GOCACHE=/app/cache

USER manu

CMD ["make", "test"]
