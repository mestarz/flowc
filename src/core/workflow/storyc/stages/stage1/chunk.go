package stage1

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const maxChunkLines = 1000
const maxChunkTokens = 32000
const splitFileTokenLimit = 64000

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

	var sources []SourceInfo
	for _, path := range files {
		fileSources, err := sourceInfos(path)
		if err != nil {
			return nil, err
		}
		sources = append(sources, fileSources...)
	}
	for index := range sources {
		sources[index].ID = sourceID(index)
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
			if entry.Name() == ".flowc" || entry.Name() == ".storyc" || entry.Name() == ".git" {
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

func sourceInfos(path string) ([]SourceInfo, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := bytes.Split(data, []byte("\n"))
	lineCount := len(lines)
	if len(data) == 0 {
		lineCount = 0
	}
	tokens := estimateTokens(data)
	if tokens <= splitFileTokenLimit {
		return []SourceInfo{{
			Path:            path,
			StartLine:       1,
			EndLine:         lineCount,
			LineCount:       lineCount,
			EstimatedTokens: tokens,
		}}, nil
	}

	var sources []SourceInfo
	start := 0
	for start < len(lines) {
		end := start
		var chunkData []byte
		for end < len(lines) {
			nextData := appendLine(chunkData, lines[end])
			if end > start && (end-start+1 > maxChunkLines || estimateTokens(nextData) > maxChunkTokens) {
				break
			}
			chunkData = nextData
			end++
		}
		sources = append(sources, SourceInfo{
			Path:            path,
			StartLine:       start + 1,
			EndLine:         end,
			LineCount:       end - start,
			EstimatedTokens: estimateTokens(chunkData),
		})
		start = end
	}
	return sources, nil
}

func appendLine(data []byte, line []byte) []byte {
	if len(data) == 0 {
		return append([]byte{}, line...)
	}
	next := append([]byte{}, data...)
	next = append(next, '\n')
	next = append(next, line...)
	return next
}

func estimateTokens(data []byte) int {
	runeEstimate := len([]rune(string(data))) / 2
	byteEstimate := len(data) / 4
	if runeEstimate > byteEstimate {
		return runeEstimate
	}
	return byteEstimate
}

func buildSourceChunks(sources []SourceInfo, outputDir string) []SourceChunk {
	var chunks []SourceChunk
	var current SourceChunk
	flush := func() {
		if len(current.Sources) == 0 {
			return
		}
		current.ID = chunkID(len(chunks))
		current.OutputPath = filepath.Join(outputDir, current.ID, "chunk_material_pack.json")
		chunks = append(chunks, current)
		current = SourceChunk{}
	}

	for _, source := range sources {
		if source.LineCount > maxChunkLines || source.EstimatedTokens > maxChunkTokens {
			flush()
			chunk := SourceChunk{
				ID:              chunkID(len(chunks)),
				Sources:         []SourceInfo{source},
				LineCount:       source.LineCount,
				EstimatedTokens: source.EstimatedTokens,
			}
			chunk.OutputPath = filepath.Join(outputDir, chunk.ID, "chunk_material_pack.json")
			chunks = append(chunks, chunk)
			continue
		}
		if len(current.Sources) > 0 && (current.LineCount+source.LineCount > maxChunkLines || current.EstimatedTokens+source.EstimatedTokens > maxChunkTokens) {
			flush()
		}
		current.Sources = append(current.Sources, source)
		current.LineCount += source.LineCount
		current.EstimatedTokens += source.EstimatedTokens
	}
	flush()
	return chunks
}

func chunkManifest(chunks []SourceChunk) ChunkManifest {
	return ChunkManifest{
		MaxLinesPerChunk:    maxChunkLines,
		MaxTokensPerChunk:   maxChunkTokens,
		SplitFileTokenLimit: splitFileTokenLimit,
		Chunks:              chunks,
		GeneratedAt:         time.Now().Format(time.RFC3339),
	}
}

func chunkID(index int) string {
	return fmt.Sprintf("chunk_%03d", index+1)
}

func sourceID(index int) string {
	return fmt.Sprintf("src_%03d", index+1)
}
