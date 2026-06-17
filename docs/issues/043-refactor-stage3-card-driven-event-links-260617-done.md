# 增加 Stage 3 卡牌驱动事件关联

| 字段 | 内容 |
| --- | --- |
| 编号 | 043 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 3 事件节点需要支持类似卡牌拖入的玩法：同一事件可以根据放入角色不同得到不同结果。蓝图之间也不应全部依赖线性 `nextNodeId`，部分关联应通过中间卡牌存在或数量阈值触发。

## 目标

- 事件卡槽能区分必选固定角色和可选候选角色。
- 事件结果能生成、增加、消耗或移除中间卡牌。
- 事件群或节点能通过中间卡牌存在或数量阈值触发。
- 支持蓝图之间通过中间卡牌桥接，增加游戏变化性。

## 实现内容

- `EventGroup` 和 `EventNode` 新增 `triggerConditions`。
- `EventSlot` 新增 `required`，表达必选或可选参与。
- `EventOutcome` 新增 `cardEffects`，表达结果对中间卡牌的影响。
- 新增 `CardCondition` 和 `CardEffect` 中间层结构。
- 更新 Stage 3 Goal/Evaluation prompt、设计文档和长期规则。

## 修改文件清单

- `src/core/workflow/storyc/stages/stage3/types.go`
- `src/core/workflow/storyc/stages/stage3/orchestrator.go`
- `src/core/workflow/storyc/stages/stage3/goal.go`
- `src/core/workflow/storyc/stages/stage3/evaluation.go`
- `src/core/workflow/storyc/stages/stage3/docs/DESIGN.md`
- `rules/stage3-event-draft.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过
