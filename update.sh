#!/usr/bin/env bash
# ARTEX update script: ① Docker update (pull new image and rebuild)  ② local build update (rebuild the binary)
# Corresponds to install.sh: install handles the first-time setup, update handles upgrading to a new version.
# The DB migration does not need to be run manually -- artex idempotently re-runs schema.sql (including ADD COLUMN/CREATE
# INDEX IF NOT EXISTS) on each startup, so "restart is migrate". The data (pgdata volume, ./data, ./skills) is unaffected.
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)"

info(){ printf '\033[36m[*]\033[0m %s\n' "$*"; }
ok(){   printf '\033[32m[+]\033[0m %s\n' "$*"; }
warn(){ printf '\033[33m[!]\033[0m %s\n' "$*"; }
die(){  printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }
ask(){  local p="$1" d="${2:-}" a; read -rp "$p${d:+ [$d]}: " a; echo "${a:-$d}"; }

# ── Optional: sync the repository to the latest code (compose/scripts/local-build source all rely on this) ───────
sync_repo(){
  [ -d .git ] && command -v git >/dev/null 2>&1 || { warn "Not a git working copy, skipping git pull"; return; }
  [ "$(ask 'Pull the latest code (git pull --ff-only)? (y/n)' y)" = y ] || return
  if ! git pull --ff-only; then
    warn "git pull could not fast-forward (local changes or a diverged branch) -- resolve it manually and retry; keeping the current code for now"
  fi
}

# ── ① Docker update ───────────────────────────────
update_docker(){
  command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1 \
    || die "docker / docker compose not detected, deploy first with ./install.sh"
  [ -f .env ] || die ".env not found, run ./install.sh first to complete the initial deployment"

  # Optional: upgrade to a specific version tag (if empty, keep ARTEX_TAG from .env, defaulting to latest)
  local tag; tag="$(ask 'Target image tag (Enter to keep .env / latest)' '')"
  if [ -n "$tag" ]; then
    if grep -q '^ARTEX_TAG=' .env; then
      sed -i.bak "s|^ARTEX_TAG=.*|ARTEX_TAG=${tag}|" .env && rm -f .env.bak
    else
      printf '\nARTEX_TAG=%s\n' "$tag" >> .env
    fi
    ok "Set ARTEX_TAG to ${tag}"
  fi

  # Only touch artex: postgres is a fixed 16-alpine and does not need to be upgraded along with it (pulling it is
  # pure bandwidth waste, and a major version change carries compatibility risk). artex declares depends_on postgres,
  # so a named-service up auto-starts pg if it is not running, and leaves a running one as-is without rebuilding.
  info "Pulling the new image (artex only)…"
  docker compose pull artex
  info "Rebuilding and starting (artex auto-migrates the schema on restart)…"
  docker compose up -d artex
  ok "Update done → http://localhost:8787"
  info "View logs: docker compose logs -f artex"
  info "Clean up old images (optional): docker image prune -f"
}

# ── ② local build update ──────────────────────────────
update_local(){
  command -v go >/dev/null 2>&1 || die "Go not detected (>=1.26): https://go.dev/dl/"
  [ -f config.json ] || warn "config.json not found -- for a first-time deployment use ./install.sh instead"
  ok "Go: $(go version)"

  if command -v npm >/dev/null 2>&1; then
    info "Rebuilding the frontend static artifacts…"
    ( cd web && npm ci && npm run build:static )
    rm -rf server/webui/dist && cp -r web/out server/webui/dist
    info "Recompiling the embedded single binary…"
    CGO_ENABLED=0 go build -tags embedui -trimpath -o artex ./cmd/artex
  else
    warn "npm not detected: compiling the backend **without the embedded frontend** (run the frontend separately with npm run dev)"
    CGO_ENABLED=0 go build -o artex ./cmd/artex
  fi
  ok "Build done → ./artex"
  warn "Restart the running artex process to take effect (it auto-migrates the schema on restart)"
}

echo "=============================="
echo "  ARTEX update"
echo "  1) Docker update (pull new image and rebuild)"
echo "  2) Local update (go recompile)"
echo "=============================="
case "$(ask 'Choose' 1)" in
  1) sync_repo; update_docker ;;
  2) sync_repo; update_local ;;
  *) die "Invalid choice" ;;
esac
