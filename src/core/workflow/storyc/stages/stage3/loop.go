package stage3

import "flowc/core/loop"

const WorkflowID = "stage3_blueprint"

func IsDone(action loop.LoopAction) bool {
	return action == loop.LoopActionDone
}
