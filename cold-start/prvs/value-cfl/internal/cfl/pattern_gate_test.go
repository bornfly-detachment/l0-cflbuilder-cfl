package cfl

import (
	"testing"
	"time"
)

func TestPatternGateClassifiesLLMHookAsL2AndConcretizes(t *testing.T) {
	out, verdict, err := EvalPatternGate(PatternGateInput{
		Where:   map[string]any{"project": "judge-test"},
		LLMCall: &LLMHookCall{Provider: "openai", ModelID: "gpt-test", Prompt: "turn this into a concrete Pattern", PromptHash: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
	}, time.Now())
	if err != nil || verdict != "pass" {
		t.Fatalf("verdict=%s err=%v out=%#v", verdict, err, out)
	}
	if out.Level != "L2" || out.HookAction != "allow" || !out.PatternValid {
		t.Fatalf("unexpected output: %#v", out)
	}
	if out.ConcretizedPattern["from"] == nil || out.ConcretizedPattern["what"] == nil || out.ConcretizedPattern["when"] == nil {
		t.Fatalf("missing concretized pattern fields: %#v", out.ConcretizedPattern)
	}
	if len(out.InformationConcreteDelta) == 0 {
		t.Fatalf("expected concrete delta")
	}
}

func TestPatternGateBlocksInvalidPatternFormat(t *testing.T) {
	out, verdict, err := EvalPatternGate(PatternGateInput{Pattern: map[string]any{"from": "local-file"}, RequireFull: true}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if verdict != "fail" || out.HookAction != "block" || out.PatternValid {
		t.Fatalf("expected block: %#v", out)
	}
}

func TestPatternGateClassifiesCFLDeclaredLayer(t *testing.T) {
	out, verdict, err := EvalPatternGate(PatternGateInput{Pattern: map[string]any{
		"from":  map[string]any{"type": "cfl", "cfl_id": "r-cfl", "layer": "L1", "cert": "sha256:cert"},
		"when":  int64(1),
		"where": map[string]any{"project": "judge-test"},
		"what":  map[string]any{"claim": "validated relation"},
	}, RequireFull: true}, time.Now())
	if err != nil || verdict != "pass" {
		t.Fatalf("verdict=%s err=%v out=%#v", verdict, err, out)
	}
	if out.Level != "L1" {
		t.Fatalf("level=%s", out.Level)
	}
}
