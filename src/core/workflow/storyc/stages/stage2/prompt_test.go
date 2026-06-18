package stage2

import (
	"strings"
	"testing"

	"flowc/core/loop"
)

func TestStoryStructureGoalPromptContainsStructureRules(t *testing.T) {
	prompt := StoryStructureGoal{}.BuildPrompt(loop.GoalContext{
		OutputDir: ".storyc/stage2/structure",
		Artifact:  loop.ArtifactSpec{Path: ".storyc/stage2/structure/story_structure_plan.md"},
	})

	for _, want := range []string{
		"故事结构规划 Agent",
		"story_structure_plan.md",
		"1 个主结构",
		"1 到 2 个辅助结构镜头",
		"结构缺口",
		"给蓝图阶段的约束",
		"不生成 Narrative Blueprint 事件文档",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q\n%s", want, prompt)
		}
	}
}
