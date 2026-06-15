package codex

import (
	"context"
	"reflect"
	"testing"

	"storyc/core/agent"
)

func TestArgsForNewTask(t *testing.T) {
	client := NewClient()
	args := client.args(agent.TaskRequest{
		WorkDir: "/repo",
		Model:   "gpt-5.4",
		Options: map[string]string{
			"sandbox":         "workspace-write",
			"approval_policy": "never",
			"config.b.value":  `"second"`,
			"config.a.value":  `"first"`,
		},
		Attachments: []agent.Attachment{{Path: "screen.png", Type: "image"}},
	}, "/tmp/last.txt")

	want := []string{
		"exec",
		"--cd", "/repo",
		"--skip-git-repo-check",
		"--model", "gpt-5.4",
		"--sandbox", "workspace-write",
		"--ask-for-approval", "never",
		"--config", `a.value="first"`,
		"--config", `b.value="second"`,
		"--image", "screen.png",
		"--json",
		"--output-last-message", "/tmp/last.txt",
		"-",
	}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("args = %#v, want %#v", args, want)
	}
}

func TestArgsForResumeTask(t *testing.T) {
	client := NewClient()
	args := client.args(agent.TaskRequest{
		SessionID: "session-1",
		WorkDir:   "/repo",
		Model:     "gpt-5.4",
		Options: map[string]string{
			"sandbox":         "workspace-write",
			"approval_policy": "never",
		},
	}, "/tmp/last.txt")

	want := []string{
		"exec",
		"resume",
		"--model", "gpt-5.4",
		"--json",
		"--output-last-message", "/tmp/last.txt",
		"session-1",
		"-",
	}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("args = %#v, want %#v", args, want)
	}
}

func TestFirstSessionID(t *testing.T) {
	stdout := "{\"type\":\"start\"}\n{\"session_id\":\"abc-123\"}\n"

	got := firstSessionID(stdout)
	if got != "abc-123" {
		t.Fatalf("session id = %q, want %q", got, "abc-123")
	}
}

func TestStatusWriterTracksSessionAndToolCall(t *testing.T) {
	client := NewClient()
	copyClient := client
	writer := newStatusWriter(copyClient.statusStore(), "")

	_, err := writer.Write([]byte("{\"type\":\"session.created\",\"session_id\":\"session-1\"}\n"))
	if err != nil {
		t.Fatal(err)
	}
	status, err := client.Status(context.Background(), agent.StatusRequest{SessionID: "session-1"})
	if err != nil {
		t.Fatal(err)
	}
	if status.State != agent.AgentStateThinking {
		t.Fatalf("state = %q, want %q", status.State, agent.AgentStateThinking)
	}

	_, err = writer.Write([]byte("{\"type\":\"tool_call\",\"session_id\":\"session-1\",\"tool_name\":\"shell\"}\n"))
	if err != nil {
		t.Fatal(err)
	}
	status, err = client.Status(context.Background(), agent.StatusRequest{SessionID: "session-1"})
	if err != nil {
		t.Fatal(err)
	}
	if status.State != agent.AgentStateToolCalling || status.ToolName != "shell" {
		t.Fatalf("status = %#v, want tool_calling shell", status)
	}
}

func TestStatusWriterParsesChunkedReasoningLine(t *testing.T) {
	client := NewClient()
	writer := newStatusWriter(client.statusStore(), "")

	_, err := writer.Write([]byte("{\"session_id\":\"session-1\",\"type\":\"reason"))
	if err != nil {
		t.Fatal(err)
	}
	status, err := client.Status(context.Background(), agent.StatusRequest{SessionID: "session-1"})
	if err != nil {
		t.Fatal(err)
	}
	if status.State != agent.AgentStateIdle {
		t.Fatalf("state before line end = %q, want %q", status.State, agent.AgentStateIdle)
	}

	_, err = writer.Write([]byte("ing\"}\n"))
	if err != nil {
		t.Fatal(err)
	}
	status, err = client.Status(context.Background(), agent.StatusRequest{SessionID: "session-1"})
	if err != nil {
		t.Fatal(err)
	}
	if status.State != agent.AgentStateThinking {
		t.Fatalf("state = %q, want %q", status.State, agent.AgentStateThinking)
	}
}

func TestStatusWriterFlushesFinalLineWithoutNewline(t *testing.T) {
	client := NewClient()
	writer := newStatusWriter(client.statusStore(), "")

	_, err := writer.Write([]byte("{\"session_id\":\"session-1\",\"type\":\"assistant_message\"}"))
	if err != nil {
		t.Fatal(err)
	}
	status, err := client.Status(context.Background(), agent.StatusRequest{SessionID: "session-1"})
	if err != nil {
		t.Fatal(err)
	}
	if status.State != agent.AgentStateIdle {
		t.Fatalf("state before flush = %q, want %q", status.State, agent.AgentStateIdle)
	}

	writer.flush()
	status, err = client.Status(context.Background(), agent.StatusRequest{SessionID: "session-1"})
	if err != nil {
		t.Fatal(err)
	}
	if status.State != agent.AgentStateReplying {
		t.Fatalf("state = %q, want %q", status.State, agent.AgentStateReplying)
	}
}

func TestEventStatusMapsAssistantAndDone(t *testing.T) {
	state, _, _ := eventStatus(map[string]any{
		"type": "assistant_message",
	})
	if state != agent.AgentStateReplying {
		t.Fatalf("assistant state = %q, want %q", state, agent.AgentStateReplying)
	}

	state, _, _ = eventStatus(map[string]any{
		"type": "turn.completed",
	})
	if state != agent.AgentStateDone {
		t.Fatalf("done state = %q, want %q", state, agent.AgentStateDone)
	}
}
