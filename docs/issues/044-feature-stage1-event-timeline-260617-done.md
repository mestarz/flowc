# 增加 Stage 1 事件时间线文档

| 字段 | 内容 |
| --- | --- |
| 编号 | 044 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

原始材料中可能已经写明事件先后顺序，但 Stage 1 汇总为零散 `events` 文档后容易丢失整体时间关系。Stage 2 生成蓝图时需要知道哪些事件有必然先后，哪些事件可以并行或在游戏中错开触发。

## 目标

- Stage 1 在多个事件存在时输出 `events/event_timeline.md`。
- 时间线文档描述大致时间顺序、必然先后关系、可并行/可错开的事件和顺序待确认项。
- Stage 2 优先读取该文档来生成蓝图事件关联，但不把可浮动事件强行线性化。

## 实现内容

- Stage 1 Goal/Merge Prompt 要求生成 `events/event_timeline.md`。
- Stage 1 Evaluation 检查多个事件时是否保留时间线文档。
- Stage 1 README/manifest 将 `events/event_timeline.md` 标为 Stage 2 入口。
- Stage 2 Goal/Evaluation Prompt 明确优先读取和继承事件时间线。
- 更新 Stage 1/Stage 2 输出定义、长期规则和 prompt 测试。

## 修改文件清单

- `src/core/workflow/storyc/stages/stage1/goal.go`
- `src/core/workflow/storyc/stages/stage1/evaluation.go`
- `src/core/workflow/storyc/stages/stage1/schema.go`
- `src/core/workflow/storyc/stages/stage1/write.go`
- `src/core/workflow/storyc/stages/stage1/docs/OUT_DEFINE.md`
- `src/core/workflow/storyc/stages/stage1/prompt_test.go`
- `src/core/workflow/storyc/stages/stage2/goal.go`
- `src/core/workflow/storyc/stages/stage2/evaluation.go`
- `src/core/workflow/storyc/stages/stage2/docs/OUT_DEFINE.md`
- `src/core/workflow/storyc/stages/stage2/prompt_test.go`
- `rules/stage1-material-pack.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过
