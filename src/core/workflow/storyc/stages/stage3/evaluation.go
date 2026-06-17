package stage3

import "storyc/core/loop"

// EventGraphEvaluation 定义 Stage 3 的审查规则。
type EventGraphEvaluation struct{}

func (e EventGraphEvaluation) Name() string {
	return "Stage 3 Event Graph Evaluation"
}

func (e EventGraphEvaluation) BuildPrompt(ctx loop.EvaluationContext) string {
	return `请审查 Stage 3 Event Graph 是否满足目标。

检查重点：
- event_output.json 是否已写入输出目录。
- JSON 顶层是否包含 eventGroups 和 questions，而不是旧版 events 扁平列表。
- 事件是否忠实于 Stage 2 蓝图。
- 每个 Stage 2 蓝图事件是否拆成一个 eventGroup，且 eventGroup 包含参与人物、入口节点、事件节点和随机候选分支。
- eventGroup 或 node 是否用 triggerConditions 表达中间卡牌触发条件，例如某张卡存在或数量达到阈值。
- 每个 node 是否包含 summary、content、participants、slots、outcomes、evidence。
- 每个 node 的 summary 是否只是短摘要，content 是否提供 200 到 300 字左右的剧情描述。
- content 是否具体包含场景、人物动作、现场气氛、冲突推进和可供后续对白/过场动画扩展的细节，而不是只复述 summary。
- slots 是否区分 required=true 的固定/必选参与和 required=false 的可选参与；固定角色是否用 requires.cardIds，不固定候选是否用 category/candidateParticipants。
- 每个 node 的 outcomes 是否固定包含 greatSuccess、success、failure、greatFailure 四档；不适用结果是否用 enabled=false 标记。
- outcomes 是否写清 nextNodeId 和 effectText；稳定推进节点允许四档指向同一个 nextNodeId。
- outcomes 是否用 cardEffects 表达结果生成、增加、消耗或移除中间卡牌，特别是蓝图之间的非线性桥接卡牌。
- 人物状态、好感、忠诚、资源、线索等变化是否放在 effectText 文本中，而不是虚构尚未确认的数值系统。
- 每个关键出口是否有对应事件或分支连接。
- 可选事件是否不会破坏主分支。
- 是否错误修改 Stage 2 蓝图或生成代码。

请用 Markdown 输出审查结论，并在末尾给出机器可读结果：
RESULT: pass 或 RESULT: needs_revision 或 RESULT: ask_user 或 RESULT: failed
`
}

func (e EventGraphEvaluation) Metrics() []loop.ValidationMetric {
	return []loop.ValidationMetric{
		{Name: "蓝图忠实度", Description: "事件不偏离 Stage 2 蓝图"},
		{Name: "事件群完整性", Description: "蓝图被拆成包含参与人物、节点、节点正文、卡槽、四档结果和随机候选分支的事件群"},
		{Name: "节点正文可扩展性", Description: "节点 content 足够支撑对白、过场动画和事件正文扩展"},
		{Name: "角色参与可变性", Description: "卡槽区分必选固定角色和可选/候选角色"},
		{Name: "卡牌桥接", Description: "事件结果和蓝图关联能通过中间卡牌触发或累积"},
		{Name: "分支完整性", Description: "四档结果的节点连接可追踪"},
	}
}
