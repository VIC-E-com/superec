# syntax=docker/dockerfile:1

# Build stage: static, reproducible binary from the tagged source.
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false \
      -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/superec ./cmd/superec \
 && /out/superec version >/dev/null

# Runtime stage: scratch — no shell, no package manager, minimal attack
# surface. CA certificates included for HTTPS evidence verification.
FROM scratch
LABEL org.opencontainers.image.title="superec" \
      org.opencontainers.image.description="Sealed, graph-native system map CLI: export, validate, diagram, context, query, diff, MCP" \
      org.opencontainers.image.url="https://github.com/VIC-E-com/superec" \
      org.opencontainers.image.source="https://github.com/VIC-E-com/superec" \
      org.opencontainers.image.licenses="Apache-2.0"
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/superec /superec
USER 65532:65532
ENTRYPOINT ["/superec"]
CMD ["version"]
