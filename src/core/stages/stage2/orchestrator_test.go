package stage2

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWritesStage2Outputs(t *testing.T) {
	dir := t.TempDir()
	writeStage1Fixture(t, dir)

	result, err := Run(context.Background(), Request{
		WorkDir: dir,
		Goal:    "完成救援主线",
		Agent:   NewLocalAgent(),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertFileContains(t, result.MainlineBlueprintPath, `BP_001_角色`)
	assertFileContains(t, result.BlueprintGraphPath, `"nodes"`)
	assertFileContains(t, result.EvidenceReportPath, `evidenceCount: 1`)
	assertFileContains(t, result.ReasoningValidationPath, `findings: 0`)
	assertFileContains(t, result.OpenQuestionPath, `[]`)
}

func TestStageDirsUsesDefaultConfig(t *testing.T) {
	dir := t.TempDir()
	dirs := stageDirs(dir)
	if !strings.Contains(dirs["blueprints"], DefaultConfig.BlueprintsDir) {
		t.Fatalf("blueprint dir = %q, want %q", dirs["blueprints"], DefaultConfig.BlueprintsDir)
	}
	if !strings.Contains(dirs["questions"], DefaultConfig.QuestionsDir) {
		t.Fatalf("question dir = %q, want %q", dirs["questions"], DefaultConfig.QuestionsDir)
	}
	if !strings.Contains(dirs["decisions"], DefaultConfig.DecisionsDir) {
		t.Fatalf("decision dir = %q, want %q", dirs["decisions"], DefaultConfig.DecisionsDir)
	}
}

func TestParseMaterialPackYAMLKeepsEvidence(t *testing.T) {
	pack := parseMaterialPackYAML(stage1MaterialPackFixture())
	if len(pack.CanonFacts) != 1 {
		t.Fatalf("canon fact count = %d, want 1", len(pack.CanonFacts))
	}
	if len(pack.CanonFacts[0].Evidence) != 1 {
		t.Fatalf("evidence count = %d, want 1", len(pack.CanonFacts[0].Evidence))
	}
	if pack.CanonFacts[0].Evidence[0].Lines[0] != 1 {
		t.Fatalf("evidence line = %d, want 1", pack.CanonFacts[0].Evidence[0].Lines[0])
	}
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
	if err := os.WriteFile(filepath.Join(materialDir, "story_material_pack.yaml"), []byte(stage1MaterialPackFixture()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(decisionDir, "confirmed_decisions.json"), []byte("[]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func stage1MaterialPackFixture() string {
	return `project: "storyc"
canonFacts:
  -
    id: "fact_1"
    text: "角色：薇蕾塔不能被写成普通求救者"
    kind: "canon"
    evidence:
      -
        text: "角色：薇蕾塔不能被写成普通求救者"
        source: "source.md"
        lines:
          - 1
          - 1
        confidence: "high"
    confidence: "high"
inferredFacts: []
legacyFacts: []
openQuestions: []
confirmedDecisions: []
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
