# 调整 Stage 1 chunk 打包策略

| 字段 | 内容 |
| --- | --- |
| 编号 | 014 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

Stage 1 旧逻辑按单文件固定 500 行切分，容易把小文件拆成过多 chunk，也会破坏单个大文件的上下文连续性。

## 目标

- 多个小文件优先打包到接近 12k token / 1000 行的 chunk。
- 单个文件超过常规目标时保持完整。
- 单个文件超过 64k token 时才按行切分。
- 保留可追溯的 source path、原始行号和 chunk 内行号。

## 实现内容

- 将 Stage 1 配置改为 `ChunkTargetTokens`、`ChunkTargetLines`、`MaxSingleFileTokens`。
- 新增 `ChunkPart` 元数据，记录原始文件片段和其在 `chunk.text` 内的位置。
- 重写 `splitSources`，支持小文件合包、单文件完整保留和超大文件按 token 估算切分。
- 更新拆分 Agent prompt、本地 Agent 行号映射与 Stage 1 设计文档。
- 更新 Stage 1 chunk 相关单元测试。

## 修改文件清单

- `src/core/stages/stage1/config.go`
- `src/core/stages/stage1/types.go`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/local_agents.go`
- `src/core/stages/stage1/prompts.go`
- `src/core/stages/stage1/orchestrator_test.go`
- `src/core/agent/stages/stage1/docs/DESIGN.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
