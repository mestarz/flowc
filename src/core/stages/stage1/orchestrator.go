package stage1

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"storyc/core/agent"
)

var errMissingAgent = errors.New("stage1 agent is required")

// Run 执行 Stage 1，产出故事材料包和过程文件。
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
	config := DefaultConfig

	dirs := stageDirs(workDir)
	if err := createDirs(dirs); err != nil {
		return nil, err
	}

	chunks, sources, err := splitSources(req.Sources, dirs["chunks"], config)
	if err != nil {
		return nil, err
	}

	splits, err := runSplitAgents(ctx, req, chunks, dirs["split"])
	if err != nil {
		return nil, err
	}

	review, err := runReviewAgent(ctx, req, splits, dirs["review"])
	if err != nil {
		return nil, err
	}

	conflictOutput, err := runConflictAgent(ctx, req, splits, review, dirs["conflicts"])
	if err != nil {
		return nil, err
	}

	pack := buildMaterialPack(workDir, sources, splits, review, conflictOutput, len(chunks))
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
		"chunks":        filepath.Join(base, "chunks"),
		"split":         filepath.Join(base, "split"),
		"review":        filepath.Join(base, "review"),
		"conflicts":     filepath.Join(base, "conflicts"),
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

func splitSources(paths []string, chunkDir string, config Config) ([]Chunk, []SourceInfo, error) {
	sourcePaths, err := expandSourcePaths(paths, config)
	if err != nil {
		return nil, nil, err
	}
	sources := make([]SourceInfo, len(sourcePaths))
	sourceIndexByPath := map[string]int{}
	for sourceIndex, sourcePath := range sourcePaths {
		sources[sourceIndex] = SourceInfo{
			ID:   fmt.Sprintf("src_%03d", sourceIndex+1),
			Path: sourcePath,
		}
		sourceIndexByPath[sourcePath] = sourceIndex
	}

	var chunks []Chunk
	var pending []chunkInput
	flushPending := func() error {
		if len(pending) == 0 {
			return nil
		}
		chunk := buildChunk(nextChunkID(len(chunks)), pending)
		chunks = append(chunks, chunk)
		for _, input := range pending {
			index := sourceIndexByPath[input.Part.Source]
			sources[index].Chunks = append(sources[index].Chunks, chunk.ID)
		}
		pending = nil
		return nil
	}

	for _, sourcePath := range sourcePaths {
		text, err := os.ReadFile(sourcePath)
		if err != nil {
			return nil, nil, err
		}
		input := newChunkInput(sourcePath, 1, sourceLines(string(text)))
		if input.Part.TokenEstimate > config.MaxSingleFileTokens {
			if err := flushPending(); err != nil {
				return nil, nil, err
			}
			parts := splitLargeFileInput(input, config.MaxSingleFileTokens)
			for _, part := range parts {
				chunk := buildChunk(nextChunkID(len(chunks)), []chunkInput{part})
				chunks = append(chunks, chunk)
				index := sourceIndexByPath[part.Part.Source]
				sources[index].Chunks = append(sources[index].Chunks, chunk.ID)
			}
			continue
		}
		if input.Part.TokenEstimate > config.ChunkTargetTokens || input.Part.LineCount > config.ChunkTargetLines {
			if err := flushPending(); err != nil {
				return nil, nil, err
			}
			chunk := buildChunk(nextChunkID(len(chunks)), []chunkInput{input})
			chunks = append(chunks, chunk)
			index := sourceIndexByPath[input.Part.Source]
			sources[index].Chunks = append(sources[index].Chunks, chunk.ID)
			continue
		}
		if len(pending) > 0 && !canAppendToChunk(pending, input, config) {
			if err := flushPending(); err != nil {
				return nil, nil, err
			}
		}
		pending = append(pending, input)
	}

	if err := flushPending(); err != nil {
		return nil, nil, err
	}
	for _, chunk := range chunks {
		if err := writeJSON(filepath.Join(chunkDir, chunk.ID+".json"), chunk); err != nil {
			return nil, nil, err
		}
	}
	return chunks, sources, nil
}

type chunkInput struct {
	Part ChunkPart
	Text string
}

func nextChunkID(index int) string {
	return fmt.Sprintf("chunk_%04d", index+1)
}

func newChunkInput(source string, startLine int, lines []string) chunkInput {
	text := strings.Join(lines, "\n")
	hashBytes := sha256.Sum256([]byte(text))
	return chunkInput{
		Part: ChunkPart{
			Source:        source,
			StartLine:     startLine,
			EndLine:       startLine + len(lines) - 1,
			Hash:          hex.EncodeToString(hashBytes[:]),
			TokenEstimate: approximateTokens(text),
			LineCount:     len(lines),
		},
		Text: text,
	}
}

