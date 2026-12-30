# OpsVault

```text
 ██████╗ ██████╗ ███████╗██╗   ██╗ █████╗ ██╗   ██╗██╗  ████████╗
██╔═══██╗██╔══██╗██╔════╝██║   ██║██╔══██╗██║   ██║██║  ╚══██╔══╝
██║   ██║██████╔╝███████╗██║   ██║███████║██║   ██║██║     ██║   
██║   ██║██╔═══╝ ╚════██║╚██╗ ██╔╝██╔══██║██║   ██║██║     ██║   
╚██████╔╝██║     ███████║ ╚████╔╝ ██║  ██║╚██████╔╝███████╗██║   
 ╚═════╝ ╚═╝     ╚══════╝  ╚═══╝  ╚═╝  ╚═╝ ╚═════╝ ╚══════╝╚═╝   
```

<p align="center">
  <a href="https://github.com/chenxi2015/opsvault/releases"><img src="https://img.shields.io/github/v/release/chenxi2015/opsvault?style=flat-square&logo=github" alt="Release"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.26.4-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/chenxi2015/opsvault?style=flat-square" alt="License"></a>
  <a href="https://github.com/chenxi2015/opsvault/actions/workflows/release.yml"><img src="https://img.shields.io/github/actions/workflow/status/chenxi2015/opsvault/release.yml?style=flat-square&logo=githubactions&logoColor=white&label=release" alt="Release Workflow"></a>
  <img src="https://img.shields.io/badge/Platform-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey?style=flat-square" alt="Platform">
  <img src="https://img.shields.io/badge/Docker%20%26%20K3s-Supported-2496ED?style=flat-square&logo=docker&logoColor=white" alt="Docker & K3s">
  <a href="https://github.com/chenxi2015/opsvault/stargazers"><img src="https://img.shields.io/github/stars/chenxi2015/opsvault?style=flat-square&logo=github" alt="Stars"></a>
</p>

<p align="center">
  <strong>English</strong> | <a href="README_ZH.md">简体中文</a>
</p>

OpsVault is an all-in-one operations toolkit tailored for CentOS 7 / CentOS Stream, providing:

- Hierarchical CLI built on `cobra` + `viper`
- Interactive TUI built on `bubbletea` + `lipgloss`
- Middleware driver framework powered by the Docker SDK
- Built-in source-compiled Nginx binary driver

## AI Agent Skills Integration (`opsvault-skill`)

