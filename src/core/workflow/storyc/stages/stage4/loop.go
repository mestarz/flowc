package stage4

import "flowc/core/loop"

const WorkflowID = "stage4_event_graph"

func IsDone(action loop.LoopAction) bool {
	return action == loop.LoopActionDone
}
