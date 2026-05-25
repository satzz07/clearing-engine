# Setup Guide — Crypto Clearing & Settlement Engine

This guide walks through installing every prerequisite needed to run the project locally, from a clean machine. Follow the sections relevant to your operating system.

---

## What You Need

| Tool | Minimum Version | Required For |
|---|---|---|
| Go | 1.22+ | Building and running the service |
| Docker | Latest stable | Running PostgreSQL + containerized app |
| Docker Compose | v2.x (bundled with Docker Desktop) | Local dev environment |
| Make | Any | Convenience commands (`make run`, `make test`) |
| golang-migrate CLI | v4.x | Running database migrations |
| Git | Any | Cloning the repository |
| jq | Any | Pretty-printing JSON in curl examples (optional but recommended) |
| minikube | Latest | Kubernetes local cluster (optional — only needed for K8s deployment) |
| kubectl | Latest | Kubernetes CLI (optional — only needed for K8s deployment) |

> **Minimum setup to run the project:** Go + Docker + Docker Compose + Make + golang-migrate.
> Everything else is optional.

---

## Quick Check — See What You Already Have

Run this to check which tools are already installed:

```bash
go version          # need 1.22+
docker --version
docker compose version
make --version
migrate --version
git --version
jq --version
minikube version    # optional
kubectl version     # optional
```

---

## 1. Go

### macOS

```bash
# Option A: Homebrew (recommended)
brew install go

# Option B: Direct download
# Go to https://go.dev/dl/ and download the .pkg installer for macOS
# Run the installer — Go will be available at /usr/local/go
```

### Linux (Ubuntu / Debian)

```bash
# Download the latest Go tarball (replace 1.22.0 with latest from https://go.dev/dl/)
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz

# Remove any existing Go installation and extract
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz

# Add Go to your PATH — add this to ~/.bashrc or ~/.zshrc
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

### Windows

```powershell
# Option A: winget
winget install GoLang.Go

# Option B: Direct download
# Go to https://go.dev/dl/ and download the .msi installer
# Run it — Go will be added to PATH automatically
```

### Verify

```bash
go version
# Expected: go version go1.22.x linux/amd64  (or darwin/arm64, windows/amd64)

# Check GOPATH is set (needed for global tools)
go env GOPATH
# Expected: /home/youruser/go  (or similar)

# Make sure $GOPATH/bin is in your PATH — add to ~/.bashrc or ~/.zshrc if missing
export PATH=$PATH:$(go env GOPATH)/bin
```

---

## 2. Docker and Docker Compose

Docker Desktop bundles the Docker engine, Docker Compose v2, and a GUI. It is the easiest way to get started on macOS and Windows. On Linux, install Docker Engine directly.

### macOS

```bash
# Option A: Homebrew
brew install --cask docker

# Then launch Docker Desktop from Applications
# Wait for the whale icon in the menu bar to stop animating

# Option B: Direct download
# https://www.docker.com/products/docker-desktop/
```

### Linux (Ubuntu / Debian)

```bash
# Remove old versions if any
sudo apt-get remove docker docker-engine docker.io containerd runc

# Install dependencies
sudo apt-get update
sudo apt-get install -y ca-certificates curl gnupg

# Add Docker's GPG key
sudo install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg \
  | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
sudo chmod a+r /etc/apt/keyrings/docker.gpg

# Add Docker repository
echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] \
  https://download.docker.com/linux/ubuntu \
  $(. /etc/os-release && echo "$VERSION_CODENAME") stable" \
  | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

# Install Docker Engine + Compose plugin
sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io \
  docker-buildx-plugin docker-compose-plugin

# Allow running docker without sudo (log out and back in after this)
sudo usermod -aG docker $USER
```

### Windows

```powershell
# Option A: winget
winget install Docker.DockerDesktop

# Option B: Direct download
# https://www.docker.com/products/docker-desktop/
# Run the installer — Docker Compose is bundled
```

### Verify

```bash
docker --version
# Expected: Docker version 26.x.x

docker compose version
# Expected: Docker Compose version v2.x.x

