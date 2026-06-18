package waterfall

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"storyc/core/agent"
)

type fakeWaterfallAgent struct{}

func (a fakeWaterfallAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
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
			data := "# " + file + "\n\nRESULT: ok\n"
			return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, file), []byte(data), 0o644)
		}
	}
	return &agent.TaskResult{LastMessage: ""}, nil
}

func (a fakeWaterfallAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestRunExecutesWaterfallControlFlow(t *testing.T) {
	dir := t.TempDir()

	var stages []string
	result, err := Run(context.Background(), Request{
		WorkDir: dir,
		Sources: []string{"新增一个功能"},
		NewAgent: func(stage string) agent.Agent {
			stages = append(stages, stage)
			return fakeWaterfallAgent{}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Flow.ID != WorkflowID {
		t.Fatalf("flow id = %q, want %q", result.Flow.ID, WorkflowID)
	}
	if result.RunID == "" {
		t.Fatal("run id is empty")
	}
	if strings.Join(stages, ",") != "stage1,stage2,stage3,stage4,stage5,stage6" {
		t.Fatalf("stages = %#v", stages)
	}
	assertWaterfallFileContains(t, result.Stage6.ArtifactPath, "delivery.md")
	assertWaterfallFileContains(t, filepath.Join(dir, ".waterfall", "runs", "waterfall_stage6_delivery", "round_001", "loop_decision.md"), "DECISION: done")
	if result.FinalArtifact != result.Stage6.ArtifactPath {
		t.Fatalf("final artifact = %q, want %q", result.FinalArtifact, result.Stage6.ArtifactPath)
	}
}

func TestRunStartsFromStage4(t *testing.T) {
	dir := t.TempDir()

	var stages []string
	result, err := Run(context.Background(), Request{
		WorkDir:    dir,
		StartStage: StageImplementation,
		RunID:      "run_shared",
		NewAgent: func(stage string) agent.Agent {
			stages = append(stages, stage)
			return fakeWaterfallAgent{}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Stage1 != nil || result.Stage2 != nil || result.Stage3 != nil {
		t.Fatal("earlier stage result is not nil")
	}
	if result.RunID != "run_shared" {
		t.Fatalf("run id = %q, want run_shared", result.RunID)
	}
	if strings.Join(stages, ",") != "stage4,stage5,stage6" {
		t.Fatalf("stages = %#v", stages)
	}
	assertWaterfallFileContains(t, result.Stage6.ArtifactPath, "delivery.md")
}

func assertWaterfallFileContains(t *testing.T, path string, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), want) {
		t.Fatalf("%s does not contain %q\n%s", path, want, string(data))
	}
}
