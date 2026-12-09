FROM golang:1.23-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /usr/local/bin/islandsim ./cmd/server

RUN mkdir -p /data
ENV PORT=8080 \
    DB_PATH=/data/islandsim.db \
    SAVE_INTERVAL_SEC=60 \
    IDLE_SLEEP_SEC=60 \
    MAX_CATCHUP_YEARS=50

EXPOSE 8080

CMD ["islandsim"]