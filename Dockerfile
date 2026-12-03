# syntax=docker/dockerfile:1
#
# Runtime image (no compilation in the image): installs only common tools and includes a **precompiled Linux single binary**.
# The binary is cross-compiled by CI's binaries job (pure Go, no QEMU) and placed per target architecture at
# dist/<TARGETARCH>/artex in the build context. This way, for a multi-arch build, arm64 only emulates the apt layer
# rather than the Next/Go compilation, which is much faster.
#
# When building the image manually in a local environment, prepare the binary yourself first:
#   cd web && npm run build:static && cd ..
#   cp -r web/out server/webui/dist
#   CGO_ENABLED=0 GOARCH=amd64 go build -tags embedui -o dist/amd64/artex ./cmd/artex
#   docker build -t artex:local .
FROM python:3.12-slim-bookworm
ARG TARGETARCH
# Common tools: ripgrep / curl / vim, plus a set of recon staples (add/remove as needed).
# Node is installed from NodeSource as 22.x, matching the major version used by the frontend build.
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates ripgrep curl wget vim git jq unzip \
      tzdata \
      dnsutils iputils-ping netcat-openbsd inetutils-telnet whois nmap \
    && curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get install -y --no-install-recommends nodejs \
    && rm -rf /var/lib/apt/lists/*
# Preinstall Playwright MCP and CLI (globally); at runtime, call playwright-mcp directly instead of downloading via npx over the network.
# The matching chromium version and its system dependencies must be installed through playwright-mcp's own install-browser,
# to avoid a version mismatch between the global playwright and the playwright-core bundled in @playwright/mcp, which would make the browser executable unfindable.
RUN npm install -g @playwright/mcp@latest @playwright/cli@latest \
    && playwright-mcp --version \
    && playwright-cli --help \
    && playwright-mcp install-browser --with-deps chromium \
    && playwright-cli install-browser chromium \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
ENV TZ=Asia/Shanghai
# precompiled binary for the matching architecture (dist/amd64/artex or dist/arm64/artex)
COPY dist/${TARGETARCH}/artex /app/artex
# Supervisor startup script: after the process exits, the exit code decides whether to restart it; the page's one-click update relies on it to swap in the new build.
# It is also responsible for forwarding SIGTERM to artex -- docker stop only sends the signal to PID 1,
# and without forwarding, artex never receives it, cannot shut down gracefully, and is hard-killed by SIGKILL after 10 seconds.
COPY start.sh /app/start.sh
RUN chmod +x /app/artex /app/start.sh
COPY skills/ /app/skills/
# data/ (SQLite + jwt.key) persistence point
VOLUME ["/app/data"]
EXPOSE 8787 8788
ENTRYPOINT ["/app/start.sh"]
CMD ["-addr", ":8787", "-proxy", ":8788"]
