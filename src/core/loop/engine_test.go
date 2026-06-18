package loop

import (
	"context"
	"errors"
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
	errors  []error
	prompts []string
}

func (a *scriptedAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	a.prompts = append(a.prompts, req.Prompt)
	if len(a.errors) > 0 {
		err := a.errors[0]
		a.errors = a.errors[1:]
		if err != nil {
			return &agent.TaskResult{SessionID: "session", RawError: err.Error()}, err
		}
	}
	reply := a.replies[0]
	a.replies = a.replies[1:]
	return &agent.TaskResult{SessionID: "session", LastMessage: reply}, nil
}

func (a *scriptedAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestEngineDoneByLoopDecision(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft"}}
	reviewer := &scriptedAgent{replies: []string{"RESULT: pass\n\n审查通过。"}}
	decider := &scriptedAgent{replies: []string{"DECISION: done"}}
	result, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		DecisionAgent:   decider,
		MaxIteration:    2,
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir(), RunID: "run_test"},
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
	if len(decider.prompts) != 1 {
		t.Fatalf("decision prompts = %d, want 1", len(decider.prompts))
	}
	for _, check := range []struct {
		name   string
		prompt string
		want   string
	}{
		{name: "goal run id", prompt: writer.prompts[0], want: "本次程序执行 run_id：run_test"},
		{name: "goal workflow", prompt: writer.prompts[0], want: "当前 workflow_id：test_workflow"},
		{name: "goal record", prompt: writer.prompts[0], want: "test_workflow_round_001_goal.md"},
		{name: "evaluation record", prompt: reviewer.prompts[0], want: "test_workflow_round_001_evaluation.md"},
		{name: "decision record", prompt: decider.prompts[0], want: "test_workflow_round_001_decision.md"},
		{name: "record instruction", prompt: writer.prompts[0], want: "当前 Agent 执行结束前"},
	} {
		if !strings.Contains(check.prompt, check.want) {
			t.Fatalf("%s prompt missing %q:\n%s", check.name, check.want, check.prompt)
		}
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
	if !strings.Contains(decider.prompts[0], "只判断是否进入下一轮循环") {
		t.Fatalf("decision prompt missing decision-only boundary:\n%s", decider.prompts[0])
	}
}

func TestDecisionPromptRestrictsLoopAgentToDecisionOnly(t *testing.T) {
	prompt := decisionPrompt(LoopContext{
		GoalPrompt:       "生成产物到 output",
		EvaluationResult: EvaluationResult{Text: "RESULT: needs_revision\n\n分支出口需要修正。"},
	})
	for _, want := range []string{
		"只判断是否进入下一轮循环，不能执行修复",
		"不要修改、创建或删除任何业务产物文件",
		"不要读取业务文件重新核对细节",
		"输出 DECISION: revise，让下一轮 Goal Agent 执行修正",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("decision prompt missing %q:\n%s", want, prompt)
		}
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

func TestEngineRevisionPromptIncludesPreviousEvaluation(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft 1", "draft 2"}}
	reviewer := &scriptedAgent{replies: []string{
		"RESULT: needs_revision\n\n缺少 evidence 字段。",
		"RESULT: pass\n\n审查通过。",
	}}
	decider := &scriptedAgent{replies: []string{"DECISION: revise", "DECISION: done"}}

	result, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		DecisionAgent:   decider,
		MaxIteration:    2,
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir(), Artifact: ArtifactSpec{Path: filepath.Join(dir, "artifact.json")}},
		WorkflowID: "revision_context_workflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Action != LoopActionDone {
		t.Fatalf("action = %q, want done", result.Action)
	}
	if len(writer.prompts) != 2 {
		t.Fatalf("writer prompts = %d, want 2", len(writer.prompts))
	}
	secondPrompt := writer.prompts[1]
	for _, want := range []string{
		"当前是第 2 轮执行，不是首次执行",
		"上一轮已经完成过生成任务，但审查发现问题",
		"缺少 evidence 字段",
		"draft 1",
		"artifact.json",
	} {
		if !strings.Contains(secondPrompt, want) {
			t.Fatalf("second prompt missing %q:\n%s", want, secondPrompt)
		}
	}
}

