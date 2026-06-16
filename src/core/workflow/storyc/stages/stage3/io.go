package stage3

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

func writeFinalOutputs(dirs map[string]string, graph GraphView, output *EventOutput, review *EventReview, decisions []Decision) error {
	normalizeOutput(output, review, &decisions)
	if err := writeJSON(filepath.Join(dirs["graph"], "graph_view.json"), graph); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dirs["events"], "event_drafts.json"), output.Events); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dirs["review"], "validation_report.md"), []byte(validationReport(output.Events, review)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dirs["review"], "branch_evidence_report.md"), []byte(branchEvidenceReport(output.Events)), 0o644); err != nil {
		return err
	}
	questions := append([]Question{}, output.Questions...)
	questions = append(questions, review.Questions...)
	if err := writeJSON(filepath.Join(dirs["questions"], "open_questions.json"), questions); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dirs["decisions"], "confirmed_decisions.json"), decisions); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dirs["decisions"], "decision_log.md"), []byte(decisionLog(decisions)), 0o644)
}

func normalizeOutput(output *EventOutput, review *EventReview, decisions *[]Decision) {
	if output.Events == nil {
		output.Events = []EventDraft{}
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
	if *decisions == nil {
		*decisions = []Decision{}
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

func parseBlueprintsYAML(text string) []Blueprint {
	var blueprints []Blueprint
	lines := strings.Split(text, "\n")
	var current *Blueprint
	var currentExit *BlueprintExit
	var currentEvidence *Evidence
	section := ""
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if line == "-" {
			if raw == "-" {
				blueprints = append(blueprints, Blueprint{})
				current = &blueprints[len(blueprints)-1]
				section = ""
				currentExit = nil
				currentEvidence = nil
				continue
			}
			switch section {
			case "exits":
				current.Exits = append(current.Exits, BlueprintExit{})
				currentExit = &current.Exits[len(current.Exits)-1]
			case "evidence":
				current.Evidence = append(current.Evidence, Evidence{})
				currentEvidence = &current.Evidence[len(current.Evidence)-1]
			}
			continue
		}
		if current == nil {
			continue
		}
		if line == "from:" || line == "requiredFacts:" || line == "lines:" {
			continue
		}
		if strings.HasSuffix(line, ":") && !strings.Contains(line, " ") {
			section = strings.TrimSuffix(line, ":")
			currentExit = nil
			currentEvidence = nil
			continue
		}
		switch section {
		case "entry":
			if strings.HasPrefix(line, "- ") {
				current.Entry.From = append(current.Entry.From, unquote(strings.TrimSpace(strings.TrimPrefix(line, "- "))))
			}
		case "mustReveal":
			if strings.HasPrefix(line, "- ") {
				current.MustReveal = append(current.MustReveal, unquote(strings.TrimSpace(strings.TrimPrefix(line, "- "))))
			}
		case "mustNotReveal":
			if strings.HasPrefix(line, "- ") {
				current.MustNotReveal = append(current.MustNotReveal, unquote(strings.TrimSpace(strings.TrimPrefix(line, "- "))))
			}
		case "inputs":
			if strings.HasPrefix(line, "- ") {
				current.Inputs.RequiredFacts = append(current.Inputs.RequiredFacts, unquote(strings.TrimSpace(strings.TrimPrefix(line, "- "))))
			}
		case "exits":
			if currentExit != nil {
				assignExitField(currentExit, line)
			}
		case "evidence":
			if currentEvidence != nil {
				assignEvidenceField(currentEvidence, line)
			}
		default:
			assignBlueprintField(current, line)
		}
	}
	return blueprints
}

func assignBlueprintField(blueprint *Blueprint, line string) {
	key, value, ok := strings.Cut(line, ":")
	if !ok {
		return
	}
	value = unquote(strings.TrimSpace(value))
	switch strings.TrimSpace(key) {
	case "id":
		blueprint.ID = value
	case "title":
		blueprint.Title = value
	case "type":
		blueprint.Type = value
	case "purpose":
		blueprint.Purpose = value
	case "coreConflict":
		blueprint.CoreConflict = value
	case "status":
		blueprint.Status = value
	}
}

func assignExitField(exit *BlueprintExit, line string) {
	key, value, ok := strings.Cut(line, ":")
	if !ok {
		return
	}
	value = unquote(strings.TrimSpace(value))
	switch strings.TrimSpace(key) {
	case "id":
		exit.ID = value
	case "to":
		exit.To = value
	case "meaning":
		exit.Meaning = value
	case "condition":
		exit.Condition = value
	case "blocksStory":
		exit.BlocksStory = value == "true"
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

func validationReport(events []EventDraft, review *EventReview) string {
	var builder strings.Builder
	builder.WriteString("# Stage 3 Validation Report\n\n")
	builder.WriteString(fmt.Sprintf("- events: %d\n", len(events)))
	builder.WriteString(fmt.Sprintf("- findings: %d\n", len(review.Findings)))
	builder.WriteString(fmt.Sprintf("- questions: %d\n\n", len(review.Questions)))
	for _, finding := range review.Findings {
		builder.WriteString("## ")
		builder.WriteString(finding.ID)
		builder.WriteByte('\n')
		builder.WriteString("- 事件: ")
		builder.WriteString(finding.EventID)
		builder.WriteByte('\n')
		builder.WriteString("- 结论: ")
		builder.WriteString(finding.Summary)
		builder.WriteString("\n\n")
	}
	return builder.String()
}

func branchEvidenceReport(events []EventDraft) string {
	var builder strings.Builder
	builder.WriteString("# Stage 3 Branch Evidence Report\n\n")
	for _, event := range events {
		builder.WriteString("## ")
		builder.WriteString(event.ID)
		builder.WriteByte('\n')
		builder.WriteString("- blueprint: ")
		builder.WriteString(event.BlueprintID)
		builder.WriteByte('\n')
		builder.WriteString(fmt.Sprintf("- evidenceCount: %d\n", len(event.Evidence)))
		if event.InheritsExitID != "" {
			builder.WriteString("- inheritsExit: ")
			builder.WriteString(event.InheritsExitID)
			builder.WriteByte('\n')
		}
		builder.WriteByte('\n')
	}
	return builder.String()
}

func decisionLog(decisions []Decision) string {
	var builder strings.Builder
	builder.WriteString("# Stage 3 Decision Log\n\n")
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
