package main

import (
	"context"
	"testing"
	"time"
)

func TestLayerClassifierSeedCorpus(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []string
	}{
		{"l0 math true", "2+2=4", []string{"L0"}},
		{"l0 math false still deterministic", "2+2=5", []string{"L0"}},
		{"l0 bool", "true", []string{"L0"}},
		{"l0 hash", "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", []string{"L0"}},
		{"l0 json syntax", `{"a":1}`, []string{"L0"}},
		{"l1 metric comparative", "GoFiber 性能比 Echo 好", []string{"L1"}},
		{"l1 numeric metric", "用户在暗色模式下 retention 比浅色高 12%", []string{"L1"}},
		{"l1 p99", "p99 延迟 250ms", []string{"L1"}},
		{"l1 qps", "QPS 1000 持续 24 小时", []string{"L1"}},
		{"l1 hit rate", "命中率 87%", []string{"L1"}},
		{"l1 human factual", "我是人，我是碳基生命", []string{"L1"}},
		{"l1 city factual", "北京是中国城市", []string{"L1"}},
		{"l1 file factual", "这个文件路径是 src/main.go", []string{"L1"}},
		{"l2 imperative", "把 src/foo.go 拆开", []string{"L2"}},
		{"l2 aesthetic", "这段代码不够优雅", []string{"L2"}},
		{"l2 subjective comparative", "我觉得 GoFiber 更好", []string{"L2"}},
		{"l2 vague better", "GoFiber 更好", []string{"L2"}},
		{"l2 token request no result", "评估前面这段文字的 Token数量", []string{"L2"}},
		{"mixed", "把 src/foo.go 拆开。GoFiber 性能比 Echo 好。2+2=4。这段代码不够优雅。p99 延迟 250ms。", []string{"L2", "L1", "L0", "L2", "L1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := classifyInputWithLLM(context.Background(), tc.input, nil)
			if got, want := len(v.Segments), len(tc.want); got != want {
				t.Fatalf("segment count got %d want %d: %#v", got, want, v.Segments)
			}
			for i, want := range tc.want {
				if got := v.Segments[i].Layer; got != want {
					t.Fatalf("segment %d got %s want %s: reason=%s evidence=%#v", i, got, want, v.Segments[i].Reason, v.Segments[i].Evidence)
				}
				if want == "L0" && v.Segments[i].RuleStrength != 1.0 {
					t.Fatalf("L0 rule_strength got %v want 1.0", v.Segments[i].RuleStrength)
				}
				if want == "L1" && v.Segments[i].RuleStrength < 0.95 {
					t.Fatalf("L1 rule_strength got %v want >= .95", v.Segments[i].RuleStrength)
				}
			}
		})
	}
}

func TestFeedbackMismatchIsTrainingSignal(t *testing.T) {
	v := classifyInputWithLLM(context.Background(), "GoFiber 更好", nil)
	m := compareFeedback(v, []ExpectedSegment{{Text: "GoFiber 更好", Layer: "L1"}})
	if len(m) != 1 {
		t.Fatalf("expected one mismatch, got %d", len(m))
	}
	if m[0].Predicted != "L2" || m[0].Expected != "L1" {
		t.Fatalf("unexpected mismatch: %#v", m[0])
	}
}

func TestFeedbackMismatchBecomesQualificationCandidate(t *testing.T) {
	v := classifyInputWithLLM(context.Background(), "GoFiber 更好", nil)
	entry := FeedbackEntry{
		At:         time.Date(2026, 5, 19, 10, 3, 38, 0, time.UTC),
		InputSHA:   v.InputSHA,
		Input:      "GoFiber 更好",
		Predicted:  v,
		Expected:   []ExpectedSegment{{Text: "GoFiber 更好", Layer: "L1"}},
		Mismatches: compareFeedback(v, []ExpectedSegment{{Text: "GoFiber 更好", Layer: "L1"}}),
		Note:       "real feedback should become qualification candidate",
		Operator:   "test",
	}
	cases := qualificationCandidatesFromFeedback(entry)
	if len(cases) != 1 {
		t.Fatalf("got %d candidates want 1", len(cases))
	}
	c := cases[0]
	if c.Source["kind"] != "feedback" {
		t.Fatalf("source kind got %q", c.Source["kind"])
	}
	if c.LayerFocus != "L1" || c.MustInclude[0] != "L1" || c.MustNotInclude[0] != "L2" {
		t.Fatalf("candidate does not preserve expected/predicted boundary: %#v", c)
	}
	if c.AdmissionWeight == "" || c.Input == "" || c.ExpectedBehavior == "" {
		t.Fatalf("candidate missing admission fields: %#v", c)
	}
}

func TestPatternConstructionPrecedesVerdict(t *testing.T) {
	v := classifyInputWithLLM(context.Background(), "GoFiber 性能比 Echo 好。2+2=4。", nil)
	if v.InputPattern.PatternRef == "" {
		t.Fatalf("input pattern_ref missing")
	}
	if len(v.Relations) < len(v.Segments) {
		t.Fatalf("expected relation graph edges, got %d for %d segments", len(v.Relations), len(v.Segments))
	}
	for i, seg := range v.Segments {
		if seg.Pattern.PatternRef == "" {
			t.Fatalf("segment %d pattern_ref missing", i)
		}
		if len(seg.Evidence) == 0 || seg.Evidence[0].Kind != "pattern_construction" {
			t.Fatalf("segment %d first evidence should be pattern construction, got %#v", i, seg.Evidence)
		}
	}
}

func TestRuleStrengthCompatibilityAlias(t *testing.T) {
	v := classifyInputWithLLM(context.Background(), "2+2=4。GoFiber 性能比 Echo 好", nil)
	for i, seg := range v.Segments {
		if seg.RuleStrength == 0 {
			t.Fatalf("segment %d missing rule_strength", i)
		}
		if seg.Confidence != seg.RuleStrength {
			t.Fatalf("segment %d compatibility confidence=%v rule_strength=%v", i, seg.Confidence, seg.RuleStrength)
		}
		for j, ev := range seg.Evidence {
			if ev.RuleStrength == 0 {
				t.Fatalf("segment %d evidence %d missing rule_strength", i, j)
			}
			if ev.Confidence != ev.RuleStrength {
				t.Fatalf("segment %d evidence %d compatibility confidence=%v rule_strength=%v", i, j, ev.Confidence, ev.RuleStrength)
			}
		}
	}
}

func TestHumanInputPatternSource(t *testing.T) {
	v := classifyInputWithLLM(context.Background(), "人主动输入的信息属于候选 Pattern", nil)
	if got := v.InputPattern.From["type"]; got != "human" {
		t.Fatalf("input pattern from.type got %v want human; pattern=%#v", got, v.InputPattern)
	}
	if got := v.InputPattern.Metadata["origin"]; got != "human" {
		t.Fatalf("input pattern metadata.origin got %v want human", got)
	}
	if got := v.InputPattern.Metadata["qualification"]; got != "candidate" {
		t.Fatalf("input pattern qualification got %v want candidate", got)
	}
	if got := v.InputPattern.Metadata["constructed_by"]; got != "value-layer-classifier-cfl" {
		t.Fatalf("constructed_by got %v", got)
	}
}
