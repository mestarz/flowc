package stage1

import "testing"

func TestUnmarshalAgentJSONNormalizesSingleEvidenceObject(t *testing.T) {
	raw := `{
		"chunkId": "chunk-1",
		"characters": [{
			"name": "薇蕾塔",
			"summary": "不能被写成普通求救者",
			"evidence": {
				"text": "薇蕾塔不能被写成普通求救者",
				"source": "source.md",
				"lines": 12,
				"confidence": "high"
			},
			"confidence": "high"
		}]
	}`

	var output SplitOutput
	if err := unmarshalAgentJSON(raw, &output); err != nil {
		t.Fatal(err)
	}
	if len(output.Characters[0].Evidence) != 1 {
		t.Fatalf("evidence count = %d, want 1", len(output.Characters[0].Evidence))
	}
	lines := output.Characters[0].Evidence[0].Lines
	if len(lines) != 2 || lines[0] != 12 || lines[1] != 12 {
		t.Fatalf("lines = %#v, want [12 12]", lines)
	}
}

func TestUnmarshalAgentJSONNormalizesOneItemLinesArray(t *testing.T) {
	raw := `{
		"findings": [],
		"conflicts": [],
		"questions": [{
			"id": "q1",
			"question": "是否确认？",
			"recommendation": "确认",
			"reason": "材料不确定",
			"impact": ["canonFacts"],
			"evidence": [{
				"text": "待确认",
				"source": "source.md",
				"lines": [7],
				"confidence": "medium"
			}],
			"blockedFields": ["canonFacts"]
		}]
	}`

	var output ReviewOutput
	if err := unmarshalAgentJSON(raw, &output); err != nil {
		t.Fatal(err)
	}
	lines := output.Questions[0].Evidence[0].Lines
	if len(lines) != 2 || lines[0] != 7 || lines[1] != 7 {
		t.Fatalf("lines = %#v, want [7 7]", lines)
	}
}
