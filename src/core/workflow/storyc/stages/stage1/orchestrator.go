package stage1

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"flowc/core/agent"
	"flowc/core/loop"
)

var errMissingAgent = errors.New("stage1 agent is required")

const defaultChunkParallelism = 4

// Run 执行 Stage 1，基于输入材料生成 Story Material Pack。
func Run(ctx context.Context, req Request) (*Result, error) {
	if req.Agent == nil && req.NewAgent == nil {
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

	if err := runChunks(ctx, req, workDir, dirs, chunks); err != nil {
		return nil, err
	}

	engine := loop.Engine{Agent: agentForRole(req, "merge"), Model: req.Model, MaxIteration: req.MaxIteration, UserInput: req.UserInput, AskUser: req.Ask}
	_, err = engine.Run(ctx, loop.RunRequest{
		Goal:       MaterialPackMergeGoal{Chunks: chunks},
		Evaluation: MaterialPackEvaluation{},
		WorkflowID: WorkflowID,
		Context: loop.GoalContext{
			ProjectDir: workDir,
			WorkDir:    workDir,
			RuntimeDir: ".storyc",
			OutputDir:  dirs["agent"],
			RunID:      req.RunID,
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

func runChunks(ctx context.Context, req Request, workDir string, dirs map[string]string, chunks []SourceChunk) error {
	workerCount := chunkWorkerCount(req, len(chunks))
	errCh := make(chan error, len(chunks))
	sem := make(chan struct{}, workerCount)

	var wg sync.WaitGroup
	for _, chunk := range chunks {
		chunk := chunk
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				errCh <- ctx.Err()
				return
			}
			if err := runChunk(ctx, req, workDir, dirs, chunk); err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	var errs []error
	for err := range errCh {
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func runChunk(ctx context.Context, req Request, workDir string, dirs map[string]string, chunk SourceChunk) error {
	if err := writeJSON(filepath.Join(dirs["chunks"], chunk.ID, "sources.json"), chunk.Sources); err != nil {
		return err
	}
	engine := loop.Engine{Agent: agentForRole(req, chunk.ID), Model: req.Model, MaxIteration: req.MaxIteration, UserInput: req.UserInput, AskUser: req.Ask}
	_, err := engine.Run(ctx, loop.RunRequest{
		Goal:       MaterialPackGoal{Chunk: chunk},
		Evaluation: MaterialPackEvaluation{},
		WorkflowID: WorkflowID + "_" + chunk.ID,
		Context: loop.GoalContext{
			ProjectDir: workDir,
			WorkDir:    workDir,
			RuntimeDir: ".storyc",
			OutputDir:  filepath.Join(dirs["chunks"], chunk.ID),
			RunID:      req.RunID,
			Artifact: loop.ArtifactSpec{
				Path:   chunk.OutputPath,
				Format: "json",
				Name:   "Chunk Material Pack",
			},
		},
	})
	if err != nil {
		return err
	}
	chunkPack, err := readMaterialPackJSON(chunk.OutputPath)
	if err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dirs["chunks"], chunk.ID, "evidence_index.json"), evidenceEntries(chunkPack)); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dirs["chunks"], chunk.ID, "coverage_report.md"), []byte(coverageReport(chunkPack)), 0o644)
}

func chunkWorkerCount(req Request, chunkCount int) int {
	if req.NewAgent == nil {
		return 1
	}
	workerCount := req.ChunkParallelism
	if workerCount < 1 {
		workerCount = defaultChunkParallelism
	}
	if workerCount > chunkCount {
		return chunkCount
	}
	return workerCount
}

func agentForRole(req Request, role string) agent.Agent {
	if req.NewAgent != nil {
		return req.NewAgent(role)
	}
	return req.Agent
}

func readMaterialPackJSON(path string) (StoryMaterialPack, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return StoryMaterialPack{}, err
	}
	var pack StoryMaterialPack
	return pack, json.Unmarshal(data, &pack)
}
