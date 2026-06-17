package stage1

import (
	"strings"
	"testing"

	"storyc/core/loop"
)

func TestMaterialPackPromptIncludesStrictSchema(t *testing.T) {
	prompt := MaterialPackGoal{}.BuildPrompt(loop.GoalContext{})

	for _, want := range []string{
		"documents",
		"characters|world|events",
		"content 必须是完整 Markdown 文本",
		"不要输出 characters、world、events、facts",
		"project 必须是字符串",
		"Evidence 必须是对象",
		"具体故事",
		"即使这些内容写在人物或世界背景里",
		"事件经过、参与者、背景、结果影响",
		"events/event_timeline.md",
		"必然先后关系、可并行/可错开",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q:\n%s", want, prompt)
		}
	}
}

func TestMaterialPackEvaluationRejectsLooseSchema(t *testing.T) {
	prompt := MaterialPackEvaluation{}.BuildPrompt(loop.EvaluationContext{})

	for _, want := range []string{
		"严格符合 StoryMaterialPack JSON 结构",
		"禁止把 project 写成对象",
		"禁止把 evidence 写成",
		"禁止用 facts、characters、world、events",
		"是否已提取为 events 文档",
		"events/event_timeline.md",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("evaluation prompt missing %q:\n%s", want, prompt)
		}
	}
}
