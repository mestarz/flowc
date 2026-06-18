Stage 1 故事材料包方向。
约束 SMP 生成、证据链、冲突处理与中间产物落盘。
适用于 `.storyc/stage1/` 及 `src/core/workflow/storyc/stages/stage1/`。

- Stage 1 只生成 Story Material Pack，不生成剧情蓝图、事件节点或代码。
- Stage 1 chunk 阶段可以并行执行，但每个 chunk 必须使用独立输出目录、独立运行记录和独立 Agent。
- Stage 1 merge 阶段必须在所有 chunk 完成后串行执行，用于统一去重、冲突识别和材料包汇总。
- Stage 1 稳定材料文档分类只使用 `characters`、`world`、`events`。
- `events` 用于沉淀具体故事、剧情片段、关键经历和已发生冲突，供 Stage 2 故事结构规划和 Stage 3 蓝图参考。
- 当原始材料中存在两个以上事件时，Stage 1 必须在 `events/event_timeline.md` 中沉淀大致时间顺序、必然先后关系、可并行/可错开事件和顺序待确认项。
- `events/event_timeline.md` 只记录原始材料可证明的时间关系，不生成蓝图，不把可浮动事件强行线性化。
- 每个事实必须保留 evidence，包含来源路径、行号、原文和置信度。
- legacy 材料只能作为旧材料进入 SMP，不得自动覆盖 canon。
- 无法自动解决的冲突必须进入 open questions。