func canAppendToChunk(inputs []chunkInput, next chunkInput, config Config) bool {
	tokenCount, lineCount := chunkInputSize(inputs)
	return tokenCount+next.Part.TokenEstimate <= config.ChunkTargetTokens &&
		lineCount+next.Part.LineCount <= config.ChunkTargetLines
}

func chunkInputSize(inputs []chunkInput) (int, int) {
	var tokens int
	var lines int
	for _, input := range inputs {
		tokens += input.Part.TokenEstimate
		lines += input.Part.LineCount
	}
	return tokens, lines
}

func splitLargeFileInput(input chunkInput, maxTokens int) []chunkInput {
	lines := sourceLines(input.Text)
	var inputs []chunkInput
	start := 0
	for start < len(lines) {
		end := start
		tokenCount := 0
		for end < len(lines) {
			lineTokens := approximateTokens(lines[end])
			if end > start && tokenCount+lineTokens > maxTokens {
				break
			}
			tokenCount += lineTokens
			end++
		}
		inputs = append(inputs, newChunkInput(input.Part.Source, input.Part.StartLine+start, lines[start:end]))
		start = end
	}
	return inputs
}

func buildChunk(id string, inputs []chunkInput) Chunk {
	texts := make([]string, 0, len(inputs))
	parts := make([]ChunkPart, 0, len(inputs))
	textLine := 1
	for _, input := range inputs {
		texts = append(texts, input.Text)
		part := input.Part
		part.TextStartLine = textLine
		part.TextEndLine = textLine + part.LineCount - 1
		parts = append(parts, part)
		textLine += part.LineCount
	}
	text := strings.Join(texts, "\n")
	hashBytes := sha256.Sum256([]byte(text))
	tokenCount, lineCount := chunkInputSize(inputs)
	chunk := Chunk{
		ID:            id,
		Source:        "multiple",
		Hash:          hex.EncodeToString(hashBytes[:]),
		TokenEstimate: tokenCount,
		LineCount:     lineCount,
		Parts:         parts,
		Text:          text,
	}
	if len(parts) == 1 {
		chunk.Source = parts[0].Source
		chunk.StartLine = parts[0].StartLine
		chunk.EndLine = parts[0].EndLine
		return chunk
	}
	chunk.StartLine = parts[0].StartLine
	chunk.EndLine = parts[len(parts)-1].EndLine
	return chunk
}

func expandSourcePaths(paths []string, config Config) ([]string, error) {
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
		dirFiles, err := filesInDir(path, config.SkipDirs)
		if err != nil {
			return nil, err
		}
		files = append(files, dirFiles...)
	}
	sort.Strings(files)
	return files, nil
}

