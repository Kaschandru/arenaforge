#!/usr/bin/env bash
# ==============================================================================
# dev.sh — ArenaForge Development Helper
# ==============================================================================
#
# USAGE:
#   ./dev.sh [command] [options]
#
# COMMANDS:
#   setup            Install all prerequisites (Go, Node, pnpm, air)
#   start            Start API + Web (default — SQLite, no Docker needed)
#   api              Start Go backend only
#   web              Start React frontend only
#   stop             Stop all running dev processes
#   restart          Stop then start
#   migrate          Run database migrations
#   migrate:down     Roll back last migration batch
#   seed             Seed development data
#   reset            Drop DB, re-migrate, re-seed
#   infra            Start Docker infra (Redis, MinIO) — optional
#   infra:stop       Stop Docker infra
#   logs [api|web]   Tail logs (defaults to both)
#   status           Show what is running
#   help             Show this message
#
# ENVIRONMENTS (set via --env flag or ENV variable):
#   dev  (default)   SQLite — no Docker required
#   uat              PostgreSQL via Docker Compose
#   prod             PostgreSQL (external — supply .env.prod)
#
# EXAMPLES:
#   ./dev.sh                          # start everything with SQLite
#   ./dev.sh start --env uat          # start with PostgreSQL (requires Docker)
#   ./dev.sh api                      # start API only
#   ./dev.sh logs api                 # tail API logs
#   ./dev.sh reset                    # wipe SQLite DB and start fresh
#   ./dev.sh infra                    # start Redis + MinIO via Docker
# ==============================================================================

set -euo pipefail

# ── Colours ───────────────────────────────────────────────────────────────────
RED='\033[0;31m'; GREEN='\033[0;32m'; YELLOW='\033[1;33m'
BLUE='\033[0;34m'; CYAN='\033[0;36m'; BOLD='\033[1m'; RESET='\033[0m'

log()  { echo -e "${CYAN}[dev]${RESET} $*"; }
ok()   { echo -e "${GREEN}[ok]${RESET}  $*"; }
warn() { echo -e "${YELLOW}[warn]${RESET} $*"; }
err()  { echo -e "${RED}[err]${RESET}  $*" >&2; }
sep()  { echo -e "${BLUE}──────────────────────────────────────────────────────${RESET}"; }

# ── Paths ─────────────────────────────────────────────────────────────────────
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
API_DIR="$REPO_ROOT/apps/api"
WEB_DIR="$REPO_ROOT/apps/web"
LOG_DIR="$REPO_ROOT/.dev/logs"
PID_DIR="$REPO_ROOT/.dev/pids"
SQLITE_DB="$API_DIR/dev.db"

mkdir -p "$LOG_DIR" "$PID_DIR"

# ── Environment resolution ─────────────────────────────────────────────────────
COMMAND="${1:-start}"
ENV_NAME="dev"

# Parse --env flag from any position
for arg in "$@"; do
  case "$arg" in
    --env=*) ENV_NAME="${arg#--env=}" ;;
    --env)   shift; ENV_NAME="${1:-dev}" ;;
  esac
done

# Load the appropriate .env file
load_env() {
  local env_file="$REPO_ROOT/.env.$ENV_NAME"
  local default_file="$REPO_ROOT/.env"

  if [[ -f "$env_file" ]]; then
    log "Loading environment: ${BOLD}$env_file${RESET}"
    set -a; source "$env_file"; set +a
  elif [[ -f "$default_file" ]]; then
    log "Loading environment: ${BOLD}$default_file${RESET}"
    set -a; source "$default_file"; set +a
  else
    warn "No .env file found. Using built-in defaults."
  fi

  # Fallback to SQLite for 'dev' if dialect not set
  if [[ "$ENV_NAME" == "dev" ]]; then
    export AF_DATABASE_DIALECT="${AF_DATABASE_DIALECT:-sqlite}"
    export AF_DATABASE_NAME="${AF_DATABASE_NAME:-$SQLITE_DB}"
    export AF_APP_PORT="${AF_APP_PORT:-8080}"
    export AF_APP_ENV="${AF_APP_ENV:-development}"
    export AF_APP_LOG_LEVEL="${AF_APP_LOG_LEVEL:-debug}"
    export AF_TENANT_HEADER="${AF_TENANT_HEADER:-X-Tenant-ID}"
    export AF_TENANT_MODE="${AF_TENANT_MODE:-shared}"
    export AF_AUTH_PROVIDER="${AF_AUTH_PROVIDER:-jwt}"
    export AF_AUTH_SECRET="${AF_AUTH_SECRET:-dev-insecure-secret-change-in-uat}"
    export AF_AUTH_EXPIRY="${AF_AUTH_EXPIRY:-24h}"
  fi
}

