package stage3

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"storyc/core/agent"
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

	blueprints, err := readBlueprints(workDir)
	if err != nil {
		return nil, err
	}
	graph, err := readBlueprintGraph(workDir)
	if err != nil {
		return nil, err
	}
	decisions, err := readStage2Decisions(workDir)
	if err != nil {
		return nil, err
	}

	eventOutput, err := runEventAgent(ctx, req, blueprints, graph, dirs["events_files"])
	if err != nil {
		return nil, err
	}
	review, err := runReviewAgent(ctx, req, blueprints, graph, eventOutput.Events, dirs["review"])
	if err != nil {
		return nil, err
	}
	graphView := buildGraphView(eventOutput.Events)
	if err := writeFinalOutputs(dirs, graphView, eventOutput, review, decisions); err != nil {
		return nil, err
	}

	return &Result{
		StageDir:              filepath.Join(workDir, ".storyc", "stage3"),
		GraphViewPath:         filepath.Join(dirs["graph"], "graph_view.json"),
		EventDraftsPath:       filepath.Join(dirs["events"], "event_drafts.json"),
		ValidationReportPath:  filepath.Join(dirs["review"], "validation_report.md"),
		BranchEvidencePath:    filepath.Join(dirs["review"], "branch_evidence_report.md"),
		OpenQuestionPath:      filepath.Join(dirs["questions"], "open_questions.json"),
		ConfirmedDecisionPath: filepath.Join(dirs["decisions"], "confirmed_decisions.json"),
	}, nil
}

func stageDirs(workDir string) map[string]string {
	config := DefaultConfig
	base := filepath.Join(workDir, ".storyc", "stage3")
	return map[string]string{
		"base":         base,
		"graph":        filepath.Join(base, config.GraphDir),
		"events":       filepath.Join(base, config.EventsDir),
		"events_files": filepath.Join(base, config.EventsDir, config.EventFilesDir),
		"review":       filepath.Join(base, config.ReviewDir),
		"questions":    filepath.Join(base, config.QuestionsDir),
		"decisions":    filepath.Join(base, config.DecisionsDir),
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

func readBlueprints(workDir string) ([]Blueprint, error) {
	path := filepath.Join(workDir, ".storyc", "stage2", "mainline_blueprint.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseBlueprintsYAML(string(data)), nil
}

func readBlueprintGraph(workDir string) (BlueprintGraph, error) {
	path := filepath.Join(workDir, ".storyc", "stage2", "blueprint_graph.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return BlueprintGraph{}, err
	}
	var graph BlueprintGraph
	return graph, json.Unmarshal(data, &graph)
}

func readStage2Decisions(workDir string) ([]Decision, error) {
	path := filepath.Join(workDir, ".storyc", "stage2", "decisions", "confirmed_decisions.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var decisions []Decision
	return decisions, json.Unmarshal(data, &decisions)
}

func runEventAgent(ctx context.Context, req Request, blueprints []Blueprint, graph BlueprintGraph, outputDir string) (*EventOutput, error) {
	result, err := req.Agent.Run(ctx, agent.TaskRequest{
		Prompt:    eventPrompt(blueprints, graph, outputDir),
		WorkDir:   req.WorkDir,
		Model:     req.Model,
		OutputDir: outputDir,
	})
	if err != nil {
		return nil, err
	}
	_ = result
	output, err := readEventOutputDir(outputDir)
	if err != nil {
		return nil, err
	}
	for _, event := range output.Events {
		if err := writeYAML(filepath.Join(outputDir, event.ID+".yaml"), event); err != nil {
			return nil, err
		}
	}
	return output, nil
}

func runReviewAgent(ctx context.Context, req Request, blueprints []Blueprint, graph BlueprintGraph, events []EventDraft, outputDir string) (*EventReview, error) {
	result, err := req.Agent.Run(ctx, agent.TaskRequest{
		Prompt:    reviewPrompt(blueprints, graph, events, outputDir),
		WorkDir:   req.WorkDir,
		Model:     req.Model,
		OutputDir: outputDir,
	})
	if err != nil {
		return nil, err
	}
	_ = result
	return readEventReviewDir(outputDir)
}

func readEventOutputDir(dir string) (*EventOutput, error) {
	var output EventOutput
	err := readJSONFiles(dir, func(data []byte) error {
		var part EventOutput
		if err := json.Unmarshal(data, &part); err != nil {
			return err
		}
		output.Events = append(output.Events, part.Events...)
		output.Questions = append(output.Questions, part.Questions...)
		return nil
	})
	return &output, err
}

func readEventReviewDir(dir string) (*EventReview, error) {
	var review EventReview
	err := readJSONFiles(dir, func(data []byte) error {
		var part EventReview
		if err := json.Unmarshal(data, &part); err != nil {
			return err
		}
		review.Findings = append(review.Findings, part.Findings...)
		review.Questions = append(review.Questions, part.Questions...)
		return nil
	})
	return &review, err
}

func buildGraphView(events []EventDraft) GraphView {
	var view GraphView
	entryByBlueprint := map[string]string{}
	for _, event := range events {
		if event.Type == "entry" {
			entryByBlueprint[event.BlueprintID] = event.ID
		}
	}
	for _, event := range events {
		view.Nodes = append(view.Nodes, GraphNode{
			ID:          event.ID,
			BlueprintID: event.BlueprintID,
			Title:       event.Title,
			Type:        event.Type,
			Optional:    event.Optional,
			Status:      event.Status,
		})
		for _, exit := range event.Exits {
			if exit.To == "" {
				continue
			}
			to := exit.To
			if entryID, ok := entryByBlueprint[exit.To]; ok {
				to = entryID
			}
			view.Edges = append(view.Edges, GraphEdge{
				From:    event.ID,
				To:      to,
				Meaning: exit.Meaning,
			})
		}
	}
	return view
}