# Quick smoke test
docker run --rm hello-world
# Expected: "Hello from Docker!" message
```

> **Linux note:** If you see `permission denied` on Docker commands, run `newgrp docker` or log out and back in for the group change to take effect.

---

## 3. Make

### macOS

```bash
# Already installed with Xcode Command Line Tools
xcode-select --install

# Or via Homebrew
brew install make
```

### Linux (Ubuntu / Debian)

```bash
sudo apt-get update && sudo apt-get install -y make
```

### Windows

```powershell
# Option A: winget (via GnuWin32)
winget install GnuWin32.Make

# Option B: via Chocolatey
choco install make

# Option C: Use WSL2 (recommended on Windows — gives a full Linux environment)
# Install WSL2: https://learn.microsoft.com/en-us/windows/wsl/install
wsl --install
# Then use Ubuntu inside WSL2 and follow the Linux instructions above
```

### Verify

```bash
make --version
# Expected: GNU Make 4.x
```

---

## 4. golang-migrate CLI

Used to run the SQL migration files that create the database tables.

### macOS

```bash
brew install golang-migrate
```

### Linux

```bash
# Download the binary directly
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz \
  | tar xvz

# Move to a directory in your PATH
sudo mv migrate /usr/local/bin/migrate
sudo chmod +x /usr/local/bin/migrate
```

### Windows

```powershell
# Via Scoop
scoop install migrate

# Or download the binary from:
# https://github.com/golang-migrate/migrate/releases
# Extract migrate.exe and add its folder to PATH
```

### Via Go install (all platforms)

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Make sure $GOPATH/bin is in PATH (see Go section above)
migrate --version
```

### Verify

```bash
migrate --version
# Expected: v4.17.x
```

---

## 5. Git

### macOS

```bash
# Already installed with Xcode Command Line Tools
xcode-select --install

# Or via Homebrew
brew install git
```

### Linux (Ubuntu / Debian)

```bash
sudo apt-get update && sudo apt-get install -y git
```

### Windows

```powershell
winget install Git.Git
# Or download from https://git-scm.com/download/win
```

### Verify

```bash
git --version
# Expected: git version 2.x.x
```

---

## 6. jq (optional but recommended)

`jq` pretty-prints JSON in the terminal. All curl examples in the README pipe through `jq` for readable output.

### macOS

```bash
brew install jq
```

### Linux (Ubuntu / Debian)

```bash
sudo apt-get update && sudo apt-get install -y jq
```

### Windows

```powershell
winget install jqlang.jq
# Or download from https://jqlang.github.io/jq/download/
```

### Verify

```bash
echo '{"status":"ok"}' | jq .
# Expected:
# {
#   "status": "ok"
# }
```

---

## 7. minikube (optional — Kubernetes deployment only)

Only needed if you want to deploy to a local Kubernetes cluster. Skip this if you are using Docker Compose.

### macOS

```bash
brew install minikube

# minikube needs a driver — Docker is the easiest (already installed above)
minikube config set driver docker
```

### Linux

```bash
# Download the binary
curl -LO https://storage.googleapis.com/minikube/releases/latest/minikube-linux-amd64

# Install it
sudo install minikube-linux-amd64 /usr/local/bin/minikube
rm minikube-linux-amd64

# Set Docker as the driver
minikube config set driver docker
```

### Windows

```powershell
winget install Kubernetes.minikube
# Or download from https://minikube.sigs.k8s.io/docs/start/
```

### Verify

```bash
minikube version
# Expected: minikube version: v1.x.x

# Start a cluster to confirm it works
minikube start
# Expected: "Done! kubectl is now configured to use "minikube" cluster"

# Stop it for now
minikube stop
```

> **minikube requires a driver.** Docker (already installed) works on all platforms and is the recommended choice. Alternatively you can use VirtualBox or HyperKit on macOS, Hyper-V on Windows.

---

## 8. kubectl (optional — Kubernetes deployment only)

### macOS

```bash
brew install kubectl
```

### Linux

