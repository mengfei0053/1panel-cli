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
1panel-cli auth
1panel-cli status
1panel-cli compose list
1panel-cli compose test
1panel-cli compose create
1panel-cli compose update
1panel-cli compose env
1panel-cli compose up|start|restart|stop|down|delete
```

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
`amd64` 与 `arm64` 二进制。

## 安全注意事项

- 不要提交 `~/.config/1panel-cli/config.json`、API Token、`.env` 文件或部署密钥。
- 不要在测试、日志、错误信息或文档示例中放入真实 Token。
- 请仅在受信任环境中使用会读取或输出 Compose 环境变量的命令。

## License

本仓库尚未包含许可证文件；在复用或分发前请先与维护者确认授权方式。