# ── Prerequisites — auto-install if missing ────────────────────────────────────

GO_VERSION="1.22.5"
NODE_VERSION="20"   # LTS major

detect_os() {
  if [[ "$OSTYPE" == "darwin"* ]]; then echo "macos"
  elif grep -qi microsoft /proc/version 2>/dev/null; then echo "wsl"
  else echo "linux"
  fi
}

# Install Go via the official tarball (Linux / WSL)
install_go_linux() {
  local ver="$GO_VERSION"
  local arch; arch="$(uname -m)"
  [[ "$arch" == "x86_64" ]] && arch="amd64"
  [[ "$arch" == "aarch64" ]] && arch="arm64"
  local tarball="go${ver}.linux-${arch}.tar.gz"
  local url="https://go.dev/dl/${tarball}"

  log "Installing Go ${ver} (${arch})..."
  curl -fsSL "$url" -o "/tmp/${tarball}"
  sudo rm -rf /usr/local/go
  sudo tar -C /usr/local -xzf "/tmp/${tarball}"
  rm -f "/tmp/${tarball}"

  # Add to PATH for this session and persist
  export PATH="/usr/local/go/bin:$PATH"
  local profile="${HOME}/.bashrc"
  grep -q '/usr/local/go/bin' "$profile" 2>/dev/null || \
    echo 'export PATH="/usr/local/go/bin:$PATH"' >> "$profile"
  ok "Go ${ver} installed → $(go version)"
}

# Install Node.js via nvm
install_node() {
  log "Installing Node.js ${NODE_VERSION} via nvm..."
  if ! command -v nvm >/dev/null 2>&1 && [[ ! -d "${HOME}/.nvm" ]]; then
    curl -fsSL https://raw.githubusercontent.com/nvm-sh/nvm/v0.39.7/install.sh | bash
  fi
  # Source nvm so it's available immediately
  export NVM_DIR="${HOME}/.nvm"
  # shellcheck disable=SC1091
  [[ -s "$NVM_DIR/nvm.sh" ]] && source "$NVM_DIR/nvm.sh"
  nvm install "${NODE_VERSION}" --lts
  nvm use "${NODE_VERSION}"
  nvm alias default "${NODE_VERSION}"
  ok "Node.js installed → $(node --version)"
}

# Install pnpm
install_pnpm() {
  log "Installing pnpm..."
  if command -v npm >/dev/null 2>&1; then
    npm install -g pnpm
  else
    curl -fsSL https://get.pnpm.io/install.sh | sh -
    export PATH="${HOME}/.local/share/pnpm:$PATH"
  fi
  ok "pnpm installed → $(pnpm --version)"
}

# Install air (Go hot-reload) — only after Go is confirmed present
install_air() {
  log "Installing air (Go hot-reload)..."
  go install github.com/air-verse/air@latest
  # air lands in $(go env GOPATH)/bin
  local gopath; gopath="$(go env GOPATH)"
  export PATH="${gopath}/bin:$PATH"
  local profile="${HOME}/.bashrc"
  grep -q "${gopath}/bin" "$profile" 2>/dev/null || \
    echo "export PATH=\"${gopath}/bin:\$PATH\"" >> "$profile"
  ok "air installed → $(air -v 2>/dev/null || echo ok)"
}

# Ensure Go module deps are up to date and go.sum exists
ensure_go_deps() {
  local sum_file="$API_DIR/go.sum"
  if [[ ! -f "$sum_file" ]]; then
    log "go.sum missing — downloading modules (first run, this may take a minute)..."
    (cd "$API_DIR" && go mod download) || { err "go mod download failed — check internet connection"; exit 1; }
  fi
  log "Running go mod tidy..."
  (cd "$API_DIR" && go mod tidy) && ok "Go deps up to date"
}

