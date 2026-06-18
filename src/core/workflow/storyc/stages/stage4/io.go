package stage4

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
	if err := writeJSON(filepath.Join(dirs["events"], "event_groups.json"), output.EventGroups); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dirs["review"], "validation_report.md"), []byte(validationReport(output.EventGroups, review)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dirs["review"], "branch_evidence_report.md"), []byte(branchEvidenceReport(output.EventGroups)), 0o644); err != nil {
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
	if output.EventGroups == nil {
		output.EventGroups = []EventGroup{}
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
		if value.IsNil() {
			prefix := strings.Repeat(" ", indent)
			if key != "" {
				buffer.WriteString(prefix)
				buffer.WriteString(key)
				buffer.WriteString(":")
			}
			buffer.WriteString(" null\n")
			return
		}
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

func validationReport(groups []EventGroup, review *EventReview) string {
	var builder strings.Builder
	builder.WriteString("# Stage 4 Validation Report\n\n")
	builder.WriteString(fmt.Sprintf("- eventGroups: %d\n", len(groups)))
	builder.WriteString(fmt.Sprintf("- eventNodes: %d\n", countEventNodes(groups)))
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

func branchEvidenceReport(groups []EventGroup) string {
	var builder strings.Builder
	builder.WriteString("# Stage 4 Branch Evidence Report\n\n")
	for _, group := range groups {
		builder.WriteString("## ")
		builder.WriteString(group.ID)
		builder.WriteByte('\n')
		builder.WriteString("- blueprint: ")
		builder.WriteString(group.BlueprintID)
		builder.WriteByte('\n')
		builder.WriteString(fmt.Sprintf("- evidenceCount: %d\n", len(group.Evidence)))
		builder.WriteString(fmt.Sprintf("- nodes: %d\n", len(group.Nodes)))
		builder.WriteString(fmt.Sprintf("- randomBranches: %d\n", len(group.RandomBranches)))
		for _, node := range group.Nodes {
			builder.WriteString("  - node: ")
			builder.WriteString(node.ID)
			builder.WriteString(" outcomes=")
			builder.WriteString(enabledOutcomeNames(node.Outcomes))
			builder.WriteByte('\n')
		}
		builder.WriteByte('\n')
	}
	return builder.String()
}

func countEventNodes(groups []EventGroup) int {
	count := 0
	for _, group := range groups {
		count += len(group.Nodes)
	}
	return count
}

func enabledOutcomeNames(outcomes NodeOutcomes) string {
	names := []string{}
	if outcomes.GreatSuccess.Enabled {
		names = append(names, "greatSuccess")
	}
	if outcomes.Success.Enabled {
		names = append(names, "success")
	}
	if outcomes.Failure.Enabled {
		names = append(names, "failure")
	}
	if outcomes.GreatFailure.Enabled {
		names = append(names, "greatFailure")
	}
	return strings.Join(names, ",")
}

func decisionLog(decisions []Decision) string {
	var builder strings.Builder
	builder.WriteString("# Stage 4 Decision Log\n\n")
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
