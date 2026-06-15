package stage1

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
	if strings.Contains(req.Prompt, "审查 Stage 1") {
		return &agent.TaskResult{LastMessage: "RESULT: pass"}, nil
	}
	data := `{
		"characters": [{
			"name": "薇蕾塔",
			"summary": "不能被写成普通求救者",
			"evidence": [{"text":"薇蕾塔不能被写成普通求救者","source":"source.md","lines":[1,1],"confidence":"high"}],
			"confidence": "high"
		}],
		"canonFacts": [{
			"id": "fact_1",
			"text": "薇蕾塔不是普通求救者",
			"kind": "canon",
			"evidence": [{"text":"薇蕾塔不能被写成普通求救者","source":"source.md","lines":[1,1],"confidence":"high"}],
			"confidence": "high"
		}]
	}`
	return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "story_material_pack.json"), []byte(data), 0o644)
}

func (a fakeAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestRunWritesStage1Outputs(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "source.md")
	if err := os.WriteFile(sourcePath, []byte("薇蕾塔不能被写成普通求救者\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Run(context.Background(), Request{
		WorkDir: dir,
		Sources: []string{sourcePath},
		Agent:   fakeAgent{},
	})
	if err != nil {
		t.Fatal(err)
	}

	assertFileContains(t, result.MaterialPackPath, `characters:`)
	assertFileContains(t, result.SourceMapPath, `src_001`)
	assertFileContains(t, result.OpenQuestionPath, `[]`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "material_pack", "README.md"), `# Story Material Pack`)
	assertFileContains(t, filepath.Join(dir, ".storyz", "runs", WorkflowID, "round_001", "loop_decision.md"), `DECISION: done`)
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
