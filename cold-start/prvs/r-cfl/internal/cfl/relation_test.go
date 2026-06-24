package cfl

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestTemporalOrder(t *testing.T) {
	strict := true
	out, verdict, err := EvalTemporalOrder(TemporalInput{Strict: &strict, Events: []TemporalEvent{{ID: "a", Ts: 1}, {ID: "b", Ts: 2}, {ID: "c", Ts: 2}, {ID: "d", Ts: 1}}}, time.Now())
	if err != nil || verdict != "fail" || len(out.Violations) != 2 || out.Violations[0].Reason != "duplicate_ts" || out.Violations[1].Reason != "backdate" {
		t.Fatalf("temporal out=%#v verdict=%s err=%v", out, verdict, err)
	}
	loose := false
	out, verdict, _ = EvalTemporalOrder(TemporalInput{Strict: &loose, Events: []TemporalEvent{{ID: "a", Ts: 1}, {ID: "b", Ts: 1}}}, time.Now())
	if verdict != "pass" || len(out.Violations) != 0 {
		t.Fatalf("non-strict should pass: %#v", out)
	}
}

func TestHashChain(t *testing.T) {
	r1 := map[string]any{"id": "1", "prev_hash": "", "payload": "a"}
	r1["self_hash"] = sha256Ref(canonicalBytes(r1))
	delete(r1, "self_hash")
	r1["self_hash"] = sha256Ref(canonicalBytes(r1))
	r2 := map[string]any{"id": "2", "prev_hash": r1["self_hash"], "payload": "b"}
	r2["self_hash"] = sha256Ref(canonicalBytes(r2))
	delete(r2, "self_hash")
	r2["self_hash"] = sha256Ref(canonicalBytes(r2))
	out, verdict, err := EvalHashChain(HashChainInput{Records: []map[string]any{r1, r2}}, time.Now())
	if err != nil || verdict != "pass" || len(out.Violations) != 0 {
		t.Fatalf("hash chain pass got %#v %s %v", out, verdict, err)
	}
	r2["prev_hash"] = "sha256:bad"
	out, verdict, _ = EvalHashChain(HashChainInput{Records: []map[string]any{r1, r2}}, time.Now())
	if verdict != "fail" || len(out.Violations) < 1 || out.Violations[0].Reason != "prev_mismatch" {
		t.Fatalf("hash chain fail got %#v", out)
	}
}

func TestCausalLink(t *testing.T) {
	out, verdict, err := EvalCausalLink(CausalInput{Events: []CausalEvent{{ID: "b", Parents: []string{"a"}, Ts: 2}, {ID: "a", Ts: 1}, {ID: "c", Parents: []string{"a"}, Ts: 3}}}, time.Now())
	if err != nil || verdict != "pass" || len(out.TopoOrder) != 3 || out.TopoOrder[0] != "a" {
		t.Fatalf("causal pass got %#v %s %v", out, verdict, err)
	}
	out, verdict, _ = EvalCausalLink(CausalInput{Events: []CausalEvent{{ID: "a", Parents: []string{"b"}}, {ID: "b", Parents: []string{"a"}}, {ID: "c", Parents: []string{"missing"}}}}, time.Now())
	if verdict != "fail" || len(out.Violations) == 0 {
		t.Fatalf("causal fail got %#v", out)
	}
}

func TestAppendOnlyGate(t *testing.T) {
	strict := true
	out, verdict, err := EvalAppendOnlyGate(GateInput{Strict: &strict, Tail: TailState{LastTs: 10, LastSelfHash: "sha256:last"}, KnownIDs: []string{"e2"}, NewEvent: Event{ID: "e2", Ts: 9, PrevHash: "bad", SelfHash: "sha256:new"}}, time.Now())
	if err != nil || verdict != "fail" || len(out.Reasons) != 3 {
		t.Fatalf("gate fail got %#v %s %v", out, verdict, err)
	}
	out, verdict, _ = EvalAppendOnlyGate(GateInput{Tail: TailState{Empty: true}, NewEvent: Event{ID: "first", Ts: 1, PrevHash: "", SelfHash: "sha256:first"}}, time.Now())
	if verdict != "pass" || len(out.Reasons) != 0 {
		t.Fatalf("first append got %#v", out)
	}
}

func TestSpatialEmbed(t *testing.T) {
	out, verdict, err := EvalSpatialEmbed(SpatialInput{SubjectFrom: "l0:sensor", ObjectFrom: "l1:resource"}, time.Now())
	if err != nil || verdict != "deny" || out.SubjectLevel != "L0" || out.ObjectLevel != "L1" {
		t.Fatalf("spatial deny got %#v %s %v", out, verdict, err)
	}
	out, verdict, _ = EvalSpatialEmbed(SpatialInput{SubjectFrom: "bornfly:l2", ObjectFrom: "l0:event"}, time.Now())
	if verdict != "allow" {
		t.Fatalf("l2 should allow l0: %#v", out)
	}
}

func TestDerivationLink(t *testing.T) {
	h := sha256.Sum256([]byte("hello"))
	step1 := Step{Operator: "sha256", Input: b64([]byte("hello")), ExpectedOutput: b64(h[:])}
	step2Actual := []byte(base64.StdEncoding.EncodeToString(h[:]))
	step2 := Step{Operator: "base64-encode", Input: b64(h[:]), ExpectedOutput: b64(step2Actual)}
	out, verdict, err := EvalDerivationLink(DerivationInput{Steps: []Step{step1, step2}}, time.Now())
	if err != nil || verdict != "pass" || out.FailedAt != -1 || len(out.StepResults) != 2 {
		t.Fatalf("derivation pass got %#v %s %v", out, verdict, err)
	}
	bad := step2
	bad.ExpectedOutput = b64([]byte("wrong"))
	out, verdict, _ = EvalDerivationLink(DerivationInput{Steps: []Step{step1, bad}}, time.Now())
	if verdict != "fail" || out.FailedAt != 1 || out.StepResults[1].ActualOutput == "" {
		t.Fatalf("derivation fail got %#v", out)
	}
}

