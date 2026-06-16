package stage2

import "storyc/core/loop"

// BlueprintEvaluation 定义 Stage 2 的审查规则。
type BlueprintEvaluation struct{}

func (e BlueprintEvaluation) Name() string {
	return "Stage 2 Blueprint Evaluation"
}

func (e BlueprintEvaluation) BuildPrompt(ctx loop.EvaluationContext) string {
	return `请审查 Stage 2 Narrative Blueprint 是否满足目标。

检查重点：
- blueprint_output.json 是否已写入输出目录。
- blueprint_output.json 是否包含 blueprints 和 questions，且每个 blueprint 的格式接近 goal prompt 中的蓝图参考。
- 每个 blueprint 是否具备 id/title/type/entry/purpose/coreConflict/mustReveal/mustNotReveal/inputs/exits。
- entry.from、inputs.requiredFacts、exits.id/to/meaning 是否表达清晰，能支撑后续蓝图连接。
- 蓝图是否有证据链，连接关系是否成立。
- 是否忠实于 Stage 1 材料和 confirmed decisions。
- 是否错误生成了 Stage 3 事件节点或代码。

请用 Markdown 输出审查结论，并在末尾给出机器可读结果：
RESULT: pass 或 RESULT: needs_revision 或 RESULT: ask_user 或 RESULT: failed
`
}

func (e BlueprintEvaluation) Metrics() []loop.ValidationMetric {
	return []loop.ValidationMetric{
		{Name: "蓝图格式", Description: "蓝图字段和粒度符合 Stage 2 参考样式"},
		{Name: "证据链", Description: "蓝图关键结论可追溯"},
		{Name: "连接关系", Description: "蓝图出口和目标节点关系成立"},
	}
}
