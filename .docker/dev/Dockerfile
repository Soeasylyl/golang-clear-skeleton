FROM golang:1.25

# Отключаем VCS‑штампы
ENV GOFLAGS="-buildvcs=false"

RUN apt-get update \
    && apt-get install -y postgresql-client gosu\
    && rm -rf /var/lib/apt/lists/* \
    && go install github.com/air-verse/air@latest \
    && go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

VOLUME ["/app"]

COPY .docker/dev/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
CMD ["air"]