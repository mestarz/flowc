# Stage 1 设计

## 目标

Stage 1 负责把原始故事材料整理为 Story Material Pack。

当前阶段只定义三类核心边界：

```text
goal.go        # 生成 Story Material Pack 的目标 Prompt
evaluation.go  # 审查 Story Material Pack 的验证 Prompt
loop.go        # Stage 1 workflow 标识和循环决策辅助
```

具体循环执行由 `core/loop.Engine` 负责。

## 输入

Stage 1 由 `storyc --workflow storyc --source <source...>` 控制流启动。

`source` 可以是文件或目录。目录输入会递归展开，并跳过 `.storyc`、`.git`。

## 执行流程

```text
收集输入源
  ↓
写入 .storyc/stage1/sources.json
  ↓
调用 loop.Engine
  ↓
Stage1 Goal Agent 写入 story_material_pack.json
  ↓
Stage1 Evaluation 输出 RESULT
  ↓
生成稳定 Stage 1 产物
```

Stage 1 不再维护拆分 Agent、审查 Agent、冲突 Agent 和本地模拟 Agent。Agent 只需要围绕单一目标生成最终材料包。

## 运行记录

Loop Engine 写入：

```text
.storyc/runs/stage1_material_pack/round_001/
  goal.md
  draft.md
  evaluation.md
  loop_decision.md
  agent_raw_output.txt
```

## Agent 输出

生成 Agent 必须写入：

```text
.storyc/stage1/agent/story_material_pack.json
```

JSON 结构使用 `StoryMaterialPack`。所有事实、角色、阵营、地点、规则、主题、冲突和问题都应保留 evidence。

Evaluation 输出 Markdown，并保留最小机器标记：

```text
RESULT: pass
RESULT: needs_revision
RESULT: ask_user
RESULT: failed
```

## 稳定产物

```text
.storyc/stage1/material_pack/story_material_pack.yaml
.storyc/stage1/material_pack/source_map.json
.storyc/stage1/material_pack/conflict_report.md
.storyc/stage1/material_pack/validation_report.md
.storyc/stage1/material_pack/README.md
.storyc/stage1/material_pack/manifest.json
.storyc/stage1/questions/open_questions.json
.storyc/stage1/decisions/confirmed_decisions.json
.storyc/stage1/decisions/decision_log.md
```

Markdown 材料包目录继续作为 Stage 2 的主要阅读入口。

## 边界约束

- Stage 1 只生成材料包，不生成蓝图、事件节点或代码。
- 业务规则写入 `goal.go` 和 `evaluation.go` 的自然语言 Prompt。
- 稳定结构体保留在 `types.go`。
- 读写最终产物的必要 IO 保留在 `orchestrator.go` 和 `write.go`。
