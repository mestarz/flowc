package loop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"storyc/core/agent"
)

var errMissingAgent = errors.New("loop agent is required")
var errMissingWorkflowID = errors.New("loop workflow id is required")

// Engine 执行 Goal -> Draft -> Evaluation -> Loop Decision 的公共循环。
type Engine struct {
	Agent           agent.Agent
	EvaluationAgent agent.Agent
	DecisionAgent   agent.Agent

	Model         string
	MaxIteration  int
	Options       map[string]string
	DeveloperNote string
	UserInput     UserInputFunc
}

// RunRequest 描述一次 Loop Engine 执行。
type RunRequest struct {
	Goal       Goal
	Evaluation Evaluation
	Context    GoalContext
	WorkflowID string

	SessionID           string
	EvaluationSessionID string
	DecisionSessionID   string
}

// RunResult 描述 Loop Engine 的最终决策和全部轮次。
type RunResult struct {
	Action              LoopAction
	Decision            LoopDecision
	Iterations          []Iteration
	SessionID           string
	EvaluationSessionID string
	DecisionSessionID   string
}

// Run 执行公共循环，直到完成、失败、需要开发者澄清或达到最大轮次。
func (e Engine) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	if e.Agent == nil {
		return nil, errMissingAgent
	}
	if req.WorkflowID == "" {
		return nil, errMissingWorkflowID
	}
	iterationLimit := e.MaxIteration
	if iterationLimit == 0 {
		iterationLimit = 1
	}

	result := &RunResult{
		SessionID:           req.SessionID,
		EvaluationSessionID: req.EvaluationSessionID,
		DecisionSessionID:   req.DecisionSessionID,
	}
	developerAnswer := e.DeveloperNote

	for attempt := 1; attempt <= iterationLimit; attempt++ {
		goalCtx := req.Context
		goalCtx.Attempt = attempt
		goalCtx.DeveloperAnswer = developerAnswer
		prompt := req.Goal.BuildPrompt(goalCtx)
		roundDir := filepath.Join(goalCtx.WorkDir, ".storyc", "runs", req.WorkflowID, fmt.Sprintf("round_%03d", attempt))
		if err := os.MkdirAll(roundDir, 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(roundDir, "goal.md"), []byte(prompt), 0o644); err != nil {
			return nil, err
		}

		task, err := e.Agent.Run(ctx, agent.TaskRequest{
			Prompt:    prompt,
			SessionID: result.SessionID,
			WorkDir:   goalCtx.WorkDir,
			Model:     e.Model,
			OutputDir: goalCtx.OutputDir,
			Options:   e.Options,
		})
		if err != nil {
			return nil, err
		}
		result.SessionID = task.SessionID
		if err := writeDraftFiles(roundDir, task); err != nil {
			return nil, err
		}

		evaluation, err := e.runEvaluation(ctx, req, goalCtx, prompt, task, result)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(roundDir, "evaluation.md"), []byte(evaluation.Text), 0o644); err != nil {
			return nil, err
		}

		decision, err := e.runDecision(ctx, req, prompt, evaluation, result, developerAnswer)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(roundDir, "loop_decision.md"), []byte(formatDecision(decision)), 0o644); err != nil {
			return nil, err
		}

		iteration := Iteration{
			Index:      attempt,
			GoalName:   req.Goal.Name(),
			Prompt:     prompt,
			TaskResult: *task,
			Evaluation: evaluation,
			Decision:   decision,
		}
		result.Iterations = append(result.Iterations, iteration)
		result.Action = decision.Action
		result.Decision = decision

		if decision.Action == LoopActionAskUser && e.UserInput != nil && attempt < iterationLimit {
			answer, err := e.UserInput(ctx, UserInputRequest{
				GoalName:          req.Goal.Name(),
				Attempt:           attempt,
				Reason:            decision.Reason,
				Question:          decision.Question,
				RecommendedAnswer: decision.RecommendedAnswer,
			})
			if err != nil {
				return nil, err
			}
			developerAnswer = answer
			continue
		}
		if decision.Action == LoopActionDone || decision.Action == LoopActionAskUser || decision.Action == LoopActionFailed {
			return result, nil
		}
	}

	result.Action = LoopActionFailed
	result.Decision = LoopDecision{Action: LoopActionFailed, Reason: "达到最大循环轮次。"}
	return result, nil
}

