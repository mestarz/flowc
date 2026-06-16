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
	data := `{
		"blueprints": [{
			"id": "BP_001",
			"title": "公开审判",
			"type": "mainline",
			"entry": {"from": []},
			"purpose": "建立主冲突",
			"coreConflict": "净化审判",
			"mustReveal": ["薇蕾塔"],
			"mustNotReveal": [],
			"inputs": {"requiredFacts": ["fact_1"]},
			"exits": [],
			"status": "ready",
			"evidence": [{"text":"薇蕾塔不是普通求救者","source":"source.md","lines":[1,1],"confidence":"high"}]
		}],
		"questions": []
	}`
	return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "blueprint_output.json"), []byte(data), 0o644)
}

func (a fakeAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestRunWritesStage2Outputs(t *testing.T) {
	dir := t.TempDir()
	writeStage1Fixture(t, dir)

	result, err := Run(context.Background(), Request{
		WorkDir: dir,
		Goal:    "完成救援主线",
		Agent:   fakeAgent{},
	})
	if err != nil {
		t.Fatal(err)
	}

	assertFileContains(t, result.MainlineBlueprintPath, `BP_001`)
	assertFileContains(t, result.BlueprintGraphPath, `"nodes"`)
	assertFileContains(t, result.EvidenceReportPath, `evidenceCount: 1`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", WorkflowID, "round_001", "loop_decision.md"), `DECISION: done`)
}

func writeStage1Fixture(t *testing.T, dir string) {
	t.Helper()
	materialDir := filepath.Join(dir, ".storyc", "stage1", "material_pack")
	decisionDir := filepath.Join(dir, ".storyc", "stage1", "decisions")
	if err := os.MkdirAll(materialDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(decisionDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(materialDir, "story_material_pack.json"), []byte(stage1MaterialPackFixture()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(decisionDir, "confirmed_decisions.json"), []byte("[]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func stage1MaterialPackFixture() string {
	return `{
  "project": "storyc",
  "sources": [{"id":"src_001","path":"source.md","startLine":1,"endLine":1,"lineCount":1,"estimatedTokens":10}],
  "documents": [{
    "category": "characters",
    "name": "薇蕾塔",
    "fileName": "薇蕾塔.md",
    "content": "# 薇蕾塔\n\n## 核心定位\n\n薇蕾塔不是普通求救者。",
    "evidence": [{"text":"薇蕾塔不是普通求救者","source":"src_001","lines":[1,1],"confidence":"high"}]
  }],
  "openQuestions": [],
  "confirmedDecisions": []
}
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
