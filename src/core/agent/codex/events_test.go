package codex

import (
	"bytes"
	"strings"
	"testing"
)

type eventSink struct {
	session string
	label   string
	text    string
}

func (s *eventSink) WriteCodexEvent(sessionID string, label string, text string) error {
	s.session = sessionID
	s.label = label
	s.text = text
	return nil
}

func (s *eventSink) Write(p []byte) (int, error) {
	return len(p), nil
}

func TestEventWriterPrintsReadableProgress(t *testing.T) {
	var output bytes.Buffer
	writer := newEventWriter(&output)

	_, err := writer.Write([]byte("{\"type\":\"reasoning\",\"summary\":\"正在分析目录\"}\n"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = writer.Write([]byte("{\"type\":\"item.started\",\"item\":{\"type\":\"command_execution\",\"command\":\"/usr/bin/bash -lc pwd\",\"status\":\"in_progress\"}}\n"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = writer.Write([]byte("{\"type\":\"item.completed\",\"item\":{\"type\":\"command_execution\",\"command\":\"/usr/bin/bash -lc pwd\",\"aggregated_output\":\"/tmp\\n\",\"exit_code\":0,\"status\":\"completed\"}}\n"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = writer.Write([]byte("{\"type\":\"item.completed\",\"item\":{\"type\":\"agent_message\",\"text\":\"<summary>正在总结当前目录</summary>\\n总结完成\"}}\n"))
	if err != nil {
		t.Fatal(err)
	}

	text := output.String()
	for _, want := range []string{
		"[PROC]",
		"正在分析目录",
		"[TOOL]",
		"/usr/bin/bash -lc pwd",
		"[DONE]",
		"tool exit=0",
		"正在总结当前目录",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("output does not contain %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "/tmp") {
		t.Fatalf("output should not contain tool result:\n%s", text)
	}
}

func TestWithProgressSummaryInstruction(t *testing.T) {
	prompt := withProgressSummaryInstruction("原始任务")
	for _, want := range []string{"<summary>当前正在做什么</summary>", "原始任务"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt does not contain %q\n%s", want, prompt)
		}
	}
}

func TestEventWriterWrapsLongToolLine(t *testing.T) {
	var output bytes.Buffer
	writer := newEventWriter(&output)
	longCommand := "/usr/bin/bash -lc find /tmp/storyc_tmp/story -maxdepth 5 -type f -name '*.md' -print | sort | head -100"

	_, err := writer.Write([]byte(`{"type":"item.started","item":{"type":"command_execution","command":` + jsonString(longCommand) + `,"status":"in_progress"}}` + "\n"))
	if err != nil {
		t.Fatal(err)
	}

	text := output.String()
	if !strings.Contains(text, "[TOOL]") || !strings.Contains(text, "\n        /usr/bin/bash") {
		t.Fatalf("tool line was not wrapped with detail indent:\n%s", text)
	}
}

func TestEventWriterSendsSessionToStructuredSink(t *testing.T) {
	sink := &eventSink{}
	writer := newEventWriter(sink)

	_, err := writer.Write([]byte("{\"type\":\"session.created\",\"session_id\":\"session-1\"}\n"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = writer.Write([]byte("{\"type\":\"reasoning\",\"summary\":\"正在分析目录\"}\n"))
	if err != nil {
		t.Fatal(err)
	}

	if sink.session != "session-1" {
		t.Fatalf("session = %q, want session-1", sink.session)
	}
	if sink.label != "PROC" || sink.text != "正在分析目录" {
		t.Fatalf("event = %q %q, want PROC 正在分析目录", sink.label, sink.text)
	}
}

func jsonString(text string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return `"` + replacer.Replace(text) + `"`
}
