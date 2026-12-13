<div align="center">

<img src="[https://graph.org/file/c0e014ff34f34d1056627.png](https://anubox.vercel.app/1797141148352.jpg)](https://anubox.vercel.app/1797141148352.jpg)" alt="TheAloneTeam Management Bot" width="120" />

# TheAloneTeam Management Bot

**Next-Gen Telegram Group Management, Anti-Spam & Moderation Bot built in Go with a Built-in Web Dashboard.**

[![Go 1.24+](https://img.shields.io/badge/Go-1.24.2+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![MongoDB](https://img.shields.io/badge/MongoDB-Atlas%20%2F%20Local-47A248?style=for-the-badge&logo=mongodb&logoColor=white)](https://www.mongodb.com/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=for-the-badge&logo=docker&logoColor=white)](#-docker-deployment)
[![CI](https://img.shields.io/github/actions/workflow/status/TheAloneTeam/ManagementBot/ci.yml?branch=main&style=for-the-badge&label=CI)](.github/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow?style=for-the-badge)](LICENSE)

[**Support Group**](https://t.me/teamaashik) • [**Updates Channel**](https://t.me/aashikteam) • [**VPS Guide**](#-vps-hosting-guide-ubuntu--debian) • [**Report Bug**](.github/ISSUE_TEMPLATE/bug_report.yml) • [**Request Feature**](.github/ISSUE_TEMPLATE/feature_request.yml)

</div>

---

## 📑 Table of Contents

- [🚀 Deploy & Hosting Buttons](#-deploy--hosting-buttons)
- [✨ All Features & Commands (How Everything Works)](#-all-features--commands-how-everything-works)
- [🌐 Built-in Web Dashboard & Health API](#-built-in-web-dashboard--health-api)
- [🔑 Get Required Credentials](#-get-required-credentials)
- [⚙️ Environment Variables](#️-environment-variables)
- [🖥️ VPS Hosting Guide (Ubuntu / Debian)](#️-vps-hosting-guide-ubuntu--debian)
- [☁️ Cloud Hosting Setup](#️-cloud-hosting-setup)
- [🐳 Docker Deployment](#-docker-deployment)
- [💻 Local Development & Testing](#-local-development--testing)
- [📊 Logs, Health Checks & Troubleshooting](#-logs-health-checks--troubleshooting)
- [🔐 Security & Maintenance](#-security--maintenance)
- [📄 License & Support](#-license--support)

---

## 🚀 Deploy & Hosting Buttons

Choose your preferred platform below. Every button is backed by a real configuration manifest or guide in this repository:

| Platform | Category | Deploy / Guide | Config File |
| --- | --- | --- | --- |
| **Ubuntu / Debian VPS** | VPS (Recommended 24/7) | [![Ubuntu VPS](https://img.shields.io/badge/Deploy_on-Ubuntu_/_Debian_VPS-E95420?style=for-the-badge&logo=ubuntu&logoColor=white)](#-vps-hosting-guide-ubuntu--debian) | [`deploy/meowguardians.service`](deploy/meowguardians.service) |
| **Railway** | Cloud PaaS | [![Deploy on Railway](https://img.shields.io/badge/Deploy_on-Railway-0B0D0E?style=for-the-badge&logo=railway&logoColor=white)](https://railway.app/new/template?template=https://github.com/TheAloneTeam/ManagementBot) | [`railway.toml`](railway.toml) |
| **Render** | Cloud PaaS | [![Deploy to Render](https://img.shields.io/badge/Deploy_to-Render-46E3B7?style=for-the-badge&logo=render&logoColor=black)](https://render.com/deploy?repo=https://github.com/TheAloneTeam/ManagementBot) | [`render.yaml`](render.yaml) |
| **Heroku** | Cloud PaaS | [![Deploy to Heroku](https://img.shields.io/badge/Deploy_to-Heroku-430098?style=for-the-badge&logo=heroku&logoColor=white)](https://dashboard.heroku.com/new?template=https://github.com/TheAloneTeam/ManagementBot) | [`app.json`](app.json) • [`heroku.yml`](heroku.yml) |
| **Koyeb** | Cloud PaaS | [![Deploy to Koyeb](https://img.shields.io/badge/Deploy_to-Koyeb-121212?style=for-the-badge&logo=koyeb&logoColor=white)](https://app.koyeb.com/deploy?type=git&repository=github.com/TheAloneTeam/ManagementBot&branch=main&builder=dockerfile) | [`koyeb.yaml`](koyeb.yaml) |
| **Fly.io** | Edge Cloud | [![Fly.io Guide](https://img.shields.io/badge/Deploy_via-Fly.io_CLI-24175B?style=for-the-badge&logo=flydotio&logoColor=white)](#flyio) | [`fly.toml`](fly.toml) |
| **Docker Compose** | Container | [![Docker Compose](https://img.shields.io/badge/Run_with-Docker_Compose-2496ED?style=for-the-badge&logo=docker&logoColor=white)](#-docker-deployment) | [`Dockerfile`](Dockerfile) • [`docker-compose.yml`](docker-compose.yml) |
| **GitHub Codespaces** | Cloud IDE | [![Open in Codespaces](https://img.shields.io/badge/Open_in-Codespaces-181717?style=for-the-badge&logo=github&logoColor=white)](https://codespaces.new/TheAloneTeam/ManagementBot) | [`.devcontainer/devcontainer.json`](.devcontainer/devcontainer.json) |
| **GitHub Actions** | CI / Security / Release | [![GitHub Actions](https://img.shields.io/badge/View-CI%2FCD_Workflows-2088FF?style=for-the-badge&logo=githubactions&logoColor=white)](.github/workflows/ci.yml) | [`.github/workflows/`](.github/workflows/) |

---

## ✨ All Features & Commands (How Everything Works)

### 🛡️ 1. Anti-Spam & Content Protection Guards
Keep groups clean automatically without manual moderation:
- **Anti-Link & Domain Allowlist**: Blocks unauthorized URLs while letting admins whitelist trusted domains.
  - `/nolinks` — Toggle link blocking in the group.
  - `/allowlink <domain>` or `/allowhost <domain>` — Allow a specific domain (e.g. `youtube.com`).
  - `/removelink <domain>` — Remove a domain from the allowlist.
  - `/listlinks` — View all allowed domains for the chat.
- **Bio-Link Guard (`/biolink`)**: Automatically checks joining/messaging users' Telegram bios for spam links and takes action.
- **Anti-Abuse (`/noabuse`)**: Filters abusive/profane messages in real time.
- **Anti-Promo (`/nopromo` / `/nopromotion`)**: Blocks promotional spam and channel/group advertisements.
- **No-Forward (`/noforward`)**: Deletes messages forwarded from channels or other chats.
- **No-Hashtags (`/nohashtags` / `/nohashtag`)**: Removes messages containing `#hashtags`.
- **No-Phone (`/nophone`)**: Blocks phone numbers shared in chat.
- **NSFW Detection**: Scans media for NSFW content with MongoDB-backed caching.
- **Edited Message Guard**: Monitors message edits (`edit` handler) to catch sneaky post-send spam edits.

### ⏱️ 2. Auto-Delete & Long Message Control
- **Media Auto-Delete**: `/mediadelete` (enable/disable) and `/setmediadelay <seconds>` to automatically clean up media after a delay.
- **Message Auto-Delete**: `/msgdelete` (enable/disable) and `/setmsgdelay <seconds>` to auto-delete messages after a set time.
- **Long Message Limiter**: `/setlonglimit <chars>` and `/setlongmode` to restrict overly long wall-of-text spam.
- **Bulk Cleanup**: `/purge` (reply to a message to delete all messages up to the latest one).

### 👮 3. Group Moderation, Administration & Automation
- **Moderation**: Bans, mutes, warns, approvals (approved users bypass automated guards), and blacklists (words, stickers, users).
- **Group Controls**: Admin promotion/demotion tools, locks, night mode (auto-lock/unlock on schedule), and reporting.
- **Community Utilities**: Custom welcome messages, filters, saved notes, group rules, AFK status, chat backups, and temp-mail tools.
- **Settings & UI**: `/settings` or `/setting` opens interactive group settings; `/webapp` opens the Telegram Mini App dashboard.

### 🌐 4. Federations, Global Bans & Owner Commands
- **Federations & GBans**: Sync bans across connected groups in a federation or globally.
- **Core Commands**: `/start`, `/help`, `/ping`, `/stats`, `/reload`, `/echo`.
- **Owner-Only Commands** (restricted to `OWNER_ID`):
  - `/gcast` — Global broadcast across chats/users.
  - `/sh` / `/bash` / `/ls` / `/eval` — Owner diagnostic & shell utilities.

---

## 🌐 Built-in Web Dashboard & Health API

The bot runs an embedded HTTP server on `PORT` (default `8080`) in [`api/server.go`](api/server.go):

| Endpoint | Description |
| --- | --- |
| `GET /` | Serves the Web Dashboard / Telegram Mini App UI ([`static/index.html`](static/index.html)) |
| `GET /ping` | Health check endpoint returning `{"success":true,"message":"pong","uptime":"..."}` |
| `GET /api/info` | Returns loaded modules and command counts in JSON |

---

## 🔑 Get Required Credentials

1. **`API_ID` & `API_HASH`**: Go to [my.telegram.org](https://my.telegram.org) -> **API development tools** -> Create a new app.
2. **`TOKEN`**: Message [@BotFather](https://t.me/BotFather) -> `/newbot` -> Copy your bot token.
3. **`OWNER_ID`**: Get your numeric Telegram user ID (e.g. via `@userinfobot`). Multiple IDs can be space-separated.
4. **`LOGGER_ID`**: Create a private Telegram group/channel, add your bot as Admin, and copy its chat ID (starts with `-100...`).
5. **`MONGO_DB_URI`**: Create a free M0 cluster on [MongoDB Atlas](https://www.mongodb.com/atlas), create a DB user, allow network access (`0.0.0.0/0` for cloud or your VPS IP), and copy the connection string.

---

## ⚙️ Environment Variables

Copy [`.env.example`](.env.example) to `.env`. Required variables are validated at startup in [`config/config.go`](config/config.go):

| Variable | Required | Default | Description |
| --- | :---: | --- | --- |
| `API_ID` | Yes | — | Telegram API ID |
| `API_HASH` | Yes | — | Telegram API Hash |
| `TOKEN` | Yes | — | Bot token from `@BotFather` |
| `MONGO_DB_URI` | Yes | — | MongoDB connection URI |
| `OWNER_ID` | Yes | — | Space-separated owner Telegram IDs |
| `LOGGER_ID` | Yes | — | Log group/channel ID (`-100...`) |
| `START_IMG_GIF` | No | `https://files.catbox.moe/w7qaj7.jpg` | Start message image/GIF URL |
| `SUPPORT_CHANNEL` | No | `https://t.me/aashikteam` | Updates channel URL |
| `SUPPORT_CHAT` | No | `https://t.me/teamaashik` | Support group URL |
| `WEB_APP_URL` | No | `""` | Telegram Mini App URL |
| `PORT` | No | `8080` | Web Dashboard & `/ping` HTTP port |

---

## 🖥️ VPS Hosting Guide (Ubuntu / Debian)

- **Supported OS**: Ubuntu 22.04 / 24.04 LTS, Debian 11 / 12 (`x86_64` or `arm64`)
- **Resources**: Minimum 1 vCPU, 512 MB RAM, 10 GB SSD (1–2 GB RAM recommended)

### Step 1: Connect via SSH & Install System Packages

```bash
ssh root@YOUR_SERVER_IP
sudo apt-get update && sudo apt-get upgrade -y
sudo apt-get install -y git curl ca-certificates
```

### Step 2: Install Go 1.24.2+

```bash
curl -fsSL https://go.dev/dl/go1.24.2.linux-amd64.tar.gz -o /tmp/go.tar.gz
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf /tmp/go.tar.gz
rm /tmp/go.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc && source ~/.bashrc
go version
```

> On ARM64 servers (AWS Graviton / Oracle Ampere), use `go1.24.2.linux-arm64.tar.gz`.

### Step 3: Clone, Configure `.env` & Build

```bash
sudo mkdir -p /opt/MeowGuardians && sudo chown "$USER":"$USER" /opt/MeowGuardians
git clone https://github.com/TheAloneTeam/ManagementBot.git /opt/MeowGuardians
cd /opt/MeowGuardians

cp .env.example .env
nano .env
chmod 600 .env

go mod download
CGO_ENABLED=0 go build -ldflags="-s -w" -o meowguardians .
```

### Step 4: Run 24/7 with `systemd` (Auto-Restart & Boot Persistence)

This is a compiled Go binary, so `systemd` is the recommended process manager (keeps running after SSH disconnect and restarts automatically on crash or reboot):

```bash
sudo cp /opt/MeowGuardians/deploy/meowguardians.service /etc/systemd/system/meowguardians.service
sudo sed -i "s/^User=.*/User=$USER/" /etc/systemd/system/meowguardians.service
sudo systemctl daemon-reload
sudo systemctl enable --now meowguardians
sudo systemctl status meowguardians
```

### Step 5: Firewall, Updates & Rollback

```bash
# UFW Firewall (keep port 8080 private unless behind Nginx/Caddy TLS)
sudo ufw default deny incoming && sudo ufw default allow outgoing
sudo ufw allow OpenSSH && sudo ufw enable

# Safe Update
cd /opt/MeowGuardians && cp meowguardians meowguardians.bak
git pull origin main && CGO_ENABLED=0 go build -ldflags="-s -w" -o meowguardians .
sudo systemctl restart meowguardians

# Rollback
mv meowguardians.bak meowguardians && sudo systemctl restart meowguardians
```

> Full backup & recovery steps (`mongodump`) are also documented in [`docs/deployment/vps.md`](docs/deployment/vps.md).

---

## ☁️ Cloud Hosting Setup

- **Railway**: Click **Deploy on Railway** above (`railway.toml` + `Dockerfile`), then add all required environment variables.
- **Render**: Click **Deploy to Render** above (`render.yaml` Blueprint with `/ping` health check).
- **Heroku**: Click **Deploy to Heroku** above, or deploy via CLI:
  ```bash
  heroku create your-app-name && heroku stack:set container
  heroku config:set API_ID=... API_HASH=... TOKEN=... MONGO_DB_URI=... OWNER_ID=... LOGGER_ID=...
  git push heroku main
  ```
- **Koyeb**: Click **Deploy to Koyeb** above (`koyeb.yaml`).
- <a id="flyio"></a>**Fly.io**:
  ```bash
  fly launch --no-deploy
  fly secrets set API_ID=... API_HASH=... TOKEN=... MONGO_DB_URI=... OWNER_ID=... LOGGER_ID=...
  fly deploy
  ```

---

## 🐳 Docker Deployment

```bash
cp .env.example .env
# Edit .env with your credentials
docker compose up -d --build
docker compose logs -f bot
```

---

## 💻 Local Development & Testing

```bash
git clone https://github.com/TheAloneTeam/ManagementBot.git
cd ManagementBot
cp .env.example .env
make vet
make test
make run
```

---

## 📊 Logs, Health Checks & Troubleshooting

- **Live systemd logs**: `sudo journalctl -u meowguardians -f`
- **Health endpoint**: `curl -fsS http://127.0.0.1:8080/ping`
- **Graceful shutdown**: [`main.go`](main.go) catches `SIGINT` / `SIGTERM` and disconnects MongoDB cleanly.
- **`ACCESS_TOKEN_EXPIRED`**: Revoke/regenerate `TOKEN` in `@BotFather`, update `.env` or cloud secrets, and restart.
- **MongoDB timeout**: Whitelist your VPS IP (or `0.0.0.0/0` for cloud hosts) in MongoDB Atlas Network Access.

---

## 🔐 Security & Maintenance

- `.env`, `*.db`, `*.dat`, and compiled binaries are excluded by [`.gitignore`](.gitignore).
- Keep `.env` readable only by the service user (`chmod 600 .env`).
- Rotate `TOKEN` via `@BotFather` (`/revoke`) immediately if exposed.
- See [SECURITY.md](.github/SECURITY.md), [CONTRIBUTING.md](.github/CONTRIBUTING.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), and [CHANGELOG.md](CHANGELOG.md).

---

## 📄 License & Support

- **License**: [MIT License](LICENSE) — Copyright (c) 2025 Vivek Kumar
- **Maintained by**: **TheAloneTeam**
- **Support Group**: [@teamaashik](https://t.me/teamaashik)
- **Updates Channel**: [@aashikteam](https://t.me/aashikteam)
