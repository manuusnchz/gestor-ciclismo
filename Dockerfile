FROM alpine:latest

WORKDIR /app/test

RUN adduser -D manu && mkdir /app/cache && chmod 777 /app/cache && apk add --no-cache make

USER manu

RUN mkdir /home/manu/sdk && wget -qO- "https://go.dev/dl/$(wget -qO- 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" | tar -C /home/manu/sdk -xz

ENV GOCACHE=/app/cache GOMODCACHE=/home/manu/go/pkg/mod PATH="/home/manu/sdk/go/bin:${PATH}"

COPY --chown=manu go.mod Makefile /home/manu/

RUN make -C /home/manu install && rm /home/manu/go.mod /home/manu/Makefile

CMD ["make", "test"]

