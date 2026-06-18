package loop

import (
	"context"
	"strings"

	"storyc/core/agent"
)

type LoopAction string

const (
	LoopActionContinue LoopAction = "continue"
	LoopActionRevise   LoopAction = "revise"
	LoopActionAskUser  LoopAction = "ask_user"
	LoopActionDone     LoopAction = "done"
	LoopActionFailed   LoopAction = "failed"
)

const maxUserQuestionLength = 500

// LoopContext 是循环决策 Prompt 的公共输入。
type LoopContext struct {
	GoalName         string
	GoalPrompt       string
	EvaluationResult EvaluationResult
	History          []Iteration
	DeveloperAnswer  string
}

// LoopDecision 保存循环控制所需的最小结构化字段。
type LoopDecision struct {
	Action            LoopAction
	Reason            string
	Question          string
	RecommendedAnswer string
}

// UserInputRequest 描述 ask_user 阶段需要展示给开发者的问题。
type UserInputRequest struct {
	GoalName          string
	Attempt           int
	Reason            string
	Question          string
	RecommendedAnswer string
}

// UserInputFunc 读取开发者针对 ask_user 问题的回答。
type UserInputFunc func(ctx context.Context, req UserInputRequest) (string, error)

// Iteration 记录一次生成、审查和循环决策。
type Iteration struct {
	Index      int
	GoalName   string
	Prompt     string
	TaskResult agent.TaskResult
	Evaluation EvaluationResult
	Decision   LoopDecision
}

func decisionPrompt(ctx LoopContext) string {
	var builder strings.Builder
	builder.WriteString("你是 Loop Decision Agent。请基于 Goal、审查结果和历史轮次决定下一步循环动作。\n\n")
	builder.WriteString("职责边界：\n")
	builder.WriteString("- 只判断是否进入下一轮循环，不能执行修复。\n")
	builder.WriteString("- 不要修改、创建或删除任何业务产物文件。\n")
	builder.WriteString("- 不要读取业务文件重新核对细节；以 Goal、Evaluation、历史轮次和开发者回答作为决策依据。\n")
	builder.WriteString("- 如果需要修正产物，输出 DECISION: revise，让下一轮 Goal Agent 执行修正。\n")
	builder.WriteString("- 如果需要开发者确认，输出 DECISION: ask_user，并提供 QUESTION 和 RECOMMENDED_ANSWER。\n\n")
	builder.WriteString("ask_user 文案要求：\n")
	builder.WriteString("- QUESTION 必须是开发者能直接理解的问题视图，500 字以内，包含当前场景、卡住原因和需要确认的唯一决策点。\n")
	builder.WriteString("- QUESTION 不要出现“沿用 Stage 3”“进入 Stage 4”这类只有内部流程才懂的表述；应改成具体产物、代码范围或业务决策。\n")
	builder.WriteString("- RECOMMENDED_ANSWER 必须给出可直接采用的建议，并说明主要优点和代价，同样避免内部阶段编号表述。\n\n")
	builder.WriteString("可选动作：continue、revise、ask_user、done、failed。\n")
	builder.WriteString("输出必须包含 DECISION: <动作>。\n\n")
	builder.WriteString("Goal:\n")
	builder.WriteString(ctx.GoalPrompt)
	builder.WriteString("\n\nEvaluation:\n")
	builder.WriteString(ctx.EvaluationResult.Text)
	if ctx.DeveloperAnswer != "" {
		builder.WriteString("\n\n开发者回答:\n")
		builder.WriteString(ctx.DeveloperAnswer)
	}
	return builder.String()
}

func parseLoopDecision(text string) LoopDecision {
	value := strings.ToLower(strings.TrimSpace(markerValue(text, "DECISION:")))
	decision := LoopDecision{
		Action:            LoopAction(value),
		Reason:            blockValue(text, "REASON:"),
		Question:          askUserQuestion(text),
		RecommendedAnswer: recommendedAnswer(text),
	}
	switch decision.Action {
	case LoopActionContinue, LoopActionRevise, LoopActionAskUser, LoopActionDone, LoopActionFailed:
		return decision
	default:
		decision.Action = LoopActionRevise
		return decision
	}
}

func decisionFromEvaluation(result EvaluationResult) LoopDecision {
	switch result.Status {
	case EvaluationStatusPass:
		return LoopDecision{Action: LoopActionDone, Reason: "审查结果通过。"}
	case EvaluationStatusAskUser:
		return LoopDecision{
			Action:            LoopActionAskUser,
			Reason:            "审查结果需要开发者澄清。",
			Question:          askUserQuestion(result.Text),
			RecommendedAnswer: recommendedAnswer(result.Text),
		}
	case EvaluationStatusFailed:
		return LoopDecision{Action: LoopActionFailed, Reason: "审查结果失败。"}
	default:
		return LoopDecision{Action: LoopActionRevise, Reason: "审查结果需要修正。"}
	}
}

func markerValue(text string, marker string) string {
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), marker) {
			return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), marker))
		}
	}
	return ""
}

func blockValue(text string, marker string) string {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), marker) {
			continue
		}
		value := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), marker))
		if value != "" {
			return value
		}
		var block []string
		for _, next := range lines[index+1:] {
			trimmed := strings.TrimSpace(next)
			if isBlockBoundary(trimmed) {
				break
			}
			block = append(block, next)
		}
		return strings.TrimSpace(strings.Join(block, "\n"))
	}
	return ""
}

func isBlockBoundary(text string) bool {
	if strings.HasSuffix(text, ":") || strings.HasSuffix(text, "：") {
		return true
	}
	return strings.HasPrefix(text, "DECISION:") || strings.HasPrefix(text, "RESULT:")
}

func askUserQuestion(text string) string {
	question := firstBlockValue(text, []string{"QUESTION:", "Question:", "question:", "问题：", "问题:", "疑问：", "疑问:", "需要确认：", "需要确认:"})
	if question == "" {
		question = fallbackQuestion(text)
	}
	return limitText(question, maxUserQuestionLength)
}

func recommendedAnswer(text string) string {
	return firstBlockValue(text, []string{"RECOMMENDED_ANSWER:", "Recommended answer:", "recommended_answer:", "建议：", "建议:", "推荐答案：", "推荐答案:"})
}

func firstBlockValue(text string, markers []string) string {
	for _, marker := range markers {
		value := blockValue(text, marker)
		if value != "" {
			return value
		}
	}
	return ""
}

func fallbackQuestion(text string) string {
	content := strings.TrimSpace(text)
	content = strings.ReplaceAll(content, "RESULT: ask_user", "")
	content = strings.ReplaceAll(content, "result: ask_user", "")
	content = strings.TrimSpace(content)
	if content == "" {
		return "验证阶段需要开发者确认：请说明下一步应如何处理。"
	}
	return "验证阶段需要开发者确认：" + content
}

func limitText(text string, maxLength int) string {
	text = strings.TrimSpace(text)
	runes := []rune(text)
	if len(runes) <= maxLength {
		return text
	}
	return strings.TrimSpace(string(runes[:maxLength]))
}
