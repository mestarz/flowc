package cmd

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"storyc/core/agent"
	"storyc/core/loop"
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
		"RESULT: needs_revision\n\n需要开发者确认。",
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

	err := app.Run([]string{"--model", "gpt-5.4", "-ask", "--goal", "写一个片段", "--validation", "检查语气"})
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
	if !strings.Contains(scripted.prompts[1], "开发者人工澄清要求") {
		t.Fatalf("evaluation prompt missing ask policy:\n%s", scripted.prompts[1])
	}
	for _, model := range scripted.models {
		if model != "gpt-5.4" {
			t.Fatalf("model = %q, want gpt-5.4", model)
		}
	}
}

func TestAskUserPrintsSummaryAfterMarkerAndCleansQuestion(t *testing.T) {
	var stdout bytes.Buffer
	app := App{
		Stdin:  strings.NewReader("\nanalysis-summary\n"),
		Stdout: &stdout,
		Stderr: io.Discard,
	}

	answer, err := app.askUser(context.Background(), loop.UserInputRequest{
		Reason: "审查结果需要开发者澄清。",
		Question: `验证阶段需要开发者确认：<summary>我在确认目录命名缺口。</summary>

当前无法自动通过：summary.md 已存在，但目录名是否符合开发者偏好没有可验证证据。
请确认总结目录应该叫什么名字。

DECISION: ask_user`,
		RecommendedAnswer: "analysis-summary",
	})
	if err != nil {
		t.Fatal(err)
	}
	if answer != "analysis-summary" {
		t.Fatalf("answer = %q", answer)
	}
	out := stdout.String()
	if !strings.Contains(out, "ASK_USER ") || !strings.Contains(out, "[SUMMARY]") || !strings.Contains(out, "我在确认目录命名缺口。") {
		t.Fatalf("stdout missing ask_user summary:\n%s", out)
	}
	if strings.Contains(out, "DECISION: ask_user") {
		t.Fatalf("stdout should hide machine decision marker:\n%s", out)
	}
	if strings.Contains(out, "<summary>") || strings.Contains(out, "</summary>") {
		t.Fatalf("stdout should hide summary tags:\n%s", out)
	}
	for _, want := range []string{"[REASON]", "[QUESTION]", "[SUGGEST]", "[INPUT]"} {
		if !strings.Contains(out, want) {
			t.Fatalf("stdout missing %s block:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "[INVALID]") {
		t.Fatalf("stdout missing empty input warning:\n%s", out)
	}
	if !strings.Contains(out, "请确认总结目录应该叫什么名字。") {
		t.Fatalf("stdout missing core question:\n%s", out)
	}
}
