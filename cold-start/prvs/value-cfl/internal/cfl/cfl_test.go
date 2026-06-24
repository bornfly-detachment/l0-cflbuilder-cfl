package cfl

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestL0CoreCFLs(t *testing.T) {
	start := time.Now()
	corr, verdict, err := EvalCorrectness(CorrectnessInput{Metric: "accuracy", Predictions: []string{"yes", "no", "yes"}, GroundTruth: []string{"yes", "yes", "yes"}, Threshold: ptr(0.6)}, start)
	if err != nil || verdict != "pass" || corr.Counts.TP != 2 || corr.MetricValue != 0.666667 {
		t.Fatalf("correctness = %#v verdict=%s err=%v", corr, verdict, err)
	}

	cons, verdict, err := EvalConsumption(ConsumptionInput{ResourceType: "tokens", Before: SnapshotPoint{Value: 10, Ts: 0}, After: SnapshotPoint{Value: 25, Ts: 1_000_000_000}, BudgetCap: ptr(20.0)}, start)
	if err != nil || verdict != "pass" || cons.DeltaAbs != 15 || cons.RatePerSec != 15 {
		t.Fatalf("consumption = %#v %s %v", cons, verdict, err)
	}

	bin, verdict, err := EvalBinary(BinaryInput{Claim: map[string]any{"status": 200.0, "body_size": 10.0}, Predicate: "status == 200 && body_size > 0"}, start)
	if err != nil || verdict != "pass" || !bin.Result {
		t.Fatalf("binary = %#v %s %v", bin, verdict, err)
	}

	roi, verdict, err := EvalCostBenefit(CostBenefitInput{Mode: "total_roi", Cost: 5, Gain: 15, Threshold: ptr(2.0)}, start)
	if err != nil || verdict != "pass" || roi.ROI != 3 {
		t.Fatalf("roi = %#v %s %v", roi, verdict, err)
	}

	testOut, verdict, err := EvalTestExecution(TestExecutionInput{Scope: "result", Actual: "ok", Expected: "ok"}, start)
	if err != nil || verdict != "pass" || testOut.PassedCases != 1 {
		t.Fatalf("test execution = %#v %s %v", testOut, verdict, err)
	}

	format, verdict, err := EvalFormat(FormatInput{Bytes: RawBytes(`{"name":"v","count":2}`), Schema: `{"type":"object","required":["name"],"properties":{"count":{"type":"number"}}}`, SchemaLang: "json-schema-draft-07"}, start)
	if err != nil || verdict != "pass" || !format.Valid {
		t.Fatalf("format = %#v %s %v", format, verdict, err)
	}

	hash, verdict, err := EvalHash(HashInput{Mode: "compute", Bytes: RawBytes("test")}, start)
	if err != nil || verdict != "pass" || hash.ComputedHash != "sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08" {
		t.Fatalf("hash = %#v %s %v", hash, verdict, err)
	}

	key, verdict, err := EvalSignature(SignatureInput{Mode: "keygen", Seed: "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"}, start)
	if err != nil || verdict != "pass" || key.PubKey == "" {
		t.Fatalf("keygen = %#v %s %v", key, verdict, err)
	}
	sig, _, err := EvalSignature(SignatureInput{Mode: "sign", PrivKey: key.PrivKey, Message: RawBytes("hello")}, start)
	if err != nil {
		t.Fatal(err)
	}
	valid, verdict, err := EvalSignature(SignatureInput{Mode: "verify", PubKey: key.PubKey, Signature: sig.Signature, Message: RawBytes("hello")}, start)
	if err != nil || verdict != "pass" || !valid.Valid {
		t.Fatalf("verify = %#v %s %v", valid, verdict, err)
	}
}

func TestConstructionConstitutionCFL(t *testing.T) {
	out, verdict, err := EvalConstructionConstitution(ConstructionConstitutionInput{
		MaxMarkdownLines:           200,
		MaxPatternCoreValueChars:   100,
		MaxSameFailureAttempts:     3,
		MaxFeedbackSilenceSeconds:  60,
		RequiredFailureFeedbackDir: "bottom_up",
		TimeoutBugAnalysisRequired: []string{"network", "control_component_fault", "relation_blocked"},
	}, time.Now())
	if err != nil || verdict != "pass" || out.Verdict != "pass" || len(out.Violations) != 0 {
		t.Fatalf("construction constitution got out=%+v verdict=%s err=%v", out, verdict, err)
	}

	out, verdict, err = EvalConstructionConstitution(ConstructionConstitutionInput{
		MaxMarkdownLines:           201,
		MaxPatternCoreValueChars:   100,
		MaxSameFailureAttempts:     4,
		MaxFeedbackSilenceSeconds:  120,
		RequiredFailureFeedbackDir: "retry",
		TimeoutBugAnalysisRequired: []string{"network"},
	}, time.Now())
	if err != nil || verdict != "fail" || len(out.Violations) == 0 {
		t.Fatalf("construction constitution fail got out=%+v verdict=%s err=%v", out, verdict, err)
	}
}