func writeDraftFiles(roundDir string, task *agent.TaskResult) error {
	draft := task.LastMessage
	if draft == "" {
		draft = task.RawOutput
	}
	if err := os.WriteFile(filepath.Join(roundDir, "draft.md"), []byte(draft), 0o644); err != nil {
		return err
	}
	raw := task.RawOutput
	if task.RawError != "" {
		raw += "\n\nSTDERR:\n" + task.RawError
	}
	return os.WriteFile(filepath.Join(roundDir, "agent_raw_output.txt"), []byte(raw), 0o644)
}

func formatDecision(decision LoopDecision) string {
	text := "DECISION: " + string(decision.Action)
	if decision.Reason != "" {
		text += "\n\nREASON:\n" + decision.Reason
	}
	if decision.Question != "" {
		text += "\n\nQUESTION:\n" + decision.Question
	}
	if decision.RecommendedAnswer != "" {
		text += "\n\nRECOMMENDED_ANSWER:\n" + decision.RecommendedAnswer
	}
	return text + "\n"
}

func (e Engine) runEvaluation(ctx context.Context, req RunRequest, goalCtx GoalContext, prompt string, task *agent.TaskResult, result *RunResult) (EvaluationResult, error) {
	evaluationCtx := EvaluationContext{
		GoalName:    req.Goal.Name(),
		GoalPrompt:  prompt,
		WorkDir:     goalCtx.WorkDir,
		OutputDir:   goalCtx.OutputDir,
		Artifact:    goalCtx.Artifact,
		DraftResult: task,
		History:     result.Iterations,
	}
	evaluationAgent := e.EvaluationAgent
	if evaluationAgent == nil {
		evaluationAgent = e.Agent
	}
	evaluationTask, err := evaluationAgent.Run(ctx, agent.TaskRequest{
		Prompt:    req.Evaluation.BuildPrompt(evaluationCtx),
		SessionID: result.EvaluationSessionID,
		WorkDir:   goalCtx.WorkDir,
		Model:     e.Model,
		OutputDir: goalCtx.OutputDir,
		Options:   e.Options,
	})
	if err != nil {
		return EvaluationResult{}, err
	}
	result.EvaluationSessionID = evaluationTask.SessionID
	text := evaluationTask.LastMessage
	if text == "" {
		text = evaluationTask.RawOutput
	}
	return EvaluationResult{
		Name:    req.Evaluation.Name(),
		Text:    text,
		Status:  parseEvaluationStatus(text),
		Metrics: req.Evaluation.Metrics(),
	}, nil
}

func (e Engine) runDecision(ctx context.Context, req RunRequest, prompt string, evaluation EvaluationResult, result *RunResult, developerAnswer string) (LoopDecision, error) {
	if e.DecisionAgent == nil {
		return decisionFromEvaluation(evaluation), nil
	}
	decisionTask, err := e.DecisionAgent.Run(ctx, agent.TaskRequest{
		Prompt:    decisionPrompt(LoopContext{GoalName: req.Goal.Name(), GoalPrompt: prompt, EvaluationResult: evaluation, History: result.Iterations, DeveloperAnswer: developerAnswer}),
		SessionID: result.DecisionSessionID,
		WorkDir:   req.Context.WorkDir,
		Model:     e.Model,
		OutputDir: req.Context.OutputDir,
		Options:   e.Options,
	})
	if err != nil {
		return LoopDecision{}, err
	}
	result.DecisionSessionID = decisionTask.SessionID
	text := decisionTask.LastMessage
	if text == "" {
		text = decisionTask.RawOutput
	}
	return parseLoopDecision(text), nil
}
