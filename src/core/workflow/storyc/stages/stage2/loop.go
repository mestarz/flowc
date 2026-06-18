package stage2

import "flowc/core/loop"

const WorkflowID = "stage2_story_structure"

func IsDone(action loop.LoopAction) bool {
	return action == loop.LoopActionDone
}
