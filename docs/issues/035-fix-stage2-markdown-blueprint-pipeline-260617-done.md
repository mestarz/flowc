# 修正 Stage 2 Markdown 蓝图链路

| 字段 | 内容 |
| --- | --- |
| 编号 | 035 |
| 类型 | fix |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 2 已调整为输出 Narrative Blueprint 文档，但编排、测试和文档中仍残留旧 `blueprint_output.json`、`mainline_blueprint.yaml` 与 `blueprint_graph.json` 约束。实际执行时，评估 Agent 还可能猜测 `events/` 下存在同名事件文件，导致读取不存在文件后失败。

## 目标

- Stage 1 prompt 强化 `events` 故事设定提取。
- Stage 2 只生成 Markdown 蓝图产物。
- Stage 3 按 prompt 读取 Stage 2 Markdown 蓝图，不再依赖旧 YAML/JSON 蓝图结构。
- 文档、规则和测试与新链路保持一致。

## 实现内容

- Stage 1 Goal/Evaluation 增加具体故事、剧情片段、关键经历和已发生冲突的提取要求。
- Stage 2 Orchestrator 只校验 `.storyc/stage2/blueprints/narrative_blueprint.md` 是否生成。
- Stage 2 删除旧结构化蓝图输出类型和旧 IO 写出逻辑。
- Stage 2 Goal/Evaluation 明确 `events/` 优先、空目录处理和禁止猜测同名事件文件。
- Stage 3 Goal 改为提示 Agent 读取 `narrative_blueprint.md`，并删除旧蓝图结构读取逻辑。
- 更新 README、设计文档、项目规则和相关测试。

## 修改文件清单

- `README.md`
- `rules/stage2-blueprint.md`
- `rules/stage3-event-draft.md`
- `src/core/cmd/app_test.go`
- `src/core/workflow/storyc/control_flow_test.go`
- `src/core/workflow/storyc/stages/stage1/evaluation.go`
- `src/core/workflow/storyc/stages/stage1/goal.go`
- `src/core/workflow/storyc/stages/stage1/prompt_test.go`
- `src/core/workflow/storyc/stages/stage2/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage2/docs/OUT_DEFINE.md`
- `src/core/workflow/storyc/stages/stage2/evaluation.go`
- `src/core/workflow/storyc/stages/stage2/goal.go`
- `src/core/workflow/storyc/stages/stage2/orchestrator.go`
- `src/core/workflow/storyc/stages/stage2/orchestrator_test.go`
- `src/core/workflow/storyc/stages/stage2/prompt_test.go`
- `src/core/workflow/storyc/stages/stage2/types.go`
- `src/core/workflow/storyc/stages/stage3/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage3/goal.go`
- `src/core/workflow/storyc/stages/stage3/io.go`
- `src/core/workflow/storyc/stages/stage3/orchestrator.go`
- `src/core/workflow/storyc/stages/stage3/orchestrator_test.go`
- `src/core/workflow/storyc/stages/stage3/types.go`

## 验证结果

- `gofmt` 已执行
- 在 `src/` 下执行 `GOCACHE=/tmp/storyc/go-build go test ./...` 通过
