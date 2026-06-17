# Stage 2 设计

## 目标

Stage 2 负责基于 Stage 1 Story Material Pack 生成 Narrative Blueprint。

当前阶段只定义三类核心边界：

```text
goal.go        # 生成蓝图的目标 Prompt
evaluation.go  # 审查蓝图的验证 Prompt
loop.go        # Stage 2 workflow 标识和循环决策辅助
```

具体循环执行由 `core/loop.Engine` 负责。

## 输入

Stage 2 由 `storyc --workflow storyc --source <source...>` 控制流在 Stage 1 完成后启动。

蓝图目标由 storyc workflow 内置，不从 CLI 单独接收参数。

Agent 按 prompt 读取：

```text
.storyc/stage1/material_pack/story_material_pack.json
.storyc/stage1/material_pack/story_material_pack.yaml
.storyc/stage1/material_pack/characters/
.storyc/stage1/material_pack/world/
.storyc/stage1/material_pack/events/
.storyc/stage1/material_pack/evidence/evidence_index.json
```

## 执行流程

```text
Agent 按 prompt 读取 Stage 1 稳定材料包
  ↓
调用 loop.Engine
  ↓
Stage2 Goal Agent 写入蓝图文档
  ↓
Stage2 Evaluation 输出 RESULT
  ↓
读取蓝图产物
  ↓
生成蓝图图谱和稳定 Stage 2 产物
```

Stage 2 不再维护独立蓝图 Agent、本地模拟 Agent 和单独 review Agent。Agent 只需要围绕单一目标生成最终蓝图输出。

## 运行记录

Loop Engine 写入：

```text
.storyc/runs/stage2_blueprint/round_001/
  goal.md
  draft.md
  evaluation.md
  loop_decision.md
  agent_raw_output.txt
```

## Agent 输出

生成 Agent 输出 Narrative Blueprint 文档。蓝图文档描述大事件范围、参与者、核心冲突、必出内容、禁出内容、成功和失败走向，以及 Stage 3 拆分事件节点时需要遵守的剧情约束。

蓝图具体内容样式由 `goal.go` 中的自然语言参考样式约束，不在 Stage 2 新增独立结构定义。Evaluation 检查蓝图是否描述大事件范围、是否有清晰分支和证据链、是否可供 Stage 3 拆分事件节点。

Evaluation 输出 Markdown，并保留最小机器标记：

```text
RESULT: pass
RESULT: needs_revision
RESULT: ask_user
RESULT: failed
```

## 稳定产物

```text
.storyc/stage2/mainline_blueprint.yaml
.storyc/stage2/blueprint_graph.json
.storyc/stage2/evidence_report.md
.storyc/stage2/reasoning_validation_report.md
.storyc/stage2/questions/open_questions.json
.storyc/stage2/decisions/confirmed_decisions.json
.storyc/stage2/decisions/decision_log.md
.storyc/stage2/blueprints/*.yaml
```

## 边界约束

- Stage 2 只生成大粒度蓝图，不生成 Stage 3 事件节点或代码。
- Stage 2 Go 编排层不预读 Stage 1 产物，只在 prompt 中指示 Agent 读取 Stage 1 稳定材料产物。
- Stage 2 Agent 不读取 Stage 1 审计或过程产物。
- 业务规则写入 `goal.go` 和 `evaluation.go` 的自然语言 Prompt。
- 稳定结构体保留在 `types.go`。
- 读写最终产物的必要 IO 保留在 `orchestrator.go` 和 `io.go`。
