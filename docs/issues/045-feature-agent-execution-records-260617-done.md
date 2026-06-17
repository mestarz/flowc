# 增加 Agent 执行记录目录

| 字段 | 内容 |
| --- | --- |
| 编号 | 045 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

同一次 storyc 程序执行中会有多个 Agent 依次或并行执行。后续 Agent 需要能追溯前面 Agent 做了什么、产物在哪里、当前执行处于哪个控制流中。

## 目标

- 一次 storyc 程序执行共享同一个 `run_id`。
- 每个 Agent prompt 中明确给出 `run_id`、`workflow_id`、Agent 角色、执行记录目录和当前执行记录文件路径。
- Agent 在完成任务前自行写入简短 Markdown 执行记录。
- 后续 Agent 可以读取 `.storyc/agent_records/<run_id>/` 追溯同一次执行上下文。

## 实现内容

- `GoalContext` 和 `EvaluationContext` 新增 Agent 执行记录上下文字段。
- `loop.Engine` 为 goal、evaluation、decision Agent 注入执行记录 prompt。
- `storyc` 控制流生成并向 Stage 1/2/3 传递共享 `run_id`。
- Stage 1/2/3 Request 新增 `RunID`。
- 更新 loop/storyc 设计文档、长期规则和测试。

## 修改文件清单

- `src/core/loop/engine.go`
- `src/core/loop/goal.go`
- `src/core/loop/evaluation.go`
- `src/core/loop/engine_test.go`
- `src/core/loop/docs/DESIGN.md`
- `src/core/workflow/storyc/control_flow.go`
- `src/core/workflow/storyc/control_flow_test.go`
- `src/core/workflow/storyc/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage1/types.go`
- `src/core/workflow/storyc/stages/stage1/orchestrator.go`
- `src/core/workflow/storyc/stages/stage2/types.go`
- `src/core/workflow/storyc/stages/stage2/orchestrator.go`
- `src/core/workflow/storyc/stages/stage3/types.go`
- `src/core/workflow/storyc/stages/stage3/orchestrator.go`
- `rules/agent-execution-records.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过
