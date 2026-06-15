package stage1

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"storyc/core/agent"
)

type fakeAgent struct {
	mu    sync.Mutex
	calls []string
}

func (f *fakeAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, req.Prompt)

	switch {
	case strings.Contains(req.Prompt, "审查 Agent"):
		data := `{"findings":[],"conflicts":[],"questions":[]}`
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "review.json"), []byte(data), 0o644)
	case strings.Contains(req.Prompt, "拆分 Agent"):
		data := `{
			"chunkId": "",
			"characters": [{
				"name": "薇蕾塔",
				"summary": "不能被写成普通求救者",
				"evidence": [{"text":"薇蕾塔不能被写成普通求救者","source":"source.md","lines":[1,1],"confidence":"high"}],
				"confidence": "high"
			}],
			"factions": [],
			"locations": [],
			"worldRules": [],
			"themes": [],
			"characterGoals": [],
			"taboos": [],
			"candidateFacts": [{
				"id": "fact-1",
				"text": "薇蕾塔不是普通求救者",
				"kind": "canon",
				"evidence": [{"text":"薇蕾塔不能被写成普通求救者","source":"source.md","lines":[1,1],"confidence":"high"}],
				"confidence": "high"
			}],
			"inferredFacts": [],
			"legacyFacts": [],
			"questionClues": []
		}`
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "split.json"), []byte(data), 0o644)
	default:
		data := `{
			"resolvedDecisions": [{
				"id": "decision-1",
				"text": "保留 canon 材料",
				"reason": "canon 优先",
				"evidence": []
			}],
			"conflicts": [],
			"questions": []
		}`
		return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "conflicts.json"), []byte(data), 0o644)
	}
}

func (f *fakeAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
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
		Agent:   &fakeAgent{},
	})
	if err != nil {
		t.Fatal(err)
	}

	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "chunks", "chunk_0001.json"), `"startLine": 1`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "chunks", "chunk_0001.json"), `"endLine": 1`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "split", "chunk_0001", "split.json"), `"characters"`)
	assertFileContains(t, result.MaterialPackPath, `characters:`)
	assertFileContains(t, result.SourceMapPath, `chunk_0001`)
	assertFileContains(t, result.OpenQuestionPath, `[]`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "decisions", "decision_log.md"), `保留 canon 材料`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "material_pack", "README.md"), `# Story Material Pack`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "material_pack", "manifest.json"), `"stage2EntryFiles"`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "material_pack", "角色定义", "index.md"), `薇蕾塔`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "material_pack", "证据链", "source_map.md"), `证据链索引`)
}

func TestRunSplitAgentsSerializesAgentWrites(t *testing.T) {
	dir := t.TempDir()
	outputDir := filepath.Join(dir, "split")
	agent := &concurrencyCheckAgent{}
	chunks := []Chunk{
		{ID: "chunk_0001", Text: "角色：A"},
		{ID: "chunk_0002", Text: "角色：B"},
		{ID: "chunk_0003", Text: "角色：C"},
	}

	if _, err := runSplitAgents(context.Background(), Request{
		WorkDir: dir,
		Agent:   agent,
	}, chunks, outputDir); err != nil {
		t.Fatal(err)
	}

	if agent.maxActive != 1 {
		t.Fatalf("max active agent runs = %d, want 1", agent.maxActive)
	}
}

