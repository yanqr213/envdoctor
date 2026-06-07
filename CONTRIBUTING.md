# Contributing / 贡献指南

Thanks for helping improve envdoctor.

感谢你帮助改进 envdoctor。

## Development Setup / 开发环境

- Install Go 1.22 or newer.
- Run `go test ./...` before sending changes.
- Keep the project dependency-free unless a new dependency clearly improves reliability or maintainability.
- 安装 Go 1.22 或更新版本。
- 提交修改前运行 `go test ./...`。
- 除非新依赖能明显提升可靠性或可维护性，否则保持项目无外部依赖。

## Code Guidelines / 代码约定

- Prefer small, focused changes.
- Keep checks deterministic and safe for CI runners.
- Do not add checks that require secrets, GitHub tokens, cloud credentials, or external services.
- Use JSON-compatible result fields so CI systems can parse reports consistently.
- 优先提交小而聚焦的修改。
- 检查逻辑应稳定、可预测，并适合在 CI runner 中运行。
- 不要加入依赖密钥、GitHub token、云凭据或外部服务的检查。
- 保持结果字段 JSON 友好，方便 CI 系统稳定解析。

## Testing / 测试

Required command:

```bash
go test ./...
```

Recommended manual checks:

```bash
go run ./cmd/envdoctor --version
go run ./cmd/envdoctor --config ./examples/envdoctor.json
go run ./cmd/envdoctor --config ./examples/envdoctor.json --json
```

## Pull Requests / Pull Request 要求

- Explain the scenario or bug the change addresses.
- Include tests for config parsing or check behavior when applicable.
- Update `README.md` when CLI flags, config fields, statuses, or exit codes change.
- Update `CHANGELOG.md` for user-visible changes.
- 说明本次修改解决的场景或问题。
- 涉及配置解析或检查行为时，请补充测试。
- CLI 参数、配置字段、状态或退出码变化时，同步更新 `README.md`。
- 用户可见变更请同步更新 `CHANGELOG.md`。
