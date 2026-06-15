package main

import "testing"

func TestParseArgsDefaultsToCodexAgent(t *testing.T) {
	config, ok := parseArgs([]string{"stage1", "story/"})
	if !ok {
		t.Fatal("parse failed")
	}
	if config.AgentName != "codex" {
		t.Fatalf("agent = %q, want codex", config.AgentName)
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

func TestParseArgsRejectsMissingAgentValue(t *testing.T) {
	_, ok := parseArgs([]string{"--agent"})
	if ok {
		t.Fatal("parse succeeded, want failure")
	}
}
