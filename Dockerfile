FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY backend backend

RUN --mount=type=cache,target=/root/.cache/go-build go build -p 2 -o ./backend/bin/server ./backend/app/cmd/server

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/backend/bin/server ./server
RUN touch .env

ARG APP_PORT=8080
EXPOSE ${APP_PORT}

CMD ["./server"]
