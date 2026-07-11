# 1panel-cli

一个基于 Go 的 1Panel 命令行辅助工具。它保存本地 1Panel 地址与 API Token，
并通过 1Panel API 管理 Docker Compose 编排；凭据与部署配置属于敏感边界，改动时不得输出或提交。

## Project Layout

### Top-Level Directories

- `internal/` — 应用实现，分为 Cobra 命令、配置持久化与 1Panel HTTP 客户端；详见 `internal/AGENTS.md`。
- `.github/workflows/` — GitHub Actions 的测试、跨平台构建与发布流程。
- `bin/`、`deploy/`、`secrets/`、`tools/` — 本地/部署辅助内容，均被 `.gitignore` 排除；不要将敏感信息或生成物加入 Git。

### Key Entry Files

- `main.go` — 解析默认配置目录并执行根 Cobra 命令。
- `go.mod` — Go 模块定义（Go 1.22）与 Cobra 依赖。
- `.github/workflows/build.yml` — `main` 推送及 PR 的 `go vet`、测试和六种目标平台
  构建。
- `.github/workflows/release.yml` — `v*` tag 的测试、带版本注入的构建和 GitHub
  Release 发布。
- `.gitignore` — 本地二进制、部署/密钥目录和 Go 生成物的忽略规则。

## Tech Stack

- Language/runtime: Go 1.22。
- CLI framework: `github.com/spf13/cobra`。
- Dependencies: Go modules（`go.mod` / `go.sum`）。
- Tests: 标准库 `testing`，测试与实现文件同目录。
- CI: GitHub Actions；CI 使用 `go vet ./...` 和 `go test ./...`。

## Common Commands

```bash
# 静态检查与完整测试（CI 使用相同命令）
go vet ./...
go test ./...

# 构建当前平台的可执行文件
go build .

# 查看命令帮助（无需配置真实凭据）
go run . --help
```

项目未检测到 Makefile、任务脚本或独立安装命令。发布构建的跨平台矩阵和归档命名以 `.github/workflows/` 为准。

## Working Agreements

- 改动前先阅读受影响的包及其同目录测试；保持 diff 小且聚焦。
- `internal/cli` 中的用户可见命令、flag 或输出变化，应同步更新对应 CLI 测试。
- 1Panel 请求、认证头或 JSON payload 的变化，必须同步检查 `internal/panel/client_test.go`。
- 本地配置包含 API Token：不得打印、记录、提交或在测试中使用真实凭据；保持配置目录 `0700` 和配置文件 `0600` 的保护语义。
- 仅在明确需要时处理被忽略的 `deploy/`、`secrets/`、`bin/` 与 `tools/` 内容；不要把这些目录的本地状态当作可发布源码。
- 修改构建、版本注入、产物格式或支持平台时，同步更新两份 GitHub Actions workflow。

## Verification

- [ ] 运行 `go vet ./...`。
- [ ] 运行 `go test ./...`。
- [ ] 若改动入口或命令树，运行 `go run . --help` 或相关子命令帮助。
- [ ] 若改动 CI/发布，检查 build 与 release workflow 的平台矩阵和产物命名仍一致。
- [ ] 确认 diff 未包含 API Token、部署密钥、`secrets/` 内容或生成二进制。

## Local Notes
<!-- 项目维护者人工补充区：业务边界、发布流程、禁改目录、环境变量说明 -->
