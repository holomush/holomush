# Runtime-only image with a prebuilt Linux server
# Use `mise run docker:build` to build this image.
FROM alpine:3.24.3@sha256:be2656061b536c1883c4034790e21d0a09c5aaaf51968b89368a3c0371ea2c9a

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata wget

# Create non-root user with config directory
RUN adduser -D -g '' holomush && \
    mkdir -p /home/holomush/.config/holomush/certs && \
    chown -R holomush:holomush /home/holomush
USER holomush

# GoReleaser supplies the archive binary. Local builds use a Linux staging path.
ARG BINARY=holomush
COPY ${BINARY} ./holomush

# Copy plugins so bootstrap can discover setting/core plugins
COPY --chown=holomush:holomush plugins/ /home/holomush/.local/share/holomush/plugins/

# Copy all compiled binary plugin architectures.
# Each binary plugin has linux-amd64/ and linux-arm64/ subdirectories.
# The plugin loader resolves the correct binary for the host arch at runtime.
COPY --chown=holomush:holomush build/plugins/ /home/holomush/.local/share/holomush/plugins/

# Expose ports
# Telnet
EXPOSE 4201
# Web/ConnectRPC
EXPOSE 8080

ENTRYPOINT ["./holomush"]
