# 1panel-cli

[![Build](https://github.com/mengfei0053/1panel-cli/actions/workflows/build.yml/badge.svg)](https://github.com/mengfei0053/1panel-cli/actions/workflows/build.yml)

一个用于管理 [1Panel](https://github.com/1Panel-dev/1Panel) Docker Compose 编排的
命令行辅助工具。它通过 1Panel API 读取、校验、创建、更新及操作 Compose 编排。

> 本工具需要可访问的 1Panel 服务与有效的 API Token。Token 仅保存在本机配置文件中；请勿提交、打印或分享该文件。

## 功能

- 交互式保存 1Panel 地址和 API Token。
- 查看本地认证状态。
- 查询 Compose 编排列表。
- 校验、创建和更新 Compose 编排。
- 读取 Compose 环境变量。
- 对 Compose 执行 `up`、`start`、`restart`、`stop`、`down` 和 `delete` 操作。

## 安装

### 从源码构建

需要 Go 1.22 或更高版本：

```bash
git clone https://github.com/mengfei0053/1panel-cli.git
cd 1panel-cli
go build -o 1panel-cli .
```

将生成的 `1panel-cli` 放入 `PATH` 中的目录，或直接在当前目录运行：

```bash
./1panel-cli --help
```

### 下载发布产物

GitHub Release 会为 Linux、macOS 和 Windows 构建 `amd64` 与 `arm64` 版本。请在
[Releases](https://github.com/mengfei0053/1panel-cli/releases) 下载与系统和架构相符的归档，
解压后执行二进制文件。

### Homebrew

macOS 和 Linux 用户可通过维护的 Homebrew Tap 安装：

首次使用第三方 Tap 时，Homebrew 可能要求显式信任。执行：

```bash
brew trust mengfei0053/tap
brew install onepanel-cli
```

如只想信任这个 Formula：

```bash
brew trust --formula mengfei0053/tap/onepanel-cli
brew install onepanel-cli
```

也可以直接安装；若 Homebrew 要求信任，先运行上述任一 `brew trust` 命令：

```bash
brew install mengfei0053/tap/onepanel-cli
```

Formula 的名称必须以字母开头，因此安装包名是 `onepanel-cli`；安装后的命令仍为
`1panel-cli`。每次成功发布 `v*` Release 后，发布工作流会自动更新 Tap 中的 Formula。

### APT（Debian / Ubuntu）

发布完成后，Debian、Ubuntu 及其衍生发行版可通过 APT 安装。以下命令仅导入本项目的
仓库签名公钥，并使用 `signed-by` 限制该密钥的信任范围；不要使用已废弃的 `apt-key`：

```bash
curl -fsSL https://mengfei0053.github.io/1panel-cli/1panel-cli-archive-keyring.asc \
  | sudo gpg --dearmor -o /usr/share/keyrings/1panel-cli-archive-keyring.gpg

sudo tee /etc/apt/sources.list.d/1panel-cli.list >/dev/null <<'EOF'
deb [signed-by=/usr/share/keyrings/1panel-cli-archive-keyring.gpg] https://mengfei0053.github.io/1panel-cli stable main
EOF

sudo apt update
sudo apt install 1panel-cli
```

升级与卸载：

```bash
sudo apt update
sudo apt upgrade  # 或：sudo apt install --only-upgrade 1panel-cli

sudo apt remove 1panel-cli
sudo rm /etc/apt/sources.list.d/1panel-cli.list
sudo rm /usr/share/keyrings/1panel-cli-archive-keyring.gpg
```

#### 维护者：配置 APT 仓库签名

Release workflow 会使用 `aptly` 将 Linux `amd64` 和 `arm64` 的 `.deb` 包发布到
`gh-pages` 分支，GitHub Pages 会提供公开 APT 源。启用前，请在仓库 **Settings → Pages**
中选择 **Deploy from a branch**，并将来源设置为 `gh-pages` 分支的 `/ (root)` 目录。

生成一个仅用于 APT 仓库的专用 GPG 签名密钥；不要复用个人主密钥，也不要将私钥提交到
仓库或保存在发布服务器上。例如，可在受信任的本地机器执行：

```bash
gpg --quick-generate-key "1panel-cli APT Archive <apt@users.noreply.github.com>" future-default sign 2y
KEY_ID="<生成后的完整指纹>"

# 仅将下面两项放入 GitHub Actions secrets，切勿提交或打印私钥。
gpg --armor --export-secret-keys "$KEY_ID" | base64 | tr -d '\n'
gpg --armor --export "$KEY_ID"
```

在仓库 **Settings → Secrets and variables → Actions** 创建以下 repository secrets：

- `APT_GPG_PRIVATE_KEY`：上一命令输出的 Base64 私钥。
- `APT_GPG_KEY_ID`：签名密钥的完整指纹。
- `APT_GPG_PASSPHRASE`：创建该密钥时设置的口令。

公开公钥会由发布工作流写入 APT 源根目录的
`1panel-cli-archive-keyring.asc`。私钥和口令绝不能输出到 workflow 日志、Issue 或提交。
发布后应在一台干净的 Debian 或 Ubuntu 环境中执行上述安装命令，确认 `apt update` 未报告
签名错误且 `1panel-cli --version` 显示预期版本。

#### 维护者：配置 Tap 更新凭据

自动更新使用跨仓库的 GitHub Fine-grained personal access token。创建一个仅授权
`mengfei0053/homebrew-tap` 的 token，并授予 **Contents: Read and write** 权限；然后在
`mengfei0053/1panel-cli` 的 **Settings → Secrets and variables → Actions** 中创建名为
`HOMEBREW_TAP_TOKEN` 的 repository secret。

不要将 token 写入仓库、workflow 文件、终端日志或 Issue。未配置该 secret 时，发布流程会在
Tap 更新 job 中明确失败，防止发布成功但 Formula 没有同步更新。

## 快速开始

### 1. 配置 1Panel 认证信息

```bash
1panel-cli auth
```

按提示输入 1Panel 地址和 API Token，例如：

```text
请输入 1Panel 地址: https://panel.example.com
请输入 1Panel API Token: <your-token>
```

配置保存在：

```text
~/.config/1panel-cli/config.json
```

配置目录使用 `0700` 权限，配置文件使用 `0600` 权限。文件包含 Token，必须妥善保管。

### 2. 检查认证状态

```bash
1panel-cli status
```

### 3. 查看 Compose 命令

```bash
1panel-cli compose --help
```

## Compose 编排操作

### 查询列表

```bash
1panel-cli compose list

# 分页与关键字搜索
1panel-cli compose list --page 2 --page-size 50 --info vaultwarden
```

### 校验 Compose 文件

在部署前向 1Panel 提交 Compose 内容进行格式检测：

```bash
1panel-cli compose test \
  --name vaultwarden \
  --file docker-compose.yml \
  --env-file .env
```

`--file` 为必填项；`--env-file` 可选。若无需环境变量文件，可省略 `--env-file`。

### 创建并部署

```bash
1panel-cli compose create \
  --name vaultwarden \
  --file docker-compose.yml \
  --env-file .env \
  --path /opt/1panel/compose/vaultwarden \
  --force-pull
```

参数说明：

- `--name`：Compose 名称，必填。
- `--file` 或 `-f`：本地 Compose 文件路径，必填。
- `--env-file`：本地环境变量文件路径，可选。
- `--path`：1Panel 服务器上的编排目录，可选。
- `--force-pull`：部署前强制拉取镜像，可选。

### 更新已有编排

`--path` 是 1Panel 中记录的 Compose 路径，更新时必填：

```bash
1panel-cli compose update \
  --name vaultwarden \
  --path /opt/1panel/compose/vaultwarden \
  --file docker-compose.yml \
  --env-file .env
```

如需指定详情路径，可附加 `--detail-path PATH`；如需在更新前强制拉取镜像，可附加 `--force-pull`。

### 执行生命周期操作

支持的操作为 `up`、`start`、`restart`、`stop`、`down` 与 `delete`：

```bash
1panel-cli compose up --name vaultwarden
1panel-cli compose restart --name vaultwarden
1panel-cli compose down --name vaultwarden

# 删除时同时删除 Compose 文件
1panel-cli compose delete --name vaultwarden --with-file --force
```

所有操作都需要 `--name`。可按需补充 `--path`；`--force` 用于强制操作。`--with-file` 主要用于删除时一并删除文件。

### 读取环境变量

```bash
1panel-cli compose env --path /opt/1panel/compose/vaultwarden
```

该命令可能输出敏感变量；请避免将结果写入终端历史、日志、Issue 或提交记录。

## 命令概览

```text
1panel-cli --version  # 或 -v
1panel-cli auth
1panel-cli status
1panel-cli compose list
1panel-cli compose test
1panel-cli compose create
1panel-cli compose update
1panel-cli compose env
1panel-cli compose up|start|restart|stop|down|delete
```

使用 `1panel-cli --version` 或 `1panel-cli -v` 查看当前版本。

使用以下命令查看每个子命令的完整 flag：

```bash
1panel-cli <command> --help
```

## 开发与验证

```bash
# 静态检查
go vet ./...

# 运行全部测试
go test ./...

# 构建当前平台的可执行文件
go build .

# 查看根命令帮助
go run . --help
```

CI 会执行 `go vet ./...`、`go test ./...`，并构建 Linux、macOS、Windows 的
`amd64` 与 `arm64` 二进制。发布工作流还会为 Linux `amd64`、`arm64` 生成 `.deb` 包，并在
配置 APT 签名凭据后将其发布为 GitHub Pages 托管的 APT 仓库。

## 安全注意事项

- 不要提交 `~/.config/1panel-cli/config.json`、API Token、`.env` 文件或部署密钥。
- 不要在测试、日志、错误信息或文档示例中放入真实 Token。
- 请仅在受信任环境中使用会读取或输出 Compose 环境变量的命令。

## License

本仓库尚未包含许可证文件；在复用或分发前请先与维护者确认授权方式。
