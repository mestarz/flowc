Stage 3 事件草稿方向。
约束 Narrative Blueprint 到剧情图和事件节点草稿的拆分。
适用于 `.storyc/stage3/` 及 `src/core/stages/stage3/`。

- Stage 3 的唯一输入是 Stage 2 产物，不重新读取 Stage 1 材料或原始文档。
- Stage 3 按 prompt 读取 `.storyc/stage2/blueprints/narrative_blueprint.md`，不得读取旧版 Stage 2 YAML、JSON 图谱或 decisions。
- Stage 3 只能节点化和图形化，不得改变 Stage 2 的阶段目标、出口含义或核心结论。
- 每个蓝图出口必须有对应结果节点，并继承出口 meaning 和目标蓝图。
- 额外事件必须 optional=true、impact=flavor、affectsMainBranch=false。
