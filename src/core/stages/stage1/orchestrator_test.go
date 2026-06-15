package stage1

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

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
		return &agent.TaskResult{LastMessage: `{"findings":[],"conflicts":[],"questions":[]}`}, nil
	case strings.Contains(req.Prompt, "拆分 Agent"):
		return &agent.TaskResult{LastMessage: `{
			"chunkId": "src_001_chunk_0001",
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
		}`}, nil
	default:
		return &agent.TaskResult{LastMessage: `{
			"resolvedDecisions": [{
				"id": "decision-1",
				"text": "保留 canon 材料",
				"reason": "canon 优先",
				"evidence": []
			}],
			"conflicts": [],
			"questions": []
		}`}, nil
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

	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "chunks", "src_001_chunk_0001.json"), `"startLine": 1`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "chunks", "src_001_chunk_0001.json"), `"endLine": 1`)
	assertFileContains(t, result.MaterialPackPath, `characters:`)
	assertFileContains(t, result.SourceMapPath, `src_001_chunk_0001`)
	assertFileContains(t, result.OpenQuestionPath, `[]`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "stage1", "decisions", "decision_log.md"), `保留 canon 材料`)
}

func TestSplitSourcesCreatesFiveHundredLineChunks(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "long.md")
	lines := make([]string, 501)
	for index := range lines {
		lines[index] = "line"
	}
	if err := os.WriteFile(sourcePath, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}

	chunkDir := filepath.Join(dir, "chunks")
	if err := os.MkdirAll(chunkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	chunks, sources, err := splitSources([]string{sourcePath}, chunkDir, DefaultConfig)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 2 {
		t.Fatalf("chunk count = %d, want 2", len(chunks))
	}
	if chunks[0].StartLine != 1 || chunks[0].EndLine != 500 {
		t.Fatalf("first chunk lines = %d-%d, want 1-500", chunks[0].StartLine, chunks[0].EndLine)
	}
	if chunks[1].StartLine != 501 || chunks[1].EndLine != 501 {
		t.Fatalf("second chunk lines = %d-%d, want 501-501", chunks[1].StartLine, chunks[1].EndLine)
	}
	if len(sources[0].Chunks) != 2 {
		t.Fatalf("source chunks = %d, want 2", len(sources[0].Chunks))
	}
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
	if len(chunks) != 2 {
		t.Fatalf("chunk count = %d, want 2", len(chunks))
	}
	if !strings.HasSuffix(sources[0].Path, "b.md") {
		t.Fatalf("first source = %q, want b.md", sources[0].Path)
	}
	if strings.Contains(chunks[0].Source, ".storyc") || strings.Contains(chunks[1].Source, ".storyc") {
		t.Fatalf("chunks include .storyc output: %#v", chunks)
	}
}

func TestSplitSourcesUsesConfig(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "source.md")
	if err := os.WriteFile(sourcePath, []byte("1\n2\n3\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	chunkDir := filepath.Join(dir, "chunks")
	if err := os.MkdirAll(chunkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	chunks, _, err := splitSources([]string{sourcePath}, chunkDir, Config{MaxChunkLines: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 2 {
		t.Fatalf("chunk count = %d, want 2", len(chunks))
	}
	if chunks[0].EndLine != 2 {
		t.Fatalf("first chunk end = %d, want 2", chunks[0].EndLine)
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