func TestEngineConvertsGoalAgentErrorToRevision(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft 2"}, errors: []error{errors.New("tool exit 1")}}
	reviewer := &scriptedAgent{replies: []string{"RESULT: pass\n\n审查通过。"}}
	decider := &scriptedAgent{replies: []string{"DECISION: done"}}

	result, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		DecisionAgent:   decider,
		MaxIteration:    2,
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir()},
		WorkflowID: "goal_agent_error_workflow",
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
	first := result.Iterations[0]
	if first.Evaluation.Status != EvaluationStatusNeedsRevision {
		t.Fatalf("evaluation status = %q, want needs_revision", first.Evaluation.Status)
	}
	if first.Decision.Action != LoopActionRevise {
		t.Fatalf("decision = %q, want revise", first.Decision.Action)
	}
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", "goal_agent_error_workflow", "round_001", "draft.md"), "Goal Agent 执行失败")
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", "goal_agent_error_workflow", "round_001", "evaluation.md"), "RESULT: needs_revision")
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", "goal_agent_error_workflow", "round_001", "loop_decision.md"), "DECISION: revise")
}

func TestEngineConvertsEvaluationAgentErrorToRevision(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft 1", "draft 2"}}
	reviewer := &scriptedAgent{
		replies: []string{"RESULT: pass\n\n审查通过。"},
		errors:  []error{errors.New("review command failed")},
	}
	decider := &scriptedAgent{replies: []string{"DECISION: done"}}

	result, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		DecisionAgent:   decider,
		MaxIteration:    2,
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir()},
		WorkflowID: "evaluation_agent_error_workflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Action != LoopActionDone {
		t.Fatalf("action = %q, want done", result.Action)
	}
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", "evaluation_agent_error_workflow", "round_001", "evaluation.md"), "Evaluation Agent 执行失败")
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", "evaluation_agent_error_workflow", "round_001", "loop_decision.md"), "DECISION: revise")
}

func TestEngineConvertsDecisionAgentErrorToRevision(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft 1", "draft 2"}}
	reviewer := &scriptedAgent{replies: []string{
		"RESULT: needs_revision\n\n需要修正。",
		"RESULT: pass\n\n审查通过。",
	}}
	decider := &scriptedAgent{
		replies: []string{"DECISION: done"},
		errors:  []error{errors.New("decision command failed")},
	}

	result, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		DecisionAgent:   decider,
		MaxIteration:    2,
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir()},
		WorkflowID: "decision_agent_error_workflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Action != LoopActionDone {
		t.Fatalf("action = %q, want done", result.Action)
	}
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", "decision_agent_error_workflow", "round_001", "loop_decision.md"), "Loop Decision Agent 执行失败")
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", "decision_agent_error_workflow", "round_001", "loop_decision.md"), "DECISION: revise")
}

func TestEngineRejectsEmptyUserInput(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft"}}
	reviewer := &scriptedAgent{replies: []string{"RESULT: needs_revision\n\n需要澄清。"}}
	decider := &scriptedAgent{replies: []string{`DECISION: ask_user

QUESTION:
总结目录应该命名为什么？`}}

	_, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		DecisionAgent:   decider,
		MaxIteration:    2,
		UserInput: func(ctx context.Context, req UserInputRequest) (string, error) {
			_ = ctx
			_ = req
			return "", nil
		},
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir()},
		WorkflowID: "empty_ask_input_workflow",
	})
	if !errors.Is(err, errEmptyUserInput) {
		t.Fatalf("err = %v, want errEmptyUserInput", err)
	}
	if len(writer.prompts) != 1 {
		t.Fatalf("writer prompts = %d, want 1", len(writer.prompts))
	}
}

