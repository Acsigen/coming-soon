FROM golang:1.25.6-alpine AS builder

COPY ./src /app/src

RUN cd /app/src && go build -o coming-soon

FROM alpine:latest AS webapp

COPY --from=builder /app/src/coming-soon /app/coming-soon

COPY --from=builder /app/src/index.html /app/index.html

EXPOSE 8080

RUN adduser -D gouser && chown -R gouser: /app

USER gouser

ENTRYPOINT ["/app/coming-soon"]

