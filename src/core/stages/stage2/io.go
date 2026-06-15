package stage2

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

func writeFinalOutputs(dirs map[string]string, pack StoryMaterialPack, output *BlueprintOutput, graph BlueprintGraph, review *BlueprintReview) error {
	normalizeOutput(output, review)
	if err := writeYAML(filepath.Join(dirs["base"], "mainline_blueprint.yaml"), output.Blueprints); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dirs["base"], "blueprint_graph.json"), graph); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dirs["base"], "evidence_report.md"), []byte(evidenceReport(output.Blueprints)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dirs["base"], "reasoning_validation_report.md"), []byte(reasoningReport(graph, review)), 0o644); err != nil {
		return err
	}
	questions := append([]Question{}, output.Questions...)
	questions = append(questions, review.Questions...)
	if err := writeJSON(filepath.Join(dirs["questions"], "open_questions.json"), questions); err != nil {
		return err
	}
	decisions := pack.ConfirmedDecisions
	if decisions == nil {
		decisions = []Decision{}
	}
	if err := writeJSON(filepath.Join(dirs["decisions"], "confirmed_decisions.json"), decisions); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dirs["decisions"], "decision_log.md"), []byte(decisionLog(decisions)), 0o644)
}

func normalizeOutput(output *BlueprintOutput, review *BlueprintReview) {
	if output.Blueprints == nil {
		output.Blueprints = []Blueprint{}
	}
	if output.Questions == nil {
		output.Questions = []Question{}
	}
	if review.Findings == nil {
		review.Findings = []ReviewFinding{}
	}
	if review.Questions == nil {
		review.Questions = []Question{}
	}
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func readJSONFiles(dir string, handle func([]byte) error) error {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return fmt.Errorf("agent output directory has no json files: %s", dir)
	}
	sort.Strings(paths)
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := handle(data); err != nil {
			return err
		}
	}
	return nil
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
			if name != "" {
				writeYAMLValue(buffer, value.Field(index), indent+indentIfKey(key), name)
			}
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
	case reflect.Bool:
		buffer.WriteByte(' ')
		buffer.WriteString(strconv.FormatBool(value.Bool()))
		buffer.WriteByte('\n')
	default:
		buffer.WriteByte(' ')
		writeYAMLScalar(buffer, value)
		buffer.WriteByte('\n')
	}
}

func writeYAMLScalar(buffer *bytes.Buffer, value reflect.Value) {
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

func indentIfKey(key string) int {
	if key != "" {
		return 2
	}
	return 0
}

func parseMaterialPackYAML(text string) StoryMaterialPack {
	var pack StoryMaterialPack
	lines := strings.Split(text, "\n")
	section := ""
	var currentFact *MaterialFact
	var currentEvidence *Evidence
	inEvidence := false
	inLines := false
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if raw == line && !strings.HasPrefix(line, "-") && strings.HasSuffix(line, ":") {
			section = strings.TrimSuffix(line, ":")
			currentFact = nil
			currentEvidence = nil
			inEvidence = false
			inLines = false
			continue
		}
		if strings.HasPrefix(line, "project:") {
			pack.Project = unquote(strings.TrimSpace(strings.TrimPrefix(line, "project:")))
			continue
		}
		if !isFactSection(section) {
			continue
		}
		if line == "-" {
			if inEvidence && currentFact != nil {
				currentFact.Evidence = append(currentFact.Evidence, Evidence{})
				currentEvidence = &currentFact.Evidence[len(currentFact.Evidence)-1]
				inLines = false
				continue
			}
			switch section {
			case "canonFacts":
				pack.CanonFacts = append(pack.CanonFacts, MaterialFact{})
				currentFact = &pack.CanonFacts[len(pack.CanonFacts)-1]
			case "inferredFacts":
				pack.InferredFacts = append(pack.InferredFacts, MaterialFact{})
				currentFact = &pack.InferredFacts[len(pack.InferredFacts)-1]
			case "legacyFacts":
				pack.LegacyFacts = append(pack.LegacyFacts, MaterialFact{})
				currentFact = &pack.LegacyFacts[len(pack.LegacyFacts)-1]
			}
			inEvidence = false
			inLines = false
			continue
		}
		if currentFact == nil {
			continue
		}
		if line == "evidence:" {
			inEvidence = true
			inLines = false
			continue
		}
		if inEvidence && currentEvidence != nil {
			if line == "lines:" {
				inLines = true
				continue
			}
			if inLines && strings.HasPrefix(line, "- ") {
				currentEvidence.Lines = append(currentEvidence.Lines, atoi(strings.TrimSpace(strings.TrimPrefix(line, "- "))))
				continue
			}
			assignEvidenceField(currentEvidence, line)
			continue
		}
		assignFactField(currentFact, line)
	}
	return pack
}

