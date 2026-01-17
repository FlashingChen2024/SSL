# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

ALLinSSL is an SSL certificate lifecycle management solution with automated certificate application, renewal, and deployment capabilities. It provides a web-based dashboard for managing certificates across multiple cloud providers and deployment targets.

**Tech Stack:**
- **Backend**: Go 1.24 with Gin framework, SQLite database
- **Frontend**: Vue 3 with Naive UI, Vite, Turbo monorepo
- **ACME Client**: go-acme/lego for certificate operations
- **Deploy targets**: CDN, WAF, panels (Baota/1Panel), cloud storage

## Architecture

### Backend Structure

The backend follows a modular architecture:

```
backend/
├── app/api/          # API endpoint handlers (cert, workflow, access, etc.)
├── internal/         # Private packages (acme, deploy, DNS providers)
├── middleware/       # Gin middleware (auth, logging, gzip)
├── migrations/       # Database schema migrations
├── public/           # Shared utilities (database, settings, helpers)
├── route/            # API route definitions
├── scheduler/        # Background certificate renewal scheduler
└── server/           # HTTP server setup
```

**Key Components:**

- **`cmd/main.go`**: CLI interface with numbered commands (1-17) for service management
  - Commands 1-3: start/stop/restart service
  - Commands 4-7: configure security settings (username, password, port, secure entry)
  - Commands 8-10: web service control
  - Commands 11-13: scheduler service control
  - Service runs two goroutines: web server (`server.Run()`) and scheduler (`scheduler.Start()`)
  - Uses SIGHUP signal handling for runtime reconfiguration via `data/.env`

- **`backend/internal/`**: Core business logic
  - ACME protocol implementation for certificate operations
  - Deployment drivers for cloud providers (Alibaba, Tencent, Cloudflare, etc.)
  - DNS provider integrations for domain validation

- **`backend/scheduler/`**: Background service that:
  - Monitors certificate expiration (30-day warning threshold)
  - Triggers automatic renewal workflows
  - Sends notifications (email, webhook)

- **Database**: SQLite with migrations in `backend/migrations/`
  - Main settings: `data/settings.db`
  - Session management: in-memory store via `gin-contrib/sessions`

### Frontend Structure (Turbo Monorepo)

```
frontend/
├── apps/
│   └── allin-ssl/    # Main SSL management application
└── packages/         # Shared workspace packages
    ├── @baota/hooks
    ├── @baota/i18n
    ├── @baota/naive-ui
    ├── @baota/pinia
    ├── @baota/router
    └── @baota/utils
```

**Key Features:**
- **Vue Flow**: Visual workflow editor for certificate deployment pipelines
- **Naive UI**: Component library for consistent design
- **Pinia**: State management with persistence
- **i18n**: Multi-language support via `@baota/i18n`

## Development Commands

### Backend (Go)

```bash
# Build
go build -o allinssl ./cmd/main.go

# Run development server
./allinssl start

# View service status
./allinssl 15              # Show login URL, username, port
./allinssl 6 <new_pwd>     # Change password
./allinssl 7 <port>        # Change port

# Service control
./allinssl 2               # Stop service
./allinssl 3               # Restart service
./allinssl start           # Start service (background)

# Run tests
go test ./...

# Build for all platforms (requires GoReleaser)
goreleaser --snapshot
```

**Important**: After frontend changes, copy built files to `static/build/` before rebuilding:
```bash
# 1. Build frontend
cd frontend && pnpm build --filter=allin-ssl

# 2. Copy to static directory
rm -rf ../static/build/*
cp -r apps/allin-ssl/dist/* ../static/build/

# 3. Rebuild backend (embeds frontend)
cd ..
go build -o allinssl ./cmd/main.go
```

**Configuration:**
- Settings stored in SQLite database (`data/settings.db`)
- Runtime control via `data/.env` file (controls web/scheduler services)
- Environment variables for Docker: `ALLINSSL_USER`, `ALLINSSL_PWD`, `ALLINSSL_URL`, `TZ`

### Frontend (Vue + Turbo)

```bash
cd frontend

# Install dependencies (requires pnpm 10.14.0+)
pnpm install

# Development
pnpm dev                    # Start all apps in watch mode
pnpm dev --filter=allin-ssl # Start only allin-ssl app

# Build
pnpm build                  # Build all apps
pnpm build --filter=allin-ssl

# Linting
pnpm lint                   # Run ESLint and Stylelint

# Type checking
pnpm check-types            # Run TypeScript checks

# Testing
pnpm test                   # Run Vitest tests
```

**Note**: The root `package.json` uses `turbo run` for monorepo orchestration. Individual app scripts are in `frontend/apps/allin-ssl/package.json`.

### Docker Development

