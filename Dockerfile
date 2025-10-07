FROM golang:1.25.1-bookworm AS builder

WORKDIR /app
COPY . .
RUN make build

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /app/kubelet-credential-provider-acr /app/
COPY entrypoint.sh /app/

USER 0

ENTRYPOINT ["/app/entrypoint.sh"]
