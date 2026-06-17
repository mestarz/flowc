package stage2

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"storyc/core/agent"
)

type fakeAgent struct{}

func (a fakeAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	if strings.Contains(req.Prompt, "审查 Stage 2") {
		return &agent.TaskResult{LastMessage: "RESULT: pass"}, nil
	}
	if strings.Contains(req.Prompt, "请基于 Goal、审查结果和历史轮次决定下一步循环动作") {
		return &agent.TaskResult{LastMessage: "DECISION: done"}, nil
	}
	index := `# Narrative Blueprint

## 事件索引

- [BP_001_public_trial](events/BP_001_public_trial.md): 公开审判，发生在求救信息之后。
`
	event := `# BP_001_public_trial 公开审判

id: BP_001
title: 公开审判
type: major_event
entry:
  mode: after_event
  from:
    - BP_000_rescue_message
  condition: 玩家确认求救信息
  timeline: 发生在求救信息之后
  floating: false
scope:
  summary: 玩家第一次面对公开审判。
coreConflict: 净化审判
stage3Guidance:
  eventGroupShape: 单入多出自闭环事件组
evidence:
  - source: source.md
    note: 薇蕾塔不是普通求救者
`
	if err := os.WriteFile(filepath.Join(req.OutputDir, "narrative_blueprint.md"), []byte(index), 0o644); err != nil {
		return nil, err
	}
	return &agent.TaskResult{LastMessage: index + "\n" + event}, os.WriteFile(filepath.Join(req.OutputDir, "events", "BP_001_public_trial.md"), []byte(event), 0o644)
}

func (a fakeAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestRunWritesStage2Outputs(t *testing.T) {
	dir := t.TempDir()

	result, err := Run(context.Background(), Request{
		WorkDir: dir,
		Goal:    "完成救援主线",
		Agent:   fakeAgent{},
	})
	if err != nil {
		t.Fatal(err)
	}

	assertFileContains(t, result.NarrativeBlueprintPath, `BP_001`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage2", "blueprints", "events", "BP_001_public_trial.md"), `单入多出自闭环事件组`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", WorkflowID, "round_001", "loop_decision.md"), `DECISION: done`)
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
