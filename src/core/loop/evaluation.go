package loop

import (
	"strings"

	"storyc/core/agent"
)

// Evaluation 描述一次循环的审查逻辑。
type Evaluation interface {
	Name() string
	BuildPrompt(ctx EvaluationContext) string
	Metrics() []ValidationMetric
}

// EvaluationContext 是审查 Prompt 的公共输入。
type EvaluationContext struct {
	GoalName   string
	GoalPrompt string
	WorkDir    string
	RuntimeDir string
	OutputDir  string
	Artifact   ArtifactSpec
	RunID      string

	AgentRecordDir  string
	AgentRecordPath string
	AgentRole       string
	WorkflowID      string

	DraftResult *agent.TaskResult
	History     []Iteration
}

// ValidationMetric 描述审查 Agent 需要关注的验证维度。
type ValidationMetric struct {
	Name        string
	Description string
}

// EvaluationStatus 是审查结果中保留的最小机器可读状态。
type EvaluationStatus string

const (
	EvaluationStatusPass          EvaluationStatus = "pass"
	EvaluationStatusNeedsRevision EvaluationStatus = "needs_revision"
	EvaluationStatusAskUser       EvaluationStatus = "ask_user"
	EvaluationStatusFailed        EvaluationStatus = "failed"
)

// EvaluationResult 保存审查输出和从 RESULT 标记中解析出的状态。
type EvaluationResult struct {
	Name    string
	Text    string
	Status  EvaluationStatus
	Metrics []ValidationMetric
}

func parseEvaluationStatus(text string) EvaluationStatus {
	value := strings.ToLower(strings.TrimSpace(markerValue(text, "RESULT:")))
	switch value {
	case string(EvaluationStatusPass):
		return EvaluationStatusPass
	case string(EvaluationStatusAskUser):
		return EvaluationStatusAskUser
	case string(EvaluationStatusFailed):
		return EvaluationStatusFailed
	default:
		return EvaluationStatusNeedsRevision
	}
}
