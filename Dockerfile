FROM golang:1.22-alpine AS build

WORKDIR /app

COPY go.mod ./
COPY . .

RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/subtrack ./cmd/server

FROM alpine:3.20

RUN adduser -D -u 10001 appuser

COPY --from=build /bin/subtrack /usr/local/bin/subtrack

USER appuser
EXPOSE 8080

ENTRYPOINT ["subtrack"]