# Ensure frontend npm deps are installed
ensure_node_deps() {
  if [[ ! -d "$WEB_DIR/node_modules" ]]; then
    log "Installing frontend dependencies (pnpm install)..."
    (cd "$REPO_ROOT" && pnpm install)
    ok "Frontend deps installed"
  fi
}

# Source nvm if available (needed when running in a non-login shell)
source_nvm() {
  export NVM_DIR="${HOME}/.nvm"
  # shellcheck disable=SC1091
  [[ -s "$NVM_DIR/nvm.sh" ]] && source "$NVM_DIR/nvm.sh" || true
}

# Add Go and Go-bin to PATH if installed but not on PATH
source_go() {
  [[ -d /usr/local/go/bin ]] && export PATH="/usr/local/go/bin:$PATH"
  if command -v go >/dev/null 2>&1; then
    local gopath; gopath="$(go env GOPATH 2>/dev/null || echo "${HOME}/go")"
    export PATH="${gopath}/bin:$PATH"
  fi
}

ensure_prereqs() {
  source_nvm
  source_go

  local os; os="$(detect_os)"
  local need_go=false need_node=false need_pnpm=false need_gcc=false

  command -v go   >/dev/null 2>&1 || need_go=true
  command -v node >/dev/null 2>&1 || need_node=true
  command -v pnpm >/dev/null 2>&1 || need_pnpm=true
  command -v gcc  >/dev/null 2>&1 || need_gcc=true

  if $need_go || $need_node || $need_pnpm || $need_gcc; then
    sep
    log "Some required tools are missing — installing now..."
    sep
  fi

  # ── gcc (required for go-sqlite3 CGO build) ──────────────────────────────────
  if $need_gcc; then
    log "Installing gcc (required for SQLite CGO build)..."
    case "$os" in
      macos)
        if command -v brew >/dev/null 2>&1; then
          brew install gcc
        else
          # Xcode command line tools provide gcc on macOS
          xcode-select --install 2>/dev/null || true
        fi
        ;;
      wsl|linux)
        if command -v apt-get >/dev/null 2>&1; then
          sudo apt-get update -qq && sudo apt-get install -y gcc
        elif command -v yum >/dev/null 2>&1; then
          sudo yum install -y gcc
        elif command -v dnf >/dev/null 2>&1; then
          sudo dnf install -y gcc
        else
          err "Cannot install gcc automatically. Please install it manually."
          exit 1
        fi
        ;;
    esac
    command -v gcc >/dev/null 2>&1 || { err "gcc install failed. Install it manually (e.g. sudo apt-get install gcc)"; exit 1; }
  fi
  ok "gcc $(gcc --version | head -1 | awk '{print $NF}')"

  # ── Go ──────────────────────────────────────────────────────────────────────
  if $need_go; then
    case "$os" in
      macos)
        if command -v brew >/dev/null 2>&1; then
          log "Installing Go via Homebrew..."
          brew install go
        else
          err "Homebrew not found. Install Go manually: https://go.dev/dl"
          exit 1
        fi
        ;;
      wsl|linux)
        install_go_linux
        ;;
    esac
    source_go
    command -v go >/dev/null 2>&1 || { err "Go install failed. Install manually: https://go.dev/dl"; exit 1; }
  fi
  ok "Go $(go version | awk '{print $3}')"

  # ── Node.js ─────────────────────────────────────────────────────────────────
  if $need_node; then
    case "$os" in
      macos)
        if command -v brew >/dev/null 2>&1; then
          log "Installing Node.js via Homebrew..."
          brew install node@${NODE_VERSION}
          brew link --overwrite node@${NODE_VERSION}
        else
          install_node
        fi
        ;;
      wsl|linux)
        install_node
        ;;
    esac
    source_nvm
    command -v node >/dev/null 2>&1 || { err "Node.js install failed. Install manually: https://nodejs.org"; exit 1; }
  fi
  ok "Node $(node --version)"

  # ── pnpm ────────────────────────────────────────────────────────────────────
  if $need_pnpm; then
    install_pnpm
    command -v pnpm >/dev/null 2>&1 || { err "pnpm install failed. Run: npm i -g pnpm"; exit 1; }
  fi
  ok "pnpm $(pnpm --version)"

  # ── air (optional — don't fail if it can't install) ─────────────────────────
  if ! command -v air >/dev/null 2>&1; then
    install_air || warn "air install failed — will fall back to 'go run' (no hot reload)"
  else
    ok "air $(air -v 2>/dev/null | head -1 || echo 'ok')"
  fi
}

