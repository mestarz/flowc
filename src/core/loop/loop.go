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
	builder.WriteString("请基于 Goal、审查结果和历史轮次决定下一步循环动作。\n\n")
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
		Question:          blockValue(text, "QUESTION:"),
		RecommendedAnswer: blockValue(text, "RECOMMENDED_ANSWER:"),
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
		return LoopDecision{Action: LoopActionAskUser, Reason: "审查结果需要开发者澄清。"}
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
			if strings.HasSuffix(trimmed, ":") || strings.HasPrefix(trimmed, "DECISION:") {
				break
			}
			block = append(block, next)
		}
		return strings.TrimSpace(strings.Join(block, "\n"))
	}
	return ""
}
