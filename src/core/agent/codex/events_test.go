package codex

import (
	"bytes"
	"strings"
	"testing"
)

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
		"分析: 正在分析目录",
		"调用: /usr/bin/bash -lc pwd",
		"调用完成: exit=0 输出: /tmp",
		"处理: 正在总结当前目录",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("output does not contain %q\n%s", want, text)
		}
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
