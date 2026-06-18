package cmd

import "testing"

func TestParseArgsDefaultsToCodexAgent(t *testing.T) {
	config, ok := parseArgs([]string{"--workflow", "storyc", "--source", "story/"})
	if !ok {
		t.Fatal("parse failed")
	}
	if config.AgentName != "codex" {
		t.Fatalf("agent = %q, want codex", config.AgentName)
	}
	if config.Model != defaultModel {
		t.Fatalf("model = %q, want %q", config.Model, defaultModel)
	}
	if config.Workflow != "storyc" {
		t.Fatalf("workflow = %q, want storyc", config.Workflow)
	}
	if len(config.Sources) != 1 || config.Sources[0] != "story/" {
		t.Fatalf("sources = %#v, want story/", config.Sources)
	}
}

func TestParseArgsSupportsCodexAgent(t *testing.T) {
	config, ok := parseArgs([]string{"--agent", "codex", "--workflow", "storyc", "--source", "story/"})
	if !ok {
		t.Fatal("parse failed")
	}
	if config.AgentName != "codex" {
		t.Fatalf("agent = %q, want codex", config.AgentName)
	}
	if config.Workflow != "storyc" {
		t.Fatalf("workflow = %q, want storyc", config.Workflow)
	}
}

func TestParseArgsSupportsModel(t *testing.T) {
	config, ok := parseArgs([]string{"--model", "gpt-5.4", "--workflow", "storyc", "--source", "story/"})
	if !ok {
		t.Fatal("parse failed")
	}
	if config.Model != "gpt-5.4" {
		t.Fatalf("model = %q, want gpt-5.4", config.Model)
	}
	if config.Workflow != "storyc" {
		t.Fatalf("workflow = %q, want storyc", config.Workflow)
	}
}

func TestParseArgsSupportsAsk(t *testing.T) {
	config, ok := parseArgs([]string{"-ask", "--workflow", "storyc", "--source", "story/"})
	if !ok {
		t.Fatal("parse failed")
	}
	if !config.Ask {
		t.Fatal("ask = false, want true")
	}
	if config.Workflow != "storyc" {
		t.Fatalf("workflow = %q, want storyc", config.Workflow)
	}
}

func TestParseArgsSupportsMultipleSources(t *testing.T) {
	config, ok := parseArgs([]string{"--workflow", "storyc", "--source", "story/a.md", "story/b.md"})
	if !ok {
		t.Fatal("parse failed")
	}
	if len(config.Sources) != 2 || config.Sources[0] != "story/a.md" || config.Sources[1] != "story/b.md" {
		t.Fatalf("sources = %#v", config.Sources)
	}
}

func TestParseArgsSupportsStartStage(t *testing.T) {
	config, ok := parseArgs([]string{"--workflow", "storyc", "--start-stage", "stage2"})
	if !ok {
		t.Fatal("parse failed")
	}
	if config.StartStage != "stage2" {
		t.Fatalf("start stage = %q, want stage2", config.StartStage)
	}
}

func TestParseArgsRejectsInvalidStartStage(t *testing.T) {
	_, ok := parseArgs([]string{"--workflow", "storyc", "--start-stage", "stage5"})
	if ok {
		t.Fatal("parse succeeded, want failure")
	}
}

func TestParseArgsSupportsWaterfallStage6(t *testing.T) {
	config, ok := parseArgs([]string{"--workflow", "waterfall", "--start-stage", "stage6"})
	if !ok {
		t.Fatal("parse failed")
	}
	if config.Workflow != "waterfall" {
		t.Fatalf("workflow = %q, want waterfall", config.Workflow)
	}
	if config.StartStage != "stage6" {
		t.Fatalf("start stage = %q, want stage6", config.StartStage)
	}
}

func TestParseArgsRejectsMissingModelValue(t *testing.T) {
	_, ok := parseArgs([]string{"--model"})
	if ok {
		t.Fatal("parse succeeded, want failure")
	}
}

func TestParseArgsRejectsMissingAgentValue(t *testing.T) {
	_, ok := parseArgs([]string{"--agent"})
	if ok {
		t.Fatal("parse succeeded, want failure")
	}
}

func TestParseArgsCustomLoopRequiresGoalAndValidation(t *testing.T) {
	config, ok := parseArgs([]string{"--model", "gpt-5.4", "-ask", "--goal", "写一个片段", "--validation", "检查是否有冲突"})
	if !ok {
		t.Fatal("parse failed")
	}
	if config.Goal != "写一个片段" || config.Validation != "检查是否有冲突" {
		t.Fatalf("config = %#v", config)
	}
	if config.Model != "gpt-5.4" {
		t.Fatalf("model = %q, want gpt-5.4", config.Model)
	}
	if !config.Ask {
		t.Fatal("ask = false, want true")
	}
}

func TestParseArgsRejectsCustomLoopWithStage(t *testing.T) {
	_, ok := parseArgs([]string{"--goal", "写一个片段", "--validation", "检查是否有冲突", "--workflow", "storyc"})
	if ok {
		t.Fatal("parse succeeded, want failure")
	}
}

func TestParseArgsRejectsCustomLoopWithStartStage(t *testing.T) {
	_, ok := parseArgs([]string{"--goal", "写一个片段", "--validation", "检查是否有冲突", "--start-stage", "stage2"})
	if ok {
		t.Fatal("parse succeeded, want failure")
	}
}

func TestParseArgsRejectsIncompleteCustomLoop(t *testing.T) {
	_, ok := parseArgs([]string{"--goal", "写一个片段"})
	if ok {
		t.Fatal("parse succeeded, want failure")
	}
}

func TestParseArgsRejectsStageCommand(t *testing.T) {
	_, ok := parseArgs([]string{"stage1", "story/"})
	if ok {
		t.Fatal("parse succeeded, want failure")
	}
}

func TestParseArgsRejectsWorkflowWithoutSource(t *testing.T) {
	_, ok := parseArgs([]string{"--workflow", "storyc"})
	if ok {
		t.Fatal("parse succeeded, want failure")
	}
}

func TestParseArgsRejectsStage1WithoutSource(t *testing.T) {
	_, ok := parseArgs([]string{"--workflow", "storyc", "--start-stage", "stage1"})
	if ok {
		t.Fatal("parse succeeded, want failure")
	}
}
