package stage2

import (
	"strings"
	"testing"

	"storyc/core/loop"
)

func TestBlueprintGoalIncludesStyleReference(t *testing.T) {
	prompt := BlueprintGoal{}.BuildPrompt(loop.GoalContext{})
	wants := []string{
		"蓝图文档参考",
		"不是 JSON",
		"BP_002_public_trial",
		"公开净化审判",
		"scope 描述大事件范围",
		"failureBranches",
		"stage3Guidance",
		"narrative_blueprint.md",
		"events/ 中的故事设定为主轴",
		".storyc/stage1/material_pack/story_material_pack.json",
		".storyc/stage1/material_pack/characters/",
		"events/ 目录可能为空",
		"不要根据蓝图标题猜测",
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
		"蓝图文档",
		"大事件范围",
		"成功、部分成功、失败走向",
		"Stage 1 稳定材料中找到证据",
	}
	for _, want := range wants {
		if !strings.Contains(prompt, want) {
			t.Fatalf("evaluation prompt missing %q:\n%s", want, prompt)
		}
	}
}