func TestL1CFLs(t *testing.T) {
	start := time.Now()
	dir := t.TempDir()
	budget, verdict, err := EvalBudget(BudgetInput{Op: "allocate", TaskID: "t1", Resource: "time_ms", BudgetCap: 100, StatePath: filepath.Join(dir, "budget.json")}, start)
	if err != nil || verdict != "pass" || budget.Phase != "fresh" {
		t.Fatalf("budget allocate = %#v %s %v", budget, verdict, err)
	}
	budget, verdict, err = EvalBudget(BudgetInput{Op: "consume", TaskID: "t1", Resource: "time_ms", DeltaConsume: 90, StatePath: filepath.Join(dir, "budget.json")}, start)
	if err != nil || verdict != "warn" || budget.Phase != "approaching" {
		t.Fatalf("budget consume = %#v %s %v", budget, verdict, err)
	}

	events := filepath.Join(dir, "events.jsonl")
	if err := os.WriteFile(events, []byte("{\"ts\":1,\"kind\":\"a\",\"value\":2}\n{\"ts\":2,\"kind\":\"b\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pout, verdict, err := EvalPerceiver(PerceiverInput{EventSource: events, SourceFormat: "jsonl", ObservationSchema: struct {
		Fields []ObservationField `json:"fields"`
	}{Fields: []ObservationField{{Name: "kind", JsonPath: "kind", Type: "string", Required: true}}}}, start)
	if err != nil || verdict != "pass" || pout.TotalCount != 2 || len(pout.Observations) != 2 {
		t.Fatalf("perceiver = %#v %s %v", pout, verdict, err)
	}

	eval, verdict, err := EvalEvaluator(EvaluatorInput{Observations: []map[string]any{{"score": 2.0}, {"score": 0.0}}, Rules: []EvalRule{{ID: "positive", Predicate: "score > 0", Score: 1, Weight: 1}}, Aggregation: "mean", Threshold: ptr(0.5)}, start)
	if err != nil || verdict != "pass" || eval.AggregateScore != 0.5 {
		t.Fatalf("evaluator = %#v %s %v", eval, verdict, err)
	}

	dev, verdict, err := EvalDeviation(DeviationInput{Current: map[string]float64{"a": 3}, Reference: map[string]float64{"a": 1}, WarnThreshold: 1, FailThreshold: 3}, start)
	if err != nil || verdict != "warn" || dev.Direction != "positive" {
		t.Fatalf("deviation = %#v %s %v", dev, verdict, err)
	}

	info, verdict, err := EvalInfo(InfoInput{Metric: "entropy", Base: "bit", Distribution: map[string]float64{"h": 0.5, "t": 0.5}}, start)
	if err != nil || verdict != "pass" || info.Value != 1 {
		t.Fatalf("info = %#v %s %v", info, verdict, err)
	}

	align, verdict, err := EvalAlign(AlignInput{Metric: "tag_overlap", ActionTags: []string{"go", "cfl"}, GoalTags: []string{"go", "value"}, Threshold: ptr(0.5)}, start)
	if err != nil || verdict != "pass" || align.Score != 0.5 {
		t.Fatalf("align = %#v %s %v", align, verdict, err)
	}

	rank, verdict, err := EvalRank(RankInput{Candidates: []Candidate{{ID: "a", Scores: map[string]float64{"v": 1}}, {ID: "b", Scores: map[string]float64{"v": 2}}}, Criteria: []Criterion{{Key: "v", Direction: "desc", Weight: 1}}}, start)
	if err != nil || verdict != "pass" || rank.RankedIDs[0] != "b" {
		t.Fatalf("rank = %#v %s %v", rank, verdict, err)
	}

	rel, verdict, err := EvalRelevance(RelevanceInput{Algorithm: "keyword_overlap", Query: []string{"value", "go"}, Item: []string{"go", "suite"}, Threshold: ptr(0.5)}, start)
	if err != nil || verdict != "pass" || rel.Score != 0.5 {
		t.Fatalf("relevance = %#v %s %v", rel, verdict, err)
	}

	opt, verdict, err := EvalOptimality(OptimalityInput{Direction: "maximize", ChosenScore: 8, OptimalScore: 10, Threshold: ptr(0.7)}, start)
	if err != nil || verdict != "pass" || opt.OptimalityScore != 0.8 {
		t.Fatalf("optimality = %#v %s %v", opt, verdict, err)
	}

	constitution, verdict, err := EvalRewardConstitution(RewardConstitutionInput{Action: map[string]any{"safe": true}, Constitution: []ConstitutionRule{{ID: "safe", Predicate: "safe == true", Severity: "error"}}}, start)
	if err != nil || verdict != "pass" || constitution.ComplianceScore != 1 {
		t.Fatalf("rw constitution = %#v %s %v", constitution, verdict, err)
	}

	op, verdict, err := EvalOpportunity(OpportunityInput{Chosen: struct {
		ID            string  `json:"id"`
		ExpectedValue float64 `json:"expected_value"`
		ActualValue   float64 `json:"actual_value"`
	}{ID: "a", ExpectedValue: 10}, Alternatives: []struct {
		ID            string  `json:"id"`
		ExpectedValue float64 `json:"expected_value"`
	}{{ID: "b", ExpectedValue: 12}}}, start)
	if err != nil || verdict != "fail" || op.OpportunityCost != 2 {
		t.Fatalf("opportunity = %#v %s %v", op, verdict, err)
	}
}

