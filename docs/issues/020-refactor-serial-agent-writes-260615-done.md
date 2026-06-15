# 串行执行写入 Agent

| 字段 | 内容 |
| --- | --- |
| 编号 | 020 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

现阶段 Agent 会直接写入 Orchestrator 指定的输出目录。为了降低并发写入和状态展示复杂度，开发者确认当前阶段一次只执行一个写入 Agent，并发后续再优化。

## 目标

- Stage 1 拆分 Agent 按 chunk 顺序串行执行。
- Stage 2、Stage 3 设计文档明确当前写入 Agent 串行执行。
- 增加测试避免后续误改回并发调用。

## 实现内容

- 移除 Stage 1 split Agent 的 goroutine 和 WaitGroup。
- 新增 Stage 1 split Agent 串行执行测试。
- 更新三个 Stage 的 `DESIGN.md`，明确写入 Agent 当前串行执行。

## 修改文件清单

- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/orchestrator_test.go`
- `src/core/stages/stage1/docs/DESIGN.md`
- `src/core/stages/stage2/docs/DESIGN.md`
- `src/core/stages/stage3/docs/DESIGN.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
