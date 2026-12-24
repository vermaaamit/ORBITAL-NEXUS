FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/network-domain-server ./cmd/network-domain-server

FROM alpine:3.20
RUN adduser -D -H -u 10001 orbital
USER orbital
COPY --from=builder /out/network-domain-server /usr/local/bin/network-domain-server
EXPOSE 8082
ENTRYPOINT ["/usr/local/bin/network-domain-server"]
