package stage2

import (
	"strings"
	"testing"

	"storyc/core/loop"
)

func TestBlueprintGoalIncludesStyleReference(t *testing.T) {
	prompt := BlueprintGoal{}.BuildPrompt(loop.GoalContext{})
	wants := []string{
		"蓝图风格参考",
		"不是 Go 结构定义",
		"BP_002_public_trial",
		"公开净化审判",
		"参考中的 entry.purpose 在 JSON 输出中写入顶层 purpose 字段",
		"exits 至少包含一个可继续推进主线的出口",
		".storyc/stage1/material_pack/story_material_pack.json",
		".storyc/stage1/material_pack/characters/",
		"不要读取 Stage 1 的审计或过程产物",
	}
	for _, want := range wants {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q:\n%s", want, prompt)
		}
	}
}

func TestBlueprintEvaluationChecksBlueprintFormat(t *testing.T) {
	prompt := BlueprintEvaluation{}.BuildPrompt(loop.EvaluationContext{})
	wants := []string{
		"蓝图参考",
		"id/title/type/entry/purpose/coreConflict/mustReveal/mustNotReveal/inputs/exits",
		"entry.from、inputs.requiredFacts、exits.id/to/meaning",
	}
	for _, want := range wants {
		if !strings.Contains(prompt, want) {
			t.Fatalf("evaluation prompt missing %q:\n%s", want, prompt)
		}
	}
}
