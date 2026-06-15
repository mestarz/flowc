# 增加各 Stage 独立配置

| 字段 | 内容 |
| --- | --- |
| 编号 | 010 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

开发者需要在不同阶段独立配置部分参数，例如 Stage 1 的 chunk 行数、目录跳过规则，以及 Stage 2/3 的输出子目录。

## 目标

- 每个 Stage 拥有独立 `config.go`。
- 配置以编译期 `DefaultConfig` 变量形式存在，开发者修改后重新编译生效。
- 不通过 `Request` 接收运行时配置。
- 同步更新对应 `DESIGN.md`。

## 实现内容

- 新增 `stage1.Config`，支持 `MaxChunkLines` 和 `SkipDirs`。
- 新增 `stage2.Config`，支持蓝图、问题、决策目录名配置。
- 新增 `stage3.Config`，支持图、事件、审查、问题、决策目录名配置。
- 新增配置相关单元测试。

## 修改文件清单

- `src/core/stages/stage1/config.go`
- `src/core/stages/stage1/types.go`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/orchestrator_test.go`
- `src/core/agent/stages/stage1/docs/DESIGN.md`
- `src/core/stages/stage2/config.go`
- `src/core/stages/stage2/types.go`
- `src/core/stages/stage2/orchestrator.go`
- `src/core/stages/stage2/orchestrator_test.go`
- `src/core/agent/stages/stage2/docs/DESIGN.md`
- `src/core/stages/stage3/config.go`
- `src/core/stages/stage3/types.go`
- `src/core/stages/stage3/orchestrator.go`
- `src/core/stages/stage3/orchestrator_test.go`
- `src/core/agent/stages/stage3/docs/DESIGN.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
