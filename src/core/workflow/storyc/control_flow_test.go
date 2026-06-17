package storyc

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"storyc/core/agent"
)

type fakeWorkflowAgent struct{}

func (a fakeWorkflowAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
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
		index := "# Narrative Blueprint\n\n## 事件索引\n\n- [BP_001](events/BP_001_public_trial.md): 公开审判，发生在求救信息之后。\n"
		event := "# BP_001 公开审判\n\nid: BP_001\ntitle: 公开审判\ntype: major_event\nentry:\n  mode: after_event\n  condition: 求救信息之后\ncoreConflict: 净化审判\n"
		if err := os.WriteFile(filepath.Join(req.OutputDir, "narrative_blueprint.md"), []byte(index), 0o644); err != nil {
			return nil, err
		}
		return &agent.TaskResult{LastMessage: index + "\n" + event}, os.WriteFile(filepath.Join(req.OutputDir, "events", "BP_001_public_trial.md"), []byte(event), 0o644)
	case strings.Contains(req.OutputDir, filepath.Join("stage3", "events", "events")):
		data := `{"events":[{"id":"EV_001","blueprintId":"BP_001","title":"公开审判现场","type":"entry","summary":"玩家进入公开审判。","playerQuestion":"是否介入？","entryFrom":[],"exits":[],"optional":false,"impact":"建立主冲突","affectsMainBranch":true,"status":"ready","evidence":[{"text":"公开审判","source":"blueprint","lines":[1,1],"confidence":"high"}]}],"questions":[]}`
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "event_output.json"), []byte(data), 0o644)
	}
	return &agent.TaskResult{LastMessage: ""}, nil
}

func (a fakeWorkflowAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestRunExecutesStoryControlFlow(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "source.md")
	if err := os.WriteFile(sourcePath, []byte("薇蕾塔不能被写成普通求救者\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Run(context.Background(), Request{
		WorkDir: dir,
		Sources: []string{sourcePath},
		NewAgent: func(stage string) agent.Agent {
			_ = stage
			return fakeWorkflowAgent{}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Flow.ID != WorkflowID {
		t.Fatalf("flow id = %q, want %q", result.Flow.ID, WorkflowID)
	}
	assertFileContains(t, result.Stage1.MaterialPackPath, "documents")
	assertFileContains(t, result.Stage2.NarrativeBlueprintPath, "BP_001")
	assertFileContains(t, result.Stage3.EventDraftsPath, "EV_001")
	if result.FinalArtifact != result.Stage3.EventDraftsPath {
		t.Fatalf("final artifact = %q, want %q", result.FinalArtifact, result.Stage3.EventDraftsPath)
	}
}

func TestRunStartsFromStage2(t *testing.T) {
	dir := t.TempDir()

	var stages []string
	result, err := Run(context.Background(), Request{
		WorkDir:    dir,
		StartStage: StageBlueprint,
		NewAgent: func(stage string) agent.Agent {
			stages = append(stages, stage)
			return fakeWorkflowAgent{}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Stage1 != nil {
		t.Fatal("stage1 result is not nil")
	}
	assertFileContains(t, result.Stage2.NarrativeBlueprintPath, "BP_001")
	assertFileContains(t, result.Stage3.EventDraftsPath, "EV_001")
	if strings.Join(stages, ",") != "stage2,stage3" {
		t.Fatalf("stages = %#v", stages)
	}
}

func TestRunRejectsInvalidStartStage(t *testing.T) {
	_, err := Run(context.Background(), Request{
		StartStage: "stage4",
		NewAgent: func(stage string) agent.Agent {
			_ = stage
			return fakeWorkflowAgent{}
		},
	})
	if !errors.Is(err, errInvalidStartStage) {
		t.Fatalf("err = %v, want %v", err, errInvalidStartStage)
	}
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
