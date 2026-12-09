FROM debian:latest

WORKDIR /app/test

RUN useradd -m manu && mkdir /app/cache && chmod 777 /app/cache && apt-get update && apt-get install -y --no-install-recommends make curl ca-certificates && curl -fsSL "https://go.dev/dl/$(curl -fsSL 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" | tar -C /usr/local -xz

ENV GOCACHE=/app/cache PATH="/usr/local/go/bin:${PATH}"

USER manu

CMD ["make", "test"]
