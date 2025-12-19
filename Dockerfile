# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS build
WORKDIR /app

RUN apk add --no-cache ca-certificates git

COPY go.mod ./
RUN go mod download

COPY . .
RUN go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/server ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=build /bin/server /app/server
EXPOSE 8080
CMD ["/app/server"]
