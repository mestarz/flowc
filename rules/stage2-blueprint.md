Stage 2 剧情蓝图方向。
约束 SMP 到 Narrative Blueprint 的转换、证据继承和蓝图图谱。
适用于 `.storyc/stage2/` 及 `src/core/stages/stage2/`。

- Stage 2 只生成大粒度剧情蓝图，不生成事件节点、正文细节或代码。
- Stage 2 只能以 Stage 1 稳定材料包作为材料来源，优先读取 `characters/`、`world/`、`events/` 与 evidence。
- 每个蓝图必须有明确入口、多个出口、出口意义和 SMP 证据链。
- legacyFacts 不得作为蓝图主依据；证据不足必须标记 needs_confirmation 或进入 open questions。
