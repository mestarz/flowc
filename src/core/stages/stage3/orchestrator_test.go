package stage3

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWritesStage3Outputs(t *testing.T) {
	dir := t.TempDir()
	writeStage2Fixture(t, dir)

	result, err := Run(context.Background(), Request{
		WorkDir: dir,
		Agent:   NewLocalAgent(),
	})
	if err != nil {
		t.Fatal(err)
	}

	assertFileContains(t, result.EventDraftsPath, `inheritsExitId`)
	assertFileContains(t, result.GraphViewPath, `"nodes"`)
	assertFileContains(t, result.ValidationReportPath, `findings: 0`)
	assertFileContains(t, result.BranchEvidencePath, `inheritsExit: success`)
	assertFileContains(t, result.OpenQuestionPath, `[]`)
}

func TestRunUsesStage3Config(t *testing.T) {
	dir := t.TempDir()
	writeStage2Fixture(t, dir)

	result, err := Run(context.Background(), Request{
		WorkDir: dir,
		Agent:   NewLocalAgent(),
		Config: Config{
			GraphDir:      "custom_graph",
			EventsDir:     "custom_events",
			EventFilesDir: "custom_event_files",
			ReviewDir:     "custom_review",
			QuestionsDir:  "custom_questions",
			DecisionsDir:  "custom_decisions",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	assertFileContains(t, filepath.Join(dir, ".storyc", "stage3", "custom_events", "custom_event_files", "E_001_rescue_01_opening.yaml"), `blueprintId`)
	assertFileContains(t, result.GraphViewPath, `"nodes"`)
	if !strings.Contains(result.ValidationReportPath, "custom_review") {
		t.Fatalf("validation path = %q, want custom_review", result.ValidationReportPath)
	}
	if !strings.Contains(result.OpenQuestionPath, "custom_questions") {
		t.Fatalf("question path = %q, want custom_questions", result.OpenQuestionPath)
	}
	if !strings.Contains(result.ConfirmedDecisionPath, "custom_decisions") {
		t.Fatalf("decision path = %q, want custom_decisions", result.ConfirmedDecisionPath)
	}
}

func TestParseBlueprintsYAMLKeepsExits(t *testing.T) {
	blueprints := parseBlueprintsYAML(mainlineBlueprintFixture())
	if len(blueprints) != 1 {
		t.Fatalf("blueprint count = %d, want 1", len(blueprints))
	}
	if len(blueprints[0].Exits) != 2 {
		t.Fatalf("exit count = %d, want 2", len(blueprints[0].Exits))
	}
	if blueprints[0].Exits[0].ID != "success" {
		t.Fatalf("first exit = %q, want success", blueprints[0].Exits[0].ID)
	}
}

func TestBuildGraphViewLinksBlueprintTargetToEntryEvent(t *testing.T) {
	view := buildGraphView([]EventDraft{
		{ID: "E_001_01_opening", BlueprintID: "BP_001", Type: "entry"},
		{ID: "E_001_04_success", BlueprintID: "BP_001", Type: "result", Exits: []EventExit{{ID: "to_blueprint", To: "BP_002", Meaning: "进入下一阶段"}}},
		{ID: "E_002_01_opening", BlueprintID: "BP_002", Type: "entry"},
	})
	if len(view.Edges) != 1 {
		t.Fatalf("edge count = %d, want 1", len(view.Edges))
	}
	if view.Edges[0].To != "E_002_01_opening" {
		t.Fatalf("edge target = %q, want E_002_01_opening", view.Edges[0].To)
	}
}

func writeStage2Fixture(t *testing.T, dir string) {
	t.Helper()
	stageDir := filepath.Join(dir, ".storyc", "stage2")
	if err := os.MkdirAll(filepath.Join(stageDir, "decisions"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stageDir, "mainline_blueprint.yaml"), []byte(mainlineBlueprintFixture()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stageDir, "blueprint_graph.json"), []byte(`{"nodes":[{"id":"BP_001_rescue","title":"救援","status":"ready"}],"edges":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stageDir, "decisions", "confirmed_decisions.json"), []byte("[]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mainlineBlueprintFixture() string {
	return `-
    id: "BP_001_rescue"
    title: "救援"
    type: "major_event"
    entry:
      from: []
    purpose: "确认救援阶段"
    coreConflict: "救人与对抗解释权"
    mustReveal:
      - "fact_1"
    mustNotReveal: []
    inputs:
      requiredFacts:
        - "fact_1"
    exits:
      -
        id: "success"
        to: ""
        meaning: "救援成功"
        condition: "玩家完成救援"
        blocksStory: false
      -
        id: "fail"
        to: ""
        meaning: "救援失败"
        condition: "玩家未完成救援"
        blocksStory: true
    status: "ready"
    evidence:
      -
        text: "角色：薇蕾塔不能被写成普通求救者"
        source: "source.md"
        lines:
          - 1
          - 1
        confidence: "high"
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
