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
	if err := os.WriteFile(filepath.Join(dirs["material_pack"], "conflict_report.md"), []byte(conflictReport(pack.Conflicts)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dirs["material_pack"], "validation_report.md"), []byte(validationReport(pack)), 0o644); err != nil {
		return err
	}
	return writeMarkdownMaterialPack(dirs["material_pack"], pack)
}

func normalizePackSlices(pack *StoryMaterialPack) {
	if pack.OpenQuestions == nil {
		pack.OpenQuestions = []Question{}
	}
	if pack.ConfirmedDecisions == nil {
		pack.ConfirmedDecisions = []Decision{}
	}
	if pack.Conflicts == nil {
		pack.Conflicts = []Conflict{}
	}
	if pack.CharacterGoals == nil {
		pack.CharacterGoals = []MaterialItem{}
	}
	if pack.Taboos == nil {
		pack.Taboos = []MaterialItem{}
	}
}

func writeMarkdownMaterialPack(baseDir string, pack StoryMaterialPack) error {
	dirs := materialPackDirs()
	for _, dir := range dirs {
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
	if err := writeMaterialItemsDir(baseDir, "角色定义", pack.Characters, "核心定位"); err != nil {
		return err
	}
	if err := writeMaterialItemsDir(baseDir, "阵营与势力", pack.Factions, "背景定位"); err != nil {
		return err
	}
	if err := writeMaterialItemsDir(baseDir, "地点与场景", pack.Locations, "场景定位"); err != nil {
		return err
	}
	if err := writeMaterialItemsDir(baseDir, "世界规则", pack.WorldRules, "规则说明"); err != nil {
		return err
	}
	if err := writeMaterialItemsDir(baseDir, "主题与风格", pack.Themes, "主题说明"); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(baseDir, "主题与风格", "writing_constraints.md"), []byte(materialListDoc("写作约束", pack.Taboos)), 0o644); err != nil {
		return err
	}
	if err := writeBackgroundDocs(baseDir, pack); err != nil {
		return err
	}
	if err := writePlotDocs(baseDir, pack); err != nil {
		return err
	}
	if err := writeQuestionsDocs(baseDir, pack); err != nil {
		return err
	}
	return writeEvidenceDocs(baseDir, pack)
}

func materialPackDirs() []string {
	return []string{
		"角色定义",
		"故事背景",
		"历史事件",
		"剧情发展",
		"阵营与势力",
		"地点与场景",
		"世界规则",
		"关系网络",
		"主题与风格",
		"冲突与疑问",
		"证据链",
	}
}

func materialPackReadme(pack StoryMaterialPack) string {
	var builder strings.Builder
	builder.WriteString("# Story Material Pack\n\n")
	builder.WriteString("## 项目概述\n\n")
	builder.WriteString("本材料包由 Stage 1 自动整理生成，用于记录当前故事世界中已确认的角色、背景、历史、冲突、世界规则和待确认问题。\n\n")
	builder.WriteString("## 生成范围\n\n")
	builder.WriteString(fmt.Sprintf("- 输入材料数量：%d\n", pack.Metadata.SourceCount))
	builder.WriteString(fmt.Sprintf("- 已处理 chunk 数量：%d\n", pack.Metadata.ChunkCount))
	builder.WriteString(fmt.Sprintf("- 已确认角色数量：%d\n", len(pack.Characters)))
	builder.WriteString(fmt.Sprintf("- 已确认阵营数量：%d\n", len(pack.Factions)))
	builder.WriteString(fmt.Sprintf("- 已发现冲突数量：%d\n", len(pack.Conflicts)))
	builder.WriteString(fmt.Sprintf("- 已解决问题数量：%d\n", len(pack.ConfirmedDecisions)))
	builder.WriteString(fmt.Sprintf("- 待开发者确认问题数量：%d\n\n", len(pack.OpenQuestions)))
	builder.WriteString("## 使用说明\n\n")
	builder.WriteString("本材料包是 Stage 2 生成 Narrative Blueprint 的主要输入来源之一。Stage 2 不应直接读取原始输入材料，而应优先读取本目录中的 Markdown 文档和证据链索引。\n")
	return builder.String()
}

