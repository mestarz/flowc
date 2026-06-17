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
	if strings.Contains(req.Prompt, "请基于 Goal、审查结果和历史轮次决定下一步循环动作") {
		return &agent.TaskResult{LastMessage: "DECISION: done"}, nil
	}
	if strings.Contains(req.Prompt, "合并所有 chunk") {
		data := `{
			"documents": [
				{
					"category": "characters",
					"name": "薇蕾塔",
					"fileName": "薇蕾塔.md",
					"content": "# 薇蕾塔\n\n## 核心定位\n\n不能被写成普通求救者。",
					"evidence": [{"text":"薇蕾塔不能被写成普通求救者","source":"src_001","lines":[1,1],"confidence":"high"}]
				},
				{
					"category": "events",
					"name": "求救信息",
					"fileName": "求救信息.md",
					"content": "# 求救信息\n\n## 事件经过\n\n薇蕾塔向玩家发出求救信息。",
					"evidence": [{"text":"薇蕾塔不能被写成普通求救者","source":"src_001","lines":[1,1],"confidence":"high"}]
				}
			]
		}`
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "story_material_pack.json"), []byte(data), 0o644)
	}
	data := `{
		"documents": [{
			"category": "characters",
			"name": "薇蕾塔",
			"fileName": "薇蕾塔.md",
			"content": "# 薇蕾塔\n\n## 核心定位\n\n不能被写成普通求救者。",
			"evidence": [{"text":"薇蕾塔不能被写成普通求救者","source":"src_001","lines":[1,1],"confidence":"high"}]
		}]
	}`
	return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "chunk_material_pack.json"), []byte(data), 0o644)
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

	assertFileContains(t, result.MaterialPackPath, `documents:`)
	assertFileContains(t, result.SourceMapPath, `src_001`)
	assertFileContains(t, result.OpenQuestionPath, `[]`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "material_pack", "README.md"), `# Story Material Pack`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "material_pack", "characters", "薇蕾塔.md"), `不能被写成普通求救者`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "material_pack", "events", "求救信息.md"), `薇蕾塔向玩家发出求救信息`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "chunks", "manifest.json"), `chunk_001`)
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