func TestL2AndMetaCFLs(t *testing.T) {
	start := time.Now()
	dir := t.TempDir()
	emp, verdict, err := EvalEmpirical(EmpiricalInput{ExperimentType: "extreme_case", BoundaryCases: []struct {
		Description    string         `json:"description"`
		Input          map[string]any `json:"input"`
		ExpectedResult string         `json:"expected_result"`
		ActualResult   string         `json:"actual_result"`
	}{{Description: "ok", ExpectedResult: "ok", ActualResult: "ok"}}, PassRateThreshold: 1}, start)
	if err != nil || verdict != "pass" || emp.PassRate != 1 {
		t.Fatalf("empirical = %#v %s %v", emp, verdict, err)
	}

	l2c, verdict, err := EvalL2Constitution(L2ConstitutionInput{Action: map[string]any{"destructive": true}, ConstitutionSnapshotID: "default"}, start)
	if err != nil || verdict != "block" || len(l2c.BlockingClauses) == 0 {
		t.Fatalf("l2 constitution = %#v %s %v", l2c, verdict, err)
	}

	id, verdict, err := EvalIdentityDynamic(IdentityInput{IdentityID: "id", RecentActions: []map[string]any{{"target": "repo", "size": 10.0}}, ClaimContext: map[string]any{"target": "repo", "size": 11.0}}, start)
	if err != nil || verdict != "pass" || id.ConsistencyScore < 0.9 {
		t.Fatalf("identity = %#v %s %v", id, verdict, err)
	}

	humanPath := filepath.Join(dir, "human.json")
	human, verdict, err := EvalHumanValidate(HumanInput{Op: "submit", EscalationID: "e1", Question: "ok?", StatePath: humanPath}, start)
	if err != nil || verdict != "pending" || human.EscalationID != "e1" {
		t.Fatalf("human submit = %#v %s %v", human, verdict, err)
	}
	human, verdict, err = EvalHumanValidate(HumanInput{Op: "respond", RespondingTo: "e1", Decision: "approved", Justification: "yes", Signature: "manual", StatePath: humanPath}, start)
	if err != nil || verdict != "approved" || !human.HumanDecision.Approved {
		t.Fatalf("human respond = %#v %s %v", human, verdict, err)
	}

	ref, verdict, err := EvalReferenceData(ReferenceDataInput{Op: "generate", Role: "testset", DatasetID: "d1", Seed: "s", Limit: 3, StatePath: filepath.Join(dir, "ref.json")}, start)
	if err != nil || verdict != "pass" || ref.TotalCount != 3 || ref.DatasetHash == "" {
		t.Fatalf("ref = %#v %s %v", ref, verdict, err)
	}

	// Use a generated executable shell substitute only for the no-target behavior of the audit evaluator.
	ind, verdict, err := EvalIndependenceAudit(IndependenceInput{TargetCFL: "missing", AuditType: "all"}, start)
	if err != nil || verdict != "fail" || ind.OverallScore != 0 {
		t.Fatalf("independence no-target = %#v %s %v", ind, verdict, err)
	}
}

func TestCommandJSONShape(t *testing.T) {
	out, verdict, err := EvalHash(HashInput{Mode: "compute", Bytes: RawBytes("hello")}, time.Now())
	if err != nil || verdict != "pass" {
		t.Fatal(err, verdict)
	}
	b, err := json.Marshal(out)
	if err != nil || !json.Valid(b) {
		t.Fatalf("invalid json: %s %v", b, err)
	}
}

func ptr[T any](v T) *T { return &v }
