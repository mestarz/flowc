package cmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"storyc/core/agent"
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
		"[start] [stage1] material-pack #1 (agent=codex)",
		"[done] [stage1] material-pack #1",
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

	_, err := wrapped.Run(context.Background(), agent.TaskRequest{Prompt: "请审查 Stage 2 Narrative Blueprint 是否满足目标。"})
	if err == nil {
		t.Fatal("expected error")
	}
	text := output.String()
	if !strings.Contains(text, "[fail] [stage2] evaluation #1") {
		t.Fatalf("output does not contain failure status\n%s", text)
	}
}

func TestAgentTaskName(t *testing.T) {
	cases := map[string]string{
		"你是 Stage 1 材料整理 Agent":                   "material-pack",
		"你是 Stage 2 蓝图生成 Agent":                   "blueprint",
		"你是 Stage 3 事件图生成 Agent":                  "event-graph",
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
