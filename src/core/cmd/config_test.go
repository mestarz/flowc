package cmd

import "testing"

func TestParseArgsDefaultsToCodexAgent(t *testing.T) {
	config, ok := parseArgs([]string{"stage1", "story/"})
	if !ok {
		t.Fatal("parse failed")
	}
	if config.AgentName != "codex" {
		t.Fatalf("agent = %q, want codex", config.AgentName)
	}
	if config.Model != defaultModel {
		t.Fatalf("model = %q, want %q", config.Model, defaultModel)
	}
	if config.Command != "stage1" {
		t.Fatalf("command = %q, want stage1", config.Command)
	}
	if len(config.Args) != 1 || config.Args[0] != "story/" {
		t.Fatalf("args = %#v, want story/", config.Args)
	}
}

func TestParseArgsSupportsCodexAgent(t *testing.T) {
	config, ok := parseArgs([]string{"--agent", "codex", "stage1", "story/"})
	if !ok {
		t.Fatal("parse failed")
	}
	if config.AgentName != "codex" {
		t.Fatalf("agent = %q, want codex", config.AgentName)
	}
	if config.Command != "stage1" {
		t.Fatalf("command = %q, want stage1", config.Command)
	}
}

func TestParseArgsSupportsModel(t *testing.T) {
	config, ok := parseArgs([]string{"--model", "gpt-5.4", "stage1", "story/"})
	if !ok {
		t.Fatal("parse failed")
	}
	if config.Model != "gpt-5.4" {
		t.Fatalf("model = %q, want gpt-5.4", config.Model)
	}
	if config.Command != "stage1" {
		t.Fatalf("command = %q, want stage1", config.Command)
	}
}

func TestParseArgsSupportsAsk(t *testing.T) {
	config, ok := parseArgs([]string{"-ask", "stage1", "story/"})
	if !ok {
		t.Fatal("parse failed")
	}
	if !config.Ask {
		t.Fatal("ask = false, want true")
	}
	if config.Command != "stage1" {
		t.Fatalf("command = %q, want stage1", config.Command)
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
	_, ok := parseArgs([]string{"--goal", "写一个片段", "--validation", "检查是否有冲突", "stage1"})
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
