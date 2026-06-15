# 实现 Stage 1 故事材料包生成

| 字段 | 内容 |
| --- | --- |
| 编号 | 002 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

Stage 1 需要将原始故事材料整理为 Story Material Pack，并保留证据链、冲突和问题队列。

## 目标

- 切分输入源为最多 500 行的 chunk。
- 调用拆分、审查、冲突解决阶段。
- 写出 `.storyc/stage1/` 下的中间产物和最终 SMP。

## 实现内容

- 新增 Stage 1 核心数据结构和编排器。
- 新增本地 Agent 基线实现。
- 新增 JSON/YAML 产物写出和报告生成。
- 新增单元测试覆盖 chunk 和 Stage 1 输出。

## 修改文件清单

- `src/core/agent/stages/stage1/docs/DESIGN.md`
- `src/core/stages/stage1/types.go`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/prompts.go`
- `src/core/stages/stage1/write.go`
- `src/core/stages/stage1/local_agents.go`
- `src/core/stages/stage1/orchestrator_test.go`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
