package stage1

import "storyc/core/loop"

// MaterialPackEvaluation 定义 Stage 1 的审查规则。
type MaterialPackEvaluation struct{}

func (e MaterialPackEvaluation) Name() string {
	return "Stage 1 Material Pack Evaluation"
}

func (e MaterialPackEvaluation) BuildPrompt(ctx loop.EvaluationContext) string {
	return `请审查 Stage 1 Story Material Pack 是否满足目标。

检查重点：
- 目标 JSON 是否已写入输出目录。
- story_material_pack.json 是否严格符合 StoryMaterialPack JSON 结构。
- 禁止把 project 写成对象，project 必须是字符串。
- 禁止把 evidence 写成 ["src_001"] 这类字符串数组，evidence 必须是对象数组。
- 禁止用 facts、characters、world、events 等顶层字段代替 documents。
- documents 只能包含 characters/world/events 三类，content 必须是完整 Markdown 文档。
- 角色、世界设定、故事设定和问题是否可追溯到 evidence。
- 原始材料中存在具体故事、剧情片段、关键经历或已发生冲突时，是否已提取为 events 文档。
- events 文档是否写清事件经过、参与者、背景、结果影响、后续线索和 evidence。
- 原始材料中存在两个以上事件时，是否输出 events/event_timeline.md，并区分大致时间顺序、必然先后关系、可并行/可错开的事件和顺序待确认项。
- 是否存在无证据推断、内部冲突或把旧材料覆盖 canon 的问题。
- 是否错误生成了蓝图、事件或代码。

` + storyMaterialPackSchemaPrompt() + `

请用 Markdown 输出审查结论，并在末尾给出机器可读结果：
RESULT: pass 或 RESULT: needs_revision 或 RESULT: ask_user 或 RESULT: failed
`
}

func (e MaterialPackEvaluation) Metrics() []loop.ValidationMetric {
	return []loop.ValidationMetric{
		{Name: "证据链", Description: "关键材料均保留来源证据"},
		{Name: "事件时间线", Description: "多个事件时输出 event_timeline.md 并区分必然先后、可浮动和待确认顺序"},
		{Name: "边界", Description: "只产出 Stage 1 材料包"},
	}
}
