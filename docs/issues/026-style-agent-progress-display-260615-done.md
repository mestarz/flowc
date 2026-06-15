# Agent 过程展示样式优化

| 字段 | 内容 |
| --- | --- |
| 编号 | 026 |
| 类型 | style |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

当前独占界面已经能展示 Codex 过程事件，但 Agent 调用没有清晰区分执行、验证和循环决策，工具调用和输出也缺少稳定视觉标识。

## 目标

- 清晰拆分执行、验证、循环决策三类 Agent 调用。
- 工具调用和工具输出使用独立标识展示。
- 使用干净 ANSI 颜色和短标签，不依赖 emoji。

## 实现内容

- `statusAgent` 输出改为 `EXEC`、`CHECK`、`LOOP` 三类调用区块。
- 增加 `style.go` 统一 ANSI 标签样式。
- Codex 事件展示改为 `PROC`、`TOOL`、`OUT`、`DONE` 等缩进标签。
- `TOOL` 和 `OUT` 长内容自动换成多行块，避免长命令撑开终端宽度。
- Loop 决策 prompt 识别为 `loop-decision`。
- 更新单元测试和 `core/cmd` 设计文档。

## 修改文件清单

- `src/core/cmd/status_agent.go`
- `src/core/cmd/status_agent_test.go`
- `src/core/cmd/style.go`
- `src/core/agent/codex/events.go`
- `src/core/agent/codex/events_test.go`
- `src/core/cmd/docs/DESIGN.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-build-cache go test ./...` 通过。
- `GOCACHE=/tmp/storyc/go-build-cache ./build.sh` 通过。
