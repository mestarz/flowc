# Stage 1 支持 chunk 并行处理

| 字段 | 内容 |
| --- | --- |
| 编号 | 036 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 1 已经会先把输入材料切成多个 chunk，并为每个 chunk 写入独立输出目录。此前 chunk 处理是串行执行，多个切片会依次等待，无法利用天然隔离的产物目录提升处理效率。

## 目标

- chunk 阶段并行执行，每个 chunk 独立 Agent、独立输出目录、独立 WorkflowID。
- merge 阶段保持单 Agent 串行汇总，用于去重、冲突识别和最终 Story Material Pack 生成。
- 保留旧的单 Agent 调用方式兼容直接调用 Stage 1 的测试或代码。

## 实现内容

- Stage 1 Request 新增 `NewAgent` 和 `ChunkParallelism`。
- Stage 1 Orchestrator 将 chunk 处理拆为 `runChunks` 和 `runChunk`，通过 worker semaphore 控制并行度。
- workflow 控制流为 Stage 1 内部角色创建 Agent，角色名为 `stage1:chunk_XXX` 和 `stage1:merge`。
- 新增测试验证两个 chunk 可以并行执行。
- 更新 Stage 1 设计文档、README 和项目规则。

## 修改文件清单

- `README.md`
- `rules/stage1-material-pack.md`
- `src/core/cmd/app_test.go`
- `src/core/workflow/storyc/control_flow.go`
- `src/core/workflow/storyc/stages/stage1/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage1/orchestrator.go`
- `src/core/workflow/storyc/stages/stage1/orchestrator_test.go`
- `src/core/workflow/storyc/stages/stage1/types.go`

## 验证结果

- `gofmt` 已执行
- 在 `src/` 下执行 `GOCACHE=/tmp/storyc/go-build go test ./...` 通过
