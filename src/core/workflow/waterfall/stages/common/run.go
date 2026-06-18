package common

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"storyc/core/loop"
)

var errMissingAgent = errors.New("waterfall stage agent is required")

// Run 执行一个瀑布编码阶段。
func Run(ctx context.Context, definition Definition, req Request) (*Result, error) {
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

	stageDir := filepath.Join(workDir, ".waterfall", definition.StageID)
	outputDir := filepath.Join(stageDir, definition.OutputSubdir)
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return nil, err
	}

	artifactPath := filepath.Join(outputDir, definition.ArtifactFile)
	_, err := loop.Engine{
		Agent:        req.Agent,
		Model:        req.Model,
		MaxIteration: req.MaxIteration,
		UserInput:    req.UserInput,
		AskUser:      req.Ask,
	}.Run(ctx, loop.RunRequest{
		Goal:       Goal{Definition: definition, Sources: req.Sources},
		Evaluation: Evaluation{Definition: definition},
		WorkflowID: definition.WorkflowID,
		Context: loop.GoalContext{
			ProjectDir: workDir,
			WorkDir:    workDir,
			RuntimeDir: ".waterfall",
			OutputDir:  outputDir,
			RunID:      req.RunID,
			Artifact: loop.ArtifactSpec{
				Path:   artifactPath,
				Format: "markdown",
				Name:   definition.ArtifactName,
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
		StageID:      definition.StageID,
		StageDir:     stageDir,
		OutputDir:    outputDir,
		ArtifactPath: artifactPath,
	}, nil
}
