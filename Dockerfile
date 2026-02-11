FROM golang:1.26.0-bookworm@sha256:eae3cdfa040d0786510a5959d36a836978724d03b34a166ba2e0e198baac9196 AS builder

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
