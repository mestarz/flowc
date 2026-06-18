Stage 3 剧情蓝图方向。
约束 Story Structure Plan 到 Markdown Narrative Blueprint 的转换、证据继承和蓝图边界。
适用于 `.storyc/stage3/` 及 `src/core/workflow/storyc/stages/stage3/`。

- Stage 3 只生成大粒度剧情蓝图，不生成事件节点、正文细节或代码。
- Stage 3 必须继承 Stage 2 Story Structure Plan 的结构选择、张力曲线和信息揭示计划。
- Stage 3 只能以 Stage 1 稳定材料包作为事实来源，优先以 `events/` 为故事主轴，并用 `characters/`、`world/` 与 evidence 校准。
- Stage 3 稳定产物只写 `.storyc/stage3/blueprints/narrative_blueprint.md`，不得输出蓝图 JSON、旧 YAML 或蓝图图谱。
- 每个蓝图必须有明确入口、多个出口、出口意义和 SMP 证据链。
- legacyFacts 不得作为蓝图主依据；证据不足必须标记 needs_confirmation 或进入 open questions。
