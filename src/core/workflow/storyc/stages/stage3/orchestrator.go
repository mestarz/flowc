package stage3

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"flowc/core/loop"
)

var errMissingAgent = errors.New("stage3 agent is required")

// Run 执行 Stage 3，基于 Stage 1 SMP 和 Stage 2 结构规划生成 Narrative Blueprint。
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
	artifactPath := filepath.Join(dirs["blueprints"], "narrative_blueprint.md")
	_, err := engine.Run(ctx, loop.RunRequest{
		Goal:       BlueprintGoal{Goal: req.Goal},
		Evaluation: BlueprintEvaluation{},
		WorkflowID: WorkflowID,
		Context: loop.GoalContext{
			ProjectDir: workDir,
			WorkDir:    workDir,
			RuntimeDir: ".storyc",
			OutputDir:  dirs["blueprints"],
			RunID:      req.RunID,
			Artifact: loop.ArtifactSpec{
				Path:   artifactPath,
				Format: "markdown",
				Name:   "Narrative Blueprint",
			},
		},
	})
	if err != nil {
		return nil, err
	}
	if _, err := os.ReadFile(artifactPath); err != nil {
		return nil, err
	}

	return &Result{
		StageDir:               filepath.Join(workDir, ".storyc", "stage3"),
		NarrativeBlueprintPath: artifactPath,
	}, nil
}

func stageDirs(workDir string) map[string]string {
	base := filepath.Join(workDir, ".storyc", "stage3")
	return map[string]string{
		"base":       base,
		"blueprints": filepath.Join(base, "blueprints"),
		"events":     filepath.Join(base, "blueprints", "events"),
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
