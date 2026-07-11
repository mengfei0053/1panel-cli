<!-- Parent: ../AGENTS.md -->

# Internal Application Packages

`internal/` 承载 CLI 的全部应用逻辑。包之间的职责边界应保持清晰：命令编排不直接实现 HTTP 协议细节，HTTP 客户端不承担交互或持久化决策。

## Current Layout

- `cli/` — Cobra 根命令及 `auth`、`status`、`compose` 子命令；读取 Compose / env
  文件，调用配置和 API 包，并输出用户结果。
  - `cli.go` — 命令树、flags、输入读取与安全输出辅助函数。
  - `cli_test.go`、`compose_test.go` — 认证/状态、帮助、未登录行为和 Compose 文件读取的
    覆盖。
- `config/` — 本地配置模型与持久化。
  - `config.go` — 在 `~/.config/1panel-cli/config.json` 读写地址和 Token；
    创建目录时使用 `0700`，写配置时使用 `0600`。
  - `config_test.go` — 默认目录、保存/加载和未配置错误的覆盖。
- `panel/` — 1Panel HTTP API 封装。
  - `client.go` — 带超时的 JSON POST 客户端、认证头、响应 envelope 处理，以及 Compose API 方法与 payload。
  - `client_test.go` — 认证头及 Compose 创建请求 payload 的 HTTP 测试。

## Local Agreements

- 新增或调整用户命令时，将 Cobra 定义、flag 校验、错误处理和同包测试一并修改。
- CLI 层通过 `config.Load` 获取配置、通过 `panel.NewClient` 发请求；不要在命令实现中复制认证或 HTTP 逻辑。
- 不要在 CLI 输出、错误包装、测试失败信息或调试日志中暴露 Token、Compose 环境变量或未脱敏的服务器响应。
- 修改 HTTP path、header、认证 token 计算、超时或 JSON schema 时，使用 `httptest` 更新 `panel` 测试以固定请求契约。
- 读取外部 Compose 或 env 文件时，保留现有错误上下文；测试使用临时目录和虚拟内容，不能依赖本机部署文件。

## Verification

```bash
go vet ./...
go test ./...
```

针对变更尽量先运行相应包：`go test ./internal/cli ./internal/config ./internal/panel`。

## Local Notes
<!-- 项目维护者人工补充区：内部模块边界、兼容的 1Panel API 版本、禁改接口说明 -->
