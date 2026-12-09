FROM alpine:latest

WORKDIR /app/test

RUN adduser -D manu && mkdir /app/cache /app/dependencias && chmod 777 /app/cache && chown manu /app/dependencias && apk add --no-cache make

USER manu

RUN mkdir /home/manu/sdk && wget -qO- "https://go.dev/dl/$(wget -qO- 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" | tar -C /home/manu/sdk -xz

ENV GOCACHE=/app/cache GOMODCACHE=/app/dependencias PATH="/home/manu/sdk/go/bin:${PATH}"

COPY go.* Makefile /app/

RUN make -C /app install

CMD ["make", "test"]
