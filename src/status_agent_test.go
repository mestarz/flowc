package main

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

	_, err := wrapped.Run(context.Background(), agent.TaskRequest{Prompt: "你是 Stage 1 拆分 Agent"})
	if err != nil {
		t.Fatal(err)
	}
	text := output.String()
	for _, want := range []string{
		"[start] [stage1] split #1 (agent=codex)",
		"[done] [stage1] split #1",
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

	_, err := wrapped.Run(context.Background(), agent.TaskRequest{Prompt: "你是 Stage 2 推理链条验证 Agent"})
	if err == nil {
		t.Fatal("expected error")
	}
	text := output.String()
	if !strings.Contains(text, "[fail] [stage2] reasoning-review #1") {
		t.Fatalf("output does not contain failure status\n%s", text)
	}
}

func TestAgentTaskName(t *testing.T) {
	cases := map[string]string{
		"拆分 Agent": "split",
		"你是 Stage 1 审查 Agent，负责审查拆分 Agent 输出。": "review",
		"冲突解决 Agent":                "conflict",
		"Narrative Blueprint Agent": "blueprint",
		"推理链条验证 Agent":              "reasoning-review",
		"核心分支拆分 Agent":              "event-split",
		"验证 Agent":                  "event-review",
	}
	for prompt, want := range cases {
		if got := agentTaskName(prompt); got != want {
			t.Fatalf("task name = %q, want %q", got, want)
		}
	}
}
