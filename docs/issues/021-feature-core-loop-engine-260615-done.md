# 实现 Core Loop 公共循环引擎

| 字段 | 内容 |
| --- | --- |
| 编号 | 021 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

`src/core/loop/docs/DESIGN.md` 已定义 Goal、Evaluation、Loop Decision 和 Engine 的公共执行边界，但 `src/core/loop` 代码尚未实现对应能力。

## 目标

- 实现 Goal、Evaluation、Loop Decision 的核心类型。
- 实现通用 Engine，串联生成、审查和循环决策。
- 写入 `.storyz/runs/{workflow_id}/round_XXX/` 过程记录。
- 保持语义输出以 Markdown 为主，仅解析最小状态标记。

## 实现内容

- 新增 `GoalContext`、`ArtifactSpec`、`InputSpec` 等目标上下文类型。
- 新增 `EvaluationContext`、`ValidationMetric`、`EvaluationResult` 和 `RESULT` 状态解析。
- 新增 `LoopAction`、`LoopDecision`、`Iteration` 和 `DECISION` 解析。
- 新增 `Engine.Run`，支持执行 Agent、审查 Agent、决策 Agent，以及无决策 Agent 时的规则决策。
- 新增 loop 单元测试，覆盖通过审查结束、决策 Agent 提问、运行目录记录。
- 更新 loop 设计文档，补充当前实现边界。

## 修改文件清单

- `src/core/loop/engine.go`
- `src/core/loop/evaluation.go`
- `src/core/loop/goal.go`
- `src/core/loop/loop.go`
- `src/core/loop/engine_test.go`
- `src/core/loop/docs/DESIGN.md`
- `docs/issues/021-feature-core-loop-engine-260615-done.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
