# envdoctor

envdoctor is a small, configuration-driven Go CLI that checks whether a developer workstation, CI runner, or project bootstrap environment is ready for work.

envdoctor 是一个配置驱动的 Go CLI 环境体检工具，用于检查开发机、CI runner 或项目初始化环境是否具备继续工作的基本条件。

## What It Is / 项目定位

envdoctor is not a package manager, shell provisioner, or security scanner. It answers a narrower question: "Does this machine have the expected tools, environment variables, local ports, command results, and disk space for this project?"

envdoctor 不是包管理器、环境安装器或安全扫描器。它专注回答一个更明确的问题：“这台机器是否满足当前项目所需的工具、环境变量、本地端口、命令结果和磁盘空间条件？”

Common use cases / 真实使用场景：

- Run before onboarding scripts so new contributors see clear missing prerequisites.
- Add to CI as an early preflight before expensive build or integration jobs.
- Check local services before starting a dev server, database, or container stack.
- Capture a JSON environment report when debugging "works on my machine" issues.
- 在新人初始化脚本前运行，提前暴露缺失的依赖。
- 在 CI 中作为昂贵构建或集成测试前的预检。
- 启动开发服务器、数据库或容器编排前检查端口与基础命令。
- 排查“我的机器可以运行”问题时输出 JSON 报告。

## Checks / 检查能力

- `tools`: verifies executables are discoverable in `PATH`.
- `commands`: runs explicit commands with arguments, timeout, and expected exit code.
- `envVars`: verifies required environment variables exist and are not empty.
- `ports`: verifies local `127.0.0.1` TCP ports are currently available.
- `diskChecks`: verifies free disk space for specific paths.
- `minDiskGB`: fallback disk check for the current directory when no `diskChecks` are configured.

- `tools`：检查命令是否能在 `PATH` 中找到。
- `commands`：执行配置的命令参数，支持超时和期望退出码。
- `envVars`：检查环境变量是否存在且非空。
- `ports`：检查本机 `127.0.0.1` TCP 端口是否可用。
- `diskChecks`：按路径检查剩余磁盘空间。
- `minDiskGB`：未配置 `diskChecks` 时，对当前目录执行默认磁盘空间检查。

## Install And Run / 安装与运行

Requires Go 1.22 or newer.

需要 Go 1.22 或更新版本。

From a checked-out source tree / 在源码目录中安装：

```bash
go install ./cmd/envdoctor
```

Run from source / 从源码运行：

```bash
go run ./cmd/envdoctor
go run ./cmd/envdoctor --json
go run ./cmd/envdoctor --config ./examples/envdoctor.json
```

Build a local binary / 构建本地二进制：

```bash
go build -o envdoctor ./cmd/envdoctor
```

CLI flags / 命令行参数：

```text
--config PATH     path to config file, defaults to envdoctor.json
--json            output machine-readable JSON
--fail-on-warn    return exit code 1 when warnings exist
--version         print version and exit
```

## Configuration / 配置格式

By default envdoctor reads `envdoctor.json` from the current directory. If the file is missing, built-in defaults are used. Set `skipDefault` to `true` to use only checks explicitly declared in the file.

默认读取当前目录的 `envdoctor.json`。如果文件不存在，会使用内置默认检查。将 `skipDefault` 设为 `true` 后，只执行配置文件中显式声明的检查。

```json
{
  "skipDefault": true,
  "tools": ["git", "go", "docker"],
  "commands": [
    {
      "name": "go toolchain",
      "command": "go",
      "args": ["version"],
      "expectExitCode": 0,
      "timeoutSeconds": 5
    }
  ],
  "ports": [3000, 5432, 6379],
  "envVars": ["PATH", "GOPATH"],
  "minDiskGB": 5,
  "diskChecks": [
    { "path": ".", "minGB": 5 }
  ]
}
```

Field reference / 字段说明：

