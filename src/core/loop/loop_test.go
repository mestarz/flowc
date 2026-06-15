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