check_infra_prereqs() {
  command -v docker >/dev/null 2>&1 || { err "Docker is required for --env uat/prod. Install Docker first."; exit 1; }
}

# ── Process management ─────────────────────────────────────────────────────────
pid_file() { echo "$PID_DIR/$1.pid"; }

is_running() {
  local pid_f; pid_f="$(pid_file "$1")"
  [[ -f "$pid_f" ]] && kill -0 "$(cat "$pid_f")" 2>/dev/null
}

save_pid() { echo "$1" > "$(pid_file "$2")"; }

stop_process() {
  local name="$1"
  local pid_f; pid_f="$(pid_file "$name")"
  if [[ -f "$pid_f" ]]; then
    local pid; pid="$(cat "$pid_f")"
    if kill -0 "$pid" 2>/dev/null; then
      log "Stopping $name (PID $pid)..."
      kill "$pid" 2>/dev/null || true
      # Wait for process to exit
      local i=0
      while kill -0 "$pid" 2>/dev/null && [[ $i -lt 30 ]]; do
        sleep 0.2; ((i++))
      done
      kill -9 "$pid" 2>/dev/null || true
    fi
    rm -f "$pid_f"
    ok "$name stopped"
  else
    warn "$name was not running"
  fi
}

# ── Hot reload detection ───────────────────────────────────────────────────────
has_air() { command -v air >/dev/null 2>&1; }

# ── API (Go backend) ───────────────────────────────────────────────────────────
start_api() {
  if is_running "api"; then
    warn "API is already running (PID $(cat "$(pid_file api)"))"
    return
  fi

  load_env
  ensure_go_deps
  log "Starting Go API (dialect: ${BOLD}${AF_DATABASE_DIALECT}${RESET}, port: ${AF_APP_PORT})..."

  local log_file="$LOG_DIR/api.log"
  : > "$log_file"  # truncate

  if has_air; then
    log "Hot reload: ${GREEN}air${RESET} detected — using live reload"
    (cd "$API_DIR" && air -c "$REPO_ROOT/.air.toml" >> "$log_file" 2>&1) &
  else
    log "Hot reload: ${YELLOW}air not found${RESET} — using go run (restart required for changes)"
    (cd "$API_DIR" && go run ./cmd/server/main.go >> "$log_file" 2>&1) &
  fi

  save_pid $! "api"
  ok "API started — logs: ${BOLD}.dev/logs/api.log${RESET}"
}

# ── Web (React frontend) ───────────────────────────────────────────────────────
start_web() {
  if is_running "web"; then
    warn "Web is already running (PID $(cat "$(pid_file web)"))"
    return
  fi

  ensure_node_deps
  log "Starting React frontend (port: 5173)..."
  local log_file="$LOG_DIR/web.log"
  : > "$log_file"

  (cd "$WEB_DIR" && pnpm dev >> "$log_file" 2>&1) &
  save_pid $! "web"
  ok "Web started — logs: ${BOLD}.dev/logs/web.log${RESET}"
}

# ── Migrations ─────────────────────────────────────────────────────────────────
run_migrations() {
  load_env
  log "Running migrations (dialect: ${BOLD}${AF_DATABASE_DIALECT}${RESET})..."
  (cd "$API_DIR" && go run ./cmd/server/main.go --migrate-up)
  ok "Migrations applied"
}

rollback_migrations() {
  load_env
  log "Rolling back migrations (dialect: ${BOLD}${AF_DATABASE_DIALECT}${RESET})..."
  (cd "$API_DIR" && go run ./cmd/server/main.go --migrate-down)
  ok "Rollback complete"
}

