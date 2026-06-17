Stage 3 事件中间层方向。
约束 Narrative Blueprint 到可导出事件群和剧情图的拆分。
适用于 `.storyc/stage3/` 及 `src/core/workflow/storyc/stages/stage3/`。

- Stage 3 的唯一输入是 Stage 2 产物，不重新读取 Stage 1 材料或原始文档。
- Stage 3 按 prompt 读取 `.storyc/stage2/blueprints/narrative_blueprint.md`，不得读取旧版 Stage 2 YAML、JSON 图谱或 decisions。
- Stage 3 只能节点化和图形化，不得改变 Stage 2 的阶段目标、出口含义或核心结论。
- 每个 Stage 2 蓝图事件必须拆成一个 `eventGroup`，每个事件群必须包含参与人物、事件节点、卡槽、四档结果和随机候选分支。
- 每个事件节点的 `outcomes` 必须固定包含 `greatSuccess`、`success`、`failure`、`greatFailure`；不适用结果使用 `enabled=false`，不得省略字段。
- 必定推进的节点允许四档结果指向同一个 `nextNodeId`，但必须用 `effectText` 写清人物状态、好感、忠诚、资源或线索差异。
- Stage 3 不提前结构化数值系统；人物关系、状态和资源变化先用文本描述。
- 随机候选分支必须写入 `randomBranches`，且 `nodeId` 必须指向 `nodes` 中真实存在的节点。
