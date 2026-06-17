# 修正 Loop Decision 职责边界

| 字段 | 内容 |
| --- | --- |
| 编号 | 038 |
| 类型 | fix |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 3 执行中，Loop Decision Agent 在判断循环动作时直接读取蓝图和事件图，并尝试修正 `event_output.json`。Loop Decision 原本只应该判断是否进入下一轮循环，不应该修改业务产物。

## 目标

- 明确 Loop Decision 只做 `continue`、`revise`、`ask_user`、`done`、`failed` 决策。
- 需要修正产物时返回 `DECISION: revise`，由下一轮 Goal Agent 执行修正。
- 避免 Loop Decision Agent 读写业务文件或越权修复产物。

## 实现内容

- 强化 `decisionPrompt` 的职责边界，明确禁止修复、禁止修改业务文件、禁止重新读取业务文件核对细节。
- 将通用 storyc 运行上下文里的“生成或修正产物”说明改为只适用于 Goal 任务。
- 补充测试覆盖 Loop Decision 的边界提示。
- 更新 Loop 设计文档和项目规则。

## 修改文件清单

- `rules/loop-decision-boundary.md`
- `src/core/loop/docs/DESIGN.md`
- `src/core/loop/engine.go`
- `src/core/loop/engine_test.go`
- `src/core/loop/loop.go`

## 验证结果

- `gofmt` 已执行
- 在 `src/` 下执行 `GOCACHE=/tmp/storyc/go-build go test ./...` 通过