# ── Seed ──────────────────────────────────────────────────────────────────────
run_seed() {
  load_env
  log "Seeding development data (dialect: ${BOLD}${AF_DATABASE_DIALECT}${RESET})..."
  (cd "$API_DIR" && go run ./cmd/server/main.go --seed)
  ok "Seed complete"
}

# ── Reset ─────────────────────────────────────────────────────────────────────
reset_dev() {
  load_env
  warn "This will destroy all local dev data. Continue? [y/N] "
  read -r confirm
  [[ "$confirm" =~ ^[Yy]$ ]] || { log "Cancelled."; return; }

  stop_api_web

  if [[ "${AF_DATABASE_DIALECT:-sqlite}" == "sqlite" ]]; then
    if [[ -f "$SQLITE_DB" ]]; then
      rm -f "$SQLITE_DB"
      ok "Removed $SQLITE_DB"
    fi
  else
    warn "Non-SQLite reset: drop and recreate the database manually, then re-run migrations."
  fi

  run_migrations
  run_seed
  ok "Reset complete — database is fresh"
}

# ── Docker infra ───────────────────────────────────────────────────────────────
start_infra() {
  check_infra_prereqs
  log "Starting Docker infrastructure (Redis, MinIO, Postgres)..."
  docker compose -f "$REPO_ROOT/deploy/docker/docker-compose.yml" up -d
  ok "Docker infra started"
  echo ""
  echo -e "  ${CYAN}PostgreSQL${RESET}  localhost:5432   user: arenaforge  db: arenaforge"
  echo -e "  ${CYAN}Redis${RESET}       localhost:6379"
  echo -e "  ${CYAN}MinIO${RESET}       localhost:9000   console: http://localhost:9001"
}

stop_infra() {
  check_infra_prereqs
  log "Stopping Docker infrastructure..."
  docker compose -f "$REPO_ROOT/deploy/docker/docker-compose.yml" down
  ok "Docker infra stopped"
}

# ── Stop helpers ───────────────────────────────────────────────────────────────
stop_api_web() {
  stop_process "api"
  stop_process "web"
}

# ── Logs ──────────────────────────────────────────────────────────────────────
show_logs() {
  local target="${2:-both}"
  case "$target" in
    api)  tail -f "$LOG_DIR/api.log" ;;
    web)  tail -f "$LOG_DIR/web.log" ;;
    *)
      # tail both with headers using multitail or fallback
      if command -v multitail >/dev/null 2>&1; then
        multitail -l "tail -f $LOG_DIR/api.log" -l "tail -f $LOG_DIR/web.log"
      else
        # Simple fallback: prefix lines from each file
        tail -f "$LOG_DIR/api.log" | sed "s/^/${CYAN}[api]${RESET} /" &
        tail -f "$LOG_DIR/web.log" | sed "s/^/${GREEN}[web]${RESET} /"
      fi
      ;;
  esac
}

# ── Status ─────────────────────────────────────────────────────────────────────
show_status() {
  sep
  echo -e "  ${BOLD}ArenaForge Dev Status${RESET}"
  sep
  if is_running "api"; then
    echo -e "  API   ${GREEN}running${RESET}  PID $(cat "$(pid_file api)")  → http://localhost:8080"
  else
    echo -e "  API   ${RED}stopped${RESET}"
  fi
  if is_running "web"; then
    echo -e "  Web   ${GREEN}running${RESET}  PID $(cat "$(pid_file web)")  → http://localhost:5173"
  else
    echo -e "  Web   ${RED}stopped${RESET}"
  fi
  sep
  echo ""
}

