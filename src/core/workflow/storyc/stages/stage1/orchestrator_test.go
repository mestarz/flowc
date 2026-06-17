package stage1

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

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

type parallelAgent struct {
	tracker *parallelTracker
}

type parallelTracker struct {
	active int32
	max    int32
}

func (a parallelAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	if strings.Contains(req.Prompt, "审查 Stage 1") {
		return &agent.TaskResult{LastMessage: "RESULT: pass"}, nil
	}
	if strings.Contains(req.Prompt, "请基于 Goal、审查结果和历史轮次决定下一步循环动作") {
		return &agent.TaskResult{LastMessage: "DECISION: done"}, nil
	}
	if strings.Contains(req.Prompt, "合并所有 chunk") {
		data := `{"documents":[{"category":"events","name":"汇总事件","fileName":"汇总事件.md","content":"# 汇总事件\n\n## 事件经过\n\n已汇总。","evidence":[{"text":"已汇总","source":"src_001","lines":[1,1],"confidence":"high"}]}]}`
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "story_material_pack.json"), []byte(data), 0o644)
	}

	active := atomic.AddInt32(&a.tracker.active, 1)
	for {
		maxActive := atomic.LoadInt32(&a.tracker.max)
		if active <= maxActive || atomic.CompareAndSwapInt32(&a.tracker.max, maxActive, active) {
			break
		}
	}
	time.Sleep(100 * time.Millisecond)
	atomic.AddInt32(&a.tracker.active, -1)

	data := `{"documents":[{"category":"events","name":"局部事件","fileName":"局部事件.md","content":"# 局部事件\n\n## 事件经过\n\n局部材料。","evidence":[{"text":"局部材料","source":"src_001","lines":[1,1],"confidence":"high"}]}]}`
	return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "chunk_material_pack.json"), []byte(data), 0o644)
}

func (a parallelAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestRunProcessesChunksInParallel(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.md", "b.md"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(strings.Repeat("局部材料\n", maxChunkLines+1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var mu sync.Mutex
	var roles []string
	tracker := &parallelTracker{}
	result, err := Run(context.Background(), Request{
		WorkDir:          dir,
		Sources:          []string{dir},
		ChunkParallelism: 2,
		NewAgent: func(role string) agent.Agent {
			mu.Lock()
			roles = append(roles, role)
			mu.Unlock()
			return parallelAgent{tracker: tracker}
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if atomic.LoadInt32(&tracker.max) < 2 {
		t.Fatalf("chunks were not parallel, max active = %d", atomic.LoadInt32(&tracker.max))
	}
	assertFileContains(t, result.MaterialPackPath, `documents:`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "chunks", "chunk_001", "chunk_material_pack.json"), `局部材料`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "chunks", "chunk_002", "chunk_material_pack.json"), `局部材料`)
	assertRolesContain(t, roles, "chunk_001", "chunk_002", "merge")
}

type noCancelChunkAgent struct {
	role    string
	started chan struct{}
	once    *sync.Once
}

func (a noCancelChunkAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	if strings.Contains(req.Prompt, "审查 Stage 1") {
		return &agent.TaskResult{LastMessage: "RESULT: pass"}, nil
	}
	if strings.Contains(req.Prompt, "请基于 Goal、审查结果和历史轮次决定下一步循环动作") {
		return &agent.TaskResult{LastMessage: "DECISION: done"}, nil
	}
	if a.role == "chunk_001" {
		a.once.Do(func() { close(a.started) })
		select {
		case <-time.After(100 * time.Millisecond):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		data := `{"documents":[{"category":"events","name":"完整 chunk","fileName":"完整-chunk.md","content":"# 完整 chunk\n\n## 事件经过\n\n该 chunk 已完成。","evidence":[{"text":"该 chunk 已完成","source":"src_001","lines":[1,1],"confidence":"high"}]}]}`
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "chunk_material_pack.json"), []byte(data), 0o644)
	}
	if a.role == "chunk_002" {
		<-a.started
		return &agent.TaskResult{LastMessage: "未写入 chunk 产物"}, nil
	}
	return &agent.TaskResult{LastMessage: "不应进入 merge"}, nil
}

func (a noCancelChunkAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestRunProcessesRemainingChunksBeforeReturningChunkError(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.md", "b.md"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(strings.Repeat("局部材料\n", maxChunkLines+1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	started := make(chan struct{})
	var once sync.Once
	_, err := Run(context.Background(), Request{
		WorkDir:          dir,
		Sources:          []string{dir},
		ChunkParallelism: 2,
		NewAgent: func(role string) agent.Agent {
			return noCancelChunkAgent{role: role, started: started, once: &once}
		},
	})
	if err == nil {
		t.Fatal("err = nil, want missing chunk output error")
	}
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "chunks", "chunk_001", "chunk_material_pack.json"), "该 chunk 已完成")
	if _, statErr := os.Stat(filepath.Join(dir, ".storyc", "stage1", "material_pack", "story_material_pack.json")); !os.IsNotExist(statErr) {
		t.Fatalf("merge output stat err = %v, want not exist", statErr)
	}
}

func assertRolesContain(t *testing.T, roles []string, wants ...string) {
	t.Helper()
	seen := map[string]bool{}
	for _, role := range roles {
		seen[role] = true
	}
	for _, want := range wants {
		if !seen[want] {
			t.Fatalf("roles = %#v, missing %q", roles, want)
		}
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
