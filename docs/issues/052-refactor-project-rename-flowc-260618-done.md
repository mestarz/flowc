# 项目改名为 flowc

| 字段 | 内容 |
| --- | --- |
| 编号 | 052 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-18 |

## 背景

项目名称从 storyc 调整为 flowc，但仓库内已有 `storyc` workflow，且该 workflow 的历史阶段产物目录为 `.storyc/`。同时公共 loop 和 custom loop 过去也默认写入 `.storyc/`，存在项目名与 workflow 名混用的问题。

## 目标

- 将项目、Go module、import 前缀、二进制和 CLI 展示名称改为 flowc。
- 将公共 loop 默认运行目录和 custom loop 产物目录改为 `.flowc/`。
- 保留 `--workflow storyc` 与 storyc workflow 的 `.storyc/` 阶段产物兼容边界。

## 实现内容

- `src/go.mod` 改为 `module flowc`，所有 Go import 前缀同步调整为 `flowc/...`。
- `build.sh` 和 `install.sh` 输出、安装 `flowc` 二进制。
- 公共 loop 默认 `RuntimeDir` 改为 `.flowc`，运行上下文文案改为 flowc。
- custom loop 输出目录和 UI 事件日志改为 `.flowc/`。
- storyc workflow 的 Stage 1/2/3 显式传入 `RuntimeDir: ".storyc"`，保持历史阶段产物、runs 和 agent_records 目录不变。
- Stage 1 目录输入跳过 `.flowc`，避免读取公共运行目录产物。
- 更新 README、DESIGN 文档和长期规则，明确公共运行目录与 workflow 专属运行目录边界。

## 修改文件清单

- `src/go.mod`
- `build.sh`
- `install.sh`
- `README.md`
- `src/core/cmd/*`
- `src/core/loop/*`
- `src/core/workflow/storyc/*`
- `src/core/workflow/waterfall/docs/DESIGN.md`
- `rules/agent-execution-records.md`
- `rules/cli-status-screen.md`
- `rules/runtime-directory-boundary.md`

## 验证结果

- `cd src && env GOCACHE=/tmp/flowc-go-build go test ./...` 通过。
- `env GOCACHE=/tmp/flowc-go-build ./build.sh` 通过，输出 `bin/flowc`。
