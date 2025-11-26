FROM cgr.dev/chainguard/go:latest-dev AS builder

ENV CGO_ENABLED=1
ENV CGO_CFLAGS="-fPIC -O -D__BLST_PORTABLE__"
ENV CGO_CFLAGS_ALLOW="-O -D__BLST_PORTABLE__"
ENV CGO_LDFLAGS="-s -w -Wl,-z,stack-size=0x800000"

WORKDIR /src

COPY . .

# Build the Go binary
RUN go build -v -o "/src/build/bin/op-node" /src/op-node/cmd/main.go

# Final image
FROM cgr.dev/chainguard/wolfi-base:latest

RUN apk add --no-cache wget

COPY --from=builder /src/build/bin/op-node /usr/bin/op-node
COPY ./build/version.json /etc/version.json
RUN ln -s /usr/bin/op-node /usr/bin/service

# Create data directory with appropriate permissions for non-root user
RUN mkdir -p /data && chown nonroot:nonroot /data && chmod 755 /data

HEALTHCHECK --interval=5s --timeout=5s --retries=10 \
    CMD wget --tries=1 --no-verbose --output-document=/dev/null http://localhost:8545/healthz || exit 1

USER nonroot
ENTRYPOINT ["/usr/bin/service"]