```bash
# Download the latest release
curl -LO "https://dl.k8s.io/release/$(curl -sL https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"

# Install
sudo install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl
rm kubectl
```

### Windows

```powershell
winget install Kubernetes.kubectl
```

### Via Docker Desktop (macOS / Windows)

Docker Desktop ships with `kubectl` built in. Enable it under:
`Docker Desktop → Settings → Kubernetes → Enable Kubernetes`

### Verify

```bash
kubectl version --client
# Expected: Client Version: v1.x.x
```

---

## Post-Install: PATH Checklist

After installing everything, confirm these are all on your `PATH`:

```bash
which go        # /usr/local/go/bin/go  or  /opt/homebrew/bin/go
which docker    # /usr/local/bin/docker
which make      # /usr/bin/make
which migrate   # /usr/local/bin/migrate  or  ~/go/bin/migrate
which git       # /usr/bin/git
which jq        # /usr/bin/jq  (optional)
which minikube  # /usr/local/bin/minikube  (optional)
which kubectl   # /usr/local/bin/kubectl   (optional)
```

If any `which` command returns nothing, the tool is not on your PATH.

**Fix on macOS / Linux** — add to `~/.bashrc` or `~/.zshrc`:

```bash
export PATH=$PATH:/usr/local/go/bin        # Go
export PATH=$PATH:$(go env GOPATH)/bin     # Go tools (migrate, etc.)
```

Then reload:

```bash
source ~/.bashrc   # or source ~/.zshrc
```

---

## Full Environment Verification

Run this one-liner to check every tool at once:

```bash
echo "=== Environment Check ===" && \
go version && \
docker --version && \
docker compose version && \
make --version | head -1 && \
migrate --version && \
git --version && \
jq --version && \
echo "=== All checks passed ==="
```

Expected output (versions may differ):
```
=== Environment Check ===
go version go1.22.3 linux/amd64
Docker version 26.1.0, build a5ee5b1
Docker Compose version v2.27.0
GNU Make 4.3
v4.17.0
git version 2.43.0
jq-1.7.1
=== All checks passed ===
```

---

## Now You Are Ready

Once all tools are installed:

```bash
# Clone the repo
git clone https://github.com/yourusername/clearing-engine
cd clearing-engine

# Copy environment config
cp .env.example .env

# Start the app and database
docker-compose up -d

# Run database migrations
make migrate

# Verify everything is up
curl -s http://localhost:8080/health | jq .
# Expected: { "status": "ok", "db": "ok", "uptime": "2s" }
```

You are now ready to follow the full testing walkthrough in [README.md](./README.md).

---

## Troubleshooting

### `docker: permission denied`
```bash
sudo usermod -aG docker $USER
newgrp docker
# or log out and back in
```

### `migrate: command not found` after `go install`
```bash
# Add Go bin to PATH
export PATH=$PATH:$(go env GOPATH)/bin
echo 'export PATH=$PATH:$(go env GOPATH)/bin' >> ~/.bashrc
source ~/.bashrc
```

### `docker-compose: command not found` (old v1 syntax)
```bash
# Use the v2 command with a space
docker compose up -d   # ✓ correct (v2)
docker-compose up -d   # ✗ old v1 — not installed
```

### `minikube start` fails with `Exiting due to DRV_NOT_HEALTHY`
```bash
# Make sure Docker is running first
docker info

# Reset minikube state if needed
minikube delete
minikube start --driver=docker
```

### Port 5432 already in use
```bash
# Check what is using the port
sudo lsof -i :5432

# Stop a local postgres if running
sudo systemctl stop postgresql   # Linux
brew services stop postgresql    # macOS

# Or change the mapped port in docker-compose.yml
ports:
  - "5433:5432"   # map to 5433 on host instead

# Then update DATABASE_URL in .env
DATABASE_URL=postgres://clearing:secret@localhost:5433/clearing?sslmode=disable
```

### Port 8080 already in use
```bash
# Check what is using the port
sudo lsof -i :8080

# Change the port in .env
PORT=9090

# And in docker-compose.yml
ports:
  - "9090:8080"
```

---

*Sathvik Allundi · 2025*
