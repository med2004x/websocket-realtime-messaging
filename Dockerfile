FROM golang:1.25-alpine AS build

WORKDIR /service

COPY go.mod go.sum ./
RUN go mod download

COPY src ./src
COPY tests ./tests
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/websocket-realtime-messaging ./src/cmd/api

FROM alpine:3.21

WORKDIR /service

COPY --from=build /bin/websocket-realtime-messaging /usr/local/bin/websocket-realtime-messaging

EXPOSE 8077

CMD ["websocket-realtime-messaging"]
