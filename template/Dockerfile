FROM golang:1.27.4-bookworm AS builder
WORKDIR /app
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o app .

FROM alpine
WORKDIR /app
COPY --from=builder /app/app /app/app
COPY --from=builder /app/config.toml /app/config.toml

ARG EXPOSE_PORT=80
EXPOSE ${EXPOSE_PORT}

ENTRYPOINT ["/app/app"]
CMD ["server", "--config", "config.toml"]