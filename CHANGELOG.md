# Changelog

All notable changes to **TheAloneTeam Management Bot** (`ManagementBot`) are documented in this file.

## [Unreleased]

### Added
- Graceful `SIGINT` / `SIGTERM` shutdown handling in `main.go` so database connections disconnect cleanly.
- `curl` and Docker `HEALTHCHECK` (`/ping`) in `Dockerfile` and `docker-compose.yml`.
- Comprehensive VPS deployment guide at `docs/deployment/vps.md`.
- GitHub Codespaces configuration in `.devcontainer/devcontainer.json`.
- Multi-platform deployment manifests: `render.yaml`, `railway.toml`, `fly.toml`, `koyeb.yaml`, `docker-compose.yml`, `deploy/meowguardians.service`, and `Makefile`.
- GitHub Actions workflows (`ci.yml`, `block.yml`, `codeql.yml`, `release.yml`, `stale.yml`), `dependabot.yml`, and issue/PR templates.
- `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md`, `SECURITY.md`, and `.env.example`.

### Changed
- Removed hardcoded credentials from `config/config.go`; required variables are validated at startup (with test-mode fallback for `go test`).
- Standardized branding to **TheAloneTeam** and updated support links (`https://t.me/teamaashik`, `https://t.me/aashikteam`).
- Updated `.gitignore` to exclude compiled binaries, `.env*`, `*.db`, and `*.dat` runtime files.
