FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/operations-server ./cmd/operations-server

FROM alpine:3.20
RUN adduser -D -H -u 10001 orbital
USER orbital
COPY --from=builder /out/operations-server /usr/local/bin/operations-server
EXPOSE 8084
ENTRYPOINT ["/usr/local/bin/operations-server"]
