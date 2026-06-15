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
	return os.WriteFile(filepath.Join(dirs["material_pack"], "validation_report.md"), []byte(validationReport(pack)), 0o644)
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
