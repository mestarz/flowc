package cmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"flowc/core/agent"
)

type statusFakeAgent struct {
	err error
}

func (a statusFakeAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	_ = req
	if a.err != nil {
		return nil, a.err
	}
	return &agent.TaskResult{SessionID: "session-1"}, nil
}

func (a statusFakeAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestStatusAgentPrintsStartAndDone(t *testing.T) {
	var output bytes.Buffer
	wrapped := &statusAgent{
		stage:     "stage1",
		agentName: "codex",
		inner:     statusFakeAgent{},
		writer:    &output,
	}

	_, err := wrapped.Run(context.Background(), agent.TaskRequest{Prompt: "你是 Stage 1 材料整理 Agent"})
	if err != nil {
		t.Fatal(err)
	}
	text := output.String()
	for _, want := range []string{
		"[EXEC]",
		"stage1",
		"material-pack",
		"#1 agent=codex",
		"[DONE]",
		"session=session-1",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("output does not contain %q\n%s", want, text)
		}
	}
}

func TestStatusAgentPrintsFailure(t *testing.T) {
	var output bytes.Buffer
	wrapped := &statusAgent{
		stage:     "stage2",
		agentName: "codex",
		inner:     statusFakeAgent{err: errors.New("boom")},
		writer:    &output,
	}

	_, err := wrapped.Run(context.Background(), agent.TaskRequest{Prompt: "请审查 Stage 2 Story Structure Plan 是否满足目标。"})
	if err == nil {
		t.Fatal("expected error")
	}
	text := output.String()
	for _, want := range []string{"[CHECK]", "stage2", "evaluation", "[FAIL]", "boom"} {
		if !strings.Contains(text, want) {
			t.Fatalf("output does not contain %q\n%s", want, text)
		}
	}
}

func TestAgentTaskPhase(t *testing.T) {
	cases := map[string]string{
		"material-pack":     "EXEC",
		"custom-goal":       "EXEC",
		"evaluation":        "CHECK",
		"custom-evaluation": "CHECK",
		"loop-decision":     "LOOP",
	}
	for taskName, want := range cases {
		if got := agentTaskPhase(taskName); got != want {
			t.Fatalf("phase = %q, want %q", got, want)
		}
	}
}

func TestAgentTaskNameDetectsLoopDecision(t *testing.T) {
	if got := agentTaskName("请基于 Goal、审查结果和历史轮次决定下一步循环动作。"); got != "loop-decision" {
		t.Fatalf("task name = %q, want loop-decision", got)
	}
}

func TestAgentTaskNameDetectsCustomEvaluationBeforeEmbeddedGoal(t *testing.T) {
	prompt := `请按以下开发者自定义验证目标审查本轮结果。

待审查目标：
请完成以下开发者自定义目标。`
	if got := agentTaskName(prompt); got != "custom-evaluation" {
		t.Fatalf("task name = %q, want custom-evaluation", got)
	}
}

func TestAgentTaskName(t *testing.T) {
	cases := map[string]string{
		"你是 Stage 1 材料整理 Agent":                   "material-pack",
		"你是 Stage 2 故事结构规划 Agent":                 "story-structure",
		"你是 Stage 3 蓝图生成 Agent":                   "blueprint",
		"你是 Stage 4 事件图生成 Agent":                  "event-graph",
		"请审查 Stage 1 Story Material Pack 是否满足目标。": "evaluation",
		"请完成以下开发者自定义目标。":                          "custom-goal",
		"请按以下开发者自定义验证目标审查本轮结果。":                   "custom-evaluation",
	}
	for prompt, want := range cases {
		if got := agentTaskName(prompt); got != want {
			t.Fatalf("task name = %q, want %q", got, want)
		}
	}
}
