# CLI 模型参数传递

| 字段 | 内容 |
| --- | --- |
| 编号 | 025 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

底层 `agent.TaskRequest`、`loop.Engine`、Stage Request 和 Codex Client 已经支持 `Model` 字段，但 `core/cmd` 没有暴露 CLI 参数，导致用户执行 `storyc` 时无法选择 Codex 模型。

## 目标

- 增加统一 CLI 参数 `--model <模型>`。
- 固定 Stage 和自定义 Loop 功能共用同一套模型参数。
- 未传 `--model` 时，Codex 默认模型使用 `gpt-5.4-mini`。

## 实现内容

- `cliConfig` 增加 `Model` 字段。
- `parseArgs` 支持 `--model`，默认值为 `gpt-5.4-mini`。
- Stage1、Stage2、Stage3 调用时传递 `Model`。
- 自定义 Loop 调用 `loop.Engine` 时传递 `Model`。
- 更新 CLI usage 和 `core/cmd` 设计文档。
- 增加单元测试覆盖默认模型、显式模型、缺失模型值和自定义 Loop 模型传递。

## 修改文件清单

- `src/core/cmd/config.go`
- `src/core/cmd/config_test.go`
- `src/core/cmd/app.go`
- `src/core/cmd/app_test.go`
- `src/core/cmd/docs/DESIGN.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-build-cache go test ./...` 通过。
- `GOCACHE=/tmp/storyc/go-build-cache ./build.sh` 通过。
