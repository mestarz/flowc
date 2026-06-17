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
- 输出是否是蓝图文档，而不是 JSON 图结构或 Stage 3 事件节点清单。
- 每个蓝图事件是否描述大事件范围，而不是细碎事件节点。
- 每个蓝图事件是否写清参与者、核心冲突、必出内容、禁出内容。
- 成功、部分成功、失败走向是否清晰，并能支撑后续剧情连接。
- failureBranches 是否描述失败原因和后续影响，而不是只写出口。
- stage3Guidance 是否能指导 Stage 3 拆分事件节点，但没有直接替 Stage 3 生成事件。
- 关键结论是否能从 Stage 1 稳定材料中找到证据。
- 蓝图之间的前后关系是否符合剧情逻辑。
- 是否忠实于 Stage 1 稳定材料包。
- 检查证据时只能读取实际存在的材料文件；events/ 目录可能为空，不要根据蓝图标题猜测同名事件文件。
- 是否错误生成了 Stage 3 事件节点或代码。

请用 Markdown 输出审查结论，并在末尾给出机器可读结果：
RESULT: pass 或 RESULT: needs_revision 或 RESULT: ask_user 或 RESULT: failed
`
}

func (e BlueprintEvaluation) Metrics() []loop.ValidationMetric {
	return []loop.ValidationMetric{
		{Name: "蓝图范围", Description: "蓝图描述大事件范围，而不是细碎事件节点"},
		{Name: "剧情约束", Description: "必出、禁出、成功和失败走向表达清晰"},
		{Name: "证据链", Description: "蓝图关键结论可追溯到 Stage 1 稳定材料"},
		{Name: "连接关系", Description: "蓝图前后关系和失败分支符合剧情逻辑"},
	}
}
