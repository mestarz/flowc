# Stage1~3 适配 Core Loop

| 字段 | 内容 |
| --- | --- |
| 编号 | 022 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

`core/loop` 已实现公共 Goal、Evaluation、Loop Decision 和 Engine。Stage1~3 仍保留旧的多 Agent 编排、本地模拟 Agent、分散 Prompt 和阶段内循环逻辑。

## 目标

- Stage1~3 改为围绕 `goal.go`、`evaluation.go`、`loop.go` 定义阶段边界。
- 删除旧多 Agent 编排和本地模拟 Agent。
- 保留必要输入读取、最终产物写入和稳定结构体。
- 保持已有 `Run/Request/Result` 对外入口。

## 实现内容

- Stage1 改为单一 `MaterialPackGoal` 和 `MaterialPackEvaluation`，通过 `loop.Engine` 生成 `story_material_pack.json`。
- Stage2 改为单一 `BlueprintGoal` 和 `BlueprintEvaluation`，通过 `loop.Engine` 生成 `blueprint_output.json`。
- Stage3 改为单一 `EventGraphGoal` 和 `EventGraphEvaluation`，通过 `loop.Engine` 生成 `event_output.json`。
- 删除 Stage1~3 的旧 local agent、prompt 文件、config 文件和旧测试。
- CLI 默认 Agent 改为 `codex`，移除对阶段 local agent 的依赖。
- 更新状态展示任务名，使用新 goal/evaluation 语义。
- 更新 Stage1~3 设计文档和 Stage1 输出定义说明。
- 新增轻量阶段测试覆盖 loop 适配后的稳定产物输出。

## 修改文件清单

- `src/main.go`
- `src/main_test.go`
- `src/status_agent.go`
- `src/status_agent_test.go`
- `src/core/stages/stage1/goal.go`
- `src/core/stages/stage1/evaluation.go`
- `src/core/stages/stage1/loop.go`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/orchestrator_test.go`
- `src/core/stages/stage1/types.go`
- `src/core/stages/stage1/write.go`
- `src/core/stages/stage1/docs/DESIGN.md`
- `src/core/stages/stage1/docs/OUT_DEFINE.md`
- `src/core/stages/stage2/goal.go`
- `src/core/stages/stage2/evaluation.go`
- `src/core/stages/stage2/loop.go`
- `src/core/stages/stage2/orchestrator.go`
- `src/core/stages/stage2/orchestrator_test.go`
- `src/core/stages/stage2/docs/DESIGN.md`
- `src/core/stages/stage3/goal.go`
- `src/core/stages/stage3/evaluation.go`
- `src/core/stages/stage3/loop.go`
- `src/core/stages/stage3/orchestrator.go`
- `src/core/stages/stage3/orchestrator_test.go`
- `src/core/stages/stage3/docs/DESIGN.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