- `skipDefault`: when `true`, clears built-in defaults before merging the file.
- `tools`: command names searched with `exec.LookPath`.
- `commands`: commands to execute; `expectExitCode` defaults to `0`, `timeoutSeconds` defaults to `5` when omitted or zero.
- `ports`: TCP ports checked on `127.0.0.1`.
- `envVars`: environment variables that must exist and be non-empty.
- `minDiskGB`: minimum free GB for the current directory when `diskChecks` is empty.
- `diskChecks`: per-path disk checks with `path` and `minGB`.
- `skipDefault`：为 `true` 时先清空内置默认检查，再合并配置文件。
- `tools`：通过 `exec.LookPath` 在 `PATH` 中查找的命令名。
- `commands`：需要执行的命令；`expectExitCode` 默认 `0`，`timeoutSeconds` 未设置或为 `0` 时默认 `5`。
- `ports`：在 `127.0.0.1` 上检查的 TCP 端口。
- `envVars`：必须存在且非空的环境变量。
- `minDiskGB`：未配置 `diskChecks` 时，对当前目录要求的最低剩余 GB。
- `diskChecks`：按 `path` 和 `minGB` 配置的磁盘空间检查。

## Exit Codes / 退出码

- `0`: all required checks passed; warnings may exist unless `--fail-on-warn` is used.
- `1`: one or more checks failed, or warnings exist with `--fail-on-warn`.
- `2`: invalid flags, invalid configuration, or internal output error.
- `0`：必要检查通过；除非使用 `--fail-on-warn`，警告不会导致失败。
- `1`：存在失败项，或使用 `--fail-on-warn` 时存在警告。
- `2`：参数错误、配置无效或内部输出错误。

Status meanings / 状态含义：

- `ok`: check passed.
- `warn`: non-blocking risk, such as an occupied port or low disk space.
- `fail`: blocking issue, such as missing tools, missing env vars, failed commands, or invalid disk paths.
- `ok`：检查通过。
- `warn`：非阻断风险，例如端口被占用或磁盘空间偏低。
- `fail`：阻断问题，例如工具缺失、环境变量缺失、命令失败或磁盘路径无效。

## CI Usage / CI 用法

Use JSON output for archiving and parsers. Add `--fail-on-warn` when warnings should block merges.

建议在 CI 中使用 JSON 输出，便于归档和解析。如果警告也应阻止合并，可加入 `--fail-on-warn`。

```bash
go run ./cmd/envdoctor --config ./examples/envdoctor.json --json --fail-on-warn
```

The repository CI uses `examples/envdoctor.ci.json`, a smaller fixture that only checks tools and environment variables guaranteed by the GitHub Actions runner. Keep `examples/envdoctor.json` as a realistic project template that may intentionally fail on machines missing Docker, `GOPATH`, or common local service ports.

仓库 CI 使用 `examples/envdoctor.ci.json`，这是一个更小的测试配置，只检查 GitHub Actions runner 保证存在的工具和环境变量。`examples/envdoctor.json` 保留为更真实的项目模板；当机器缺少 Docker、`GOPATH` 或常见本地服务端口不可用时，它可能按设计失败。

GitHub Actions example / GitHub Actions 示例：

```yaml
name: ci

on:
  push:
  pull_request:

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"
      - run: go test ./...
      - run: go run ./cmd/envdoctor --config ./examples/envdoctor.ci.json --json
```

## Development Structure / 开发结构

```text
cmd/envdoctor/        CLI entry point and flag handling
internal/config/      JSON config loading, defaults, and validation
internal/checks/      tool, command, env var, port, and disk checks
examples/             example project configuration
.github/workflows/    CI workflow
```

```text
cmd/envdoctor/        CLI 入口与参数处理
internal/config/      JSON 配置加载、默认值与校验
internal/checks/      工具、命令、环境变量、端口和磁盘检查
examples/             示例项目配置
.github/workflows/    CI 工作流
```

Run tests / 运行测试：

```bash
go test ./...
```

## Limitations / 限制

- Port checks only test TCP connections to `127.0.0.1`; they do not inspect firewall rules or remote hosts.
- Command checks run locally and should not require secrets, network services, or privileged access.
- Disk checks report available bytes using OS APIs and may vary on network mounts or container filesystems.
- Tool names and command paths are resolved according to the current process environment.
- Windows and Unix disk checks use different system calls; behavior is covered by build tags but should be verified in release CI.
- 端口检查仅测试 `127.0.0.1` TCP 连接，不检查防火墙规则或远程主机。
- 命令检查在本地执行，不应依赖密钥、外部服务或特权访问。
- 磁盘检查使用操作系统 API 获取可用空间，在网络挂载或容器文件系统中可能存在差异。
- 工具名与命令路径按当前进程环境解析。
- Windows 与 Unix 磁盘检查使用不同系统调用，通过 build tag 区分，正式发布前应在 CI 中覆盖验证。

## License / 许可证

MIT