func TestEngineUsesDecisionAgentWhenEvaluationAsksUser(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft 1", "draft 2"}}
	reviewer := &scriptedAgent{replies: []string{`RESULT: ask_user

QUESTION:
总结目录应该命名为什么？

RECOMMENDED_ANSWER:
建议使用 analysis-summary。`, "RESULT: pass"}}
	decider := &scriptedAgent{replies: []string{`DECISION: ask_user

QUESTION:
总结目录应该命名为什么？

RECOMMENDED_ANSWER:
建议使用 analysis-summary。`, "DECISION: done"}}

	result, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		DecisionAgent:   decider,
		MaxIteration:    2,
		UserInput: func(ctx context.Context, req UserInputRequest) (string, error) {
			_ = ctx
			if req.Question != "总结目录应该命名为什么？" {
				t.Fatalf("question = %q", req.Question)
			}
			return "analysis-summary", nil
		},
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir()},
		WorkflowID: "evaluation_ask_user_workflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Action != LoopActionDone {
		t.Fatalf("action = %q, want done", result.Action)
	}
	if len(decider.prompts) != 2 {
		t.Fatalf("decision prompts = %d, want 2", len(decider.prompts))
	}
	if !strings.Contains(decider.prompts[0], "RESULT: ask_user") {
		t.Fatalf("first decision prompt missing ask_user evaluation:\n%s", decider.prompts[0])
	}
	if !strings.Contains(decider.prompts[1], "analysis-summary") {
		t.Fatalf("decision prompt missing developer answer:\n%s", decider.prompts[0])
	}
}

func TestEngineAskUserPolicyAddsEvaluationPromptAndQuestion(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft 1", `DECISION: ask_user

QUESTION:
是否采用人工确认版本？

RECOMMENDED_ANSWER:
建议采用人工确认版本。`, "draft 2", "DECISION: done"}}
	reviewer := &scriptedAgent{replies: []string{`RESULT: ask_user

QUESTION:
是否采用人工确认版本？

RECOMMENDED_ANSWER:
建议采用人工确认版本。`, "RESULT: pass"}}

	result, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		MaxIteration:    2,
		AskUser:         true,
		UserInput: func(ctx context.Context, req UserInputRequest) (string, error) {
			_ = ctx
			if req.Question != "是否采用人工确认版本？" {
				t.Fatalf("question = %q, want 是否采用人工确认版本？", req.Question)
			}
			if req.RecommendedAnswer != "建议采用人工确认版本。" {
				t.Fatalf("recommended answer = %q", req.RecommendedAnswer)
			}
			return "采用人工确认版本", nil
		},
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir()},
		WorkflowID: "ask_policy_workflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Action != LoopActionDone {
		t.Fatalf("action = %q, want done", result.Action)
	}
	if !strings.Contains(reviewer.prompts[0], "开发者人工澄清要求") {
		t.Fatalf("evaluation prompt missing ask policy:\n%s", reviewer.prompts[0])
	}
}

func TestEngineFallsBackToMainAgentForLoopDecision(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft", "DECISION: done"}}
	reviewer := &scriptedAgent{replies: []string{"RESULT: pass"}}

	result, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir()},
		WorkflowID: "fallback_decision_workflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Action != LoopActionDone {
		t.Fatalf("action = %q, want done", result.Action)
	}
	if len(writer.prompts) != 2 {
		t.Fatalf("writer prompts = %d, want generation and decision prompts", len(writer.prompts))
	}
	if !strings.Contains(writer.prompts[1], "请基于 Goal、审查结果和历史轮次决定下一步循环动作") {
		t.Fatalf("fallback decision prompt missing loop instruction:\n%s", writer.prompts[1])
	}
}

func TestEnginePromptsIncludeStorycAgentContext(t *testing.T) {
	dir := t.TempDir()
	writer := &scriptedAgent{replies: []string{"draft"}}
	reviewer := &scriptedAgent{replies: []string{"RESULT: pass"}}
	decider := &scriptedAgent{replies: []string{"DECISION: done"}}

	_, err := Engine{
		Agent:           writer,
		EvaluationAgent: reviewer,
		DecisionAgent:   decider,
	}.Run(context.Background(), RunRequest{
		Goal:       testGoal{},
		Evaluation: testEvaluation{},
		Context:    GoalContext{WorkDir: dir, OutputDir: t.TempDir()},
		WorkflowID: "storyc_context_workflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, prompt := range []string{writer.prompts[0], reviewer.prompts[0], decider.prompts[0]} {
		if !strings.Contains(prompt, "你是 storyc 工程当前流程中的 Agent") {
			t.Fatalf("prompt missing storyc agent context:\n%s", prompt)
		}
		if !strings.Contains(prompt, "当前 workflow 运行目录用于保存阶段产物") {
			t.Fatalf("prompt missing workflow runtime dir context:\n%s", prompt)
		}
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
