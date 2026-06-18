package stage3

import "flowc/core/loop"

// BlueprintEvaluation 定义 Stage 3 的审查规则。
type BlueprintEvaluation struct{}

func (e BlueprintEvaluation) Name() string {
	return "Stage 3 Blueprint Evaluation"
}

func (e BlueprintEvaluation) BuildPrompt(ctx loop.EvaluationContext) string {
	return `请审查 Stage 3 Narrative Blueprint 是否满足目标。

检查重点：
- 输出是否是蓝图 Markdown 文档集合，而不是 JSON 图结构或 Stage 4 事件节点清单。
- narrative_blueprint.md 是否只是总览、阅读入口和事件索引，没有把所有事件正文合并在一个文件里。
- 每个蓝图事件是否都有独立 Markdown 文档，且文档路径能从 narrative_blueprint.md 的事件索引找到。
- 每个蓝图事件是否描述大事件范围，而不是细碎事件节点。
- 每个蓝图事件是否写清参与者、核心冲突、必出内容、禁出内容、成功/部分成功/失败走向。
- 每个蓝图事件是否写清事件关联：发生在什么事件之后、触发条件是什么；独立浮动事件是否明确标记 floating_event 并写清可插入条件。
- 事件之间的前后关系是否清晰，是否存在循环依赖、跳跃、缺少前置条件、同一结果指向矛盾等问题。
- 如果 Stage 1 存在 events/event_timeline.md，蓝图是否尊重其中的必然先后关系，并保留可并行/可错开事件的浮动空间。
- 单个事件文档是否完备：scope、entry、participants、coreConflict、structureRole、mustReveal、mustNotReveal、mustHappen、mustNotHappen、successCriteria、failureBranches、stage4Guidance、evidence 是否缺失关键信息。
- 文档语言是否符合逻辑：是否存在自相矛盾、因果不成立、时间顺序不可能、角色行为不符合已知设定、概念前后用词不一致的问题。
- failureBranches 是否描述失败原因和后续影响，而不是只写出口。
- structureRole 是否继承 Stage 2 Story Structure Plan 的结构阶段、戏剧功能、张力作用和信息揭示策略。
- stage4Guidance 是否能指导 Stage 4 拆成单入单出或单入多出的自闭环事件组，但没有直接替 Stage 4 生成事件节点。
- 蓝图是否继承 .storyc/stage2/structure/story_structure_plan.md 的主结构、辅助结构镜头、张力曲线和信息揭示计划。
- 关键结论是否能从 Stage 1 稳定材料中找到证据。
- 蓝图之间的前后关系是否符合剧情逻辑。
- 是否忠实于 Stage 1 稳定材料包。
- 检查证据时只能读取实际存在的材料文件；events/ 目录可能为空，不要根据蓝图标题猜测同名事件文件。
- 是否错误生成了 Stage 4 事件节点或代码。

请用 Markdown 输出审查结论，并在末尾给出机器可读结果：
RESULT: pass 或 RESULT: needs_revision 或 RESULT: ask_user 或 RESULT: failed
`
}

func (e BlueprintEvaluation) Metrics() []loop.ValidationMetric {
	return []loop.ValidationMetric{
		{Name: "文档拆分", Description: "总览只做索引，每个蓝图事件都有独立 Markdown 文档"},
		{Name: "事件关联", Description: "事件前置关系、触发条件和浮动事件插入条件表达清晰且无矛盾"},
		{Name: "时间线继承", Description: "尊重 Stage 1 event_timeline.md 的必然先后与可浮动关系"},
		{Name: "事件完备", Description: "每个事件的大事件范围、参与者、结构功能、冲突、必出禁出和分支走向完整"},
		{Name: "结构继承", Description: "蓝图继承 Stage 2 结构规划的主结构、张力曲线和信息揭示边界"},
		{Name: "逻辑语言", Description: "文档语言没有自相矛盾、因果不成立或时间顺序错误"},
		{Name: "证据链", Description: "蓝图关键结论可追溯到 Stage 1 稳定材料"},
	}
}
