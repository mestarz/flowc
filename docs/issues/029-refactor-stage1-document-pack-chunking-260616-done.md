# 重构 Stage 1 文档型材料包与输入切片

| 字段 | 内容 |
| --- | --- |
| 编号 | 029 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-16 |

## 背景

Stage 1 原实现由单个 Agent 直接分析全部原始材料，并输出抽象事实/条目型材料包。真实材料规模增大后，单次 Agent 输入需要限制；同时开发者希望 Stage 1 稳定产物更贴近原始素材写法，输出 `characters/` 与 `world/` Markdown 文档树。

## 目标

- 为 Stage 1 增加 source chunk，限制单次 Agent 分析规模。
- 尽量不拆单个文件，仅当单文件估算超过 64K token 时拆分。
- 将 `StoryMaterialPack` 改为文档型结构。
- 稳定材料包输出 `characters/*.md` 与 `world/*.md`。
- 保留 chunk 与最终材料包的 evidence 中间产物，便于验证和合并追踪。
- 调整 Stage 2 读取新的文档型材料包。

## 实现内容

- 新增 `SourceChunk`、`ChunkManifest` 与 `MaterialDocument`。
- Stage 1 执行流程改为：收集源文件、估算行数/token、构建 chunk、逐 chunk 生成局部材料包、最终 merge 生成正式材料包。
- 新增 `.storyc/stage1/chunks/` 中间产物，包括 manifest、chunk sources、chunk 材料包、证据索引和覆盖报告。
- Stage 1 最终输出改为 `characters/`、`world/`、`evidence/` 文档树。
- Stage 2 改为读取 `.storyc/stage1/material_pack/story_material_pack.json`，并在 prompt 中引导读取 characters/world Markdown 文档。

## 修改文件清单

- `README.md`
- `src/core/workflow/storyc/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage1/types.go`
- `src/core/workflow/storyc/stages/stage1/chunk.go`
- `src/core/workflow/storyc/stages/stage1/chunk_test.go`
- `src/core/workflow/storyc/stages/stage1/goal.go`
- `src/core/workflow/storyc/stages/stage1/evaluation.go`
- `src/core/workflow/storyc/stages/stage1/schema.go`
- `src/core/workflow/storyc/stages/stage1/orchestrator.go`
- `src/core/workflow/storyc/stages/stage1/write.go`
- `src/core/workflow/storyc/stages/stage1/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage1/docs/OUT_DEFINE.md`
- `src/core/workflow/storyc/stages/stage2/types.go`
- `src/core/workflow/storyc/stages/stage2/goal.go`
- `src/core/workflow/storyc/stages/stage2/orchestrator.go`
- `src/core/workflow/storyc/stages/stage2/io.go`
- `src/core/workflow/storyc/stages/stage2/docs/DESIGN.md`

## 验证结果

```bash
env GOCACHE=/tmp/storyc-go-cache go test ./...
env GOCACHE=/tmp/storyc-go-cache ./build.sh
```

验证通过。
