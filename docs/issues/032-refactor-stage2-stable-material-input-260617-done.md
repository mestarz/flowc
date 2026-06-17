# Stage 2 由 Agent 按 prompt 读取 Stage 1 稳定材料产物

| 字段 | 内容 |
| --- | --- |
| 编号 | 032 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 2 原本由 Go 编排层预读 Stage 1 材料包，并曾读取 `.storyc/stage1/decisions/confirmed_decisions.json`。Stage 1 产物应由 Stage 2 Agent 按 prompt 自行读取，Go 编排层不应隐藏输入逻辑。

## 目标

- Stage 2 Go 编排层不预读 Stage 1 产物。
- Stage 2 prompt 明确要求 Agent 读取 `.storyc/stage1/material_pack/` 稳定材料产物。
- Stage 2 prompt 明确禁止读取 Stage 1 审计或过程产物。

## 实现内容

- 移除 Stage 2 Go 侧对 Stage 1 material pack 和 confirmed decisions 文件的读取。
- Stage 2 prompt 明确列出 `story_material_pack.json`、`story_material_pack.yaml`、`characters/`、`world/` 和 `evidence/evidence_index.json`。
- 调整 Stage 2 prompt 和 evaluation 表述，统一为“Stage 1 稳定材料包”。
- 移除 Stage 2 内部的 Stage 1 material pack 解析结构。
- 更新 Stage 2 设计文档、workflow 设计文档和 README。
- 调整测试夹具，验证 Stage 2 Go 编排层不依赖 Stage 1 material pack 文件。

## 修改文件清单

- `README.md`
- `src/core/workflow/storyc/control_flow_test.go`
- `src/core/workflow/storyc/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage2/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage2/evaluation.go`
- `src/core/workflow/storyc/stages/stage2/goal.go`
- `src/core/workflow/storyc/stages/stage2/io.go`
- `src/core/workflow/storyc/stages/stage2/orchestrator.go`
- `src/core/workflow/storyc/stages/stage2/orchestrator_test.go`
- `src/core/workflow/storyc/stages/stage2/prompt_test.go`
- `src/core/workflow/storyc/stages/stage2/types.go`

## 验证结果

- `GOCACHE=/tmp/storyc/go-build go test ./...` ✅
