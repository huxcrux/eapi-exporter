FROM golang:1.26-alpine3.23 AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w -X main.version=$(git describe --tags --always 2>/dev/null || echo dev) -X main.commit=$(git rev-parse --short HEAD 2>/dev/null || echo none)" -o eapi-exporter .

FROM alpine:3.23

RUN apk --no-cache add ca-certificates
COPY --from=builder /build/eapi-exporter /usr/local/bin/eapi-exporter

EXPOSE 9200
ENTRYPOINT ["eapi-exporter"]
CMD ["--config", "/etc/eapi-exporter/config.yaml"]
