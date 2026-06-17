# 调整 Stage 2 蓝图事件为独立文档

| 字段 | 内容 |
| --- | --- |
| 编号 | 040 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 2 当前要求 Agent 只输出 `narrative_blueprint.md`，导致所有蓝图事件正文被合并到一个文档里。实际预期是每个蓝图事件独立成文档，便于 Stage 3 后续把单个蓝图事件拆成单入单出或单入多出的自闭环事件组。

## 目标

- 不新增复杂结构体，用 Markdown 文档集合表达 Stage 2 蓝图。
- `narrative_blueprint.md` 只作为总览、阅读入口和事件索引。
- 每个蓝图事件写入独立 Markdown 文档。
- 每个事件文档写清前置关系、触发条件、时间位置或浮动事件插入条件。
- Evaluation 重点检查事件关联、矛盾、完备性和语言逻辑。

## 实现内容

- 更新 Stage 2 Goal Prompt，要求输出 `narrative_blueprint.md` 和 `blueprints/events/*.md`。
- 更新 Stage 2 Evaluation Prompt，强化事件关联、矛盾、完备性和语言逻辑审查。
- 创建 Stage 2 `blueprints/events/` 输出目录。
- 更新 Stage 3 Goal Prompt，读取 Stage 2 总览和事件文档目录。
- 更新 Stage 2/3 设计文档、项目规则和回归测试。

## 修改文件清单

- `rules/stage2-blueprint-event-documents.md`
- `src/core/workflow/storyc/control_flow_test.go`
- `src/core/workflow/storyc/stages/stage2/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage2/evaluation.go`
- `src/core/workflow/storyc/stages/stage2/goal.go`
- `src/core/workflow/storyc/stages/stage2/orchestrator.go`
- `src/core/workflow/storyc/stages/stage2/orchestrator_test.go`
- `src/core/workflow/storyc/stages/stage2/prompt_test.go`
- `src/core/workflow/storyc/stages/stage3/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage3/goal.go`
- `src/core/workflow/storyc/stages/stage3/prompt_test.go`

## 验证结果

- `gofmt` 已执行
- 在 `src/` 下执行 `GOCACHE=/tmp/storyc/go-build go test ./...` 通过
