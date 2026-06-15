package codex

const progressSummaryInstruction = `界面进度协议：
- 每次非工具调用回复的开头必须先输出一段简短进度摘要，格式为 <summary>当前正在做什么</summary>。
- summary 控制在一句话内，只描述当前处理动作，不写隐藏推理链。
- 工具调用不需要写 summary，直接调用工具。
- summary 之后再继续完成原任务要求。
`

func withProgressSummaryInstruction(prompt string) string {
	return progressSummaryInstruction + "\n" + prompt
}