func TestSplitSourcesPacksSmallFiles(t *testing.T) {
	dir := t.TempDir()
	firstPath := filepath.Join(dir, "a.md")
	secondPath := filepath.Join(dir, "b.md")
	if err := os.WriteFile(firstPath, []byte("角色：A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secondPath, []byte("角色：B\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	chunkDir := filepath.Join(dir, "chunks")
	if err := os.MkdirAll(chunkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	chunks, sources, err := splitSources([]string{firstPath, secondPath}, chunkDir, DefaultConfig)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 1 {
		t.Fatalf("chunk count = %d, want 1", len(chunks))
	}
	if len(chunks[0].Parts) != 2 {
		t.Fatalf("chunk parts = %d, want 2", len(chunks[0].Parts))
	}
	if chunks[0].Source != "multiple" {
		t.Fatalf("chunk source = %q, want multiple", chunks[0].Source)
	}
	if chunks[0].Parts[0].TextStartLine != 1 || chunks[0].Parts[1].TextStartLine != 2 {
		t.Fatalf("part text lines = %#v, want second part to start at chunk text line 2", chunks[0].Parts)
	}
	if sources[0].Chunks[0] != chunks[0].ID || sources[1].Chunks[0] != chunks[0].ID {
		t.Fatalf("source chunks do not point to packed chunk: %#v", sources)
	}
}

type concurrencyCheckAgent struct {
	mu        sync.Mutex
	active    int
	maxActive int
}

func (a *concurrencyCheckAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	a.mu.Lock()
	a.active++
	if a.active > a.maxActive {
		a.maxActive = a.active
	}
	a.mu.Unlock()

	time.Sleep(20 * time.Millisecond)

	data := `{
		"chunkId": "",
		"characters": [],
		"factions": [],
		"locations": [],
		"worldRules": [],
		"themes": [],
		"characterGoals": [],
		"taboos": [],
		"candidateFacts": [],
		"inferredFacts": [],
		"legacyFacts": [],
		"questionClues": []
	}`
	err := os.WriteFile(filepath.Join(req.OutputDir, "split.json"), []byte(data), 0o644)

	a.mu.Lock()
	a.active--
	a.mu.Unlock()

	return &agent.TaskResult{LastMessage: data}, err
}

func (a *concurrencyCheckAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestSplitSourcesExpandsDirectoryInputs(t *testing.T) {
	dir := t.TempDir()
	sourceDir := filepath.Join(dir, "story")
	nestedDir := filepath.Join(sourceDir, "nested")
	stageDir := filepath.Join(sourceDir, ".storyc", "stage1")
	for _, path := range []string{nestedDir, stageDir} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(sourceDir, "b.md"), []byte("角色：B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nestedDir, "a.md"), []byte("角色：A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stageDir, "ignored.md"), []byte("角色：忽略\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	chunkDir := filepath.Join(dir, "chunks")
	if err := os.MkdirAll(chunkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	chunks, sources, err := splitSources([]string{sourceDir}, chunkDir, DefaultConfig)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 1 {
		t.Fatalf("chunk count = %d, want 1", len(chunks))
	}
	if !strings.HasSuffix(sources[0].Path, "b.md") {
		t.Fatalf("first source = %q, want b.md", sources[0].Path)
	}
	if strings.Contains(chunks[0].Text, "忽略") {
		t.Fatalf("chunks include .storyc output: %#v", chunks)
	}
}

func TestSplitSourcesKeepsSingleFileWholeWhenOverTarget(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "source.md")
	if err := os.WriteFile(sourcePath, []byte("1\n2\n3\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	chunkDir := filepath.Join(dir, "chunks")
	if err := os.MkdirAll(chunkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	chunks, _, err := splitSources([]string{sourcePath}, chunkDir, Config{
		ChunkTargetTokens:   1,
		ChunkTargetLines:    2,
		MaxSingleFileTokens: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 1 {
		t.Fatalf("chunk count = %d, want 1", len(chunks))
	}
	if chunks[0].StartLine != 1 || chunks[0].EndLine != 3 {
		t.Fatalf("chunk lines = %d-%d, want 1-3", chunks[0].StartLine, chunks[0].EndLine)
	}
}

func TestSplitSourcesSplitsSingleFileOverMaxTokens(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "source.md")
	if err := os.WriteFile(sourcePath, []byte("aaaa\naaaa\naaaa\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	chunkDir := filepath.Join(dir, "chunks")
	if err := os.MkdirAll(chunkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	chunks, sources, err := splitSources([]string{sourcePath}, chunkDir, Config{
		ChunkTargetTokens:   1,
		ChunkTargetLines:    1,
		MaxSingleFileTokens: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 2 {
		t.Fatalf("chunk count = %d, want 2", len(chunks))
	}
	if chunks[0].StartLine != 1 || chunks[0].EndLine != 2 {
		t.Fatalf("first chunk lines = %d-%d, want 1-2", chunks[0].StartLine, chunks[0].EndLine)
	}
	if chunks[1].StartLine != 3 || chunks[1].EndLine != 3 {
		t.Fatalf("second chunk lines = %d-%d, want 3-3", chunks[1].StartLine, chunks[1].EndLine)
	}
	if len(sources[0].Chunks) != 2 {
		t.Fatalf("source chunks = %d, want 2", len(sources[0].Chunks))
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
