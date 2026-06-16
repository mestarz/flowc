package stage1

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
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

	engine := loop.Engine{Agent: req.Agent, Model: req.Model, MaxIteration: req.MaxIteration, UserInput: req.UserInput, AskUser: req.Ask}
	_, err = engine.Run(ctx, loop.RunRequest{
		Goal:       MaterialPackGoal{Sources: sources},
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

func collectSources(paths []string) ([]SourceInfo, error) {
	var files []string
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			files = append(files, path)
			continue
		}
		dirFiles, err := filesInDir(path)
		if err != nil {
			return nil, err
		}
		files = append(files, dirFiles...)
	}
	sort.Strings(files)

	sources := make([]SourceInfo, len(files))
	for index, path := range files {
		sources[index] = SourceInfo{ID: sourceID(index), Path: path}
	}
	return sources, nil
}

func filesInDir(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".storyc" || entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func sourceID(index int) string {
	return fmt.Sprintf("src_%03d", index+1)
}

func readMaterialPackJSON(path string) (StoryMaterialPack, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return StoryMaterialPack{}, err
	}
	var pack StoryMaterialPack
	return pack, json.Unmarshal(data, &pack)
}
