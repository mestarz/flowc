package stage1

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"storyc/core/loop"
)

var errMissingAgent = errors.New("stage1 agent is required")

// Run 执行 Stage 1，基于输入材料生成 Story Material Pack。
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

	sources, err := collectSources(req.Sources)
	if err != nil {
		return nil, err
	}
	if err := writeJSON(filepath.Join(dirs["base"], "sources.json"), sources); err != nil {
		return nil, err
	}
	chunks := buildSourceChunks(sources, dirs["chunks"])
	if err := createChunkDirs(chunks); err != nil {
		return nil, err
	}
	if err := writeJSON(filepath.Join(dirs["chunks"], "manifest.json"), chunkManifest(chunks)); err != nil {
		return nil, err
	}

	for _, chunk := range chunks {
		if err := writeJSON(filepath.Join(dirs["chunks"], chunk.ID, "sources.json"), chunk.Sources); err != nil {
			return nil, err
		}
		engine := loop.Engine{Agent: req.Agent, Model: req.Model, MaxIteration: req.MaxIteration, UserInput: req.UserInput, AskUser: req.Ask}
		_, err = engine.Run(ctx, loop.RunRequest{
			Goal:       MaterialPackGoal{Chunk: chunk},
			Evaluation: MaterialPackEvaluation{},
			WorkflowID: WorkflowID + "_" + chunk.ID,
			Context: loop.GoalContext{
				ProjectDir: workDir,
				WorkDir:    workDir,
				OutputDir:  filepath.Join(dirs["chunks"], chunk.ID),
				Artifact: loop.ArtifactSpec{
					Path:   chunk.OutputPath,
					Format: "json",
					Name:   "Chunk Material Pack",
				},
			},
		})
		if err != nil {
			return nil, err
		}
		chunkPack, err := readMaterialPackJSON(chunk.OutputPath)
		if err != nil {
			return nil, err
		}
		if err := writeJSON(filepath.Join(dirs["chunks"], chunk.ID, "evidence_index.json"), evidenceEntries(chunkPack)); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dirs["chunks"], chunk.ID, "coverage_report.md"), []byte(coverageReport(chunkPack)), 0o644); err != nil {
			return nil, err
		}
	}

	engine := loop.Engine{Agent: req.Agent, Model: req.Model, MaxIteration: req.MaxIteration, UserInput: req.UserInput, AskUser: req.Ask}
	_, err = engine.Run(ctx, loop.RunRequest{
		Goal:       MaterialPackMergeGoal{Chunks: chunks},
		Evaluation: MaterialPackEvaluation{},
		WorkflowID: WorkflowID,
		Context: loop.GoalContext{
			ProjectDir: workDir,
			WorkDir:    workDir,
			OutputDir:  dirs["agent"],
			Artifact: loop.ArtifactSpec{
				Path:   filepath.Join(dirs["agent"], "story_material_pack.json"),
				Format: "json",
				Name:   "Story Material Pack",
			},
		},
	})
	if err != nil {
		return nil, err
	}

	pack, err := readMaterialPackJSON(filepath.Join(dirs["agent"], "story_material_pack.json"))
	if err != nil {
		return nil, err
	}
	pack.Project = filepath.Base(workDir)
	pack.Sources = sources
	pack.Metadata.GeneratedAt = time.Now().Format(time.RFC3339)
	pack.Metadata.SourceCount = len(sources)

	if err := writeFinalOutputs(dirs, pack); err != nil {
		return nil, err
	}

	return &Result{
		StageDir:         filepath.Join(workDir, ".storyc", "stage1"),
		MaterialPackPath: filepath.Join(dirs["material_pack"], "story_material_pack.yaml"),
		SourceMapPath:    filepath.Join(dirs["material_pack"], "source_map.json"),
		ConflictPath:     filepath.Join(dirs["material_pack"], "conflict_report.md"),
		ValidationPath:   filepath.Join(dirs["material_pack"], "validation_report.md"),
		OpenQuestionPath: filepath.Join(dirs["questions"], "open_questions.json"),
	}, nil
}

func stageDirs(workDir string) map[string]string {
	base := filepath.Join(workDir, ".storyc", "stage1")
	return map[string]string{
		"base":          base,
		"agent":         filepath.Join(base, "agent"),
		"questions":     filepath.Join(base, "questions"),
		"decisions":     filepath.Join(base, "decisions"),
		"material_pack": filepath.Join(base, "material_pack"),
		"chunks":        filepath.Join(base, "chunks"),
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

func createChunkDirs(chunks []SourceChunk) error {
	for _, chunk := range chunks {
		if err := os.MkdirAll(filepath.Dir(chunk.OutputPath), 0o755); err != nil {
			return err
		}
	}
	return nil
}

func readMaterialPackJSON(path string) (StoryMaterialPack, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return StoryMaterialPack{}, err
	}
	var pack StoryMaterialPack
	return pack, json.Unmarshal(data, &pack)
}
