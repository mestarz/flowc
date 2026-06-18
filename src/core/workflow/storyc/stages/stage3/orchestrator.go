package stage3

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"flowc/core/loop"
)

var errMissingAgent = errors.New("stage3 agent is required")

// Run 执行 Stage 3，基于 Stage 2 蓝图生成事件草稿和可浏览剧情图。
func Run(ctx context.Context, req Request) (*Result, error) {
	if req.Agent == nil {
		return nil, errMissingAgent
	}
	workDir := req.WorkDir
	if workDir == "" {
		current, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		workDir = current
	}
	req.WorkDir = workDir

	dirs := stageDirs(workDir)
	if err := createDirs(dirs); err != nil {
		return nil, err
	}

	engine := loop.Engine{Agent: req.Agent, Model: req.Model, MaxIteration: req.MaxIteration, UserInput: req.UserInput, AskUser: req.Ask}
	_, err := engine.Run(ctx, loop.RunRequest{
		Goal:       EventGraphGoal{},
		Evaluation: EventGraphEvaluation{},
		WorkflowID: WorkflowID,
		Context: loop.GoalContext{
			ProjectDir: workDir,
			WorkDir:    workDir,
			RuntimeDir: ".storyc",
			OutputDir:  dirs["events_files"],
			RunID:      req.RunID,
			Artifact: loop.ArtifactSpec{
				Path:   filepath.Join(dirs["events_files"], "event_output.json"),
				Format: "json",
				Name:   "Event Drafts",
			},
		},
	})
	if err != nil {
		return nil, err
	}

	eventOutput, err := readEventOutputDir(dirs["events_files"])
	if err != nil {
		return nil, err
	}
	for _, group := range eventOutput.EventGroups {
		for _, node := range group.Nodes {
			if err := writeYAML(filepath.Join(dirs["events_files"], node.ID+".yaml"), node); err != nil {
				return nil, err
			}
		}
	}
	review := &EventReview{}
	graphView := buildGraphView(eventOutput.EventGroups)
	if err := writeFinalOutputs(dirs, graphView, eventOutput, review, nil); err != nil {
		return nil, err
	}

	eventGroupsPath := filepath.Join(dirs["events"], "event_groups.json")
	return &Result{
		StageDir:              filepath.Join(workDir, ".storyc", "stage3"),
		GraphViewPath:         filepath.Join(dirs["graph"], "graph_view.json"),
		EventGroupsPath:       eventGroupsPath,
		EventDraftsPath:       eventGroupsPath,
		ValidationReportPath:  filepath.Join(dirs["review"], "validation_report.md"),
		BranchEvidencePath:    filepath.Join(dirs["review"], "branch_evidence_report.md"),
		OpenQuestionPath:      filepath.Join(dirs["questions"], "open_questions.json"),
		ConfirmedDecisionPath: filepath.Join(dirs["decisions"], "confirmed_decisions.json"),
	}, nil
}

func stageDirs(workDir string) map[string]string {
	base := filepath.Join(workDir, ".storyc", "stage3")
	return map[string]string{
		"base":         base,
		"graph":        filepath.Join(base, "graph"),
		"events":       filepath.Join(base, "events"),
		"events_files": filepath.Join(base, "events", "events"),
		"review":       filepath.Join(base, "review"),
		"questions":    filepath.Join(base, "questions"),
		"decisions":    filepath.Join(base, "decisions"),
	}
}

func createDirs(dirs map[string]string) error {
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func readEventOutputDir(dir string) (*EventOutput, error) {
	var output EventOutput
	err := readJSONFiles(dir, func(data []byte) error {
		var part EventOutput
		if err := json.Unmarshal(data, &part); err != nil {
			return err
		}
		output.EventGroups = append(output.EventGroups, part.EventGroups...)
		output.Questions = append(output.Questions, part.Questions...)
		return nil
	})
	return &output, err
}

func buildGraphView(groups []EventGroup) GraphView {
	var view GraphView
	for _, group := range groups {
		for _, node := range group.Nodes {
			view.Nodes = append(view.Nodes, GraphNode{
				ID:                node.ID,
				GroupID:           group.ID,
				BlueprintID:       group.BlueprintID,
				Title:             node.Title,
				Type:              node.Type,
				Optional:          node.Optional,
				Status:            node.Status,
				TriggerConditions: mergeCardConditions(group.TriggerConditions, node.TriggerConditions),
			})
			appendOutcomeEdge(&view, node.ID, "greatSuccess", node.Outcomes.GreatSuccess)
			appendOutcomeEdge(&view, node.ID, "success", node.Outcomes.Success)
			appendOutcomeEdge(&view, node.ID, "failure", node.Outcomes.Failure)
			appendOutcomeEdge(&view, node.ID, "greatFailure", node.Outcomes.GreatFailure)
		}
	}
	return view
}

func appendOutcomeEdge(view *GraphView, from string, outcomeName string, outcome EventOutcome) {
	if !outcome.Enabled || outcome.NextNodeID == "" {
		return
	}
	view.Edges = append(view.Edges, GraphEdge{
		From:        from,
		To:          outcome.NextNodeID,
		Outcome:     outcomeName,
		Meaning:     outcome.BranchMeaning,
		EffectText:  outcome.EffectText,
		CardEffects: outcome.CardEffects,
	})
}

func mergeCardConditions(groupConditions []CardCondition, nodeConditions []CardCondition) []CardCondition {
	conditions := append([]CardCondition{}, groupConditions...)
	return append(conditions, nodeConditions...)
}
