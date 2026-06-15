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
- 事件是否忠实于 Stage 2 蓝图。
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
		{Name: "分支完整性", Description: "出口和事件连接可追踪"},
	}
}
