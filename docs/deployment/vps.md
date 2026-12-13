# VPS Deployment Guide — TheAloneTeam Management Bot

This guide covers deploying **TheAloneTeam Management Bot** (`Tg-Managment`) on a Linux Virtual Private Server (VPS) with `systemd` for automatic restarts and continuous operation after SSH disconnection.

---

## 1. Supported Linux Distributions

- **Ubuntu** 22.04 LTS / 24.04 LTS (Recommended)
- **Debian** 11 (Bullseye) / 12 (Bookworm)
- Any modern systemd-based x86_64 or arm64 Linux distribution

---

## 2. Server Resource Requirements

| Tier | CPU | RAM | Disk | Notes |
| --- | --- | --- | --- | --- |
| **Minimum** | 1 vCPU | 512 MB | 10 GB SSD | Using external MongoDB Atlas |
| **Recommended** | 1–2 vCPU | 1–2 GB | 20 GB SSD | Smooth headroom for large groups & logs |

---

## 3. Connect via SSH

```bash
ssh root@YOUR_SERVER_IP
```

For production, create a non-root sudo user (or use `ubuntu`):

```bash
adduser botadmin
usermod -aG sudo botadmin
su - botadmin
```

---

## 4. Install System Dependencies

Update packages and install `git`, `curl`, and `ca-certificates`:

```bash
sudo apt-get update && sudo apt-get upgrade -y
sudo apt-get install -y git curl ca-certificates
```

---

## 5. Install Go (1.24.2+)

Check if Go is already installed (`go version`). If not, install Go 1.24.2:

```bash
curl -fsSL https://go.dev/dl/go1.24.2.linux-amd64.tar.gz -o /tmp/go.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf /tmp/go.tar.gz
rm /tmp/go.tar.gz

echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
go version
```

> On ARM64 servers (e.g., AWS Graviton, Oracle Ampere), replace `linux-amd64` with `linux-arm64`.

---

## 6. Clone the Repository & Build

```bash
sudo mkdir -p /opt/MeowGuardians
sudo chown "$USER":"$USER" /opt/MeowGuardians
git clone https://github.com/TheAloneTeam/ManagementBot.git /opt/MeowGuardians
cd /opt/MeowGuardians

go mod download
CGO_ENABLED=0 go build -ldflags="-s -w" -o meowguardians .
```

---

## 7. Database Setup (MongoDB)

The bot requires a MongoDB connection string (`MONGO_DB_URI`).

- **Recommended (Managed)**: Create a free M0 cluster on [MongoDB Atlas](https://www.mongodb.com/atlas), create a database user, allow your VPS IP in Network Access, and copy the SRV connection string.
- **Self-Hosted**: Install MongoDB locally on the VPS and use `mongodb://127.0.0.1:27017`.

---

## 8. Configure Environment Variables (`.env`)

Copy the example template and edit it:

```bash
cp .env.example .env
nano .env
```

Fill in your real values (never commit `.env` to Git):

```env
API_ID=123456
API_HASH=your_api_hash_here
TOKEN=123456789:your_bot_token_here
MONGO_DB_URI=mongodb+srv://user:password@cluster.mongodb.net/?retryWrites=true&w=majority
OWNER_ID=123456789
LOGGER_ID=-1001234567890
START_IMG_GIF=https://files.catbox.moe/w7qaj7.jpg
SUPPORT_CHANNEL=https://t.me/aashikteam
SUPPORT_CHAT=https://t.me/teamaashik
WEB_APP_URL=https://t.me/YourBotUsername/settings
PORT=8080
```

Lock down file permissions so only the service owner can read `.env`:

```bash
chmod 600 /opt/MeowGuardians/.env
```

---

## 9. Test Run Manually

Run the binary briefly to verify startup, MongoDB connection, and Telegram login:

```bash
cd /opt/MeowGuardians
./meowguardians
```

You should see `✅ Bot Started` and `🌐 Web UI: http://localhost:8080`. Press `Ctrl+C` to stop gracefully.

---

## 10. Run Continuously with `systemd` (Auto-Restart & Boot Persistence)

Because this is a compiled Go binary, **`systemd` is the recommended process manager** (PM2 is a Node.js process manager and is unnecessary here).

1. Copy the provided unit file and adjust `User=` if your user is not `ubuntu`:

```bash
sudo cp /opt/MeowGuardians/deploy/meowguardians.service /etc/systemd/system/meowguardians.service
sudo sed -i "s/^User=.*/User=$USER/" /etc/systemd/system/meowguardians.service
```

2. Reload systemd, enable on boot, and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable meowguardians
sudo systemctl start meowguardians
```

3. Verify it is running:

```bash
sudo systemctl status meowguardians
```

You can now safely disconnect from SSH; the bot will keep running and automatically restart on crashes or server reboots.

---

## 11. Logs, Health Checks & Troubleshooting

- **Live logs**:
  ```bash
  sudo journalctl -u meowguardians -f
  ```
- **Recent error logs**:
  ```bash
  sudo journalctl -u meowguardians -n 100 --no-pager
  ```
- **HTTP Health Check**:
  ```bash
  curl -fsS http://127.0.0.1:8080/ping
  ```
  Expected JSON: `{"message":"pong","success":true,"uptime":"..."}`

**Common Issues**:
- `TOKEN variable is empty` / `MONGO_DB_URI variable is empty`: Check `/opt/MeowGuardians/.env` exists and `EnvironmentFile=` in `/etc/systemd/system/meowguardians.service` points to it.
- `ACCESS_TOKEN_EXPIRED`: Regenerate your bot token via `@BotFather`, update `.env`, and run `sudo systemctl restart meowguardians`.
- MongoDB connection timeout: Verify your VPS IP is whitelisted in MongoDB Atlas Network Access.

---

## 12. Firewall & Security Hardening

Do **not** expose port `8080` publicly unless you put it behind a TLS reverse proxy (Nginx/Caddy):

```bash
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow OpenSSH
# Only if serving the Web UI via Nginx/Caddy:
# sudo ufw allow 80/tcp
# sudo ufw allow 443/tcp
sudo ufw enable
sudo ufw status
```

**Token Rotation**:
1. Revoke the old token in `@BotFather` (`/revoke`).
2. Update `TOKEN=` in `/opt/MeowGuardians/.env`.
3. Restart: `sudo systemctl restart meowguardians`.

---

## 13. Updating the Bot Safely

```bash
cd /opt/MeowGuardians
cp meowguardians meowguardians.bak
git pull origin main
go mod download
CGO_ENABLED=0 go build -ldflags="-s -w" -o meowguardians .
sudo systemctl restart meowguardians
sudo systemctl status meowguardians
```

---

## 14. Backup & Recovery

- **Config backup** (store securely offline, never in Git):
  ```bash
  cp /opt/MeowGuardians/.env ~/meowguardians.env.backup
  chmod 600 ~/meowguardians.env.backup
  ```
- **MongoDB backup** (with `mongodb-database-tools` installed):
  ```bash
  mongodump --uri="YOUR_MONGO_DB_URI" --out=/var/backups/meowguardians-$(date +%F)
  ```

---

## 15. Rollback & Removal

- **Rollback to previous binary**:
  ```bash
  cd /opt/MeowGuardians
  mv meowguardians.bak meowguardians
  sudo systemctl restart meowguardians
  ```
- **Complete removal**:
  ```bash
  sudo systemctl stop meowguardians
  sudo systemctl disable meowguardians
  sudo rm -f /etc/systemd/system/meowguardians.service
  sudo systemctl daemon-reload
  sudo rm -rf /opt/MeowGuardians
  ```
