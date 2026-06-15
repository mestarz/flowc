package stage2

import "storyc/core/loop"

const WorkflowID = "stage2_blueprint"

func IsDone(action loop.LoopAction) bool {
	return action == loop.LoopActionDone
}
