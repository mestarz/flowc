package stage3

import (
	"strings"
	"testing"

	"flowc/core/loop"
)

func TestBlueprintGoalIncludesStyleReference(t *testing.T) {
	prompt := BlueprintGoal{}.BuildPrompt(loop.GoalContext{})
	wants := []string{
		"蓝图文档参考",
		"不是 JSON",
		"每个蓝图事件的独立 Markdown 文档",
		"events/BP_002_public_trial.md",
		"narrative_blueprint.md 总览要求",
		"不要把所有蓝图事件正文合并写在 narrative_blueprint.md 中",
		"BP_002_public_trial",
		"公开净化审判",
		"scope 描述大事件范围",
		"floating_event",
		"发生在什么事件之后",
		"单入单出或单入多出的自闭环事件组",
		"failureBranches",
		"structureRole",
		"stage4Guidance",
		"narrative_blueprint.md",
		".storyc/stage2/structure/story_structure_plan.md",
		"events/ 中的故事设定为主轴",
		"events/event_timeline.md",
		"可并行/可错开",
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
		"蓝图 Markdown 文档集合",
		"每个蓝图事件是否都有独立 Markdown 文档",
		"事件关联",
		"event_timeline.md",
		"循环依赖",
		"单个事件文档是否完备",
		"文档语言是否符合逻辑",
		"大事件范围",
		"成功/部分成功/失败走向",
		"structureRole",
		"单入单出或单入多出的自闭环事件组",
		"Story Structure Plan",
		"Stage 1 稳定材料中找到证据",
	}
	for _, want := range wants {
		if !strings.Contains(prompt, want) {
			t.Fatalf("evaluation prompt missing %q:\n%s", want, prompt)
		}
	}
}
