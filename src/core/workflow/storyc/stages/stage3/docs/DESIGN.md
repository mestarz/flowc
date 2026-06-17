# Stage 3 设计

## 目标

Stage 3 负责基于 Stage 2 蓝图生成事件草稿和可浏览剧情图。

当前阶段只定义三类核心边界：

```text
goal.go        # 生成事件图的目标 Prompt
evaluation.go  # 审查事件图的验证 Prompt
loop.go        # Stage 3 workflow 标识和循环决策辅助
```

具体循环执行由 `core/loop.Engine` 负责。

## 输入

Stage 3 由 `storyc --workflow storyc --source <source...>` 控制流在 Stage 2 完成后启动。

Agent 按 prompt 读取：

```text
.storyc/stage2/blueprints/narrative_blueprint.md
.storyc/stage2/blueprints/events/*.md
```

Stage 3 不读取旧版 Stage 2 YAML、JSON 图谱或 decisions 目录。

## 执行流程

```text
Agent 按 prompt 读取 Stage 2 Markdown 蓝图总览和事件文档
  ↓
调用 loop.Engine
  ↓
Stage3 Goal Agent 写入 event_output.json
  ↓
Stage3 Evaluation 输出 RESULT
  ↓
读取事件 JSON
  ↓
生成 graph_view 和稳定 Stage 3 产物
```

Stage 3 不再维护独立事件 Agent、本地模拟 Agent 和单独 review Agent。Agent 只需要围绕单一目标生成最终事件输出。

## 运行记录

Loop Engine 写入：

```text
.storyc/runs/stage3_event_graph/round_001/
  goal.md
  draft.md
  evaluation.md
  loop_decision.md
  agent_raw_output.txt
```

## Agent 输出

生成 Agent 必须写入：

```text
.storyc/stage3/events/events/event_output.json
```

JSON 结构：

```text
EventOutput
  events
  questions
```

Evaluation 输出 Markdown，并保留最小机器标记：

```text
RESULT: pass
RESULT: needs_revision
RESULT: ask_user
RESULT: failed
```

## 稳定产物

```text
.storyc/stage3/graph/graph_view.json
.storyc/stage3/events/event_drafts.json
.storyc/stage3/events/events/*.yaml
.storyc/stage3/review/validation_report.md
.storyc/stage3/review/branch_evidence_report.md
.storyc/stage3/questions/open_questions.json
.storyc/stage3/decisions/confirmed_decisions.json
.storyc/stage3/decisions/decision_log.md
```

## 边界约束

- Stage 3 只生成事件草稿和剧情图，不修改 Stage 2 蓝图，不生成代码。
- Stage 3 Go 编排层不预读 Stage 2 蓝图结构，只在 prompt 中指示 Agent 读取 Stage 2 Markdown 蓝图总览和事件文档。
- Stage 3 以 `.storyc/stage2/blueprints/events/*.md` 作为蓝图事件正文来源，每个蓝图事件拆成一个单入单出或单入多出的自闭环事件组。
- Stage 3 不读取 `.storyc/stage2/mainline_blueprint.yaml`、`.storyc/stage2/blueprint_graph.json` 或 `.storyc/stage2/decisions/`。
- 业务规则写入 `goal.go` 和 `evaluation.go` 的自然语言 Prompt。
- 稳定结构体保留在 `types.go`。
- 读写最终产物的必要 IO 保留在 `orchestrator.go` 和 `io.go`。
