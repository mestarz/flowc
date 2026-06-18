package loop

import (
	"strings"
	"testing"
)

func TestDecisionFromEvaluationUsesChineseAskUserQuestion(t *testing.T) {
	decision := decisionFromEvaluation(EvaluationResult{
		Status: EvaluationStatusAskUser,
		Text: `RESULT: ask_user

问题：
目录名需要使用中文还是英文？

建议：
建议使用英文目录名 analysis-summary。`,
	})

	if decision.Question != "目录名需要使用中文还是英文？" {
		t.Fatalf("question = %q", decision.Question)
	}
	if decision.RecommendedAnswer != "建议使用英文目录名 analysis-summary。" {
		t.Fatalf("recommended answer = %q", decision.RecommendedAnswer)
	}
}

func TestDecisionQuestionLimitedToCoreLength(t *testing.T) {
	decision := decisionFromEvaluation(EvaluationResult{
		Status: EvaluationStatusAskUser,
		Text:   "RESULT: ask_user\n\nQUESTION:\n" + strings.Repeat("问题", 260),
	})

	if len([]rune(decision.Question)) != maxUserQuestionLength {
		t.Fatalf("question length = %d", len([]rune(decision.Question)))
	}
}

func TestDecisionPromptRequiresUserFacingAskUserView(t *testing.T) {
	prompt := decisionPrompt(LoopContext{
		GoalName:   "测试目标",
		GoalPrompt: "生成目标产物。",
		EvaluationResult: EvaluationResult{
			Status: EvaluationStatusAskUser,
			Text:   "RESULT: ask_user",
		},
	})

	for _, want := range []string{
		"当前场景、卡住原因和需要确认的唯一决策点",
		"不要出现“沿用 Stage 3”“进入 Stage 4”",
		"具体产物、代码范围或业务决策",
		"主要优点和代价",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("decision prompt missing %q:\n%s", want, prompt)
		}
	}
}