func isFactSection(section string) bool {
	return section == "canonFacts" || section == "inferredFacts" || section == "legacyFacts"
}

func assignFactField(fact *MaterialFact, line string) {
	key, value, ok := strings.Cut(line, ":")
	if !ok {
		return
	}
	value = unquote(strings.TrimSpace(value))
	switch strings.TrimSpace(key) {
	case "id":
		fact.ID = value
	case "text":
		fact.Text = value
	case "kind":
		fact.Kind = value
	case "confidence":
		fact.Confidence = value
	}
}

func assignEvidenceField(evidence *Evidence, line string) {
	key, value, ok := strings.Cut(line, ":")
	if !ok {
		return
	}
	value = unquote(strings.TrimSpace(value))
	switch strings.TrimSpace(key) {
	case "text":
		evidence.Text = value
	case "source":
		evidence.Source = value
	case "confidence":
		evidence.Confidence = value
	}
}

func atoi(text string) int {
	value, err := strconv.Atoi(text)
	if err != nil {
		panic(err)
	}
	return value
}

func unquote(text string) string {
	if text == "[]" {
		return ""
	}
	var value string
	if err := json.Unmarshal([]byte(text), &value); err == nil {
		return value
	}
	return text
}

func evidenceReport(blueprints []Blueprint) string {
	var builder strings.Builder
	builder.WriteString("# Stage 2 Evidence Report\n\n")
	for _, blueprint := range blueprints {
		builder.WriteString("## ")
		builder.WriteString(blueprint.ID)
		builder.WriteByte('\n')
		builder.WriteString("- requiredFacts: ")
		builder.WriteString(strings.Join(blueprint.Inputs.RequiredFacts, ", "))
		builder.WriteByte('\n')
		builder.WriteString(fmt.Sprintf("- evidenceCount: %d\n\n", len(blueprint.Evidence)))
	}
	return builder.String()
}

func reasoningReport(graph BlueprintGraph, review *BlueprintReview) string {
	var builder strings.Builder
	builder.WriteString("# Stage 2 Reasoning Validation Report\n\n")
	builder.WriteString(fmt.Sprintf("- nodes: %d\n", len(graph.Nodes)))
	builder.WriteString(fmt.Sprintf("- edges: %d\n", len(graph.Edges)))
	builder.WriteString(fmt.Sprintf("- findings: %d\n", len(review.Findings)))
	builder.WriteString(fmt.Sprintf("- questions: %d\n\n", len(review.Questions)))
	for _, finding := range review.Findings {
		builder.WriteString("## ")
		builder.WriteString(finding.ID)
		builder.WriteByte('\n')
		builder.WriteString("- 蓝图: ")
		builder.WriteString(finding.BlueprintID)
		builder.WriteByte('\n')
		builder.WriteString("- 结论: ")
		builder.WriteString(finding.Summary)
		builder.WriteString("\n\n")
	}
	return builder.String()
}

func decisionLog(decisions []Decision) string {
	var builder strings.Builder
	builder.WriteString("# Stage 2 Decision Log\n\n")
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
