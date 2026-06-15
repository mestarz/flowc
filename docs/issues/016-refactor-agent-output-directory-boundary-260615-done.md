# 调整 Agent 输出目录边界

| 字段 | 内容 |
| --- | --- |
| 编号 | 016 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

上一版让 Agent 写入指定文件，仍然让 Orchestrator 过度规定产物文件名和文件数量，不符合“Agent 直接干活”的边界。

## 目标

- Orchestrator 只指定输出目录和 JSON 格式。
- Agent 自行决定输出几个文件以及文件名。
- Orchestrator 从输出目录读取所有 JSON 并合并。
- 同步 Stage 1/2/3 设计文档。

## 实现内容

- 将 `agent.TaskRequest.OutputPath` 改为 `OutputDir`。
- Stage 1 chunk 输出改为 `.storyc/stage1/split/<chunk>/` 子目录。
- Stage 1/2/3 Prompt 改为要求写入输出目录。
- Stage 1/2/3 Orchestrator 改为读取目录内所有 JSON 文件并合并结果。
- LocalAgent 改为向输出目录写入 JSON 文件。

## 修改文件清单

- `src/core/agent/agent.go`
- `src/core/stages/stage1/*`
- `src/core/stages/stage2/*`
- `src/core/stages/stage3/*`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