# ── Help ───────────────────────────────────────────────────────────────────────
show_help() {
  sep
  echo -e "  ${BOLD}ArenaForge dev.sh${RESET}"
  sep
  echo ""
  echo -e "  ${CYAN}./dev.sh [command] [--env dev|uat|prod]${RESET}"
  echo ""
  echo -e "  ${BOLD}Commands:${RESET}"
  echo -e "    ${GREEN}setup${RESET}          Install Go, Node, pnpm, air (run first on a new machine)"
  echo -e "    ${GREEN}start${RESET}          Start API + Web  (default)"
  echo -e "    ${GREEN}api${RESET}            Start API only"
  echo -e "    ${GREEN}web${RESET}            Start Web only"
  echo -e "    ${GREEN}stop${RESET}           Stop API + Web"
  echo -e "    ${GREEN}restart${RESET}        Stop + Start"
  echo -e "    ${GREEN}status${RESET}         Show what is running"
  echo -e "    ${GREEN}migrate${RESET}        Run pending migrations"
  echo -e "    ${GREEN}migrate:down${RESET}   Roll back last migration"
  echo -e "    ${GREEN}seed${RESET}           Seed dev data"
  echo -e "    ${GREEN}reset${RESET}          Wipe DB, re-migrate, re-seed (dev only)"
  echo -e "    ${GREEN}infra${RESET}          Start Docker (Redis, MinIO, Postgres)"
  echo -e "    ${GREEN}infra:stop${RESET}     Stop Docker infra"
  echo -e "    ${GREEN}logs [api|web]${RESET} Tail logs"
  echo -e "    ${GREEN}help${RESET}           Show this help"
  echo ""
  echo -e "  ${BOLD}Environments:${RESET}"
  echo -e "    ${YELLOW}dev${RESET}   (default) SQLite — zero Docker dependency"
  echo -e "    ${YELLOW}uat${RESET}             PostgreSQL via Docker Compose (loads .env.uat)"
  echo -e "    ${YELLOW}prod${RESET}            PostgreSQL external (loads .env.prod)"
  echo ""
  echo -e "  ${BOLD}Examples:${RESET}"
  echo -e "    ./dev.sh setup                 # first-time: install all tools"
  echo -e "    ./dev.sh                       # SQLite dev, start everything"
  echo -e "    ./dev.sh start --env uat       # PostgreSQL UAT"
  echo -e "    ./dev.sh logs api              # tail API logs"
  echo -e "    ./dev.sh reset                 # wipe SQLite + fresh start"
  echo -e "    ./dev.sh infra                 # start Redis + MinIO + Postgres"
  echo ""
  sep
}

# ── Main ───────────────────────────────────────────────────────────────────────
main() {
  ensure_prereqs

  sep
  echo -e "  ${BOLD}ArenaForge${RESET}  env=${CYAN}$ENV_NAME${RESET}"
  sep

  case "$COMMAND" in
    setup)
      log "Setup complete — all tools are installed."
      ensure_go_deps
      ensure_node_deps
      ok "Ready! Run ${BOLD}./dev.sh${RESET} to start."
      ;;
    start)
      if [[ "$ENV_NAME" == "uat" || "$ENV_NAME" == "prod" ]]; then
        start_infra
      fi
      run_migrations
      start_api
      sleep 1
      start_web
      echo ""
      echo -e "  ${GREEN}${BOLD}Everything is running!${RESET}"
      echo -e "  ${CYAN}API${RESET}  → http://localhost:8080      ${CYAN}health${RESET} → http://localhost:8080/healthz"
      echo -e "  ${CYAN}Web${RESET}  → http://localhost:5173"
      echo ""
      echo -e "  Logs:  ${BOLD}./dev.sh logs${RESET}"
      echo -e "  Stop:  ${BOLD}./dev.sh stop${RESET}"
      echo ""
      ;;
    api)
      run_migrations
      start_api
      ;;
    web)
      start_web
      ;;
    stop)
      stop_api_web
      ;;
    restart)
      stop_api_web
      sleep 1
      run_migrations
      start_api
      sleep 1
      start_web
      ;;
    migrate)
      run_migrations
      ;;
    migrate:down)
      rollback_migrations
      ;;
    seed)
      run_seed
      ;;
    reset)
      reset_dev
      ;;
    infra)
      start_infra
      ;;
    infra:stop)
      stop_infra
      ;;
    logs)
      show_logs "$@"
      ;;
    status)
      show_status
      ;;
    help|--help|-h)
      show_help
      ;;
    *)
      err "Unknown command: $COMMAND"
      show_help
      exit 1
      ;;
  esac
}

# Trap Ctrl+C to clean up background processes started by this script in
# the foreground (e.g. when watching logs)
trap 'echo ""; log "Interrupted. Background services keep running. Use ./dev.sh stop to stop them."' INT

main "$@"
