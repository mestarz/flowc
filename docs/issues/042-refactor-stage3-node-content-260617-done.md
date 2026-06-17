# 增加 Stage 3 事件节点正文内容

| 字段 | 内容 |
| --- | --- |
| 编号 | 042 |
| 类型 | refactor |
| 状态 | done |
| 时间 | 2026-06-17 |

## 背景

Stage 3 事件节点只有 `summary` 短摘要，无法支撑后续人物对白、过场动画和剧情正文扩写。事件中间层需要保留更完整的剧情描述。

## 目标

- 保留 `summary` 作为图谱速览字段。
- 新增 `content` 作为事件节点正文素材。
- 要求每个节点的 `content` 写 200 到 300 字左右，包含场景、人物动作、现场气氛、冲突推进和可演出细节。

## 实现内容

- `EventNode` 新增 `content` 字段。
- Stage 3 Goal prompt 要求每个 node 输出 `content`，并说明 `summary` 与 `content` 的职责区别。
- Stage 3 Evaluation prompt 增加节点正文长度和可扩展性检查。
- 更新测试 fixture、Stage 3 设计文档和长期规则。

## 修改文件清单

- `src/core/workflow/storyc/stages/stage3/types.go`
- `src/core/workflow/storyc/stages/stage3/goal.go`
- `src/core/workflow/storyc/stages/stage3/evaluation.go`
- `src/core/workflow/storyc/stages/stage3/docs/DESIGN.md`
- `src/core/workflow/storyc/stages/stage3/orchestrator_test.go`
- `src/core/workflow/storyc/control_flow_test.go`
- `src/core/cmd/app_test.go`
- `rules/stage3-event-draft.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过