func filesInDir(root string, skipDirs []string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if shouldSkipDir(entry.Name(), skipDirs) {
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

func shouldSkipDir(name string, skipDirs []string) bool {
	for _, skipDir := range skipDirs {
		if name == skipDir {
			return true
		}
	}
	return false
}

func sourceLines(text string) []string {
	lines := strings.Split(text, "\n")
	if len(lines) > 1 && lines[len(lines)-1] == "" {
		return lines[:len(lines)-1]
	}
	return lines
}

func approximateTokens(text string) int {
	asciiCount := 0
	nonASCII := 0
	for _, r := range text {
		if r < 128 {
			asciiCount++
		} else {
			nonASCII++
		}
	}
	return nonASCII + (asciiCount+3)/4
}

func runSplitAgents(ctx context.Context, req Request, chunks []Chunk, outputDir string) ([]SplitOutput, error) {
	splits := make([]SplitOutput, len(chunks))
	errs := make(chan error, len(chunks))
	var wg sync.WaitGroup

	for index, chunk := range chunks {
		wg.Add(1)
		go func(index int, chunk Chunk) {
			defer wg.Done()
			chunkOutputDir := filepath.Join(outputDir, chunk.ID)
			if err := os.MkdirAll(chunkOutputDir, 0o755); err != nil {
				errs <- err
				return
			}
			result, err := req.Agent.Run(ctx, agent.TaskRequest{
				Prompt:    splitPrompt(chunk, chunkOutputDir),
				WorkDir:   req.WorkDir,
				Model:     req.Model,
				OutputDir: chunkOutputDir,
			})
			if err != nil {
				errs <- err
				return
			}
			_ = result
			output, err := readSplitOutputDir(chunkOutputDir)
			if err != nil {
				errs <- err
				return
			}
			if output.ChunkID == "" {
				output.ChunkID = chunk.ID
			}
			splits[index] = output
			errs <- nil
		}(index, chunk)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return splits, nil
}

func runReviewAgent(ctx context.Context, req Request, splits []SplitOutput, outputDir string) (*ReviewOutput, error) {
	result, err := req.Agent.Run(ctx, agent.TaskRequest{
		Prompt:    reviewPrompt(splits, outputDir),
		WorkDir:   req.WorkDir,
		Model:     req.Model,
		OutputDir: outputDir,
	})
	if err != nil {
		return nil, err
	}
	_ = result
	return readReviewOutputDir(outputDir)
}

func runConflictAgent(ctx context.Context, req Request, splits []SplitOutput, review *ReviewOutput, outputDir string) (*ConflictOutput, error) {
	result, err := req.Agent.Run(ctx, agent.TaskRequest{
		Prompt:    conflictPrompt(splits, review, outputDir),
		WorkDir:   req.WorkDir,
		Model:     req.Model,
		OutputDir: outputDir,
	})
	if err != nil {
		return nil, err
	}
	_ = result
	return readConflictOutputDir(outputDir)
}

func readSplitOutputDir(dir string) (SplitOutput, error) {
	var output SplitOutput
	err := readAgentJSONFiles(dir, func(data []byte) error {
		var part SplitOutput
		if err := unmarshalAgentJSON(string(data), &part); err != nil {
			return err
		}
		output.Characters = append(output.Characters, part.Characters...)
		output.Factions = append(output.Factions, part.Factions...)
		output.Locations = append(output.Locations, part.Locations...)
		output.WorldRules = append(output.WorldRules, part.WorldRules...)
		output.Themes = append(output.Themes, part.Themes...)
		output.CharacterGoals = append(output.CharacterGoals, part.CharacterGoals...)
		output.Taboos = append(output.Taboos, part.Taboos...)
		output.CandidateFacts = append(output.CandidateFacts, part.CandidateFacts...)
		output.InferredFacts = append(output.InferredFacts, part.InferredFacts...)
		output.LegacyFacts = append(output.LegacyFacts, part.LegacyFacts...)
		output.QuestionClues = append(output.QuestionClues, part.QuestionClues...)
		if output.ChunkID == "" {
			output.ChunkID = part.ChunkID
		}
		return nil
	})
	return output, err
}

func readReviewOutputDir(dir string) (*ReviewOutput, error) {
	var output ReviewOutput
	err := readAgentJSONFiles(dir, func(data []byte) error {
		var part ReviewOutput
		if err := unmarshalAgentJSON(string(data), &part); err != nil {
			return err
		}
		output.Findings = append(output.Findings, part.Findings...)
		output.Conflicts = append(output.Conflicts, part.Conflicts...)
		output.Questions = append(output.Questions, part.Questions...)
		return nil
	})
	return &output, err
}

func readConflictOutputDir(dir string) (*ConflictOutput, error) {
	var output ConflictOutput
	err := readAgentJSONFiles(dir, func(data []byte) error {
		var part ConflictOutput
		if err := unmarshalAgentJSON(string(data), &part); err != nil {
			return err
		}
		output.ResolvedDecisions = append(output.ResolvedDecisions, part.ResolvedDecisions...)
		output.Conflicts = append(output.Conflicts, part.Conflicts...)
		output.Questions = append(output.Questions, part.Questions...)
		return nil
	})
	return &output, err
}

func buildMaterialPack(workDir string, sources []SourceInfo, splits []SplitOutput, review *ReviewOutput, conflictOutput *ConflictOutput, chunkCount int) StoryMaterialPack {
	var pack StoryMaterialPack
	pack.Project = filepath.Base(workDir)
	pack.Sources = sources
	pack.Metadata = Metadata{
		GeneratedAt: time.Now().Format(time.RFC3339),
		ChunkCount:  chunkCount,
		SourceCount: len(sources),
	}

	for _, split := range splits {
		pack.Characters = append(pack.Characters, split.Characters...)
		pack.Factions = append(pack.Factions, split.Factions...)
		pack.Locations = append(pack.Locations, split.Locations...)
		pack.WorldRules = append(pack.WorldRules, split.WorldRules...)
		pack.Themes = append(pack.Themes, split.Themes...)
		pack.CharacterGoals = append(pack.CharacterGoals, split.CharacterGoals...)
		pack.Taboos = append(pack.Taboos, split.Taboos...)
		pack.CanonFacts = append(pack.CanonFacts, split.CandidateFacts...)
		pack.InferredFacts = append(pack.InferredFacts, split.InferredFacts...)
		pack.LegacyFacts = append(pack.LegacyFacts, split.LegacyFacts...)
		pack.OpenQuestions = append(pack.OpenQuestions, split.QuestionClues...)
	}

	pack.Conflicts = append(pack.Conflicts, review.Conflicts...)
	pack.OpenQuestions = append(pack.OpenQuestions, review.Questions...)
	pack.Conflicts = append(pack.Conflicts, conflictOutput.Conflicts...)
	pack.OpenQuestions = append(pack.OpenQuestions, conflictOutput.Questions...)
	pack.ConfirmedDecisions = append(pack.ConfirmedDecisions, conflictOutput.ResolvedDecisions...)
	return pack
}
