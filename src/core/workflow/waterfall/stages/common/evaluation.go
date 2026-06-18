package common

import "storyc/core/loop"

// Evaluation 审查单个瀑布阶段产物是否满足阶段目标。
type Evaluation struct {
	Definition Definition
}

func (e Evaluation) Name() string {
	return e.Definition.Name + " Evaluation"
}

func (e Evaluation) BuildPrompt(ctx loop.EvaluationContext) string {
	return `请审查瀑布模型编码流程当前阶段产物是否满足阶段目标。

检查重点：
- 是否写入了目标 Markdown 产物。
- 产物是否聚焦当前阶段，没有越权改写其他阶段的职责。
- 是否承接了开发者输入和上游阶段产物。
- 是否存在需求遗漏、内部矛盾、未经确认的关键假设或伪造验证结果。
- 如果当前阶段涉及源码修改，是否只修改与任务目标直接相关的文件。
- 如果当前阶段涉及验证，是否明确记录实际执行的命令和结果。
- 如果发现需要开发者决策的问题，请返回 RESULT: ask_user，并给出 QUESTION 与 RECOMMENDED_ANSWER。
- QUESTION 必须在 500 字以内，包含当前场景、卡住原因和唯一决策点，不要使用只有内部流程才懂的阶段编号表达。
- RECOMMENDED_ANSWER 必须给出可直接采用的建议，并说明主要优点和代价。

请用 Markdown 输出审查结论，并在末尾给出机器可读结果：
RESULT: pass 或 RESULT: needs_revision 或 RESULT: ask_user 或 RESULT: failed
`
}

func (e Evaluation) Metrics() []loop.ValidationMetric {
	return []loop.ValidationMetric{
		{Name: "阶段边界", Description: "产物聚焦当前瀑布阶段职责"},
		{Name: "输入继承", Description: "产物承接开发者输入和上游阶段产物"},
		{Name: "真实性", Description: "不伪造源码修改、命令或验证结果"},
	}
}
