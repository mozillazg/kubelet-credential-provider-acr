FROM golang:1.25.2-bookworm@sha256:42d8e9dea06f23d0bfc908826455213ee7f3ed48c43e287a422064220c501be9 AS builder

WORKDIR /app
COPY . .
RUN make build

FROM debian:bookworm-slim@sha256:78d2f66e0fec9e5a39fb2c72ea5e052b548df75602b5215ed01a17171529f706

WORKDIR /app
COPY --from=builder /app/kubelet-credential-provider-acr /app/
COPY entrypoint.sh /app/
RUN chmod +x /app/entrypoint.sh

USER 0

ENTRYPOINT ["/app/entrypoint.sh"]
