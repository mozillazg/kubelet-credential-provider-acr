FROM golang:1.25.3-bookworm@sha256:51b6b12427dc03451c24f7fc996c43a20e8a8e56f0849dd0db6ff6e9225cc892 AS builder

WORKDIR /app
COPY . .
RUN make build

FROM debian:bookworm-slim@sha256:7e490910eea2861b9664577a96b54ce68ea3e02ce7f51d89cb0103a6f9c386e0

WORKDIR /app
COPY --from=builder /app/kubelet-credential-provider-acr /app/
COPY entrypoint.sh /app/
RUN chmod +x /app/entrypoint.sh

USER 0

ENTRYPOINT ["/app/entrypoint.sh"]
