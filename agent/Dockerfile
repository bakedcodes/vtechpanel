FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . ./

RUN CGO_ENABLED=0 go build -o /bin/agent ./cmd/agent

FROM alpine:3.19

RUN apk add --no-cache ca-certificates evilginx

COPY --from=builder /bin/agent /bin/agent

EXPOSE 8080

ENV AGENT_SERVER_URL=wss://api.virtualtech-saas.com/agent/connect
ENV AGENT_TOKEN=""
ENV AGENT_SERVER_ID=""
ENV EVILGINX_BIN=/usr/bin/evilginx
ENV EVILGINX_CONFIG_DIR=/etc/evilginx
ENV HEARTBEAT_INTERVAL=30s
ENV RECONNECT_INTERVAL=5s

ENTRYPOINT ["/bin/agent"]
