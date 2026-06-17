package stage3

import (
	"strings"
	"testing"

	"storyc/core/loop"
)

func TestEventGraphGoalReadsStage2EventDocuments(t *testing.T) {
	prompt := EventGraphGoal{}.BuildPrompt(loop.GoalContext{})
	wants := []string{
		".storyc/stage2/blueprints/narrative_blueprint.md",
		".storyc/stage2/blueprints/events/",
		"不是唯一蓝图正文来源",
		"自闭环事件组",
		"eventGroups",
		"greatSuccess、success、failure、greatFailure",
		"effectText",
		"content",
		"200 到 300 字",
		"triggerConditions",
		"cardEffects",
		"required=true",
		"candidateParticipants",
	}
	for _, want := range wants {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q:\n%s", want, prompt)
		}
	}
}
