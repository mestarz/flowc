# Stage 1 新增 events 故事设定分类

| 字段 | 内容 |
| --- | --- |
| 编号 | 034 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 1 原本只输出 `characters` 和 `world` 两类材料。Stage 2 生成蓝图时还需要具体故事、剧情片段、关键经历和已发生冲突作为参考。

## 目标

- Stage 1 新增 `events` 稳定材料分类。
- `.storyc/stage1/material_pack/events/` 写出 Markdown 文档。
- Stage 2 prompt 将 `events/` 作为稳定材料入口。

## 实现内容

- 扩展 Stage 1 schema、Goal 和 Evaluation，允许 `documents.category` 使用 `events`。
- Stage 1 Markdown 材料包新增 `events/` 目录、README 和 manifest 入口。
- 更新 Stage 1/Stage 2 设计文档、输出定义、README 和项目规则。
- 补充测试覆盖 `events` 文档落盘和 prompt 约束。

## 修改文件清单

- `README.md`
- `rules/stage1-material-pack.md`
- `rules/stage2-blueprint.md`
- `src/core/workflow/storyc/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage1/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage1/docs/OUT_DEFINE.md`
- `src/core/workflow/storyc/stages/stage1/evaluation.go`
- `src/core/workflow/storyc/stages/stage1/goal.go`
- `src/core/workflow/storyc/stages/stage1/orchestrator_test.go`
- `src/core/workflow/storyc/stages/stage1/prompt_test.go`
- `src/core/workflow/storyc/stages/stage1/schema.go`
- `src/core/workflow/storyc/stages/stage1/write.go`
- `src/core/workflow/storyc/stages/stage2/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage2/goal.go`

## 验证结果

- `GOCACHE=/tmp/storyc/go-build go test ./...` ✅
