package stage1

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"
)

func writeFinalOutputs(dirs map[string]string, pack StoryMaterialPack) error {
	normalizePackSlices(&pack)
	if err := writeJSON(filepath.Join(dirs["material_pack"], "story_material_pack.json"), pack); err != nil {
		return err
	}
	if err := writeYAML(filepath.Join(dirs["material_pack"], "story_material_pack.yaml"), pack); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dirs["material_pack"], "source_map.json"), pack.Sources); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dirs["questions"], "open_questions.json"), pack.OpenQuestions); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dirs["decisions"], "confirmed_decisions.json"), pack.ConfirmedDecisions); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dirs["decisions"], "decision_log.md"), []byte(decisionLog(pack.ConfirmedDecisions)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dirs["material_pack"], "conflict_report.md"), []byte("# Stage 1 Conflict Report\n\n文档型材料包不再单独输出冲突报告，冲突应整理进 characters/world/events 文档或 open_questions。\n"), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dirs["material_pack"], "validation_report.md"), []byte(validationReport(pack)), 0o644); err != nil {
		return err
	}
	return writeMarkdownMaterialPack(dirs["material_pack"], pack)
}

func normalizePackSlices(pack *StoryMaterialPack) {
	if pack.Sources == nil {
		pack.Sources = []SourceInfo{}
	}
	if pack.Documents == nil {
		pack.Documents = []MaterialDocument{}
	}
	if pack.OpenQuestions == nil {
		pack.OpenQuestions = []Question{}
	}
	if pack.ConfirmedDecisions == nil {
		pack.ConfirmedDecisions = []Decision{}
	}
}

func writeMarkdownMaterialPack(baseDir string, pack StoryMaterialPack) error {
	for _, dir := range []string{"characters", "world", "events", "evidence"} {
		if err := os.MkdirAll(filepath.Join(baseDir, dir), 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(baseDir, "README.md"), []byte(materialPackReadme(pack)), 0o644); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(baseDir, "manifest.json"), materialPackManifest(pack)); err != nil {
		return err
	}
	if err := writeDocumentDirs(baseDir, pack.Documents); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(baseDir, "evidence", "evidence_index.json"), evidenceEntries(pack)); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(baseDir, "evidence", "coverage_report.md"), []byte(coverageReport(pack)), 0o644)
}

func materialPackReadme(pack StoryMaterialPack) string {
	var builder strings.Builder
	builder.WriteString("# Story Material Pack\n\n")
	builder.WriteString("## 项目概述\n\n")
	builder.WriteString("本材料包由 Stage 1 自动整理生成，用 Markdown 文档沉淀人物角色、世界背景设定与具体故事设定。\n\n")
	builder.WriteString("## 目录\n\n")
	builder.WriteString("- [characters/](characters/)：人物角色材料汇总\n")
	builder.WriteString("- [world/](world/)：世界背景与设定汇总\n")
	builder.WriteString("- [events/](events/)：具体故事、剧情片段与关键经历汇总\n")
	builder.WriteString("- [events/event_timeline.md](events/event_timeline.md)：事件大致时间顺序、必然先后关系与可浮动关系\n")
	builder.WriteString("- [evidence/coverage_report.md](evidence/coverage_report.md)：证据覆盖报告\n")
	builder.WriteString("- [evidence/evidence_index.json](evidence/evidence_index.json)：机器可读证据索引\n\n")
	builder.WriteString("## 生成范围\n\n")
	builder.WriteString(fmt.Sprintf("- 输入材料数量：%d\n", pack.Metadata.SourceCount))
	builder.WriteString(fmt.Sprintf("- 文档数量：%d\n", len(pack.Documents)))
	builder.WriteString(fmt.Sprintf("- 待开发者确认问题数量：%d\n\n", len(pack.OpenQuestions)))
	builder.WriteString("## 使用说明\n\n")
	builder.WriteString("Stage 2 应优先读取 characters/、world/ 与 events/ 中的 Markdown 文档，并通过 evidence/ 追溯来源。\n")
	return builder.String()
}

