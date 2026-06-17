package cmd

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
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

type workflowCmdAgent struct{}

func (a workflowCmdAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	if strings.Contains(req.Prompt, "审查 Stage") {
		return &agent.TaskResult{LastMessage: "RESULT: pass"}, nil
	}
	switch {
	case strings.Contains(req.OutputDir, filepath.Join("stage1", "chunks")):
		data := `{"documents":[{"category":"characters","name":"薇蕾塔","fileName":"薇蕾塔.md","content":"# 薇蕾塔\n\n## 核心定位\n\n薇蕾塔不是普通求救者。","evidence":[{"text":"薇蕾塔不是普通求救者","source":"src_001","lines":[1,1],"confidence":"high"}]}]}`
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "chunk_material_pack.json"), []byte(data), 0o644)
	case strings.Contains(req.OutputDir, filepath.Join("stage1", "agent")):
		data := `{"documents":[{"category":"characters","name":"薇蕾塔","fileName":"薇蕾塔.md","content":"# 薇蕾塔\n\n## 核心定位\n\n薇蕾塔不是普通求救者。","evidence":[{"text":"薇蕾塔不是普通求救者","source":"src_001","lines":[1,1],"confidence":"high"}]}]}`
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "story_material_pack.json"), []byte(data), 0o644)
	case strings.Contains(req.OutputDir, filepath.Join("stage2", "blueprints")):
		data := `{"blueprints":[{"id":"BP_001","title":"公开审判","type":"mainline","entry":{"from":[]},"purpose":"建立主冲突","coreConflict":"净化审判","mustReveal":["薇蕾塔"],"mustNotReveal":[],"inputs":{"requiredFacts":["fact_1"]},"exits":[],"status":"ready","evidence":[{"text":"薇蕾塔不是普通求救者","source":"source.md","lines":[1,1],"confidence":"high"}]}],"questions":[]}`
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "blueprint_output.json"), []byte(data), 0o644)
	case strings.Contains(req.OutputDir, filepath.Join("stage3", "events", "events")):
		data := `{"events":[{"id":"EV_001","blueprintId":"BP_001","title":"公开审判现场","type":"entry","summary":"玩家进入公开审判。","playerQuestion":"是否介入？","entryFrom":[],"exits":[],"optional":false,"impact":"建立主冲突","affectsMainBranch":true,"status":"ready","evidence":[{"text":"公开审判","source":"blueprint","lines":[1,1],"confidence":"high"}]}],"questions":[]}`
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "event_output.json"), []byte(data), 0o644)
	}
	return &agent.TaskResult{LastMessage: ""}, nil
}

func (a workflowCmdAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestWorkflowRunsFromCLI(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "source.md")
	if err := os.WriteFile(sourcePath, []byte("薇蕾塔不能被写成普通求救者\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stages []string
	app := App{
		Stdin:        strings.NewReader(""),
		Stdout:       &stdout,
		Stderr:       io.Discard,
		WorkDir:      dir,
		MaxLoopTurns: 1,
		NewAgent: func(stage string, agentName string, writer io.Writer) agent.Agent {
			_ = agentName
			_ = writer
			stages = append(stages, stage)
			return workflowCmdAgent{}
		},
	}

	err := app.Run([]string{"--workflow", "storyc", "--source", sourcePath})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), filepath.Join(".storyc", "stage3", "events", "event_drafts.json")) {
		t.Fatalf("stdout missing final artifact:\n%s", stdout.String())
	}
	if strings.Join(stages, ",") != "stage1,stage2,stage3" {
		t.Fatalf("stages = %#v", stages)
	}
}

func TestWorkflowStartsFromStage3CLI(t *testing.T) {
	dir := t.TempDir()
	writeStage2Fixture(t, dir)

	var stdout bytes.Buffer
	var stages []string
	app := App{
		Stdin:        strings.NewReader(""),
		Stdout:       &stdout,
		Stderr:       io.Discard,
		WorkDir:      dir,
		MaxLoopTurns: 1,
		NewAgent: func(stage string, agentName string, writer io.Writer) agent.Agent {
			_ = agentName
			_ = writer
			stages = append(stages, stage)
			return workflowCmdAgent{}
		},
	}

	err := app.Run([]string{"--workflow", "storyc", "--start-stage", "stage3"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), filepath.Join(".storyc", "stage3", "events", "event_drafts.json")) {
		t.Fatalf("stdout missing final artifact:\n%s", stdout.String())
	}
	if strings.Join(stages, ",") != "stage3" {
		t.Fatalf("stages = %#v", stages)
	}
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

func writeStage2Fixture(t *testing.T, dir string) {
	t.Helper()
	stageDir := filepath.Join(dir, ".storyc", "stage2")
	decisionDir := filepath.Join(stageDir, "decisions")
	if err := os.MkdirAll(decisionDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stageDir, "mainline_blueprint.yaml"), []byte(stage2BlueprintFixture()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stageDir, "blueprint_graph.json"), []byte(`{"nodes":[{"id":"BP_001","title":"公开审判","status":"ready"}],"edges":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(decisionDir, "confirmed_decisions.json"), []byte("[]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func stage2BlueprintFixture() string {
	return `-
  id: "BP_001"
  title: "公开审判"
  type: "mainline"
  entry:
    from: []
  purpose: "建立主冲突"
  coreConflict: "净化审判"
  mustReveal:
    - "薇蕾塔"
  mustNotReveal: []
  inputs:
    requiredFacts:
      - "fact_1"
  exits: []
  status: "ready"
  evidence:
    -
      text: "公开审判"
      source: "source.md"
      lines:
        - 1
        - 1
      confidence: "high"
`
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