func TestProtocolValidate(t *testing.T) {
	out, verdict, err := EvalProtocolValidate(ProtocolInput{Protocol: "http", Payload: map[string]any{"status_code": 200.0, "headers": map[string]any{"content-type": "application/json"}}, Required: []string{"headers.content-type"}}, time.Now())
	if err != nil || verdict != "pass" || len(out.Violations) != 0 {
		t.Fatalf("protocol pass got %#v %s %v", out, verdict, err)
	}
	out, verdict, _ = EvalProtocolValidate(ProtocolInput{Protocol: "jsonl", Payload: map[string]any{"raw": "{\"a\":1}\nnot-json\n"}}, time.Now())
	if verdict != "fail" || len(out.Violations) != 1 {
		t.Fatalf("protocol jsonl fail got %#v", out)
	}
}

func TestSchemaConsistency(t *testing.T) {
	out, verdict, err := EvalSchemaConsistency(SchemaInput{Records: []SchemaRecord{{CflID: "a1", SchemaName: "A", Fields: []string{"id", "x"}}, {CflID: "a2", SchemaName: "A", Fields: []string{"id", "y"}}, {CflID: "b", SchemaName: "B", Fields: []string{"id"}, Required: []string{"id", "x"}}}, CompatPairs: []CompatPair{{Producer: "A", Consumer: "B"}}}, time.Now())
	if err != nil || verdict != "fail" || len(out.Violations) != 1 || out.Violations[0].Kind != "schema_drift" {
		t.Fatalf("schema drift got %#v %s %v", out, verdict, err)
	}
	out, verdict, _ = EvalSchemaConsistency(SchemaInput{Records: []SchemaRecord{{SchemaName: "Out", Fields: []string{"id", "body"}}, {SchemaName: "In", Fields: []string{"id"}, Required: []string{"id"}}}, CompatPairs: []CompatPair{{Producer: "Out", Consumer: "In"}}}, time.Now())
	if verdict != "pass" {
		t.Fatalf("schema compat got %#v", out)
	}
}

func TestDeterministicTag(t *testing.T) {
	cases := []struct {
		in           DeterministicInput
		tag, verdict string
	}{
		{DeterministicInput{Operator: "sha256"}, "deterministic", "pass"},
		{DeterministicInput{Source: "llm-api:openai", Operator: "sha256"}, "nondeterministic", "pass"},
		{DeterministicInput{RelationKind: "statistical"}, "statistical", "pass"},
		{DeterministicInput{Source: "mystery"}, "unknown", "needs-human"},
	}
	for _, c := range cases {
		out, verdict, err := EvalDeterministicTag(c.in, time.Now())
		if err != nil || out.Tag != c.tag || verdict != c.verdict {
			t.Fatalf("deterministic %#v got %#v %s %v", c.in, out, verdict, err)
		}
	}
}

func TestStatisticalLaw(t *testing.T) {
	zeros := make([]float64, 30)
	out, verdict, err := EvalStatisticalLaw(StatisticalInput{Samples: zeros, Claim: Claim{Kind: "mean_convergence", Target: 0, Epsilon: 1e-9}}, time.Now())
	if err != nil || verdict != "pass" || out.ActualValue != 0 {
		t.Fatalf("mean got %#v %s %v", out, verdict, err)
	}
	x := make([]float64, 30)
	y := make([]float64, 30)
	for i := range x {
		x[i] = float64(i)
		y[i] = float64(i * 2)
	}
	out, verdict, _ = EvalStatisticalLaw(StatisticalInput{Samples: x, Samples2: y, Claim: Claim{Kind: "pearson_correlation", Threshold: 0.999}}, time.Now())
	if verdict != "pass" || out.ActualValue < 0.999 {
		t.Fatalf("pearson got %#v", out)
	}
	cats := []string{}
	for i := 0; i < 30; i++ {
		cats = append(cats, "a", "b")
	}
	out, verdict, _ = EvalStatisticalLaw(StatisticalInput{Categories: cats, Claim: Claim{Kind: "frequency_distribution", Expected: map[string]float64{"a": 0.5, "b": 0.5}, Epsilon: 0}}, time.Now())
	if verdict != "pass" || out.ActualValue != 0 {
		t.Fatalf("frequency got %#v", out)
	}
	out, verdict, _ = EvalStatisticalLaw(StatisticalInput{Samples: []float64{1, 2, 3}, Claim: Claim{Kind: "mean_convergence"}}, time.Now())
	if verdict != "n/a" || out.Detail != "sample_size_below_30" {
		t.Fatalf("small sample got %#v", out)
	}
}

func TestCLIJSON(t *testing.T) {
	payload := []byte(`{"events":[{"id":"a","ts":1},{"id":"b","ts":2}]}`)
	cmd := exec.Command("go", "run", "./cmd/l0-r-temporal-order-cfl")
	cmd.Dir = "../.."
	cmd.Env = append(os.Environ(), "GOCACHE=/private/tmp/r-cfl-go-cache")
	cmd.Stdin = bytes.NewReader(payload)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go run failed: %v output=%s", err, out)
	}
	var resp TemporalOutput
	if err := json.Unmarshal(out, &resp); err != nil || resp.Verdict != "pass" || resp.EventCount != 2 {
		t.Fatalf("bad cli json err=%v out=%s resp=%#v", err, out, resp)
	}
}

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }
