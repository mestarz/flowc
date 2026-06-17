# 修正 Agent 执行错误导致 workflow 中断

| 字段 | 内容 |
| --- | --- |
| 编号 | 039 |
| 类型 | fix |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 1 并行 chunk 执行时，某个 Agent 内部命令失败会让 `Agent.Run` 返回错误，Loop Engine 直接向外返回该错误。Stage 1 还会在第一个 chunk 出错后取消其他 chunk，导致后续阶段不再执行，也不利于定位哪个 chunk 已完成、哪个 chunk 失败。

## 目标

- Agent 执行错误不直接中断 workflow，而是进入下一轮修复。
- Goal、Evaluation、Loop Decision 三类 Agent 执行错误都形成可追踪的 round 记录。
- Stage 1 并行 chunk 不因单个 chunk 失败立即取消其他 chunk。
- 保留程序级错误的向外暴露能力。

## 实现内容

- Loop Engine 将 Agent 执行错误转换为 `RESULT: needs_revision` 与 `DECISION: revise`。
- Codex Client 在 CLI 返回错误时仍返回已捕获的 session、stdout、stderr 和 last message。
- Stage 1 chunk 并发执行不再首错取消，等待所有 chunk 完成后汇总错误。
- 补充 Loop Engine 与 Stage 1 的回归测试。
- 更新 Loop 与 Stage 1 设计文档，并新增项目规则。

## 修改文件清单

- `rules/loop-recoverable-agent-errors.md`
- `src/core/agent/codex/client.go`
- `src/core/loop/docs/DESIGN.md`
- `src/core/loop/engine.go`
- `src/core/loop/engine_test.go`
- `src/core/workflow/storyc/stages/stage1/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage1/orchestrator.go`
- `src/core/workflow/storyc/stages/stage1/orchestrator_test.go`

## 验证结果

- `gofmt` 已执行
- 在 `src/` 下执行 `GOCACHE=/tmp/storyc/go-build go test ./...` 通过
