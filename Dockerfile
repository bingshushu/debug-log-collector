FROM golang:1.22-alpine AS builder

WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /debug-log-collector .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /debug-log-collector /usr/local/bin/debug-log-collector
EXPOSE 7242
ENTRYPOINT ["debug-log-collector"]
