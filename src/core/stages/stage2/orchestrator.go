package stage2

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"storyc/core/agent"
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

	blueprintOutput, err := runBlueprintAgent(ctx, req, pack, dirs["blueprints"])
	if err != nil {
		return nil, err
	}
	graph := buildGraph(blueprintOutput.Blueprints)
	review, err := runReviewAgent(ctx, req, pack, blueprintOutput.Blueprints, graph, dirs["base"])
	if err != nil {
		return nil, err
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
	config := DefaultConfig
	base := filepath.Join(workDir, ".storyc", "stage2")
	return map[string]string{
		"base":       base,
		"blueprints": filepath.Join(base, config.BlueprintsDir),
		"questions":  filepath.Join(base, config.QuestionsDir),
		"decisions":  filepath.Join(base, config.DecisionsDir),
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
	path := filepath.Join(workDir, ".storyc", "stage1", "material_pack", "story_material_pack.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return StoryMaterialPack{}, err
	}
	return parseMaterialPackYAML(string(data)), nil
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

func runBlueprintAgent(ctx context.Context, req Request, pack StoryMaterialPack, outputDir string) (*BlueprintOutput, error) {
	result, err := req.Agent.Run(ctx, agent.TaskRequest{
		Prompt:    blueprintPrompt(req.Goal, pack, outputDir),
		WorkDir:   req.WorkDir,
		Model:     req.Model,
		OutputDir: outputDir,
	})
	if err != nil {
		return nil, err
	}
	_ = result
	output, err := readBlueprintOutputDir(outputDir)
	if err != nil {
		return nil, err
	}
	for _, blueprint := range output.Blueprints {
		if err := writeYAML(filepath.Join(outputDir, safeBlueprintFileName(blueprint)+".yaml"), blueprint); err != nil {
			return nil, err
		}
	}
	return output, nil
}

func runReviewAgent(ctx context.Context, req Request, pack StoryMaterialPack, blueprints []Blueprint, graph BlueprintGraph, outputDir string) (*BlueprintReview, error) {
	agentOutputDir := filepath.Join(outputDir, "review_agent")
	if err := os.MkdirAll(agentOutputDir, 0o755); err != nil {
		return nil, err
	}
	result, err := req.Agent.Run(ctx, agent.TaskRequest{
		Prompt:    reviewPrompt(pack, blueprints, graph, agentOutputDir),
		WorkDir:   req.WorkDir,
		Model:     req.Model,
		OutputDir: agentOutputDir,
	})
	if err != nil {
		return nil, err
	}
	_ = result
	return readBlueprintReviewDir(agentOutputDir)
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

func readBlueprintReviewDir(dir string) (*BlueprintReview, error) {
	var review BlueprintReview
	err := readJSONFiles(dir, func(data []byte) error {
		var part BlueprintReview
		if err := json.Unmarshal(data, &part); err != nil {
			return err
		}
		review.Findings = append(review.Findings, part.Findings...)
		review.Questions = append(review.Questions, part.Questions...)
		return nil
	})
	return &review, err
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