If you use an AI coding assistant that supports the Agent Skills specification (such as Claude Code, Codex, Cursor, Antigravity, etc.), you can install the official [`opsvault-skill`](https://github.com/chenxi2015/opsvault-skill). It enables your AI agent to operate the `opsvault` CLI through natural language for middleware deployment, Nginx vhost/SSL management, Ansible cluster orchestration, and troubleshooting.

### 1. Installation

- **Option 1: Install via `skills` CLI (Recommended)**

  ```bash
  npx skills add https://github.com/chenxi2015/opsvault-skill
  ```

- **Option 2: Manual Git Clone**

  ```bash
  git clone https://github.com/chenxi2015/opsvault-skill.git ~/.agents/skills/opsvault
  ```

  > [!TIP]
  > If your AI tool reads skills from a tool-specific directory (e.g., `~/.claude/skills/opsvault` for Claude Code), clone or symlink the repository into that directory.

### 2. Capabilities & Safety Guardrails

- **Natural Language Operations**: Ask the AI agent directly to install, start, stop, or upgrade middleware, configure Nginx `vhost`s and Let's Encrypt SSL certificates, run `opsvault doctor`, execute `ansible` cluster operations, inspect K3s resources, or back up and migrate configurations.
- **Mandatory Confirmation for Sensitive Actions**: Built-in safety rules require explicit user confirmation before executing destructive or high-impact commands—including `uninstall`, `--purge`, deleting `vhost`s or SSL certificates, production-targeted operations (`-e prod` / `--group all`), and config restore/migration—by first presenting the exact command and blast radius.

## Current Capabilities

- Complete command tree:
  - `opsvault tui` (Full-featured interactive terminal console with dynamic config editing)
  - `opsvault init` (Export default configuration files and launch dynamic service selection wizard)
  - `opsvault reconfig` (Lossless config sync and reorganization with automatic backup, preserving existing credentials)
  - `opsvault upgrade` (Online release check, atomic in-place self-upgrade, and incremental config merge)
  - `opsvault version` (Inspect current version, target platform, and Go runtime info)
  - `opsvault doctor` (System and runtime environment diagnostics)
  - `opsvault nginx ...` (Nginx source compilation and vhost/SSL management)
  - `opsvault mysql ...` (MySQL relational database)
  - `opsvault redis ...` (Redis in-memory cache and persistence)
  - `opsvault postgres ...` (PostgreSQL relational database)
  - `opsvault milvus ...` (Milvus vector database in Standalone mode)
  - `opsvault qdrant ...` (Qdrant vector database with API Key authentication)
  - `opsvault ollama ...` (Ollama local LLM / Embedding inference engine)
  - `opsvault kafka ...` (Kafka message broker in KRaft mode)
  - `opsvault rocketmq ...` (RocketMQ message broker with integrated NameServer+Broker)
  - `opsvault rabbitmq ...` (RabbitMQ message broker with Management UI)
  - `opsvault minio ...` (MinIO object storage with built-in Console)
  - `opsvault prometheus ...` (Prometheus monitoring service)
  - `opsvault grafana ...` (Grafana observability dashboard)
  - `opsvault node-exporter ...` (Node Exporter host metrics collector)
  - `opsvault nacos ...` (Nacos service discovery and configuration center)
  - `opsvault elk ...` (ELK logging stack)
  - `opsvault gitlab ...` (GitLab code hosting platform)
  - `opsvault jenkins ...` (Jenkins CI/CD automation server)
  - `opsvault k8s ...` (Lightweight K3s Kubernetes cluster and Kuboard dashboard)
  - `opsvault bak ...` (Configuration backup and restore)
  - `opsvault migrate ...` (Cross-host service migration and engine conversion)
  - `opsvault ansible ...` (Multi-host connectivity checks, inspection, automated deployment, binary push, and cleanup)
- Global configuration loading with embedded default templates (`//go:embed` single-binary self-contained)
- Unified `driver.ServiceDriver` interface and `ServiceStatus` state model
- Docker network & base driver wrapper (dedicated `opsvault-net` bridge)
- Nginx source download, compilation, systemd unit, and base configuration generation
- Rich interactive BubbleTea TUI panels
- Automated unit tests and cross-platform Makefile build targets

## Quick Installation & Self-Upgrade

### 1. Install on Linux or macOS

```bash
curl -fsSL https://raw.githubusercontent.com/chenxi2015/opsvault/main/scripts/install.sh | bash
```

This installs the latest release. The script detects your architecture, switches mirrors if the download fails, verifies the package SHA256, and initializes the configuration.

<details>
<summary>Can't reach GitHub? Download and verify the installer using mirrors</summary>

This tries GitHub, `gh-proxy.com`, `gh-proxy.org`, and `ghproxy.com` in order. The script runs only if its SHA256 matches the value below.

<!-- install-sh:start -->
```bash
(
  url=https://raw.githubusercontent.com/chenxi2015/opsvault/main/scripts/install.sh
  sha=527368d64a990446f4a2b770d1afe1237b048ff122f1c86b4d7bce9b84e25c5f
  file=$(mktemp) || exit 1
  trap 'rm -f "$file"' EXIT
  for proxy in "" https://gh-proxy.com/ https://gh-proxy.org/ https://ghproxy.com/; do
    if curl -fsSL --proto '=https' --connect-timeout 5 --max-time 15 -o "$file" "$proxy$url" &&
       digest=$(sha256sum "$file" 2>/dev/null || shasum -a 256 "$file") &&
       [ "${digest%% *}" = "$sha" ]; then
      bash "$file"
      exit $?
    fi
    echo "Download or SHA256 check failed: $proxy$url" >&2
  done
  exit 1
)
```
<!-- install-sh:end -->

To pin a version and directory, replace `bash "$file"` above with `bash "$file" --version v0.1.12 --install-dir /data/opsvault`.

</details>

- **Linux (root)** installs to `/data/opsvault` by default (binary at `/data/opsvault/bin/opsvault`, config at `/data/opsvault/configs/default.yaml`, symlinked to `/usr/local/bin/opsvault`).
- **macOS / non-root user** installs to `~/.opsvault` by default (config at `~/.opsvault/configs/default.yaml`).

### 2. Install with Windows PowerShell

```powershell
irm https://raw.githubusercontent.com/chenxi2015/opsvault/main/scripts/install.ps1 | iex
```

On Windows 10/11 (amd64), the installer uses `%USERPROFILE%\.opsvault`, updates your user `PATH`, and initializes the configuration.

<details>
<summary>Can't reach GitHub? Download and verify the installer using mirrors</summary>

```powershell
& {
    $url = 'https://raw.githubusercontent.com/chenxi2015/opsvault/main/scripts/install.ps1'
    $sha = '4084cdf3c64f941c219d8e86418629006dcc6bf8847f0e7a00aafd7f09e44a82'
    $file = [IO.Path]::GetTempFileName()
    try {
        foreach ($proxy in '', 'https://gh-proxy.com/', 'https://gh-proxy.org/', 'https://ghproxy.com/') {
            try {
                Invoke-WebRequest "$proxy$url" -OutFile $file -UseBasicParsing -TimeoutSec 15 -ErrorAction Stop
                if ((Get-FileHash $file -Algorithm SHA256).Hash -eq $sha) { break }
            } catch { Write-Warning $_ }
            Write-Warning "Download or SHA256 check failed: $proxy$url"
        }
        if ((Get-FileHash $file -Algorithm SHA256).Hash -ne $sha) { throw 'No verified installer found.' }
        & ([scriptblock]::Create([IO.File]::ReadAllText($file)))
    } finally { Remove-Item -LiteralPath $file -Force }
}
```

To specify a version and directory, set `$env:OPSVAULT_VERSION = 'v0.1.12'` and `$env:OPSVAULT_INSTALL_DIR = 'D:\opsvault'` before running the block.

</details>

> [!NOTE]
> Windows supports the local CLI/TUI, configuration management, and Docker-based middleware via **Docker Desktop**. Commands requiring native Linux environments such as `nginx` and `k8s` only apply to Linux servers, and multi-host `ansible` is recommended under WSL2.

### 3. Online Version Check & Self-Upgrade (`opsvault upgrade`)

Machines with `opsvault` installed can upgrade or roll back directly using the built-in self-update command:

```bash
# Check current version and runtime platform
opsvault version

# Check for new releases only (prints Release Notes without replacing the binary)
opsvault upgrade --check

# Upgrade to the latest stable release
opsvault upgrade

# Upgrade or roll back to a specific version tag
opsvault upgrade --tag v0.1.0

# Force re-download and replace the binary (--force does not overwrite your config file)
opsvault upgrade --force
```

Self-upgrades use the same three default mirrors as the installer. If the configuration still contains the previous default list unchanged, the updater uses the new mirrors at runtime. Custom lists and local configuration files are preserved.

The updater probes the mirrors in `system.github_proxies` and GitHub directly in parallel. It tries sources in the order they finish sending the first 64 KiB. Every 5 seconds it checks throughput. If the rate falls below 64 KiB/s and another source is ready, the download starts over from that source. An interval with no data ends the attempt. Use `--debug` for probe and retry details.

The updater prefers a verified `.tar.gz` (Linux and macOS) or `.zip` (Windows) and extracts only the platform executable. It can fall back to the standalone binary. If no source returns `checksums.txt`, it retains the legacy behavior of warning and downloading the standalone binary without verification.

> [!TIP]
> After an upgrade, OpsVault runs `opsvault reconfig --dry-run` if a local `default.yaml` exists. Review the differences and run `opsvault reconfig` to merge new settings.

## Configuration Initialization & Lossless Sync (`opsvault init` / `opsvault reconfig`)

OpsVault embeds full `default.yaml` and `ansible.yaml` templates inside the binary via Go `embed`. Even with a single standalone binary, you can export or upgrade configuration files at any time:

```bash
# Generate default.yaml and ansible.yaml only (does not overwrite existing files by default)
opsvault init --config-only

# Specify output directory or force reset to defaults (--force also creates a timestamped backup first)
opsvault init --config-only --config-dir /data/opsvault/configs --force

# Launch the interactive TUI wizard to select and install middleware
opsvault init

# Lossless config reorganization: backs up default.yaml, preserves all credentials/comments, appends missing fields
opsvault reconfig

# Preview new fields to be added without writing to disk or creating backups
opsvault reconfig --dry-run
```

Configuration file search precedence:

1. Explicit flag: `opsvault --config /path/to/config.yaml ...`
2. Current working directory: `./configs/default.yaml`, `./default.yaml`
3. Executable directory or parent config directory: `<install_dir>/configs/default.yaml`
4. User & global directories: `~/.opsvault/configs/default.yaml`, `/data/opsvault/configs/default.yaml`, `/etc/opsvault/default.yaml`

### Automatic Random Password Generation

To ensure secure defaults for databases and middleware:
- If a password field in `default.yaml` is left empty (e.g., `mysql.root_password: ""`, `redis.password: ""`, `postgres.password: ""`, `rabbitmq.admin_pwd: ""`, or `minio.root_password: ""`) and no custom password is passed via CLI/TUI, OpsVault **automatically generates a 20-character strong random password**.
- The generated password is **automatically persisted back into the config file**, ensuring consistent credential reads for subsequent `status`, `credentials`, restart, or container recreation operations.

### GitLab Initial Password Lookup & Reset Guide

For GitLab credential management:

1. **View the initial root password** (valid within 24 hours of first install if unchanged):
   - **Via OpsVault status command**:
     ```bash
     opsvault gitlab status
     ```
   - **Via Docker CLI**:
     ```bash
     docker exec -it gitlab cat /etc/gitlab/initial_root_password
     ```
   - **Via host-mounted file** (default path `/data/opsvault/gitlab/config/initial_root_password`):
     ```bash
     cat /data/opsvault/gitlab/config/initial_root_password
     ```

2. **Reset password when forgotten or changed (no reinstall needed)**:
   - One-line CLI reset for `root`:
     ```bash
     docker exec -it gitlab gitlab-rake "gitlab:password:reset[root]"
     ```
   - Or reset manually via the GitLab Rails console:
     ```bash
     docker exec -it gitlab gitlab-rails console -e production
     # Inside the interactive console:
     # user = User.find_by(username: 'root')
     # user.password = 'YourNewPassword123'
     # user.password_confirmation = 'YourNewPassword123'
     # user.save!
     ```

> [!NOTE]
> **Security Best Practice**: Do not hardcode user login passwords in `default.yaml` or write them into `audit.log`. Initial passwords live in a temporary credential file, and updated passwords are stored encrypted in GitLab's internal database.

## AI & Vector Database Services

OpsVault natively integrates popular open-source vector databases and local LLM inference engines with full lifecycle management:

### 1. Milvus Vector Database (Docker Standalone)

Uses the official standalone embedded mode (with built-in etcd and local filesystem persistence), ready out of the box:

```bash
# Install and start Milvus standalone
opsvault milvus install

# Lifecycle controls
opsvault milvus start
opsvault milvus stop
opsvault milvus restart
opsvault milvus status

# Logs and version upgrade
opsvault milvus log
opsvault milvus upgrade --tag v2.4.15

# Uninstall (use --purge to remove host-mounted data)
opsvault milvus uninstall [--purge]
```

- **Default Ports**: `19530` (gRPC / RESTful API), `9091` (Metrics / Healthz)
- **Mount Path**: `/data/opsvault/milvus/data` -> `/var/lib/milvus`

### 2. Qdrant Vector Database (Docker)

Lightweight and high-performance Rust vector database with a built-in Web Dashboard:

```bash
# Install Qdrant (supports --api-key for access control)
opsvault qdrant install [--api-key your_secret_key]

# Lifecycle management
opsvault qdrant start
opsvault qdrant stop
opsvault qdrant restart
opsvault qdrant status
opsvault qdrant log
opsvault qdrant upgrade --tag v1.13.0
opsvault qdrant uninstall [--purge]
```

- **Default Ports**: `6333` (REST API / Web Dashboard), `6334` (gRPC)
- **Mount Path**: `/data/opsvault/qdrant/storage`

### 3. Ollama Local Inference Engine (Docker)

Local LLM and Embedding inference server providing an OpenAI-compatible API:

```bash
opsvault ollama install
opsvault ollama start
opsvault ollama stop
opsvault ollama status
opsvault ollama log
opsvault ollama upgrade --tag latest
opsvault ollama uninstall [--purge]
```

- **Default Port**: `11434` (HTTP API / OpenAI Compatible Base URL `/v1`)
- **Mount Path**: `/data/opsvault/ollama/models`

## Kubernetes Cluster & Dashboard (`k8s`)

One-click single-node / edge Kubernetes distribution powered by lightweight K3s:

```bash
# Install lightweight Kubernetes cluster
opsvault k8s install

# Deploy and access Web management UI (e.g. Kuboard)
opsvault k8s dashboard

# Inspect cluster status and core resources
opsvault k8s status
opsvault k8s get nodes
opsvault k8s get pods

# Cluster diagnostics and uninstall
opsvault k8s doctor
opsvault k8s uninstall [--purge]
```

## Service Asset Migration (`migrate`)

Supports cross-host group data synchronization and runtime engine conversion:

```bash
# Cross-host migration: sync mysql config and data from test_servers to prod_servers
opsvault migrate host --service mysql --source test_servers --target prod_servers --sync-data

# Engine conversion: migrate a Docker-based service to Kubernetes
opsvault migrate engine --service redis --from docker --to k8s

# Check current migration task status and progress
opsvault migrate status
```

## Configuration Backup & Restore (`bak`)

`opsvault bak` backs up and restores middleware configuration files (such as `my.cnf`, `redis.conf`, Nginx `conf/`, etc.) along with the global `default.yaml`.

### 1. Create Backup
Backups are named `backup_YYYYMMDD_HHMMSS` by default, or you can specify a custom name and description.

```bash
# Back up all service configs and global config
opsvault bak create --desc "Initial system config backup"

# Back up specific services only (e.g. mysql and nginx)
opsvault bak create mysql nginx --name my-init-backup
```

### 2. List Backups
```bash
opsvault bak list
```

### 3. Restore Configuration
Prompts for confirmation before restoring, or use `-f` to force overwrite.

```bash
# Restore all service configs from a backup
opsvault bak restore my-init-backup

# Restore only nginx config from a backup
opsvault bak restore my-init-backup nginx

# Force restore without interactive confirmation
opsvault bak restore my-init-backup -f
```

### 4. Delete Backup
```bash
opsvault bak delete my-init-backup
```

## Nginx Service & Virtual Host Management

OpsVault includes a production-ready Nginx vhost config generator (isolated access/error logs, security headers, Let's Encrypt ACME verification, and WebSocket proxying):

```bash
# 1. Basic lifecycle management
opsvault nginx install
opsvault nginx start
opsvault nginx status

# 2. Add a static website vhost
opsvault nginx vhost add --domain web.example.com --root /data/wwwroot/web

# 3. Add a reverse proxy vhost (supports --proxy / -p)
# Automatically maps local port 8080 to proxy_pass http://127.0.0.1:8080;
opsvault nginx vhost add --domain api.example.com --proxy 8080

# Or specify an explicit backend URL
opsvault nginx vhost add --domain service.example.com --proxy http://127.0.0.1:9000

# 4. Apply for a Let's Encrypt SSL certificate and enable HTTPS
opsvault nginx ssl apply --domain api.example.com
```

## Build & Test

A standard `Makefile` is included for local builds and cross-platform compilation:

```bash
# 1. Run unit tests
go test ./...

# 2. Quick local build
make build                  # Compile binary for current platform to bin/opsvault

# 3. Cross-platform builds (output to bin/)
make build-linux            # Linux (amd64) binary (production server target)
make build-darwin-arm64     # macOS (Apple Silicon)
make build-darwin-amd64     # macOS (Intel)
make build-windows          # Windows (amd64)
make build-all              # Build binaries for all supported platforms

# 4. Code quality & cleanup
make fmt                    # Run go fmt
make vet                    # Run go vet
make clean                  # Clean bin/ directory
```

## Core Architecture Highlights

- **Unified Driver Abstraction (`driver.ServiceDriver`)**: Defines a standard lifecycle interface (`Install` / `Start` / `Stop` / `Restart` / `Uninstall` / `Upgrade` / `Status`), cleanly decoupling CLI/TUI layers from underlying Docker/Binary/K8s drivers.
- **CLI Factory Pattern (`cmd/common/factory.go`)**: All 18+ middleware commands assemble their lifecycle subcommands via a shared factory, eliminating boilerplate and allowing new services to be added in just a few lines.
- **Dedicated Docker Bridge & Standardized Persistence**: All containerized services join the `opsvault-net` (`172.28.0.0/16`) bridge for inter-container communication, with host data persisted under `/data/opsvault/{service}` and optional `--purge` cleanup.
- **Native AI & Vector DB Ecosystem**: Built-in support for Milvus (Standalone), Qdrant, and Ollama with automated health probes and formatted credential cards.
- **Built-in Nginx Binary Orchestration**: Pure Go orchestration downloads and compiles Nginx/PCRE/OpenSSL from source, configuring Systemd units and Logrotate automatically.
- **Center-to-Edge Collaboration**: Combines `ansible push` and batch orchestration so managed nodes can run `opsvault tui` locally for on-site diagnostics.

## Notes

The current release establishes the core infrastructure and command/driver architecture:

- Complete hierarchical command tree
- Decoupled driver and command layers
- Unified Docker operations via `pkg/dockercli`
- Unified Nginx operations via Binary Driver

Areas for continued refinement:

- Fine-grained Docker container creation flags and health check tuning
- Live RocketMQ dead-letter queue statistics
- Deeper Nginx vhost/SSL integration and HTTPS redirect rules
- Real-time TUI state synchronization with drivers
- Expanded unit test coverage

## Ansible Batch Multi-Host Operations (`ansible`)

The `opsvault ansible` command group lets you run connectivity checks, ad-hoc shell commands, multi-host diagnostics, and one-click middleware deployments from a local control machine (e.g., your MacBook) across multiple remote servers.

### 1. Prerequisites

*   **Control Machine (e.g., MacBook)**: Requires `ansible` and `ansible-playbook`.
    ```bash
    # Install on macOS via Homebrew
    brew install ansible
    ```
*   **Managed Remote Servers**: Only SSH and Python are required—**no** Ansible agent or client installation needed.
*   **Inventory Configuration**:

    Ansible uses a dedicated config file. Copy `configs/ansible.example.yaml` to `configs/ansible.yaml`:

    ```bash
    cp configs/ansible.example.yaml configs/ansible.yaml
    ```

    Then configure host groups, IPs, SSH ports, users, and passwords/private keys in `configs/ansible.yaml`:

    ```yaml
    ansible:
      bin_path: "ansible"
      playbook_bin_path: "ansible-playbook"
      temp_dir: "./ansible_tmp"                     # Temp directory for generated inventory files
      inventory:
        groups:
          - name: "db_servers"
            hosts:
              - ip: "192.168.1.10"
                port: 22
                user: "root"
                ssh_password: "YourPassword"         # Fill in for password auth
                ssh_private_key: "/Users/yourname/.ssh/id_rsa" # Absolute path for key auth
                python_interpreter: "/usr/bin/python3"         # Remote Python path
    ```

### 1.2 Multi-Environment Configuration & Switching

The Ansible command group supports multiple environments via `-e` or `--env`:

1. **Test Environment**:
   Copy to `configs/ansible.test.yaml` and fill in your test hosts:
   ```bash
   cp configs/ansible.example.yaml configs/ansible.test.yaml
   ```
   Run with `-e test`:
   ```bash
   opsvault ansible ping -e test --group db_servers
   ```

2. **Production Environment**:
   Copy to `configs/ansible.prod.yaml` and fill in your production hosts:
   ```bash
   cp configs/ansible.example.yaml configs/ansible.prod.yaml
   ```
   Run with `-e prod`:
   ```bash
   opsvault ansible ping -e prod --group db_servers
   ```

> [!IMPORTANT]
> **Write Permissions on macOS Control Machines**:
> If `ansible.temp_dir` defaults to `/data/opsvault/ansible/tmp`, macOS may fail with `mkdir /data: read-only file system` because `/` is read-only.
> **Solution**: Set `ansible.temp_dir` in your `configs/ansible*.yaml` to a writable local path such as `./ansible_tmp` or `/tmp/ansible`.

### 2. Batch Operation Examples

*   **Batch Connectivity Test (`ping`)**:
    ```bash
    # Test SSH connectivity across all hosts in the group
    opsvault ansible ping --group my_servers
    ```
*   **Batch Ad-Hoc Shell Execution (`exec`)**:
    ```bash
    # Run ad-hoc commands concurrently across managed hosts
    opsvault ansible exec --cmd "uptime" --group my_servers
    ```
*   **List Host Groups & Inventory (`list`)**:
    Quickly inspect all configured server groups, target hosts, and auth methods for the active environment:
    ```bash
    opsvault ansible list
    ```
*   **Multi-Host Health Check (`doctor`)**:
    Collect CPU load, memory, disk usage, and Docker/Nginx status from remote nodes and render a Lipgloss table:
    ```bash
    opsvault ansible doctor --group my_servers
    ```
*   **Batch Middleware Deployment (`deploy`)**:
    Deploy middleware across remote hosts via Ansible Playbooks (supports `docker`, `mysql`, `redis`, `rabbitmq`, `nginx`, `minio`):
    ```bash
    # Batch deploy Redis containers with dedicated bridge networking and persistent volumes
    opsvault ansible deploy --service redis --group my_servers
    ```
    > [!NOTE]
    > When deploying `mysql`, `redis`, `rabbitmq`, or `minio` without an explicit password, OpsVault automatically generates a 20-character strong password via `credutil.GenPassword(20)`, deploys it across the cluster, and prints a styled credential card in the terminal.
*   **Push Binary & Config to Edge Nodes (`push`)**:
    Push a locally compiled Linux binary (e.g., `opsvault-linux-amd64`) and `default.yaml` to `/data/opsvault/bin` and `/configs` on remote hosts, creating a `/usr/local/bin/opsvault` symlink automatically:
    ```bash
    # Push binary and configuration to managed hosts
    opsvault ansible push --group my_servers --bin ./bin/opsvault-linux-amd64 --config-path ./configs/default.yaml
    ```
    **✨ Edge Collaboration**: Once pushed, SSH into any target node and run `opsvault tui` or `opsvault status` locally—enabling centralized batch automation with local on-node troubleshooting.
*   **Batch Uninstall & Cleanup (`uninstall`)**:
    Uninstall middleware or Docker Engine across remote clusters. Add `--purge` to wipe mounted data volumes and log directories:
    ```bash
    # Uninstall service containers/processes (preserves data volumes)
    opsvault ansible uninstall --service mysql --group my_servers

    # Deep purge (removes host mount directory /data/opsvault/rabbitmq as well)
    opsvault ansible uninstall --service rabbitmq --group my_servers --purge
    ```

## TUI Operations Console Guide

Run `opsvault tui` to launch the interactive OpsVault terminal console.

### Focus Areas & Switching

- The console has three focus areas: **Sidebar**, **Detail**, and **Drawer** (bottom drawer).
- Press **`Tab`** to cycle focus between currently visible areas.

### Global Navigation

- Press **`h` / `l`** or **`←` / `→`** to switch between top tabs: `Dashboard`, `Nginx`, `Docker`, `Doctor`, and `Config`.
- In the `5:Config` tab, left categories and right parameters are **dynamically mapped from Viper's loaded YAML config** (newly added middleware appears automatically), supporting interactive editing and saving of scalars, booleans, and `[]string` lists.
- Press **`Enter`** on a highlighted row in `Dashboard` to jump directly to its management sub-panel.
- Press **`q`** or **`Ctrl+C`** to exit the console.

### Quick Action Shortcuts

In `Dashboard`, `Docker`, or `Nginx` panels, select a service and press:

- **`s`**: Start service
- **`x`**: Stop service
- **`r`**: Restart service
- **`i`**: Install service
- **`l`**: View latest logs in the bottom drawer
- **`t`**: Toggle the bottom drawer to inspect recent task status and output
- **`d`**: Uninstall service / Delete vhost (**destructive action** — triggers a red confirmation prompt)
- **`esc`**: Cancel confirmation prompt or collapse the bottom drawer

### Resource Management Shortcuts (Nginx Panel)

In the Nginx panel's `VHosts` and `Certificates` modes:

- **VHosts (Virtual Host Management)**:
  - **`a`**: Add a new virtual host. Enter the domain name and confirm or customize the suggested root directory to generate the config and reload Nginx.
  - **`d`**: Delete the selected virtual host config (preserves the web root directory by default; requires `y` or `Enter` confirmation).
- **Certificates (SSL Certificate Management)**:
  - **`a`**: Apply for a Let's Encrypt certificate for a domain and enable HTTPS.
  - **`r`**: Renew the SSL certificate for the selected site.
  - **`d`**: Delete the SSL certificate and revert to HTTP.

