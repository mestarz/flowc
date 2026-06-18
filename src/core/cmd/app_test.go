package cmd

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"flowc/core/agent"
	"flowc/core/loop"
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
	case strings.Contains(req.OutputDir, filepath.Join("stage2", "structure")):
		data := "# Story Structure Plan\n\n## 结构选择\n\n主结构：三幕式。\n\n## 给蓝图阶段的约束\n\n保留公开审判危机。"
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "story_structure_plan.md"), []byte(data), 0o644)
	case strings.Contains(req.OutputDir, filepath.Join("stage3", "blueprints")):
		data := "# Narrative Blueprint\n\nid: BP_001\ntitle: 公开审判\ntype: major_event\ncoreConflict: 净化审判\n"
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "narrative_blueprint.md"), []byte(data), 0o644)
	case strings.Contains(req.OutputDir, filepath.Join("stage4", "events", "events")):
		data := stage3EventOutputFixture()
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "event_output.json"), []byte(data), 0o644)
	}
	return &agent.TaskResult{LastMessage: ""}, nil
}

func (a workflowCmdAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestInterruptHandlerRequiresTwoCtrlC(t *testing.T) {
	var output bytes.Buffer
	screen := newScreen(&output)
	screen.Start()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	signals := make(chan os.Signal, 2)
	stop := watchInterrupts(signals, screen, cancel)
	defer stop()

	signals <- os.Interrupt
	time.Sleep(20 * time.Millisecond)
	if ctx.Err() != nil {
		t.Fatal("context canceled after first Ctrl+C")
	}
	if !strings.Contains(output.String(), "再按一次 Ctrl+C 强制退出") {
		t.Fatalf("first Ctrl+C should show exit hint:\n%s", output.String())
	}

	signals <- os.Interrupt
	deadline := time.Now().Add(time.Second)
	for ctx.Err() == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if ctx.Err() == nil {
		t.Fatal("context was not canceled after second Ctrl+C")
	}
}

type waterfallCmdAgent struct{}

func (a waterfallCmdAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	if strings.Contains(req.Prompt, "审查瀑布模型") {
		return &agent.TaskResult{LastMessage: "RESULT: pass"}, nil
	}
	if strings.Contains(req.Prompt, "请基于 Goal、审查结果和历史轮次决定下一步循环动作") {
		return &agent.TaskResult{LastMessage: "DECISION: done"}, nil
	}
	files := map[string]string{
		filepath.Join("stage1", "requirements"):   "requirements.md",
		filepath.Join("stage2", "design"):         "design.md",
		filepath.Join("stage3", "task_plan"):      "task_plan.md",
		filepath.Join("stage4", "implementation"): "implementation.md",
		filepath.Join("stage5", "verification"):   "verification.md",
		filepath.Join("stage6", "delivery"):       "delivery.md",
	}
	for marker, file := range files {
		if strings.Contains(req.OutputDir, marker) {
			data := "# " + file + "\n"
			return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, file), []byte(data), 0o644)
		}
	}
	return &agent.TaskResult{LastMessage: ""}, nil
}

