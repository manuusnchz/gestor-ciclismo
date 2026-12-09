FROM alpine:latest

WORKDIR /app/test

RUN adduser -D manu && mkdir /app/cache && chmod 777 /app/cache && apk add --no-cache make && curl -fsSL "https://go.dev/dl/$(curl -fsSL 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" | tar -C /usr/local -xz

ENV GOCACHE=/app/cache PATH="/usr/local/go/bin:${PATH}"

USER manu

CMD ["make", "test"]
