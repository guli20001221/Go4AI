FROM m.daocloud.io/docker.io/library/golang:1.24-bookworm AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=0
RUN go build -o /out/gopherai .

FROM m.daocloud.io/docker.io/library/debian:bookworm-slim

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*

COPY --from=builder /out/gopherai /app/gopherai
COPY config /app/config

RUN mkdir -p /app/uploads

EXPOSE 9090

CMD ["/app/gopherai"]
