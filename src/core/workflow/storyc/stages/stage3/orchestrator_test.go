package stage3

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
	if strings.Contains(req.Prompt, "审查 Stage 3") {
		return &agent.TaskResult{LastMessage: "RESULT: pass"}, nil
	}
	if strings.Contains(req.Prompt, "请基于 Goal、审查结果和历史轮次决定下一步循环动作") {
		return &agent.TaskResult{LastMessage: "DECISION: done"}, nil
	}
	data := `{
		"events": [{
			"id": "EV_001",
			"blueprintId": "BP_001",
			"title": "公开审判现场",
			"type": "entry",
			"summary": "玩家进入公开审判。",
			"playerQuestion": "是否介入？",
			"entryFrom": [],
			"exits": [],
			"optional": false,
			"impact": "建立主冲突",
			"affectsMainBranch": true,
			"status": "ready",
			"evidence": [{"text":"公开审判","source":"blueprint","lines":[1,1],"confidence":"high"}]
		}],
		"questions": []
	}`
	return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "event_output.json"), []byte(data), 0o644)
}

func (a fakeAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestRunWritesStage3Outputs(t *testing.T) {
	dir := t.TempDir()
	writeStage2Fixture(t, dir)

	result, err := Run(context.Background(), Request{
		WorkDir: dir,
		Agent:   fakeAgent{},
	})
	if err != nil {
		t.Fatal(err)
	}

	assertFileContains(t, result.EventDraftsPath, `EV_001`)
	assertFileContains(t, result.GraphViewPath, `"nodes"`)
	assertFileContains(t, result.BranchEvidencePath, `evidenceCount: 1`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", WorkflowID, "round_001", "loop_decision.md"), `DECISION: done`)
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