func materialPackManifest(pack StoryMaterialPack) map[string]any {
	return map[string]any{
		"schemaVersion": 2,
		"packId":        "story_material_pack",
		"generatedAt":   pack.Metadata.GeneratedAt,
		"directories": map[string]string{
			"characters": "characters/",
			"world":      "world/",
			"events":     "events/",
			"evidence":   "evidence/",
		},
		"stage2EntryFiles": []string{
			"characters/",
			"world/",
			"events/",
			"events/event_timeline.md",
			"evidence/evidence_index.json",
		},
	}
}

func writeDocumentDirs(baseDir string, documents []MaterialDocument) error {
	for _, document := range documents {
		if document.Category != "characters" && document.Category != "world" && document.Category != "events" {
			continue
		}
		fileName := document.FileName
		if fileName == "" {
			fileName = safeFileName(document.Name) + ".md"
		}
		if err := os.WriteFile(filepath.Join(baseDir, document.Category, fileName), []byte(markdownDocument(document)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func markdownDocument(document MaterialDocument) string {
	content := strings.TrimSpace(document.Content)
	if content == "" {
		content = "# " + document.Name
	}
	if !strings.HasPrefix(content, "# ") {
		content = "# " + document.Name + "\n\n" + content
	}
	if len(document.Evidence) == 0 {
		return content + "\n"
	}
	return content + "\n\n" + evidenceTable(document.Evidence)
}

type evidenceEntry struct {
	ID         string `json:"id"`
	Claim      string `json:"claim"`
	Source     string `json:"source"`
	Lines      []int  `json:"lines"`
	Confidence string `json:"confidence"`
	UsedIn     string `json:"usedIn"`
}

func evidenceEntries(pack StoryMaterialPack) []evidenceEntry {
	var entries []evidenceEntry
	appendEvidence := func(claim string, usedIn string, evidence []Evidence) {
		for _, item := range evidence {
			entries = append(entries, evidenceEntry{
				ID:         fmt.Sprintf("evidence_%04d", len(entries)+1),
				Claim:      claim,
				Source:     item.Source,
				Lines:      item.Lines,
				Confidence: item.Confidence,
				UsedIn:     usedIn,
			})
		}
	}
	for _, document := range pack.Documents {
		appendEvidence(document.Name, filepath.Join(document.Category, document.FileName), document.Evidence)
	}
	for _, question := range pack.OpenQuestions {
		appendEvidence(question.Question, "questions/open_questions.json", question.Evidence)
	}
	for _, decision := range pack.ConfirmedDecisions {
		appendEvidence(decision.Text, "decisions/confirmed_decisions.json", decision.Evidence)
	}
	return entries
}

func coverageReport(pack StoryMaterialPack) string {
	entries := evidenceEntries(pack)
	var builder strings.Builder
	builder.WriteString("# Stage 1 Evidence Coverage\n\n")
	builder.WriteString(fmt.Sprintf("- sources: %d\n", len(pack.Sources)))
	builder.WriteString(fmt.Sprintf("- documents: %d\n", len(pack.Documents)))
	builder.WriteString(fmt.Sprintf("- evidence: %d\n", len(entries)))
	builder.WriteString(fmt.Sprintf("- openQuestions: %d\n", len(pack.OpenQuestions)))
	builder.WriteString(fmt.Sprintf("- generatedAt: %s\n", pack.Metadata.GeneratedAt))
	return builder.String()
}

func validationReport(pack StoryMaterialPack) string {
	var builder strings.Builder
	builder.WriteString("# Stage 1 Validation Report\n\n")
	builder.WriteString(fmt.Sprintf("- sources: %d\n", len(pack.Sources)))
	builder.WriteString(fmt.Sprintf("- documents: %d\n", len(pack.Documents)))
	builder.WriteString(fmt.Sprintf("- openQuestions: %d\n", len(pack.OpenQuestions)))
	builder.WriteString(fmt.Sprintf("- generatedAt: %s\n", pack.Metadata.GeneratedAt))
	return builder.String()
}

func evidenceTable(evidence []Evidence) string {
	var builder strings.Builder
	builder.WriteString("## 证据链\n\n")
	builder.WriteString("| 结论 | 来源 | 行号 | 置信度 |\n|---|---|---:|---|\n")
	for _, item := range evidence {
		builder.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n",
			mdCell(item.Text),
			mdCell(item.Source),
			mdCell(lineRange(item.Lines)),
			mdCell(item.Confidence),
		))
	}
	return builder.String()
}

func decisionLog(decisions []Decision) string {
	var builder strings.Builder
	builder.WriteString("# Stage 1 Decision Log\n\n")
	builder.WriteString("更新时间: ")
	builder.WriteString(time.Now().Format(time.RFC3339))
	builder.WriteString("\n\n")
	if len(decisions) == 0 {
		builder.WriteString("暂无 confirmed decision。\n")
		return builder.String()
	}
	for _, decision := range decisions {
		builder.WriteString("## ")
		builder.WriteString(decision.ID)
		builder.WriteByte('\n')
		builder.WriteString("- 决策: ")
		builder.WriteString(decision.Text)
		builder.WriteByte('\n')
		builder.WriteString("- 理由: ")
		builder.WriteString(decision.Reason)
		builder.WriteString("\n\n")
	}
	return builder.String()
}

func lineRange(lines []int) string {
	if len(lines) == 0 {
		return ""
	}
	if len(lines) == 1 || lines[0] == lines[len(lines)-1] {
		return fmt.Sprintf("%d", lines[0])
	}
	return fmt.Sprintf("%d-%d", lines[0], lines[len(lines)-1])
}

func mdCell(text string) string {
	text = strings.ReplaceAll(text, "|", "\\|")
	text = strings.ReplaceAll(text, "\n", "<br>")
	return text
}

func safeFileName(name string) string {
	name = strings.TrimSpace(name)
	replacer := strings.NewReplacer("/", "_", "\\", "_", "：", "_", ":", "_")
	name = replacer.Replace(name)
	if name == "" {
		return "item"
	}
	return name
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func writeYAML(path string, value any) error {
	var buffer bytes.Buffer
	writeYAMLValue(&buffer, reflect.ValueOf(value), 0, "")
	return os.WriteFile(path, buffer.Bytes(), 0o644)
}

func writeYAMLValue(buffer *bytes.Buffer, value reflect.Value, indent int, key string) {
	if value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	prefix := strings.Repeat(" ", indent)
	if key != "" {
		buffer.WriteString(prefix)
		buffer.WriteString(key)
		buffer.WriteString(":")
	}

	switch value.Kind() {
	case reflect.Struct:
		if key != "" {
			buffer.WriteByte('\n')
		}
		valueType := value.Type()
		for index := 0; index < value.NumField(); index++ {
			field := valueType.Field(index)
			name := jsonName(field)
			if name == "" {
				continue
			}
			writeYAMLValue(buffer, value.Field(index), indent+boolIndent(key != ""), name)
		}
	case reflect.Slice:
		if value.Len() == 0 {
			buffer.WriteString(" []\n")
			return
		}
		buffer.WriteByte('\n')
		for index := 0; index < value.Len(); index++ {
			item := value.Index(index)
			buffer.WriteString(strings.Repeat(" ", indent+2))
			buffer.WriteString("-")
			if item.Kind() == reflect.Struct {
				buffer.WriteByte('\n')
				writeYAMLValue(buffer, item, indent+4, "")
			} else {
				buffer.WriteByte(' ')
				writeYAMLScalar(buffer, item)
				buffer.WriteByte('\n')
			}
		}
	default:
		buffer.WriteByte(' ')
		writeYAMLScalar(buffer, value)
		buffer.WriteByte('\n')
	}
}

func writeYAMLScalar(buffer *bytes.Buffer, value reflect.Value) {
	if value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	switch value.Kind() {
	case reflect.String:
		data, err := json.Marshal(value.String())
		if err != nil {
			panic(err)
		}
		buffer.Write(data)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		buffer.WriteString(fmt.Sprintf("%d", value.Int()))
	default:
		data, err := json.Marshal(value.Interface())
		if err != nil {
			panic(err)
		}
		buffer.Write(data)
	}
}

func jsonName(field reflect.StructField) string {
	tag := field.Tag.Get("json")
	if tag == "-" {
		return ""
	}
	name := strings.Split(tag, ",")[0]
	if name != "" {
		return name
	}
	return field.Name
}

func boolIndent(hasKey bool) int {
	if hasKey {
		return 2
	}
	return 0
}
