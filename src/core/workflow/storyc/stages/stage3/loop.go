package stage3

import "storyc/core/loop"

const WorkflowID = "stage3_event_graph"

func IsDone(action loop.LoopAction) bool {
	return action == loop.LoopActionDone
}
