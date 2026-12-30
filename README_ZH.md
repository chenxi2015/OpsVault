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
  <a href="README.md">English</a> | <strong>简体中文</strong>
</p>

OpsVault 是一个面向 CentOS 7 / CentOS Stream 的运维工具箱，提供：

- 基于 `cobra` + `viper` 的分层 CLI
- 基于 `bubbletea` + `lipgloss` 的 TUI 入口
- 基于 Docker SDK 的中间件驱动骨架
- 内建源码编译的 Nginx 二进制驱动骨架

## AI Agent Skills 集成 (`opsvault-skill`)

如果您正在使用支持 Agent Skills 规范的 AI 编程助手（如 Claude Code、Codex、Cursor、Antigravity 等），可以配置官方配套的 [`opsvault-skill`](https://github.com/chenxi2015/opsvault-skill)，让 AI 直接通过自然语言安全地调用 `opsvault` CLI 进行中间件部署、Nginx 站点/证书管理、Ansible 集群编排与故障排查。

### 1. 安装配置

- **方式一：使用 `skills` CLI 一键安装（推荐）**

  ```bash
  npx skills add https://github.com/chenxi2015/opsvault-skill
  ```

- **方式二：手动克隆安装**

  ```bash
  git clone https://github.com/chenxi2015/opsvault-skill.git ~/.agents/skills/opsvault
  ```

  > [!TIP]
  > 若您使用的工具读取特定目录（如 Claude Code 的 `~/.claude/skills/opsvault`），可将仓库克隆或软链到对应的 skills 目录中。

### 2. 核心能力与安全约束

- **自然语言运维**：支持直接用自然语言让 AI 安装/启停/升级各类中间件、配置 Nginx `vhost` 与 Let's Encrypt SSL 证书、执行 `opsvault doctor` 体检、使用 `ansible` 批量操作集群、查看 K3s 资源以及备份迁移配置。
- **敏感操作二次确认铁律**：Skill 内置安全护栏，涉及 `uninstall`、`--purge`、删除 `vhost` / SSL 证书、生产环境（`-e prod` / `--group all`）变更、配置恢复与迁移等高危操作时，AI 会先列出完整命令与影响范围并等待您明确确认后才会执行。

## 当前已完成

- 完整命令树：
  - `opsvault tui` (全功能终端交互控制台，支持动态配置同步编辑)
  - `opsvault init` (一键导出默认配置文件与动态服务选择安装)
  - `opsvault reconfig` (无损配置同步与重整，自动备份并保留已有账号密码)
  - `opsvault upgrade` (在线检测新版本、原地原子自升级与配置自动增量合并)
  - `opsvault version` (查看当前版本、平台架构与 Go 运行时信息)
  - `opsvault doctor` (系统与运行环境体检诊断)
  - `opsvault nginx ...` (Nginx 二进制编译与 vhost/SSL 管理)
  - `opsvault mysql ...` (MySQL 关系型数据库)
  - `opsvault redis ...` (Redis 内存缓存与持久化)
  - `opsvault postgres ...` (PostgreSQL 关系型数据库)
  - `opsvault milvus ...` (Milvus 向量数据库，支持单机 Standalone)
  - `opsvault qdrant ...` (Qdrant 向量数据库，支持 API Key 认证)
  - `opsvault ollama ...` (Ollama 本地大模型/Embedding 推理引擎)
  - `opsvault kafka ...` (Kafka 消息队列，KRaft 模式)
  - `opsvault rocketmq ...` (RocketMQ 消息队列，一体化 Broker+NameServer)
  - `opsvault rabbitmq ...` (RabbitMQ 消息队列，含 Management 界面)
  - `opsvault minio ...` (MinIO 对象存储管理，内置 Console)
  - `opsvault prometheus ...` (Prometheus 监控服务)
  - `opsvault grafana ...` (Grafana 监控看板)
  - `opsvault node-exporter ...` (Node Exporter 系统指标采集)
  - `opsvault nacos ...` (Nacos 注册与配置中心)
  - `opsvault elk ...` (ELK 日志堆栈)
  - `opsvault gitlab ...` (GitLab 代码托管平台)
  - `opsvault jenkins ...` (Jenkins CI/CD 自动化流水线)
  - `opsvault k8s ...` (K3s 轻量级 Kubernetes 集群与 Kuboard 控制台)
  - `opsvault bak ...` (配置备份与恢复)
  - `opsvault migrate ...` (服务跨主机迁移与引擎转换)
  - `opsvault ansible ...` (多机批量连接、巡检、自动化部署、二进制分发与服务回收)
- 全局配置加载与内嵌默认配置模板（`//go:embed` 单二进制自包含）
- `driver.ServiceDriver` 统一接口与 `ServiceStatus` 状态结构
- Docker 网络/基础驱动封装（专属 `opsvault-net` 网桥）
- Nginx 源码下载、编译安装、systemd 与基础配置生成
- 丰富交互的 BubbleTea TUI 页面
- 自动化单测与全平台 Makefile 交叉编译构建支持

## 快速安装与自升级

### 1. Linux / macOS 一键安装

```bash
curl -fsSL https://raw.githubusercontent.com/chenxi2015/opsvault/main/scripts/install.sh | bash
```

默认安装最新版本。脚本自动识别架构，下载发布包时自动换源，校验 SHA256 后安装并初始化配置。

<details>
<summary>无法直连 GitHub？使用多镜像下载并校验安装脚本</summary>

依次尝试 GitHub、`gh-proxy.com`、`gh-proxy.org` 和 `ghproxy.com`。只有安装脚本的 SHA256 与下方预期值一致时才会执行。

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

指定版本和目录时，将上面的 `bash "$file"` 换成 `bash "$file" --version v0.1.12 --install-dir /data/opsvault`。

</details>

- **Linux (root)** 默认安装至 `/data/opsvault`（二进制位于 `/data/opsvault/bin/opsvault`，配置文件位于 `/data/opsvault/configs/default.yaml`，并自动软链至 `/usr/local/bin/opsvault`）。
- **macOS / 普通用户** 默认安装至 `~/.opsvault`（配置文件位于 `~/.opsvault/configs/default.yaml`）。

### 2. Windows PowerShell 一键安装

```powershell
irm https://raw.githubusercontent.com/chenxi2015/opsvault/main/scripts/install.ps1 | iex
```

Windows 10/11（amd64）默认安装到 `%USERPROFILE%\.opsvault`，自动更新用户 `PATH` 并初始化配置。

<details>
<summary>无法直连 GitHub？使用多镜像下载并校验安装脚本</summary>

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

如需指定版本和目录，在运行前设置 `$env:OPSVAULT_VERSION = 'v0.1.12'` 和 `$env:OPSVAULT_INSTALL_DIR = 'D:\opsvault'`。

</details>

> [!NOTE]
> Windows 本地支持 CLI/TUI、配置管理及配合 **Docker Desktop** 使用 Docker 类中间件；`nginx`、`k8s` 等依赖 Linux 原生环境的命令仅适用于 Linux 服务器，多机 `ansible` 建议在 WSL2 下使用。

### 3. 在线版本检测与一键自升级 (`opsvault upgrade`)

已安装 `opsvault` 的机器无需重新运行脚本，可直接通过内置自更新命令完成升级或版本回滚：

```bash
# 查看当前版本与运行平台
opsvault version

# 仅检查是否有新版本发布（输出 Release Notes，不替换二进制）
opsvault upgrade --check

# 升级到最新稳定版
opsvault upgrade

# 升级或回滚至指定版本 Tag
opsvault upgrade --tag v0.1.0

# 仅强制重新下载并替换二进制文件（--force 不会覆盖你的配置文件）
opsvault upgrade --force
```

自升级默认使用与安装脚本相同的三个镜像。如果配置仍是旧版完整的默认列表，新版会在运行时自动换用新镜像。自定义列表和本地配置文件保持不变。

升级器并发请求 `system.github_proxies` 中的镜像和 GitHub 直连地址，按读取前 64 KiB 的完成顺序选择下载源。每 5 秒检查一次下载速度。有可用备选源且速度低于 64 KiB/s 时，自动换源从头下载。整段时间没有收到数据时会中止该次请求。使用 `--debug` 查看测速与换源记录。

优先下载并校验 `.tar.gz`（Linux、macOS）或 `.zip`（Windows），只提取对应平台的程序。压缩包不可用时可回退到独立程序。若所有来源都无法提供 `checksums.txt`，升级器沿用旧版兼容行为，发出警告并下载未经校验的独立程序。

> [!TIP]
> 升级完成后，若本地存在 `default.yaml`，OpsVault 会运行 `opsvault reconfig --dry-run` 显示配置差异。需要合并新增配置时再运行 `opsvault reconfig`。

## 配置文件初始化与无损同步 (`opsvault init` / `opsvault reconfig`)

OpsVault 二进制文件内部已通过 Go `embed` 内嵌完整的 `default.yaml` 与 `ansible.yaml` 配置模板。即使仅下载了单个二进制文件，也可以随时一键导出或无损升级配置文件：

```bash
# 仅初始化生成 default.yaml 与 ansible.yaml 配置文件（默认已存在时不覆盖，保护用户配置）
opsvault init --config-only

# 指定输出目录或强制重置为默认配置模板（--force 覆盖前同样会自动生成时间戳备份）
opsvault init --config-only --config-dir /data/opsvault/configs --force

# 启动交互式 TUI 向导勾选并安装中间件（服务列表与已注册驱动及配置文件动态保持一致）
opsvault init

# 无损重整配置：先自动备份原 default.yaml，保留全部已有账号密码与注释，仅追加新版缺失字段
opsvault reconfig

# 预览将新增哪些配置字段（不写盘、不创建备份）
opsvault reconfig --dry-run
```

配置文件默认搜索路径优先级：

1. 显式指定：`opsvault --config /path/to/config.yaml ...`
2. 当前工作目录：`./configs/default.yaml`、`./default.yaml`
3. 可执行文件同级或上级配置目录：`<install_dir>/configs/default.yaml`
4. 用户与系统全局目录：`~/.opsvault/configs/default.yaml`、`/data/opsvault/configs/default.yaml`、`/etc/opsvault/default.yaml`

### 自动生成随机密码说明

为了保证数据库等中间件的部署安全性：
- 如果 `default.yaml` 中相关服务的密码项被配置为空（例如 `mysql.root_password: ""`、`redis.password: ""`、`postgres.password: ""`、`rabbitmq.admin_pwd: ""` 或 `minio.root_password: ""`），且在 CLI 或 TUI 安装时未额外指定自定义密码参数，系统将**自动生成一个 20 位的强随机密码**。
- 生成的随机密码会**自动持久化写回配置文件**中。这确保了后续查看状态 (`status`)、读取凭证 (`credentials`)、重启或容器重建等操作对密码读取的一致性。

### GitLab 初始密码查看与重置指南

针对 GitLab 的凭证与密码管理：

1. **查看初始 root 密码**（仅适用于首次安装 24 小时内未修改密码）：
   - **通过 OpsVault 凭证查询命令**：
     ```bash
     opsvault gitlab status
     ```
   - **通过 Docker 命令行直接读取**：
     ```bash
     docker exec -it gitlab cat /etc/gitlab/initial_root_password
     ```
   - **通过宿主机挂载文件读取**（默认位于 `/data/opsvault/gitlab/config/initial_root_password`）：
     ```bash
     cat /data/opsvault/gitlab/config/initial_root_password
     ```

2. **忘记密码或密码已修改时的重置命令（无需重新安装）**：
   - 运行命令行一键重置 root 密码：
     ```bash
     docker exec -it gitlab gitlab-rake "gitlab:password:reset[root]"
     ```
   - 或进入 GitLab Rails 控制台手动重置：
     ```bash
     docker exec -it gitlab gitlab-rails console -e production
     # 交互控制台中执行:
     # user = User.find_by(username: 'root')
     # user.password = 'YourNewPassword123'
     # user.password_confirmation = 'YourNewPassword123'
     # user.save!
     ```

> [!NOTE]
> **安全最佳实践**：无需也不建议将用户登录密码硬编码在 `default.yaml` 配置文件中或写入 `audit.log` 审计日志中。初始密码存在系统临时凭据文件中，修改后的密码由 GitLab 内部数据库加密存储，忘记密码可随时通过上述命令重置。


## AI 与向量数据库服务

OpsVault 原生集成了目前主流的开源向量数据库与大模型本地推理引擎，支持单机快速拉起与全生命周期运维：

### 1. Milvus 向量数据库 (Docker Standalone)

采用官方单机嵌入式模式（内置嵌入式 etcd 与本地文件系统持久化存储），开箱即用：

```bash
# 安装并拉起 Milvus 单机实例
opsvault milvus install

# 启停与状态检查
opsvault milvus start
opsvault milvus stop
opsvault milvus restart
opsvault milvus status

# 查看日志与版本升级
opsvault milvus log
opsvault milvus upgrade --tag v2.4.15

# 卸载服务（可选 --purge 彻底删除宿主机挂载数据）
opsvault milvus uninstall [--purge]
```

- **默认端口**：`19530` (gRPC / RESTful API)、`9091` (Metrics / Healthz)
- **挂载目录**：`/data/opsvault/milvus/data` 挂载至容器 `/var/lib/milvus`

### 2. Qdrant 向量数据库 (Docker)

轻量高效的 Rust 向量数据库，内置可视化 Web 控制台：

```bash
# 安装 Qdrant（支持通过 --api-key 启用安全访问控制）
opsvault qdrant install [--api-key your_secret_key]

# 生命周期管理
opsvault qdrant start
opsvault qdrant stop
opsvault qdrant restart
opsvault qdrant status
opsvault qdrant log
opsvault qdrant upgrade --tag v1.13.0
opsvault qdrant uninstall [--purge]
```

- **默认端口**：`6333` (REST API / Web Dashboard)、`6334` (gRPC)
- **挂载目录**：`/data/opsvault/qdrant/storage`

### 3. Ollama 本地推理引擎 (Docker)

本地大模型与向量 Embedding 模型推理工具，提供兼容 OpenAI 的 API 接口：

```bash
opsvault ollama install
opsvault ollama start
opsvault ollama stop
opsvault ollama status
opsvault ollama log
opsvault ollama upgrade --tag latest
opsvault ollama uninstall [--purge]
```

- **默认端口**：`11434` (HTTP API / OpenAI Compatible Base URL `/v1`)
- **挂载目录**：`/data/opsvault/ollama/models`


## Kubernetes 集群与控制台 (k8s)

基于轻量级 K3s 实现的一键单机/边缘 Kubernetes 发行版管理：

```bash
# 一键安装轻量 Kubernetes 集群
opsvault k8s install

# 部署并访问 Web 可视化管理面板 (如 Kuboard)
opsvault k8s dashboard

# 查看集群运行状态与核心资源
opsvault k8s status
opsvault k8s get nodes
opsvault k8s get pods

# 集群健康诊断与卸载
opsvault k8s doctor
opsvault k8s uninstall [--purge]
```


## 服务资产迁移 (migrate)

支持跨主机群组的数据同步迁移与运行引擎格式转换：

```bash
# 跨主机迁移：将 mysql 服务配置与数据从 test 主机组同步至 prod 主机组
opsvault migrate host --service mysql --source test_servers --target prod_servers --sync-data

# 引擎转换：将单机 Docker 模式运行的服务转换并迁移至 Kubernetes
opsvault migrate engine --service redis --from docker --to k8s

# 查看当前迁移任务状态与进度
opsvault migrate status
```


## 配置备份与恢复 (bak)

`opsvault bak` 子命令用于备份和恢复各中间件服务的配置文件（如 MySQL 的 `my.cnf`、Redis 的 `redis.conf`、Nginx 的 `conf/` 目录等）以及全局 `default.yaml` 配置文件。

### 1. 创建备份
备份文件默认以 `backup_YYYYMMDD_HHMMSS` 命名，也可以自定义名称和描述。

```bash
# 备份所有服务的配置及全局配置
opsvault bak create --desc "系统初始化配置备份"

# 备份指定服务的配置（如仅备份 mysql 和 nginx）
opsvault bak create mysql nginx --name my-init-backup
```

### 2. 查看备份列表
```bash
opsvault bak list
```

### 3. 恢复配置
恢复指定备份的配置文件，在执行恢复前有安全确认交互，也可使用 `-f` 强行覆盖。

```bash
# 恢复备份中的所有服务配置
opsvault bak restore my-init-backup

# 仅恢复备份中的 nginx 配置
opsvault bak restore my-init-backup nginx

# 强制恢复无需确认交互
opsvault bak restore my-init-backup -f
```

### 4. 删除备份
```bash
opsvault bak delete my-init-backup
```

## Nginx 服务与 vhost 虚拟主机管理

OpsVault 内置生产级 Nginx vhost 配置生成器（支持独立日志隔离、安全 Header、Let's Encrypt 证书验证与 WebSocket 代理）：

```bash
# 1. 基础生命周期管理
opsvault nginx install
opsvault nginx start
opsvault nginx status

# 2. 添加静态 Web 站点虚拟主机
opsvault nginx vhost add --domain web.example.com --root /data/wwwroot/web

# 3. 添加后端服务端口反向代理 (支持 --proxy / -p 参数)
# 自动将本地 8080 端口转发为标准 proxy_pass http://127.0.0.1:8080;
opsvault nginx vhost add --domain api.example.com --proxy 8080

# 也可显式指定后端服务 URL
opsvault nginx vhost add --domain service.example.com --proxy http://127.0.0.1:9000

# 4. Let's Encrypt SSL 证书申请与一键 HTTPS 绑定
opsvault nginx ssl apply --domain api.example.com
```

## 构建与测试

项目提供标准 `Makefile` 支持本地编译与跨平台交叉打包构建：

```bash
# 1. 运行单元测试
go test ./...

# 2. 本地快速构建
make build                  # 编译当前平台可执行文件至 bin/opsvault

# 3. 跨平台交叉编译 (输出至 bin/)
make build-linux            # 编译 Linux (amd64) 二进制 (生产服务器目标)
make build-darwin-arm64     # 编译 macOS (Apple Silicon M系列)
make build-darwin-amd64     # 编译 macOS (Intel)
make build-windows          # 编译 Windows (amd64)
make build-all              # 一键编译所有主流平台二进制

# 4. 代码质量与格式化
make fmt                    # go fmt 格式化源码
make vet                    # go vet 静态代码检查
make clean                  # 清理 bin/ 目录
```

## 核心架构设计亮点

- **统一驱动抽象 (`driver.ServiceDriver`)**：严格定义标准组件生命周期（Install / Start / Stop / Restart / Uninstall / Upgrade / Status）通用接口，CLI、TUI 命令层与底层 Docker/二进制/K8s 驱动完全解耦。
- **CLI 工厂模式规约 (`cmd/common/factory.go`)**：全量 18+ 个中间件统一通过工厂函数自动组装生命周期子命令，零样板代码冗余，扩展新服务仅需数行代码。
- **Docker 专属网桥与规范持久化**：所有容器驱动组件统一接入专属网桥 `opsvault-net` (`172.28.0.0/16`) 实现容器内网互通，宿主机数据持久化目录统一规范于 `/data/opsvault/{service}`，支持 `--purge` 级联清理。
- **原生 AI & 向量数据库生态支持**：开箱即用集成 Milvus (单机嵌入式)、Qdrant 与 Ollama，全自动化健康探针与客户端访问凭据卡片输出。
- **Nginx Binary 驱动内建编排**：由 OpsVault Go 源码内建编排下载 Nginx/PCRE/OpenSSL 源码并编译优化，自动注册 Systemd 服务与 Logrotate。
- **中心与边缘协同架构**：结合 `ansible push` 边缘推流与批量编排，中心端一键批量批量巡检与部署，目标节点即可直接独立运行 `opsvault tui` 就地排查。

## 说明

当前版本重点完成项目基础设施与命令/驱动骨架，已经满足：

- 命令分层完整
- 驱动层和命令层解耦
- Docker 统一走 `pkg/dockercli`
- Nginx 统一走 Binary Driver

仍需继续深化的部分包括：

- Docker 容器创建参数与健康检查细节
- RocketMQ 死信统计真实实现
- Nginx vhost/SSL 配置联动与 HTTPS 强制跳转
- TUI 与实时驱动状态联动
- 更细粒度测试覆盖

## Ansible 批量多机运维命令 (ansible)

`opsvault ansible` 子命令组允许您从本地控制端（如您的 Mac 笔记本）批量对多台远程服务器进行环境测试、Shell 命令执行、多机系统巡检以及中间件一键部署。

### 1. 准备工作

*   **控制机 (如 Mac 笔记本)**：需要安装 `ansible` 和 `ansible-playbook`。
    ```bash
    # 在 macOS 上使用 Homebrew 安装
    brew install ansible
    ```
*   **受控远程服务器**：只需开启 SSH 且内置 Python，**无需**安装任何 Ansible 代理或客户端。
*   **配置主机清单**：
    
    Ansible 使用独立的配置文件。首先需要将示例配置 `configs/ansible.example.yaml` 复制为 `configs/ansible.yaml`：
    
    ```bash
    cp configs/ansible.example.yaml configs/ansible.yaml
    ```
    
    然后在 `configs/ansible.yaml` 中配置远程主机组、IP、SSH端口、账号及密码/私钥：
    
    ```yaml
    ansible:
      bin_path: "ansible"
      playbook_bin_path: "ansible-playbook"
      temp_dir: "./ansible_tmp"                     # 临时清单文件生成目录
      inventory:
        groups:
          - name: "db_servers"
            hosts:
              - ip: "192.168.1.10"
                port: 22
                user: "root"
                ssh_password: "YourPassword"         # 使用密码登录时填入
                ssh_private_key: "/Users/yourname/.ssh/id_rsa" # 使用私钥登录时填入绝对路径
                python_interpreter: "/usr/bin/python3"         # 远程 Python 解释器路径
    ```

### 1.2 多环境配置与切换

Ansible 命令组支持多环境配置，通过 `-e` 或 `--env` 参数指定环境：

1. **测试环境配置**：
   复制为 `configs/ansible.test.yaml` 并填写测试机资产：
   ```bash
   cp configs/ansible.example.yaml configs/ansible.test.yaml
   ```
   使用 `-e test` 执行命令：
   ```bash
   opsvault ansible ping -e test --group db_servers
   ```

2. **生产环境配置**：
   复制为 `configs/ansible.prod.yaml` 并填写生产机资产：
   ```bash
   cp configs/ansible.example.yaml configs/ansible.prod.yaml
   ```
   使用 `-e prod` 执行命令：
   ```bash
   opsvault ansible ping -e prod --group db_servers
   ```

> [!IMPORTANT]
> **关于 macOS 控制端的写权限说明**：
> 默认的临时目录如果配置为 `/data/opsvault/ansible/tmp`，而在 macOS 上根目录 `/data` 可能是只读的，会导致报错：`mkdir /data: read-only file system`。
> **解决方法**：请在对应的配置文件（如 `configs/ansible.yaml`）中，将 `ansible.temp_dir` 修改为本地可写目录（如 `./ansible_tmp` 或 `/tmp/ansible`）。

### 2. 批量运维命令示例

*   **批量连通性测试 (Ping)**：
    ```bash
    # 测试所有主机的 SSH 连通性
    opsvault ansible ping --group my_servers
    ```
*   **批量执行临时 Shell 命令 (Exec)**：
    ```bash
    # 在受控机器上并发执行 ad-hoc 命令
    opsvault ansible exec --cmd "uptime" --group my_servers
    ```
*   **查看主机与分组清单 (List)**：
    快速查看当前 Ansible 配置文件（如 `ansible.yaml` 或 `-e prod` 对应环境）中已配置的所有服务器分组列表、目标主机及连接认证方式：
    ```bash
    opsvault ansible list
    ```
*   **多机环境巡检 (Doctor)**：
    获取远程节点的负载、内存、磁盘以及 Docker/Nginx 服务运行状态，并在终端渲染出 Lipgloss 漂亮的统计表格：
    ```bash
    opsvault ansible doctor --group my_servers
    ```
*   **批量一键部署中间件 (Deploy)**：
    通过 Ansible Playbook 批量向远程机器部署指定中间件（支持 docker、mysql、redis、rabbitmq、nginx、minio）：
    ```bash
    # 远程批量拉取并部署 Redis 容器，包含专属网桥与持久化挂载
    opsvault ansible deploy --service redis --group my_servers
    ```
    > [!NOTE]
    > 当部署 `mysql`、`redis`、`rabbitmq`、`minio` 时如果密码为空，系统会自动通过 `credutil.GenPassword(20)` 生成 20 位高强度密码下发至集群，并在终端通过 Lipgloss 彩色边框卡片清晰输出部署成功凭据。
*   **二进制与配置一键下发 (Push)**：
    将控制端本地编译好的 Linux 二进制文件（如 `opsvault-linux-amd64`）和 `default.yaml` 配置文件推送至被控集群主机的 `/data/opsvault/bin` 和 `/configs` 中，并自动在目标服务器创建 `/usr/local/bin/opsvault` 软链接。
    ```bash
    # 下发可执行文件与配置文件到被控端
    opsvault ansible push --group my_servers --bin ./bin/opsvault-linux-amd64 --config-path ./configs/default.yaml
    ```
    **✨ 边缘协同亮点**：下发成功后，登录任意目标节点 SSH，敲下 `opsvault tui` 或 `opsvault status` 即可就地使用可视化运维终端，实现“中心批量自动化，边缘单机深度排查”！
*   **批量优雅回收与清理 (Uninstall)**：
    对远程集群批量卸载指定组件或 Docker Engine。携带 `--purge` 标志时会彻底物理擦除挂载数据卷与站点日志目录：
    ```bash
    # 仅卸载服务容器/进程（安全保留数据卷）
    opsvault ansible uninstall --service mysql --group my_servers

    # 深度物理回收（连同宿主机 /data/opsvault/rabbitmq 挂载目录彻底清空）
    opsvault ansible uninstall --service rabbitmq --group my_servers --purge
    ```

## TUI 运维工作台说明

使用 `opsvault tui` 命令即可启动全交互式的 OpsVault 运维控制台。

### 核心区域与焦点切换

- 控制台拥有三个焦点区域：**Sidebar（左侧边栏）**、**Detail（右侧详情区）**、**Drawer（底部抽屉）**。
- 按下 **`Tab`** 键可在当前开启的焦点区域之间循环切换焦点。

### 全局导航

- 按 **`h` / `l`** 或 **`←` / `→`** 键可在顶部的 `Dashboard`、`Nginx`、`Docker`、`Doctor`、`Config` 面板页签之间切换。
- 在 `5:Config` 面板中，左侧分类与右侧参数**动态映射自 Viper 加载的 YAML 配置**（新增任何中间件均自动出现），支持标量、布尔、`[]string` 列表的交互式编辑与保存。
- 在 `Dashboard` 面板的高亮行按下 **`Enter`** 可以直接跳转到对应的子管理面板。
- 按 **`q`** 或 **`Ctrl+C`** 退出控制台。

### 高频操作快捷键

在 `Dashboard` 或 `Docker`/`Nginx` 服务面板，当选中具体服务后，可通过以下单键快捷执行操作：

- **`s`**：启动服务 (Start)
- **`x`**：停止服务 (Stop)
- **`r`**：重启服务 (Restart)
- **`i`**：安装服务 (Install)
- **`l`**：在底部抽屉查看最新日志 (Logs)
- **`t`**：切换底部抽屉，显示最近执行任务的状态与输出 (Task Logs)
- **`d`**：卸载服务 / 删除虚拟主机 (Uninstall / Delete) — 属于**危险操作**，会触发红色的二次确认提示
- **`esc`**：取消当前确认提示或折叠底部抽屉

### 资源管理快捷键 (Nginx 面板)

在 Nginx 子面板的 `VHosts` 与 `Certificates` 子模式中：

- **VHosts（虚拟主机管理）**：
  - **`a`**：添加新的虚拟主机。交互式提示您输入域名（Domain Name），按回车后系统会自动推荐 Root 目录，按回车或修改后回车即可一键生成配置并自动热重载 Nginx。
  - **`d`**：删除所选中的虚拟主机配置文件（安全起见，默认保留网站根目录文件），需要输入 `y` 或 `Enter` 二次确认。
- **Certificates（SSL 证书管理）**：
  - **`a`**：输入域名为特定站点申请 Let's Encrypt 证书并绑定启用 HTTPS。
  - **`r`**：为当前选中的站点手动续期 SSL 证书。
  - **`d`**：删除 SSL 证书并恢复 HTTP 状态。