func (a waterfallCmdAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

type stageNameWriter struct {
	names map[string]string
}

func (w *stageNameWriter) Write(p []byte) (int, error) {
	return len(p), nil
}

func (w *stageNameWriter) SetStageNames(names map[string]string) {
	w.names = names
}

func TestWorkflowRunsFromCLI(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "source.md")
	if err := os.WriteFile(sourcePath, []byte("薇蕾塔不能被写成普通求救者\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stages []string
	stderr := &stageNameWriter{}
	app := App{
		Stdin:        strings.NewReader(""),
		Stdout:       &stdout,
		Stderr:       stderr,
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
	if !strings.Contains(stdout.String(), filepath.Join(".storyc", "stage4", "events", "event_groups.json")) {
		t.Fatalf("stdout missing final artifact:\n%s", stdout.String())
	}
	if strings.Join(stages, ",") != "stage1:chunk_001,stage1:merge,stage2,stage3,stage4" {
		t.Fatalf("stages = %#v", stages)
	}
	if stderr.names["stage1"] != "材料整理" || stderr.names["stage2"] != "故事结构" || stderr.names["stage3"] != "叙事蓝图" || stderr.names["stage4"] != "事件图生成" {
		t.Fatalf("stage names = %#v", stderr.names)
	}
}

func TestWorkflowStartsFromStage4CLI(t *testing.T) {
	dir := t.TempDir()
	writeStage3Fixture(t, dir)

	var stdout bytes.Buffer
	var stages []string
	stderr := &stageNameWriter{}
	app := App{
		Stdin:        strings.NewReader(""),
		Stdout:       &stdout,
		Stderr:       stderr,
		WorkDir:      dir,
		MaxLoopTurns: 1,
		NewAgent: func(stage string, agentName string, writer io.Writer) agent.Agent {
			_ = agentName
			_ = writer
			stages = append(stages, stage)
			return workflowCmdAgent{}
		},
	}

	err := app.Run([]string{"--workflow", "storyc", "--start-stage", "stage4"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), filepath.Join(".storyc", "stage4", "events", "event_groups.json")) {
		t.Fatalf("stdout missing final artifact:\n%s", stdout.String())
	}
	if strings.Join(stages, ",") != "stage4" {
		t.Fatalf("stages = %#v", stages)
	}
	if stderr.names["stage4"] != "事件图生成" {
		t.Fatalf("stage names = %#v", stderr.names)
	}
}

func TestWaterfallWorkflowRunsFromCLI(t *testing.T) {
	dir := t.TempDir()

	var stdout bytes.Buffer
	var stages []string
	stderr := &stageNameWriter{}
	app := App{
		Stdin:        strings.NewReader(""),
		Stdout:       &stdout,
		Stderr:       stderr,
		WorkDir:      dir,
		MaxLoopTurns: 1,
		NewAgent: func(stage string, agentName string, writer io.Writer) agent.Agent {
			_ = agentName
			_ = writer
			stages = append(stages, stage)
			return waterfallCmdAgent{}
		},
	}

	err := app.Run([]string{"--workflow", "waterfall", "--source", "新增一个功能"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), filepath.Join(".waterfall", "stage6", "delivery", "delivery.md")) {
		t.Fatalf("stdout missing final artifact:\n%s", stdout.String())
	}
	if strings.Join(stages, ",") != "stage1,stage2,stage3,stage4,stage5,stage6" {
		t.Fatalf("stages = %#v", stages)
	}
	if stderr.names["stage1"] != "需求整理" || stderr.names["stage6"] != "交付整理" {
		t.Fatalf("stage names = %#v", stderr.names)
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
	stderr := &stageNameWriter{}
	app := App{
		Stdin:        strings.NewReader("冷静克制\n"),
		Stdout:       &stdout,
		Stderr:       stderr,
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
	assertCmdFileContains(t, filepath.Join(app.WorkDir, ".flowc", "runs", customWorkflowID, "round_002", "loop_decision.md"), "DECISION: done")
	if stderr.names["custom"] != "自定义循环" {
		t.Fatalf("stage names = %#v", stderr.names)
	}
	if len(scripted.prompts) != 6 {
		t.Fatalf("prompts = %d, want 6", len(scripted.prompts))
	}
	if !strings.Contains(scripted.prompts[0], filepath.Join(".flowc", "custom_loop")) {
		t.Fatalf("goal prompt missing custom loop output dir:\n%s", scripted.prompts[0])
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

func writeStage3Fixture(t *testing.T, dir string) {
	t.Helper()
	blueprintDir := filepath.Join(dir, ".storyc", "stage3", "blueprints")
	if err := os.MkdirAll(blueprintDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blueprintDir, "narrative_blueprint.md"), []byte(stage3BlueprintFixture()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func stage3BlueprintFixture() string {
	return `# Narrative Blueprint

id: BP_001
title: 公开审判
type: major_event
scope:
  summary: 玩家第一次面对公开审判。
coreConflict: 净化审判
evidence:
  - source: source.md
    note: 公开审判
`
}

func stage3EventOutputFixture() string {
	return `{"eventGroups":[{"id":"EG_BP_001","blueprintId":"BP_001","title":"公开审判事件群","type":"major_event","summary":"玩家进入公开审判。","entryNodeId":"EV_BP_001_01","participants":[{"id":"npc_violetta","name":"薇蕾塔","role":"被审判者","required":true}],"nodes":[{"id":"EV_BP_001_01","title":"公开审判现场","type":"entry","summary":"玩家进入公开审判。","content":"审判厅的门被推开时，火把光先落在薇蕾塔脚边。她站在石阶下，手腕束带被磨出深色痕迹，旁听席的低语像潮水一样压过来。主审神父没有立刻开口，只把卷宗压在掌心下，等玩家看清守卫的位置、证人的表情和书记官已经蘸满墨水的笔。这个节点要呈现公开审判开场的压迫感，说明玩家介入前已经能察觉现场被教会控制，也给后续对白和过场动画留下薇蕾塔孤立、群众摇摆、主审试探的演出空间。","playerQuestion":"是否介入？","participants":["npc_violetta"],"slots":[],"outcomes":{"greatSuccess":{"enabled":true,"nextNodeId":"EV_BP_001_02","effectText":"薇蕾塔更信任玩家。","branchMeaning":"强势介入"},"success":{"enabled":true,"nextNodeId":"EV_BP_001_02","effectText":"审判正常推进。","branchMeaning":"介入成功"},"failure":{"enabled":true,"nextNodeId":"EV_BP_001_02","effectText":"教会开始怀疑玩家。","branchMeaning":"带着代价推进"},"greatFailure":{"enabled":false,"nextNodeId":"","effectText":"本节点不会大失败。","branchMeaning":""}},"optional":false,"impact":"建立主冲突","status":"ready","evidence":[{"text":"公开审判","source":"blueprint","lines":[1,1],"confidence":"high"}]},{"id":"EV_BP_001_02","title":"证据呈现","type":"resolution","summary":"玩家推进证据。","content":"玩家把证据推到桌面中央时，审判厅里短暂安静下来。书记官停笔，旁听席有人伸长脖子，也有人立刻看向主审神父，想知道这份材料会不会被当场压下。薇蕾塔没有急着辩解，只盯着证据边角，像是在确认自己终于不再独自承受指控。这个节点用于表现证据改变现场重心的瞬间：教会仍握有程序优势，但玩家已经制造出公开质疑的裂缝，后续可以扩展成证人对白、神父反击或群众态度变化的动画桥段。","playerQuestion":"如何收束审判？","participants":["npc_violetta"],"slots":[],"outcomes":{"greatSuccess":{"enabled":true,"nextNodeId":"","effectText":"获得额外支持。","branchMeaning":"大成功收束"},"success":{"enabled":true,"nextNodeId":"","effectText":"审判完成。","branchMeaning":"成功收束"},"failure":{"enabled":true,"nextNodeId":"","effectText":"审判完成但留下怀疑。","branchMeaning":"失败收束"},"greatFailure":{"enabled":true,"nextNodeId":"","effectText":"审判完成但关系严重受损。","branchMeaning":"大失败收束"}},"optional":false,"impact":"完成事件群","status":"ready","evidence":[]}],"randomBranches":[{"id":"RB_BP_001_witness","nodeId":"EV_BP_001_02","weight":1,"triggerText":"证人临时动摇。"}],"successOutcomeText":"审判向玩家有利方向推进。","failureOutcomeText":"审判仍推进，但留下关系代价。","status":"ready","evidence":[{"text":"公开审判","source":"blueprint","lines":[1,1],"confidence":"high"}],"affectsMainBranch":true,"sourceBlueprintPath":".storyc/stage3/blueprints/events/BP_001.md"}],"questions":[]}`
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
	for _, want := range []string{"[REASON]", "[QUESTION]", "[SUGGEST]", "[INPUT]", "[ANSWER]"} {
		if !strings.Contains(out, want) {
			t.Fatalf("stdout missing %s block:\n%s", want, out)
		}
	}
	if !strings.Contains(stripANSI(out), "[ANSWER] analysis-summary") {
		t.Fatalf("stdout missing marked answer:\n%s", out)
	}
	if !strings.Contains(out, "[INVALID]") {
		t.Fatalf("stdout missing empty input warning:\n%s", out)
	}
	if !strings.Contains(out, "请确认总结目录应该叫什么名字。") {
		t.Fatalf("stdout missing core question:\n%s", out)
	}
}

func TestAskUserReturnsWhenContextCanceled(t *testing.T) {
	var stdout bytes.Buffer
	reader, writer := io.Pipe()
	defer writer.Close()
	defer reader.Close()
	app := App{
		Stdin:  reader,
		Stdout: &stdout,
		Stderr: io.Discard,
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := app.askUser(ctx, loop.UserInputRequest{Question: "是否继续？"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if !strings.Contains(stdout.String(), "[INPUT]") {
		t.Fatalf("stdout missing input prompt:\n%s", stdout.String())
	}
}

func assertCmdFileContains(t *testing.T, path string, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), want) {
		t.Fatalf("%s missing %q:\n%s", path, want, string(data))
	}
}
