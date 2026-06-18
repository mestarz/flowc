package stage2

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"flowc/core/agent"
)

type fakeStructureAgent struct{}

func (a fakeStructureAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	if strings.Contains(req.Prompt, "审查 Stage 2") {
		return &agent.TaskResult{LastMessage: "RESULT: pass"}, nil
	}
	data := "# Story Structure Plan\n\n## 结构选择\n\n主结构：三幕式。\n\n## 扩展结构镜头\n\n辅助结构：道德前提。\n\n## 给蓝图阶段的约束\n\n蓝图必须保留危机代价。"
	return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "story_structure_plan.md"), []byte(data), 0o644)
}

func (a fakeStructureAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestRunWritesStoryStructurePlan(t *testing.T) {
	dir := t.TempDir()
	result, err := Run(context.Background(), Request{WorkDir: dir, Agent: fakeStructureAgent{}})
	if err != nil {
		t.Fatal(err)
	}
	assertFileContains(t, result.StoryStructurePlanPath, "给蓝图阶段的约束")
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage2", "structure", "story_structure_plan.md"), "三幕式")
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
