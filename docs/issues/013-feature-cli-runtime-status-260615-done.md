# 增加 CLI 运行状态展示

| 字段 | 内容 |
| --- | --- |
| 编号 | 013 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

使用 Codex Agent 运行 Stage 时，任务可能耗时较长，CLI 需要展示当前运行状态，但不需要交互式操作。

## 目标

- CLI 运行时展示 Agent 任务开始、完成、失败和耗时。
- 状态输出不影响 stdout 的最终产物路径。
- 不修改 Stage 核心 Request API。

## 实现内容

- 新增 CLI 层 `statusAgent` 包装器。
- Stage 1/2/3 CLI 创建 Agent 时统一包裹状态输出。
- 状态日志写入 stderr，stdout 继续输出最终产物路径。
- 新增状态包装器单元测试。
- 更新 Stage 1/2/3 设计文档说明状态输出行为。

## 修改文件清单

- `src/main.go`
- `src/status_agent.go`
- `src/status_agent_test.go`
- `src/core/agent/stages/stage1/docs/DESIGN.md`
- `src/core/agent/stages/stage2/docs/DESIGN.md`
- `src/core/agent/stages/stage3/docs/DESIGN.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