func materialPackManifest(pack StoryMaterialPack) map[string]any {
	return map[string]any{
		"schemaVersion": 1,
		"packId":        "story_material_pack",
		"generatedAt":   pack.Metadata.GeneratedAt,
		"directories": map[string]string{
			"characters":    "角色定义/",
			"background":    "故事背景/",
			"history":       "历史事件/",
			"plot":          "剧情发展/",
			"factions":      "阵营与势力/",
			"locations":     "地点与场景/",
			"worldRules":    "世界规则/",
			"relationships": "关系网络/",
			"themes":        "主题与风格/",
			"questions":     "冲突与疑问/",
			"evidence":      "证据链/",
		},
		"stage2EntryFiles": []string{
			"角色定义/index.md",
			"故事背景/index.md",
			"剧情发展/main_conflicts.md",
			"冲突与疑问/conflicts.md",
			"冲突与疑问/resolved_decisions.md",
			"证据链/source_map.md",
		},
	}
}

func writeMaterialItemsDir(baseDir string, dirName string, items []MaterialItem, summaryTitle string) error {
	dir := filepath.Join(baseDir, dirName)
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte(materialItemsIndex(dirName, items)), 0o644); err != nil {
		return err
	}
	for index, item := range items {
		fileName := fmt.Sprintf("%03d_%s.md", index+1, safeFileName(item.Name))
		if err := os.WriteFile(filepath.Join(dir, fileName), []byte(materialItemDoc(item, summaryTitle)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func materialItemsIndex(title string, items []MaterialItem) string {
	var builder strings.Builder
	builder.WriteString("# ")
	builder.WriteString(title)
	builder.WriteString("\n\n")
	if len(items) == 0 {
		builder.WriteString("暂无已确认条目。\n")
		return builder.String()
	}
	for index, item := range items {
		builder.WriteString(fmt.Sprintf("- [%s](%03d_%s.md)：%s\n", item.Name, index+1, safeFileName(item.Name), item.Summary))
	}
	return builder.String()
}

func materialItemDoc(item MaterialItem, summaryTitle string) string {
	var builder strings.Builder
	builder.WriteString("# ")
	builder.WriteString(item.Name)
	builder.WriteString("\n\n")
	builder.WriteString("## 基本信息\n\n")
	builder.WriteString("- 名称：")
	builder.WriteString(item.Name)
	builder.WriteByte('\n')
	builder.WriteString("- 置信度：")
	builder.WriteString(item.Confidence)
	builder.WriteString("\n\n")
	builder.WriteString("## ")
	builder.WriteString(summaryTitle)
	builder.WriteString("\n\n")
	builder.WriteString(item.Summary)
	builder.WriteString("\n\n")
	builder.WriteString(evidenceTable(item.Evidence))
	return builder.String()
}

func materialListDoc(title string, items []MaterialItem) string {
	var builder strings.Builder
	builder.WriteString("# ")
	builder.WriteString(title)
	builder.WriteString("\n\n")
	if len(items) == 0 {
		builder.WriteString("暂无。\n")
		return builder.String()
	}
	for _, item := range items {
		builder.WriteString("## ")
		builder.WriteString(item.Name)
		builder.WriteString("\n\n")
		builder.WriteString(item.Summary)
		builder.WriteString("\n\n")
		builder.WriteString(evidenceTable(item.Evidence))
		builder.WriteByte('\n')
	}
	return builder.String()
}

func writeBackgroundDocs(baseDir string, pack StoryMaterialPack) error {
	if err := os.WriteFile(filepath.Join(baseDir, "故事背景", "index.md"), []byte(backgroundIndex(pack)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(baseDir, "故事背景", "world_overview.md"), []byte(factsDoc("世界概览", pack.CanonFacts, pack.InferredFacts, pack.LegacyFacts)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(baseDir, "历史事件", "index.md"), []byte("# 历史事件\n\n历史事件由 canonFacts、inferredFacts 和 legacyFacts 中的相关材料整理而来。\n"), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(baseDir, "历史事件", "timeline.md"), []byte(factsDoc("时间线与历史线索", pack.CanonFacts, pack.InferredFacts, pack.LegacyFacts)), 0o644)
}

func backgroundIndex(pack StoryMaterialPack) string {
	var builder strings.Builder
	builder.WriteString("# 故事背景\n\n")
	builder.WriteString("- [世界概览](world_overview.md)\n")
	builder.WriteString(fmt.Sprintf("- 已确认事实：%d\n", len(pack.CanonFacts)))
	builder.WriteString(fmt.Sprintf("- 推断事实：%d\n", len(pack.InferredFacts)))
	builder.WriteString(fmt.Sprintf("- 旧材料事实：%d\n", len(pack.LegacyFacts)))
	return builder.String()
}

func writePlotDocs(baseDir string, pack StoryMaterialPack) error {
	dir := filepath.Join(baseDir, "剧情发展")
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte("# 剧情发展\n\n- [主要剧情冲突](main_conflicts.md)\n- [人物目标](character_goals.md)\n- [潜在故事线](potential_storylines.md)\n- [未解决剧情线索](unresolved_plot_threads.md)\n"), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "main_conflicts.md"), []byte(mainConflictsDoc(pack.Conflicts)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "character_goals.md"), []byte(materialListDoc("人物目标", pack.CharacterGoals)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "potential_storylines.md"), []byte(factsDoc("潜在故事线", pack.CanonFacts, pack.InferredFacts, nil)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "unresolved_plot_threads.md"), []byte(questionsDoc(pack.OpenQuestions)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(baseDir, "关系网络", "index.md"), []byte(relationshipsDoc(pack)), 0o644); err != nil {
		return err
	}
	return nil
}

func factsDoc(title string, canon []MaterialFact, inferred []MaterialFact, legacy []MaterialFact) string {
	var builder strings.Builder
	builder.WriteString("# ")
	builder.WriteString(title)
	builder.WriteString("\n\n")
	writeFactSection(&builder, "已确认内容", canon)
	writeFactSection(&builder, "推断内容", inferred)
	writeFactSection(&builder, "旧材料", legacy)
	return builder.String()
}

func writeFactSection(builder *strings.Builder, title string, facts []MaterialFact) {
	builder.WriteString("## ")
	builder.WriteString(title)
	builder.WriteString("\n\n")
	if len(facts) == 0 {
		builder.WriteString("暂无。\n\n")
		return
	}
	for _, fact := range facts {
		builder.WriteString("- ")
		builder.WriteString(fact.Text)
		builder.WriteString("（")
		builder.WriteString(fact.Confidence)
		builder.WriteString("）\n")
	}
	builder.WriteByte('\n')
}

func mainConflictsDoc(conflicts []Conflict) string {
	var builder strings.Builder
	builder.WriteString("# 主要剧情冲突\n\n")
	if len(conflicts) == 0 {
		builder.WriteString("暂无已识别冲突。\n")
		return builder.String()
	}
	for index, conflict := range conflicts {
		builder.WriteString(fmt.Sprintf("## 冲突 %d：%s\n\n", index+1, conflict.Summary))
		builder.WriteString("### 状态\n\n")
		builder.WriteString(conflict.Status)
		builder.WriteString("\n\n")
		if conflict.Resolution != "" {
			builder.WriteString("### 推荐解决\n\n")
			builder.WriteString(conflict.Resolution)
			builder.WriteString("\n\n")
		}
		builder.WriteString(evidenceTable(conflict.Evidence))
		builder.WriteByte('\n')
	}
	return builder.String()
}

func relationshipsDoc(pack StoryMaterialPack) string {
	var builder strings.Builder
	builder.WriteString("# 关系网络\n\n")
	builder.WriteString("## 角色\n\n")
	for _, item := range pack.Characters {
		builder.WriteString("- ")
		builder.WriteString(item.Name)
		builder.WriteString("：")
		builder.WriteString(item.Summary)
		builder.WriteByte('\n')
	}
	builder.WriteString("\n## 阵营\n\n")
	for _, item := range pack.Factions {
		builder.WriteString("- ")
		builder.WriteString(item.Name)
		builder.WriteString("：")
		builder.WriteString(item.Summary)
		builder.WriteByte('\n')
	}
	return builder.String()
}

func writeQuestionsDocs(baseDir string, pack StoryMaterialPack) error {
	dir := filepath.Join(baseDir, "冲突与疑问")
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte("# 冲突与疑问\n\n- [冲突报告](conflicts.md)\n- [待澄清问题](open_questions.md)\n- [已确认决策](resolved_decisions.md)\n"), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "conflicts.md"), []byte(conflictsMarkdown(pack.Conflicts)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "open_questions.md"), []byte(questionsDoc(pack.OpenQuestions)), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "resolved_decisions.md"), []byte(decisionsMarkdown(pack.ConfirmedDecisions)), 0o644)
}

func conflictsMarkdown(conflicts []Conflict) string {
	var builder strings.Builder
	builder.WriteString("# 冲突报告\n\n")
	if len(conflicts) == 0 {
		builder.WriteString("暂无冲突。\n")
		return builder.String()
	}
	for index, conflict := range conflicts {
		builder.WriteString(fmt.Sprintf("## 冲突 %d：%s\n\n", index+1, conflict.Summary))
		builder.WriteString("### 状态\n\n")
		builder.WriteString(conflict.Status)
		builder.WriteString("\n\n")
		if len(conflict.Options) > 0 {
			builder.WriteString("### 涉及材料\n\n")
			builder.WriteString("| 来源 | 内容 | 可信度 |\n|---|---|---|\n")
			for _, option := range conflict.Options {
				source := ""
				if len(option.Evidence) > 0 {
					source = option.Evidence[0].Source
				}
				builder.WriteString(fmt.Sprintf("| %s | %s | %s |\n", mdCell(source), mdCell(option.Text), mdCell(option.Priority)))
			}
			builder.WriteByte('\n')
		}
		if conflict.Resolution != "" {
			builder.WriteString("### 最终决策\n\n")
			builder.WriteString(conflict.Resolution)
			builder.WriteString("\n\n")
		}
	}
	return builder.String()
}

func questionsDoc(questions []Question) string {
	var builder strings.Builder
	builder.WriteString("# 待澄清问题\n\n")
	if len(questions) == 0 {
		builder.WriteString("暂无待澄清问题。\n")
		return builder.String()
	}
	for index, question := range questions {
		builder.WriteString(fmt.Sprintf("## 问题 %d：%s\n\n", index+1, question.Question))
		builder.WriteString("### 推荐答案\n\n")
		builder.WriteString(question.Recommendation)
		builder.WriteString("\n\n### 理由\n\n")
		builder.WriteString(question.Reason)
		builder.WriteString("\n\n### 影响范围\n\n")
		for _, impact := range question.Impact {
			builder.WriteString("- ")
			builder.WriteString(impact)
			builder.WriteByte('\n')
		}
		builder.WriteString("\n### 状态\n\npending\n\n")
		builder.WriteString(evidenceTable(question.Evidence))
		builder.WriteByte('\n')
	}
	return builder.String()
}

func decisionsMarkdown(decisions []Decision) string {
	var builder strings.Builder
	builder.WriteString("# 已确认决策\n\n")
	if len(decisions) == 0 {
		builder.WriteString("暂无已确认决策。\n")
		return builder.String()
	}
	for index, decision := range decisions {
		builder.WriteString(fmt.Sprintf("## 决策 %d：%s\n\n", index+1, decision.ID))
		builder.WriteString("### 最终记录\n\n")
		builder.WriteString(decision.Text)
		builder.WriteString("\n\n### 理由\n\n")
		builder.WriteString(decision.Reason)
		builder.WriteString("\n\n")
		builder.WriteString(evidenceTable(decision.Evidence))
		builder.WriteByte('\n')
	}
	return builder.String()
}

func writeEvidenceDocs(baseDir string, pack StoryMaterialPack) error {
	dir := filepath.Join(baseDir, "证据链")
	entries := evidenceEntries(pack)
	if err := os.WriteFile(filepath.Join(dir, "source_map.md"), []byte(sourceMapMarkdown(entries)), 0o644); err != nil {
		return err
	}
	return writeJSON(filepath.Join(dir, "evidence_index.json"), entries)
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
	for index, item := range pack.Characters {
		appendEvidence(item.Summary, fmt.Sprintf("角色定义/%03d_%s.md", index+1, safeFileName(item.Name)), item.Evidence)
	}
	for index, item := range pack.Factions {
		appendEvidence(item.Summary, fmt.Sprintf("阵营与势力/%03d_%s.md", index+1, safeFileName(item.Name)), item.Evidence)
	}
	for index, item := range pack.Locations {
		appendEvidence(item.Summary, fmt.Sprintf("地点与场景/%03d_%s.md", index+1, safeFileName(item.Name)), item.Evidence)
	}
	for index, item := range pack.WorldRules {
		appendEvidence(item.Summary, fmt.Sprintf("世界规则/%03d_%s.md", index+1, safeFileName(item.Name)), item.Evidence)
	}
	for index, item := range pack.Themes {
		appendEvidence(item.Summary, fmt.Sprintf("主题与风格/%03d_%s.md", index+1, safeFileName(item.Name)), item.Evidence)
	}
	for _, item := range pack.CharacterGoals {
		appendEvidence(item.Summary, "剧情发展/character_goals.md", item.Evidence)
	}
	for _, item := range pack.Taboos {
		appendEvidence(item.Summary, "主题与风格/writing_constraints.md", item.Evidence)
	}
	for _, fact := range append(append(pack.CanonFacts, pack.InferredFacts...), pack.LegacyFacts...) {
		appendEvidence(fact.Text, "故事背景/world_overview.md", fact.Evidence)
	}
	for _, conflict := range pack.Conflicts {
		appendEvidence(conflict.Summary, "冲突与疑问/conflicts.md", conflict.Evidence)
	}
	for _, question := range pack.OpenQuestions {
		appendEvidence(question.Question, "冲突与疑问/open_questions.md", question.Evidence)
	}
	for _, decision := range pack.ConfirmedDecisions {
		appendEvidence(decision.Text, "冲突与疑问/resolved_decisions.md", decision.Evidence)
	}
	return entries
}

func sourceMapMarkdown(entries []evidenceEntry) string {
	var builder strings.Builder
	builder.WriteString("# 证据链索引\n\n")
	builder.WriteString("| ID | 结论 | 来源 | 行号 | 置信度 | 使用位置 |\n|---|---|---|---:|---|---|\n")
	for _, entry := range entries {
		builder.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s |\n",
			mdCell(entry.ID),
			mdCell(entry.Claim),
			mdCell(entry.Source),
			mdCell(lineRange(entry.Lines)),
			mdCell(entry.Confidence),
			mdCell(entry.UsedIn),
		))
	}
	return builder.String()
}

