# 调整 Stage 3 事件群中间层输出

| 字段 | 内容 |
| --- | --- |
| 编号 | 041 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 3 旧产物是扁平 `events` 事件草稿，缺少参与人物、卡槽、四档结果和随机候选分支，无法稳定导出到游戏事件文件。

## 目标

- 将 Stage 3 主产物调整为 `eventGroups` 事件群中间层。
- 每个事件节点固定包含大成功、成功、失败、大失败四档结果。
- 必定推进节点允许四档结果指向同一节点，差异用文本描述。
- 不提前结构化数值系统，人物状态、好感、忠诚、资源和线索变化先写入 `effectText`。

## 实现内容

- 新增 `EventGroup`、`EventNode`、`NodeOutcomes`、`EventOutcome` 等 Stage 3 类型。
- Stage 3 Goal/Evaluation prompt 改为要求输出 `eventGroups`。
- GraphView 改为从四档 outcome 生成边。
- 稳定产物从 `event_drafts.json` 调整为 `event_groups.json`。
- 更新 Stage 3 设计文档和长期规则。
- 新增 Agent 文件读取边界规则：AI 生成/审查侧自行读文件，程序侧只做格式、JSON 和质量校验。

## 修改文件清单

- `src/core/workflow/storyc/stages/stage3/types.go`
- `src/core/workflow/storyc/stages/stage3/goal.go`
- `src/core/workflow/storyc/stages/stage3/evaluation.go`
- `src/core/workflow/storyc/stages/stage3/orchestrator.go`
- `src/core/workflow/storyc/stages/stage3/io.go`
- `src/core/workflow/storyc/stages/stage3/docs/DESIGN.md`
- `src/core/workflow/storyc/control_flow.go`
- `src/core/cmd/app_test.go`
- `src/core/workflow/storyc/control_flow_test.go`
- `src/core/workflow/storyc/stages/stage3/orchestrator_test.go`
- `src/core/workflow/storyc/stages/stage3/prompt_test.go`
- `rules/stage3-event-draft.md`
- `rules/agent-file-reading-boundary.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过
