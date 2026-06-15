package loop

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"storyc/core/agent"
)

type testGoal struct{}

func (g testGoal) Name() string {
	return "测试目标"
}

func (g testGoal) BuildPrompt(ctx GoalContext) string {
	return "生成产物到 " + ctx.OutputDir
}

type testEvaluation struct {
	text string
}

func (e testEvaluation) Name() string {
	return "测试审查"
}

func (e testEvaluation) BuildPrompt(ctx EvaluationContext) string {
	return "审查：" + ctx.GoalPrompt
}

func (e testEvaluation) Metrics() []ValidationMetric {
	return []ValidationMetric{{Name: "完整性", Description: "产物满足目标要求"}}
}

type scriptedAgent struct {
	replies []string
	prompts []string
}

func (a *scriptedAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	a.prompts = append(a.prompts, req.Prompt)
	reply := a.replies[0]
	a.replies = a.replies[1:]
	return &agent.TaskResult{SessionID: "session", LastMessage: reply}, nil
}

func (a *scriptedAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestEngineDoneByEvaluationResult(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft"}}
	reviewer := &scriptedAgent{replies: []string{"RESULT: pass\n\n审查通过。"}}
	result, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		MaxIteration:    2,
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir()},
		WorkflowID: "test_workflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Action != LoopActionDone {
		t.Fatalf("action = %q, want done", result.Action)
	}
	if len(result.Iterations) != 1 {
		t.Fatalf("iterations = %d, want 1", len(result.Iterations))
	}
	if result.Iterations[0].Evaluation.Status != EvaluationStatusPass {
		t.Fatalf("evaluation status = %q, want pass", result.Iterations[0].Evaluation.Status)
	}
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", "test_workflow", "round_001", "goal.md"), "生成产物")
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", "test_workflow", "round_001", "draft.md"), "draft")
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", "test_workflow", "round_001", "evaluation.md"), "RESULT: pass")
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", "test_workflow", "round_001", "loop_decision.md"), "DECISION: done")
}

func TestEngineUsesDecisionAgent(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft"}}
	reviewer := &scriptedAgent{replies: []string{"RESULT: needs_revision\n\n需要澄清。"}}
	decider := &scriptedAgent{replies: []string{`DECISION: ask_user

REASON:
证据冲突无法自动解决。

QUESTION:
是否保留公开审判现场？

RECOMMENDED_ANSWER:
建议保留公开审判现场。`}}

	result, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		DecisionAgent:   decider,
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir()},
		WorkflowID: "ask_workflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Action != LoopActionAskUser {
		t.Fatalf("action = %q, want ask_user", result.Action)
	}
	if !strings.Contains(result.Decision.Question, "公开审判现场") {
		t.Fatalf("question = %q, want contain 公开审判现场", result.Decision.Question)
	}
	if !strings.Contains(decider.prompts[0], "可选动作") {
		t.Fatalf("decision prompt missing action list:\n%s", decider.prompts[0])
	}
}

func TestEngineAsksUserAndContinues(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft 1", "draft 2"}}
	reviewer := &scriptedAgent{replies: []string{
		"RESULT: needs_revision\n\n需要澄清。",
		"RESULT: pass\n\n审查通过。",
	}}
	decider := &scriptedAgent{replies: []string{
		`DECISION: ask_user

QUESTION:
是否保留公开审判现场？`,
		"DECISION: done",
	}}

	result, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		DecisionAgent:   decider,
		MaxIteration:    2,
		UserInput: func(ctx context.Context, req UserInputRequest) (string, error) {
			_ = ctx
			if !strings.Contains(req.Question, "公开审判现场") {
				t.Fatalf("question = %q, want contain 公开审判现场", req.Question)
			}
			return "保留公开审判现场", nil
		},
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir()},
		WorkflowID: "ask_continue_workflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Action != LoopActionDone {
		t.Fatalf("action = %q, want done", result.Action)
	}
	if len(result.Iterations) != 2 {
		t.Fatalf("iterations = %d, want 2", len(result.Iterations))
	}
	if !strings.Contains(decider.prompts[1], "保留公开审判现场") {
		t.Fatalf("second decision prompt missing developer answer:\n%s", decider.prompts[1])
	}
}

func assertFileContains(t *testing.T, path string, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), want) {
		t.Fatalf("%s does not contain %q\n%s", path, want, string(data))
	}
}