func evidenceTable(evidence []Evidence) string {
	var builder strings.Builder
	builder.WriteString("## 证据链\n\n")
	if len(evidence) == 0 {
		builder.WriteString("暂无证据链。\n")
		return builder.String()
	}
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
	name = strings.TrimSpace(strings.ToLower(name))
	replacer := strings.NewReplacer("/", "_", "\\", "_", " ", "_", "：", "_", ":", "_", "，", "_", ",", "_", "。", "_")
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

func conflictReport(conflicts []Conflict) string {
	var builder strings.Builder
	builder.WriteString("# Stage 1 Conflict Report\n\n")
	if len(conflicts) == 0 {
		builder.WriteString("无未解决冲突。\n")
		return builder.String()
	}
	for _, conflict := range conflicts {
		builder.WriteString("## ")
		builder.WriteString(conflict.ID)
		builder.WriteByte('\n')
		builder.WriteString("- 状态: ")
		builder.WriteString(conflict.Status)
		builder.WriteByte('\n')
		builder.WriteString("- 摘要: ")
		builder.WriteString(conflict.Summary)
		builder.WriteByte('\n')
		if conflict.Resolution != "" {
			builder.WriteString("- 处理: ")
			builder.WriteString(conflict.Resolution)
			builder.WriteByte('\n')
		}
		builder.WriteByte('\n')
	}
	return builder.String()
}

func validationReport(pack StoryMaterialPack) string {
	var builder strings.Builder
	builder.WriteString("# Stage 1 Validation Report\n\n")
	builder.WriteString(fmt.Sprintf("- sources: %d\n", len(pack.Sources)))
	builder.WriteString(fmt.Sprintf("- chunks: %d\n", pack.Metadata.ChunkCount))
	builder.WriteString(fmt.Sprintf("- canonFacts: %d\n", len(pack.CanonFacts)))
	builder.WriteString(fmt.Sprintf("- inferredFacts: %d\n", len(pack.InferredFacts)))
	builder.WriteString(fmt.Sprintf("- legacyFacts: %d\n", len(pack.LegacyFacts)))
	builder.WriteString(fmt.Sprintf("- conflicts: %d\n", len(pack.Conflicts)))
	builder.WriteString(fmt.Sprintf("- openQuestions: %d\n", len(pack.OpenQuestions)))
	builder.WriteString(fmt.Sprintf("- generatedAt: %s\n", pack.Metadata.GeneratedAt))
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
