方向：Stage 3 蓝图事件产物格式。
范围：Stage 3 Narrative Blueprint 的 Markdown 文档集合。
目的：保证蓝图事件可被 Stage 4 按事件组拆分，而不是全部挤在单一总览文档中。

# Stage 3 蓝图事件文档

- Stage 3 不新增复杂结构体约束，蓝图格式由 Prompt 和 Evaluation 语义检查约束。
- `narrative_blueprint.md` 只作为总览、阅读入口和事件索引。
- 每个蓝图事件必须写入 `blueprints/events/` 下的独立 Markdown 文档。
- 每个事件文档必须写清前置事件、触发条件、时间位置；浮动事件必须标记 `floating_event` 并写清插入条件。
- Evaluation 重点检查事件关联、矛盾、完备性和语言逻辑。
