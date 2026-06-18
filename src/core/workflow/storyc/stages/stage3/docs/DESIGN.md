# Stage 3 设计

## 目标

Stage 3 负责基于 Stage 1 Story Material Pack 和 Stage 2 Story Structure Plan 生成 Narrative Blueprint。

当前阶段只定义三类核心边界：

```text
goal.go        # 生成蓝图的目标 Prompt
evaluation.go  # 审查蓝图的验证 Prompt
loop.go        # Stage 3 workflow 标识和循环决策辅助
```

具体循环执行由 `core/loop.Engine` 负责。

## 输入

Stage 3 由 `flowc --workflow storyc --source <source...>` 控制流在 Stage 2 完成后启动。

蓝图目标由 storyc workflow 内置，不从 CLI 单独接收参数。

Agent 按 prompt 读取：

```text
.storyc/stage2/structure/story_structure_plan.md
.storyc/stage1/material_pack/story_material_pack.json
.storyc/stage1/material_pack/story_material_pack.yaml
.storyc/stage1/material_pack/characters/
.storyc/stage1/material_pack/world/
.storyc/stage1/material_pack/events/
.storyc/stage1/material_pack/events/event_timeline.md
.storyc/stage1/material_pack/evidence/evidence_index.json
```

## 执行流程

```text
Agent 按 prompt 读取 Stage 2 结构规划和 Stage 1 稳定材料包
  ↓
调用 loop.Engine
  ↓
Stage3 Goal Agent 写入蓝图文档
  ↓
Stage3 Evaluation 输出 RESULT
  ↓
确认 narrative_blueprint.md 已写入
```

Stage 3 不再维护独立蓝图 Agent、本地模拟 Agent 和单独 review Agent。Agent 只需要围绕单一目标生成最终蓝图输出。

## 运行记录

Loop Engine 写入：

```text
.storyc/runs/stage3_blueprint/round_001/
  goal.md
  draft.md
  evaluation.md
  loop_decision.md
  agent_raw_output.txt
```

## Agent 输出

生成 Agent 输出 Narrative Blueprint 文档集合。`narrative_blueprint.md` 只作为总览、阅读入口和事件索引；每个蓝图事件必须写入 `blueprints/events/` 下的独立 Markdown 文档。

每个蓝图事件文档描述大事件范围、参与者、核心冲突、必出内容、禁出内容、成功和失败走向，以及 Stage 4 拆分事件节点时需要遵守的剧情约束。

每个蓝图事件还必须写清事件关联：

```text
发生在什么事件之后
触发条件是什么
时间位置是什么
如果是独立浮动事件，在哪些条件下可以插入
```

浮动事件需要明确标记为 `floating_event`，并写清可插入条件和不可插入场景。

Stage 4 会把每个蓝图事件文档拆成一个自闭环事件组，事件组可以是单入单出或单入多出。Stage 3 只提供拆分指导，不直接生成 Stage 4 事件节点。

蓝图生成以 `events/` 中的故事设定为主轴；`characters/` 用于校准角色性格、人物背景和角色动机，`world/` 用于校准世界规则和事件背景。`events/` 可以为空，此时 Agent 从 characters/world 文档中的相关剧情、关键经历和已发生冲突抽象蓝图，但不得猜测 events 目录下存在同名文件。

蓝图具体内容样式由 `goal.go` 中的自然语言参考样式约束，不在 Stage 3 新增独立结构定义。Evaluation 主要检查事件关联是否清晰、事件之间是否矛盾、单个事件文档是否完备、语言是否符合逻辑，以及是否可供 Stage 4 拆分事件节点。

Evaluation 输出 Markdown，并保留最小机器标记：

```text
RESULT: pass
RESULT: needs_revision
RESULT: ask_user
RESULT: failed
```

## 稳定产物

```text
.storyc/stage3/blueprints/narrative_blueprint.md
.storyc/stage3/blueprints/events/BP_001_*.md
.storyc/stage3/blueprints/events/BP_002_*.md
```

## 边界约束

- Stage 3 只生成大粒度蓝图，不生成 Stage 4 事件节点或代码。
- Stage 3 必须继承 Stage 2 Story Structure Plan 的结构选择、张力曲线、信息揭示计划和结构缺口。
- Stage 3 使用 Markdown 文档集合表达蓝图，不新增复杂结构体约束。
- `narrative_blueprint.md` 是总览和索引，不承载所有事件正文。
- 每个蓝图事件必须是独立 Markdown 文档，并写清前置关系、触发条件或浮动事件插入条件。
- Stage 3 Go 编排层不预读 Stage 2 或 Stage 1 产物，只在 prompt 中指示 Agent 读取 Stage 2 结构规划和 Stage 1 稳定材料产物。
- Stage 3 Agent 不读取 Stage 2 或 Stage 1 的审计、决策或过程产物。
- Stage 3 不输出 `blueprint_output.json`、`mainline_blueprint.yaml` 或 `blueprint_graph.json`。
- 业务规则写入 `goal.go` 和 `evaluation.go` 的自然语言 Prompt。
- 稳定结果路径保留在 `types.go`。
- 读写最终产物的必要 IO 保留在 `orchestrator.go`。
