# 增强 Stage 1 Agent 输出归一化

| 字段 | 内容 |
| --- | --- |
| 编号 | 011 |
| 类型 | fix |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

使用 Codex Agent 执行 Stage 1 时，模型可能将单条 `evidence` 输出为对象，而 Go 结构要求 `evidence` 为数组，导致解析 panic。

## 目标

- 兼容常见 JSON 形态差异。
- 保持最终 SMP 结构稳定，`evidence` 仍统一为数组。
- 不伪造事实，不补充缺失证据。

## 实现内容

- 新增 Stage 1 Agent 输出归一化逻辑。
- 支持 `evidence` 单对象转数组。
- 支持 `lines` 单数字或单元素数组转 `[line, line]`。
- 强化 Stage 1 prompt 的 JSON schema 示例。
- 更新 Stage 1 设计文档说明归一化边界。

## 修改文件清单

- `src/core/stages/stage1/normalize.go`
- `src/core/stages/stage1/normalize_test.go`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/prompts.go`
- `src/core/agent/stages/stage1/docs/DESIGN.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
