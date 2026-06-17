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
				"content": "审判厅的门被推开时，火把光先落在薇蕾塔脚边。她站在石阶下，手腕束带被磨出深色痕迹，旁听席的低语像潮水一样压过来。主审神父没有立刻开口，只把卷宗压在掌心下，等玩家看清守卫的位置、证人的表情和书记官已经蘸满墨水的笔。这个节点要呈现公开审判开场的压迫感，说明玩家介入前已经能察觉现场被教会控制，也给后续对白和过场动画留下薇蕾塔孤立、群众摇摆、主审试探的演出空间。",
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
				"content": "玩家把证据推到桌面中央时，审判厅里短暂安静下来。书记官停笔，旁听席有人伸长脖子，也有人立刻看向主审神父，想知道这份材料会不会被当场压下。薇蕾塔没有急着辩解，只盯着证据边角，像是在确认自己终于不再独自承受指控。这个节点用于表现证据改变现场重心的瞬间：教会仍握有程序优势，但玩家已经制造出公开质疑的裂缝，后续可以扩展成证人对白、神父反击或群众态度变化的动画桥段。",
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
