# 定义 Stage 2 蓝图文档输出

| 字段 | 内容 |
| --- | --- |
| 编号 | 033 |
| 类型 | docs |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 2 的蓝图输出不应被理解为 JSON 图结构，也不应提前拆成 Stage 3 事件节点。开发者确认蓝图应描述剧情大方向、大事件范围、成功失败走向和后续拆节点约束。

## 目标

- 新增 Stage 2 输出定义文档。
- 将 Stage 2 prompt 调整为蓝图文档语义。
- 将 Stage 2 Evaluation 调整为检查剧情逻辑、证据链和分支约束。

## 实现内容

- 新增 `OUT_DEFINE.md`，定义蓝图事件文档的内容边界。
- Prompt 不再要求 JSON，改为要求 Narrative Blueprint 文档。
- Evaluation 检查大事件范围、必出/禁出内容、成功失败走向、失败分支和 Stage 3 拆分指导。
- 更新 Stage 2 设计文档和 prompt 测试。

## 修改文件清单

- `src/core/workflow/storyc/stages/stage2/docs/OUT_DEFINE.md`
- `src/core/workflow/storyc/stages/stage2/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage2/goal.go`
- `src/core/workflow/storyc/stages/stage2/evaluation.go`
- `src/core/workflow/storyc/stages/stage2/prompt_test.go`

## 验证结果

- `GOCACHE=/tmp/storyc/go-build go test ./...` ✅
