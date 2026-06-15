# 调整 Agent 输出文件边界

| 字段 | 内容 |
| --- | --- |
| 编号 | 015 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

原实现把 Agent 当成 JSON 返回函数，Orchestrator 读取最后一条回复并写入阶段文件；这不符合“Agent 直接执行任务并写产物，Orchestrator 只编排任务”的边界。

## 目标

- Agent 任务直接写入 Orchestrator 指定的输出文件。
- Orchestrator 不再把 `LastMessage` 作为业务数据来源。
- local/codex Agent 使用同一套任务语义。
- 同步 Stage 1/2/3 设计文档。

## 实现内容

- 在 `agent.TaskRequest` 中新增 `OutputPath`。
- Stage 1/2/3 Prompt 明确要求 Agent 写入输出文件。
- Stage 1/2/3 Orchestrator 改为从输出文件读取 Agent 产物。
- LocalAgent 改为执行任务后直接写 `OutputPath`。
- 保留 `LastMessage` 作为日志和排查信息，不作为业务数据。

## 修改文件清单

- `src/core/agent/agent.go`
- `src/core/stages/stage1/*`
- `src/core/stages/stage2/*`
- `src/core/stages/stage3/*`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
