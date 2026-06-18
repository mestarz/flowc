package stage1

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCollectSourcesKeepsLargeFileUntilTokenLimit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "large.md")
	lines := strings.Repeat("一行材料\n", 1200)
	if err := os.WriteFile(path, []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}

	sources, err := collectSources([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 1 {
		t.Fatalf("sources = %d, want 1", len(sources))
	}
	chunks := buildSourceChunks(sources, filepath.Join(dir, "chunks"))
	if len(chunks) != 1 {
		t.Fatalf("chunks = %d, want 1", len(chunks))
	}
	if chunks[0].Sources[0].LineCount < 1000 {
		t.Fatalf("line count = %d, want >= 1000", chunks[0].Sources[0].LineCount)
	}
}

func TestCollectSourcesSplitsFileOverTokenLimit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "huge.md")
	line := strings.Repeat("很长的材料", 80) + "\n"
	if err := os.WriteFile(path, []byte(strings.Repeat(line, 400)), 0o644); err != nil {
		t.Fatal(err)
	}

	sources, err := collectSources([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) < 2 {
		t.Fatalf("sources = %d, want split sources", len(sources))
	}
	for _, source := range sources {
		if source.EstimatedTokens > maxChunkTokens {
			t.Fatalf("source estimated tokens = %d, want <= %d", source.EstimatedTokens, maxChunkTokens)
		}
	}
}

func TestCollectSourcesSkipsRuntimeDirs(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{
		filepath.Join(dir, "story.md"),
		filepath.Join(dir, ".flowc", "runs", "goal.md"),
		filepath.Join(dir, ".storyc", "runs", "goal.md"),
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("材料"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	sources, err := collectSources([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 1 {
		t.Fatalf("sources = %d, want 1", len(sources))
	}
	if filepath.Base(sources[0].Path) != "story.md" {
		t.Fatalf("source path = %q, want story.md", sources[0].Path)
	}
}