```bash
# Build image
docker build -t allinssl .

# Run container
docker run -d \
  --name allinssl \
  -p 8888:8888 \
  -v /www/allinssl/data:/www/allinssl/data \
  -e ALLINSSL_USER=allinssl \
  -e ALLINSSL_PWD=allinssldocker \
  -e ALLINSSL_URL=allinssl \
  -e TZ=Asia/Shanghai \
  allinssl/allinssl:latest
```

## Plugin System

Cloud provider integrations are in `plugins/` directory:

```
plugins/
├── alicloud/    # Alibaba Cloud (CDN, ESA, WAF, OSS)
├── doge/        # Doge DNS provider
└── kuocai/      # Kuocai provider
```

Each plugin follows a standard structure with provider implementations for DNS and deployment operations. Main backend providers are in `backend/internal/`.

## Certificate Authority Support

Supported CAs: Let's Encrypt, ZeroSSL, Google Trust Services, SSL.com, BuyPass, TrustAsia, Racent

The `go-acme/lego` library handles ACME protocol operations. Each CA may require specific configuration (EAB credentials, account registration, etc.).

## HTTP-01 Validation Implementation

This version includes HTTP-01 domain validation support as an alternative to DNS-01 validation.

**Backend Implementation:**
- **HTTP-01 Provider**: `backend/internal/cert/apply/http01provider/provider.go`
  - Singleton pattern with thread-safe token storage (`sync.RWMutex`)
  - Implements `challenge.Provider` interface: `Present()`, `CleanUp()`
  - HTTP handler serves tokens at `/.well-known/acme-challenge/<token>`
  - Global instance via `GetGlobalProvider()`

- **Route Registration**: `backend/route/route.go` (lines 17-25)
  - Registers `/.well-known/acme-challenge/*token` endpoint
  - Delegates to HTTP-01 provider's handler
  - Returns plain text key authorization for ACME verification

- **Certificate Application**: `backend/internal/cert/apply/apply.go`
  - Uses HTTP-01 provider instead of DNS provider
  - Code change: `client.Challenge.SetHTTP01Provider(http01Provider)`
  - No DNS provider configuration required

**Frontend Changes:**
- **UI Update**: `frontend/apps/allin-ssl/src/views/autoDeploy/children/workflowView/node/apply/model.tsx`
  - Removed DNS provider selector
  - Shows HTTP-01 validation information and requirements
  - Displays usage notes (domain resolution, server accessibility, no wildcard support)

- **Validation Rules**: `frontend/apps/allin-ssl/src/views/autoDeploy/children/workflowView/node/apply/verify.tsx`
  - Removed `provider_id` required validation
  - HTTP-01 validation does not require DNS provider configuration

**HTTP-01 vs DNS-01:**
- HTTP-01: Domain ownership proven via HTTP endpoint, requires port 80/8888 accessibility
- DNS-01: Domain ownership proven via TXT record, requires DNS provider credentials
- HTTP-01 limitations: No wildcard certificates, server must be accessible from internet

## Key Design Patterns

1. **Dual Service Architecture**: Web server and scheduler run as separate goroutines, controlled via signal handling
2. **Workflow Engine**: Certificate deployment pipelines are defined as visual workflows using Vue Flow
3. **Plugin Architecture**: Cloud providers are isolated modules that can be added/extended
4. **Security**: Session-based authentication with configurable secure entry path
5. **Database**: SQLite with automatic migrations on startup

## Important Notes

- The project uses **AGPL-3.0 license** - ensure derivative works comply
- Main development branch is `1.1.2` (not main/master)
- Frontend uses **pnpm** as package manager (not npm/yarn)
- Go version requires **1.24.0+** (toolchain go1.24.6)
- Node.js requires **18+**
- The application supports both standard TLS and Chinese GMSSL (SM2/SM4/SM3 cryptographic algorithms)

## Common Tasks

When working on certificate-related features:
- Backend: Modify `backend/app/api/cert.go` for API endpoints
- Backend: Add deployment logic in `backend/internal/` packages
- Frontend: Update workflow editor in `frontend/apps/allin-ssl/src/`

When adding cloud provider support:
- Create DNS provider implementation in `backend/internal/` or `plugins/`
- Add deployment driver in `backend/internal/deploy/`
- Update frontend provider selection UI in workflow editor

When modifying scheduler behavior:
- Edit `backend/scheduler/scheduler.go`
- Test renewal logic with certificate expiration dates

## CI/CD

- **GitHub Actions**:
  - `codeql.yml`: Security scanning
  - `docker-image.yml`: Automated Docker builds
  - `goreleaser.yml`: Multi-platform binary releases
  - `go.yml`: Go testing
- Releases are automated via GoReleaser with builds for Linux, macOS, Windows (amd64/arm64)

# Other
Please chat with user by Chiniese.