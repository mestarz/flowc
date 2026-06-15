package cmd

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"storyc/core/agent"
)

type scriptedCmdAgent struct {
	replies []string
	prompts []string
	models  []string
}

func (a *scriptedCmdAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	a.prompts = append(a.prompts, req.Prompt)
	a.models = append(a.models, req.Model)
	reply := a.replies[0]
	a.replies = a.replies[1:]
	return &agent.TaskResult{SessionID: "session", LastMessage: reply}, nil
}

func (a *scriptedCmdAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestCustomLoopAsksUserAndContinues(t *testing.T) {
	scripted := &scriptedCmdAgent{replies: []string{
		"draft 1",
		"RESULT: ask_user\n\n需要开发者确认。",
		`DECISION: ask_user

REASON:
缺少语气要求。

QUESTION:
使用什么语气？

RECOMMENDED_ANSWER:
冷静克制。`,
		"draft 2",
		"RESULT: pass\n\n审查通过。",
		"DECISION: done\n\nREASON:\n已满足。",
	}}
	var stdout bytes.Buffer
	app := App{
		Stdin:        strings.NewReader("冷静克制\n"),
		Stdout:       &stdout,
		Stderr:       io.Discard,
		WorkDir:      t.TempDir(),
		MaxLoopTurns: 2,
		NewAgent: func(stage string, agentName string, writer io.Writer) agent.Agent {
			_ = stage
			_ = agentName
			_ = writer
			return scripted
		},
	}

	err := app.Run([]string{"--model", "gpt-5.4", "--goal", "写一个片段", "--validation", "检查语气"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "ASK_USER") {
		t.Fatalf("stdout missing ask_user prompt:\n%s", stdout.String())
	}
	if !strings.Contains(stdout.String(), "done") {
		t.Fatalf("stdout missing final action:\n%s", stdout.String())
	}
	if len(scripted.prompts) != 6 {
		t.Fatalf("prompts = %d, want 6", len(scripted.prompts))
	}
	if !strings.Contains(scripted.prompts[3], "冷静克制") {
		t.Fatalf("second goal prompt missing developer answer:\n%s", scripted.prompts[3])
	}
	for _, model := range scripted.models {
		if model != "gpt-5.4" {
			t.Fatalf("model = %q, want gpt-5.4", model)
		}
	}
}
