package stage3

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"storyc/core/agent"
)

type fakeAgent struct{}

func (a fakeAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	if strings.Contains(req.Prompt, "审查 Stage 3") {
		return &agent.TaskResult{LastMessage: "RESULT: pass"}, nil
	}
	if strings.Contains(req.Prompt, "请基于 Goal、审查结果和历史轮次决定下一步循环动作") {
		return &agent.TaskResult{LastMessage: "DECISION: done"}, nil
	}
	data := stage3EventOutputFixture()
	return &agent.TaskResult{LastMessage: data}, os.WriteFile(filepath.Join(req.OutputDir, "event_output.json"), []byte(data), 0o644)
}

func (a fakeAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func TestRunWritesStage3Outputs(t *testing.T) {
	dir := t.TempDir()
	writeStage2Fixture(t, dir)

	result, err := Run(context.Background(), Request{
		WorkDir: dir,
		Agent:   fakeAgent{},
	})
	if err != nil {
		t.Fatal(err)
	}

	assertFileContains(t, result.EventGroupsPath, `EG_BP_001`)
	assertFileContains(t, result.GraphViewPath, `"nodes"`)
	assertFileContains(t, result.BranchEvidencePath, `evidenceCount: 1`)
	assertFileContains(t, filepath.Join(dir, ".storyc", "runs", WorkflowID, "round_001", "loop_decision.md"), `DECISION: done`)
}

func stage3EventOutputFixture() string {
	return `{
		"eventGroups": [{
			"id": "EG_BP_001",
			"blueprintId": "BP_001",
			"title": "公开审判事件群",
			"type": "major_event",
			"summary": "玩家进入公开审判。",
			"entryNodeId": "EV_BP_001_01",
			"participants": [{"id":"npc_violetta","name":"薇蕾塔","role":"被审判者","required":true}],
			"nodes": [{
				"id": "EV_BP_001_01",
				"title": "公开审判现场",
				"type": "entry",
				"summary": "玩家进入公开审判。",
				"playerQuestion": "是否介入？",
				"participants": ["npc_violetta"],
				"slots": [],
				"outcomes": {
					"greatSuccess": {"enabled":true,"nextNodeId":"EV_BP_001_02","effectText":"薇蕾塔更信任玩家。","branchMeaning":"强势介入"},
					"success": {"enabled":true,"nextNodeId":"EV_BP_001_02","effectText":"审判正常推进。","branchMeaning":"介入成功"},
					"failure": {"enabled":true,"nextNodeId":"EV_BP_001_02","effectText":"教会开始怀疑玩家。","branchMeaning":"带着代价推进"},
					"greatFailure": {"enabled":false,"nextNodeId":"","effectText":"本节点不会大失败。","branchMeaning":""}
				},
				"optional": false,
				"impact": "建立主冲突",
				"status": "ready",
				"evidence": [{"text":"公开审判","source":"blueprint","lines":[1,1],"confidence":"high"}]
			}, {
				"id": "EV_BP_001_02",
				"title": "证据呈现",
				"type": "resolution",
				"summary": "玩家推进证据。",
				"playerQuestion": "如何收束审判？",
				"participants": ["npc_violetta"],
				"slots": [],
				"outcomes": {
					"greatSuccess": {"enabled":true,"nextNodeId":"","effectText":"获得额外支持。","branchMeaning":"大成功收束"},
					"success": {"enabled":true,"nextNodeId":"","effectText":"审判完成。","branchMeaning":"成功收束"},
					"failure": {"enabled":true,"nextNodeId":"","effectText":"审判完成但留下怀疑。","branchMeaning":"失败收束"},
					"greatFailure": {"enabled":true,"nextNodeId":"","effectText":"审判完成但关系严重受损。","branchMeaning":"大失败收束"}
				},
				"optional": false,
				"impact": "完成事件群",
				"status": "ready",
				"evidence": []
			}],
			"randomBranches": [{"id":"RB_BP_001_witness","nodeId":"EV_BP_001_02","weight":1,"triggerText":"证人临时动摇。"}],
			"successOutcomeText": "审判向玩家有利方向推进。",
			"failureOutcomeText": "审判仍推进，但留下关系代价。",
			"status": "ready",
			"evidence": [{"text":"公开审判","source":"blueprint","lines":[1,1],"confidence":"high"}],
			"affectsMainBranch": true,
			"sourceBlueprintPath": ".storyc/stage2/blueprints/events/BP_001.md"
		}],
		"questions": []
	}`
}

func writeStage2Fixture(t *testing.T, dir string) {
	t.Helper()
	blueprintDir := filepath.Join(dir, ".storyc", "stage2", "blueprints")
	if err := os.MkdirAll(blueprintDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blueprintDir, "narrative_blueprint.md"), []byte(stage2BlueprintFixture()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func stage2BlueprintFixture() string {
	return `# Narrative Blueprint

id: BP_001
title: 公开审判
type: major_event
scope:
  summary: 玩家第一次面对公开审判。
coreConflict: 净化审判
evidence:
  - source: source.md
    note: 公开审判
`
}

func assertFileContains(t *testing.T, path string, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), want) {
		t.Fatalf("%s does not contain %q\n%s", path, want, string(data))
	}
}
