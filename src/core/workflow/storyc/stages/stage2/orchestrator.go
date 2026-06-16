package stage2

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"storyc/core/loop"
)

var errMissingAgent = errors.New("stage2 agent is required")

// Run 执行 Stage 2，基于 Stage 1 SMP 生成 Narrative Blueprint。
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

	pack, err := readMaterialPack(workDir)
	if err != nil {
		return nil, err
	}
	decisions, err := readStage1Decisions(workDir)
	if err != nil {
		return nil, err
	}
	pack.ConfirmedDecisions = decisions

	engine := loop.Engine{Agent: req.Agent, Model: req.Model, MaxIteration: req.MaxIteration, UserInput: req.UserInput, AskUser: req.Ask}
	_, err = engine.Run(ctx, loop.RunRequest{
		Goal:       BlueprintGoal{Goal: req.Goal, Pack: pack},
		Evaluation: BlueprintEvaluation{},
		WorkflowID: WorkflowID,
		Context: loop.GoalContext{
			ProjectDir: workDir,
			WorkDir:    workDir,
			OutputDir:  dirs["blueprints"],
			Artifact: loop.ArtifactSpec{
				Path:   filepath.Join(dirs["blueprints"], "blueprint_output.json"),
				Format: "json",
				Name:   "Narrative Blueprint",
			},
		},
	})
	if err != nil {
		return nil, err
	}

	blueprintOutput, err := readBlueprintOutputDir(dirs["blueprints"])
	if err != nil {
		return nil, err
	}
	graph := buildGraph(blueprintOutput.Blueprints)
	review := &BlueprintReview{}

	for _, blueprint := range blueprintOutput.Blueprints {
		if err := writeYAML(filepath.Join(dirs["blueprints"], safeBlueprintFileName(blueprint)+".yaml"), blueprint); err != nil {
			return nil, err
		}
	}
	if err := writeFinalOutputs(dirs, pack, blueprintOutput, graph, review); err != nil {
		return nil, err
	}

	return &Result{
		StageDir:                filepath.Join(workDir, ".storyc", "stage2"),
		MainlineBlueprintPath:   filepath.Join(dirs["base"], "mainline_blueprint.yaml"),
		BlueprintGraphPath:      filepath.Join(dirs["base"], "blueprint_graph.json"),
		EvidenceReportPath:      filepath.Join(dirs["base"], "evidence_report.md"),
		ReasoningValidationPath: filepath.Join(dirs["base"], "reasoning_validation_report.md"),
		OpenQuestionPath:        filepath.Join(dirs["questions"], "open_questions.json"),
		ConfirmedDecisionPath:   filepath.Join(dirs["decisions"], "confirmed_decisions.json"),
	}, nil
}

func stageDirs(workDir string) map[string]string {
	base := filepath.Join(workDir, ".storyc", "stage2")
	return map[string]string{
		"base":       base,
		"blueprints": filepath.Join(base, "blueprints"),
		"questions":  filepath.Join(base, "questions"),
		"decisions":  filepath.Join(base, "decisions"),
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

func readMaterialPack(workDir string) (StoryMaterialPack, error) {
	path := filepath.Join(workDir, ".storyc", "stage1", "material_pack", "story_material_pack.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return StoryMaterialPack{}, err
	}
	var pack StoryMaterialPack
	return pack, json.Unmarshal(data, &pack)
}

func readStage1Decisions(workDir string) ([]Decision, error) {
	path := filepath.Join(workDir, ".storyc", "stage1", "decisions", "confirmed_decisions.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var decisions []Decision
	return decisions, json.Unmarshal(data, &decisions)
}

func readBlueprintOutputDir(dir string) (*BlueprintOutput, error) {
	var output BlueprintOutput
	err := readJSONFiles(dir, func(data []byte) error {
		var part BlueprintOutput
		if err := json.Unmarshal(data, &part); err != nil {
			return err
		}
		output.Blueprints = append(output.Blueprints, part.Blueprints...)
		output.Questions = append(output.Questions, part.Questions...)
		return nil
	})
	return &output, err
}

func buildGraph(blueprints []Blueprint) BlueprintGraph {
	graph := BlueprintGraph{}
	for _, blueprint := range blueprints {
		graph.Nodes = append(graph.Nodes, BlueprintGraphNode{
			ID:     blueprint.ID,
			Title:  blueprint.Title,
			Status: blueprint.Status,
		})
		for _, exit := range blueprint.Exits {
			if exit.To == "" {
				continue
			}
			graph.Edges = append(graph.Edges, BlueprintGraphEdge{
				From:      blueprint.ID,
				To:        exit.To,
				ExitID:    exit.ID,
				Meaning:   exit.Meaning,
				Condition: exit.Condition,
			})
		}
	}
	return graph
}

func safeBlueprintFileName(blueprint Blueprint) string {
	title := strings.ToLower(blueprint.ID)
	title = strings.TrimPrefix(title, "bp_")
	title = strings.ReplaceAll(title, " ", "_")
	return title
}

func nowRFC3339() string {
	return time.Now().Format(time.RFC3339)
}
