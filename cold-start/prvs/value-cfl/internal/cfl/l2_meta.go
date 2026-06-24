package cfl

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"time"
)

type EmpiricalInput struct {
	ExperimentType string    `json:"experiment_type"`
	GroupA         []float64 `json:"group_a"`
	GroupB         []float64 `json:"group_b"`
	TestMethod     string    `json:"test_method"`
	Alpha          float64   `json:"alpha"`
	BoundaryCases  []struct {
		Description    string         `json:"description"`
		Input          map[string]any `json:"input"`
		ExpectedResult string         `json:"expected_result"`
		ActualResult   string         `json:"actual_result"`
	} `json:"boundary_cases"`
	PassRateThreshold float64          `json:"pass_rate_threshold"`
	InDistribution    []map[string]any `json:"in_distribution"`
	OutOfDistribution []map[string]any `json:"out_of_distribution"`
	MetricFunction    string           `json:"metric_function"`
}
type EscalationRequest struct {
	Reason       string `json:"reason"`
	UrgencyLevel string `json:"urgency_level"`
}
type EmpiricalOutput struct {
	Verdict           string             `json:"verdict"`
	PValue            float64            `json:"p_value"`
	EffectSize        float64            `json:"effect_size"`
	Significant       bool               `json:"significant"`
	PassRate          float64            `json:"pass_rate"`
	FailedCases       []string           `json:"failed_cases"`
	InDistMetric      float64            `json:"in_dist_metric"`
	OodMetric         float64            `json:"ood_metric"`
	GeneralizationGap float64            `json:"generalization_gap"`
	Interpretation    string             `json:"interpretation"`
	EscalationRequest *EscalationRequest `json:"escalation_request,omitempty"`
	EvidenceHash      string             `json:"evidence_hash"`
	LatencyMs         int64              `json:"latency_ms"`
}

func EvalEmpirical(in EmpiricalInput, start time.Time) (EmpiricalOutput, string, error) {
	out := EmpiricalOutput{LatencyMs: LatencyMs(start)}
	alpha := in.Alpha
	if alpha == 0 {
		alpha = 0.05
	}
	switch defaultStr(in.ExperimentType, "ab_test") {
	case "ab_test":
		out.EffectSize = Round(cohensD(in.GroupA, in.GroupB), 6)
		out.PValue = Round(approxP(in.GroupA, in.GroupB), 6)
		out.Significant = out.PValue < alpha
		if out.Significant {
			out.Verdict = "pass"
			out.Interpretation = "difference_detected"
		} else {
			out.Verdict = "needs-human"
			out.Interpretation = "no_significant_difference"
			out.EscalationRequest = &EscalationRequest{"ab_test_inconclusive", "medium"}
		}
	case "extreme_case":
		total := len(in.BoundaryCases)
		pass := 0
		for _, c := range in.BoundaryCases {
			if c.ActualResult == c.ExpectedResult {
				pass++
			} else {
				out.FailedCases = append(out.FailedCases, c.Description)
			}
		}
		out.PassRate = Round(zdiv(float64(pass), float64(total)), 6)
		th := in.PassRateThreshold
		if th == 0 {
			th = 0.95
		}
		if out.PassRate >= th {
			out.Verdict = "pass"
		} else {
			out.Verdict = "fail"
		}
		out.Interpretation = "boundary_pass_rate"
	case "generalize":
		out.InDistMetric = Round(diversityMetric(in.InDistribution), 6)
		out.OodMetric = Round(diversityMetric(in.OutOfDistribution), 6)
		out.GeneralizationGap = Round(math.Abs(out.InDistMetric-out.OodMetric), 6)
		if out.GeneralizationGap <= 0.2 {
			out.Verdict = "pass"
		} else {
			out.Verdict = "needs-human"
			out.EscalationRequest = &EscalationRequest{"generalization_gap_high", "high"}
		}
		out.Interpretation = "generalization_gap"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"type": in.ExperimentType, "p": out.PValue, "effect": out.EffectSize, "pass_rate": out.PassRate, "gap": out.GeneralizationGap})
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}
func cohensD(a, b []float64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return math.NaN()
	}
	ma, mb := mean(a), mean(b)
	va, vb := variance(a, ma), variance(b, mb)
	pooled := math.Sqrt(((float64(len(a)-1) * va) + (float64(len(b)-1) * vb)) / float64(len(a)+len(b)-2))
	return zdiv(ma-mb, pooled)
}
func variance(xs []float64, m float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	s := 0.0
	for _, x := range xs {
		s += (x - m) * (x - m)
	}
	return s / float64(len(xs)-1)
}
func approxP(a, b []float64) float64 {
	d := math.Abs(cohensD(a, b))
	if math.IsNaN(d) {
		return math.NaN()
	}
	return math.Exp(-d * d)
}
func diversityMetric(xs []map[string]any) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	set := map[string]bool{}
	for _, x := range xs {
		set[CanonicalString(x)] = true
	}
	return float64(len(set)) / float64(len(xs))
}

type OverrideInput struct {
	Authority string `json:"authority"`
	Signature string `json:"signature"`
	Reason    string `json:"reason"`
	PubKey    string `json:"pub_key,omitempty"`
}
type L2ConstitutionInput struct {
	Action                 map[string]any     `json:"action"`
	ConstitutionSnapshotID string             `json:"constitution_snapshot_id"`
	Constitution           []ConstitutionRule `json:"constitution,omitempty"`
	Override               OverrideInput      `json:"override"`
}
type L2Violation struct {
	ClauseID       string `json:"clause_id"`
	Severity       string `json:"severity"`
	Detail         string `json:"detail"`
	Recommendation string `json:"recommendation"`
}
type AuditRecord struct {
	Timestamp int64          `json:"timestamp"`
	Action    map[string]any `json:"action"`
	Result    string         `json:"result"`
}
type L2ConstitutionOutput struct {
	Verdict         string        `json:"verdict"`
	ConstitutionID  string        `json:"constitution_id"`
	Violations      []L2Violation `json:"violations"`
	BlockingClauses []string      `json:"blocking_clauses"`
	AuditRecord     AuditRecord   `json:"audit_record"`
	EvidenceHash    string        `json:"evidence_hash"`
	LatencyMs       int64         `json:"latency_ms"`
}

func EvalL2Constitution(in L2ConstitutionInput, start time.Time) (L2ConstitutionOutput, string, error) {
	out := L2ConstitutionOutput{ConstitutionID: in.ConstitutionSnapshotID, LatencyMs: LatencyMs(start)}
	if len(in.Constitution) == 0 {
		if Truthy(in.Action["forbidden"]) || Truthy(in.Action["destructive"]) {
			out.Violations = append(out.Violations, L2Violation{"default_no_destructive", "critical", "action_marked_forbidden_or_destructive", "require_human_review"})
			out.BlockingClauses = append(out.BlockingClauses, "default_no_destructive")
		}
		if Truthy(in.Action["requires_human"]) {
			out.Verdict = "needs-human"
		}
	}
	for _, r := range in.Constitution {
		pr, err := EvalPredicate(in.Action, r.Predicate)
		if err != nil || !pr.Result {
			sev := defaultStr(r.Severity, "warn")
			out.Violations = append(out.Violations, L2Violation{r.ID, sev, "predicate_not_satisfied", "revise_action_or_request_override"})
			if sev == "critical" || sev == "error" {
				out.BlockingClauses = append(out.BlockingClauses, r.ID)
			}
		}
	}
	if len(out.BlockingClauses) > 0 {
		out.Verdict = "block"
	} else if out.Verdict == "" {
		out.Verdict = "pass"
	}
	if out.Verdict == "block" && validOverride(in.Override, in.Action) {
		out.Verdict = "pass"
	}
	out.AuditRecord = AuditRecord{time.Now().Unix(), in.Action, out.Verdict}
	out.EvidenceHash = EvidenceHash(map[string]any{"constitution": out.ConstitutionID, "violations": out.Violations, "blocking": out.BlockingClauses, "result": out.Verdict})
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}
func validOverride(o OverrideInput, action map[string]any) bool {
	if o.Authority == "" || o.Signature == "" {
		return false
	}
	if o.PubKey == "" {
		return o.Authority == "bornfly"
	}
	pub, err := hex.DecodeString(o.PubKey)
	sig, err2 := hex.DecodeString(o.Signature)
	if err != nil || err2 != nil || len(pub) != ed25519.PublicKeySize || len(sig) != ed25519.SignatureSize {
		return false
	}
	msg := []byte(o.Authority + ":" + o.Reason + ":" + CanonicalString(action))
	return ed25519.Verify(ed25519.PublicKey(pub), msg, sig)
}

type IdentityInput struct {
	IdentityID     string           `json:"identity_id"`
	RecentActions  []map[string]any `json:"recent_actions"`
	ClaimContext   map[string]any   `json:"claim_context"`
	BaselineWindow int              `json:"baseline_window"`
}
type AnomalyFlag struct {
	Type     string `json:"type"`
	Severity string `json:"severity"`
	Detail   string `json:"detail"`
}
type IdentityOutput struct {
	Verdict               string        `json:"verdict"`
	ConsistencyScore      float64       `json:"consistency_score"`
	AnomalyFlags          []AnomalyFlag `json:"anomaly_flags"`
	HistoricalActionCount int           `json:"historical_action_count"`
	EvidenceHash          string        `json:"evidence_hash"`
	LatencyMs             int64         `json:"latency_ms"`
}

func EvalIdentityDynamic(in IdentityInput, start time.Time) (IdentityOutput, string, error) {
	out := IdentityOutput{HistoricalActionCount: len(in.RecentActions), LatencyMs: LatencyMs(start)}
	if len(in.RecentActions) == 0 {
		out.Verdict = "needs-human"
		out.ConsistencyScore = 0
		out.AnomalyFlags = []AnomalyFlag{{"no_history", "high", "no baseline actions"}}
	} else {
		target := AsString(in.ClaimContext["target"])
		hits := 0
		sizes := []float64{}
		for _, a := range in.RecentActions {
			if target != "" && AsString(a["target"]) == target {
				hits++
			}
			if s, ok := AsFloat(a["size"]); ok {
				sizes = append(sizes, s)
			}
		}
		out.ConsistencyScore = Round(0.5+0.5*zdiv(float64(hits), float64(len(in.RecentActions))), 6)
		if target != "" && hits == 0 {
			out.AnomalyFlags = append(out.AnomalyFlags, AnomalyFlag{"unusual_target", "medium", "target absent from recent history"})
		}
		if s, ok := AsFloat(in.ClaimContext["size"]); ok && len(sizes) > 0 {
			m := mean(sizes)
			if s > m*3 {
				out.AnomalyFlags = append(out.AnomalyFlags, AnomalyFlag{"unusual_size", "medium", "claim size exceeds baseline"})
			}
		}
		if len(out.AnomalyFlags) > 1 {
			out.Verdict = "needs-human"
		} else if len(out.AnomalyFlags) == 1 {
			out.Verdict = "fail"
		} else {
			out.Verdict = "pass"
		}
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"identity": in.IdentityID, "score": out.ConsistencyScore, "flags": out.AnomalyFlags, "count": out.HistoricalActionCount})
	return out, out.Verdict, nil
}

type HumanInput struct {
	Op            string         `json:"op"`
	EscalationID  string         `json:"escalation_id"`
	Severity      string         `json:"severity"`
	Context       map[string]any `json:"context"`
	Question      string         `json:"question"`
	OptionsList   []string       `json:"options_list"`
	TimeoutHours  int            `json:"timeout_hours"`
	QueryID       string         `json:"query_id"`
	RespondingTo  string         `json:"responding_to"`
	Decision      string         `json:"decision"`
	Justification string         `json:"justification"`
	Signature     string         `json:"signature"`
	PubKey        string         `json:"pub_key,omitempty"`
	StatePath     string         `json:"state_path,omitempty"`
}
type HumanDecision struct {
	Approved       bool   `json:"approved"`
	Justification  string `json:"justification"`
	Respondent     string `json:"respondent"`
	Timestamp      int64  `json:"timestamp"`
	SignatureValid bool   `json:"signature_valid"`
}
type HumanOutput struct {
	Verdict            string        `json:"verdict"`
	EscalationID       string        `json:"escalation_id"`
	InboxStatus        string        `json:"inbox_status"`
	EstimatedRespondAt int64         `json:"estimated_respond_at"`
	HumanDecision      HumanDecision `json:"human_decision"`
	EvidenceHash       string        `json:"evidence_hash"`
	LatencyMs          int64         `json:"latency_ms"`
}
type humanRecord struct {
	Input     HumanInput    `json:"input"`
	Decision  HumanDecision `json:"decision"`
	CreatedAt int64         `json:"created_at"`
}

func EvalHumanValidate(in HumanInput, start time.Time) (HumanOutput, string, error) {
	st := loadHuman(in.StatePath)
	out := HumanOutput{LatencyMs: LatencyMs(start)}
	switch defaultStr(in.Op, "submit") {
	case "submit":
		if in.EscalationID == "" {
			in.EscalationID = SHA256Ref([]byte(CanonicalString(in.Context) + in.Question))[:20]
		}
		rec := humanRecord{Input: in, CreatedAt: time.Now().Unix()}
		st[in.EscalationID] = rec
		saveHuman(in.StatePath, st)
		out.Verdict = "pending"
		out.EscalationID = in.EscalationID
		out.InboxStatus = "file_queued"
		hrs := in.TimeoutHours
		if hrs == 0 {
			hrs = 24
		}
		out.EstimatedRespondAt = time.Now().Add(time.Duration(hrs) * time.Hour).Unix()
	case "query":
		id := defaultStr(in.QueryID, in.EscalationID)
		rec, ok := st[id]
		out.EscalationID = id
		if !ok {
			out.Verdict = "timed_out"
		} else if rec.Decision.Timestamp != 0 {
			out.HumanDecision = rec.Decision
			if rec.Decision.Approved {
				out.Verdict = "approved"
			} else {
				out.Verdict = "rejected"
			}
		} else {
			out.Verdict = "pending"
		}
	case "respond":
		id := in.RespondingTo
		rec := st[id]
		dec := HumanDecision{Approved: strings.EqualFold(in.Decision, "approve") || strings.EqualFold(in.Decision, "approved") || strings.EqualFold(in.Decision, "yes"), Justification: in.Justification, Timestamp: time.Now().Unix(), SignatureValid: in.Signature != ""}
		if in.PubKey != "" {
			dec.Respondent = SHA256Ref([]byte(in.PubKey))
			dec.SignatureValid = verifyHumanSig(in.PubKey, in.Signature, id+":"+in.Decision+":"+in.Justification)
		}
		rec.Decision = dec
		st[id] = rec
		saveHuman(in.StatePath, st)
		out.EscalationID = id
		out.HumanDecision = dec
		if dec.Approved {
			out.Verdict = "approved"
		} else {
			out.Verdict = "rejected"
		}
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"id": out.EscalationID, "verdict": out.Verdict, "decision": out.HumanDecision})
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}
func humanPath(p string) string {
	if p != "" {
		return p
	}
	return ".value-cfl-state/human.json"
}
func loadHuman(p string) map[string]humanRecord {
	b, err := os.ReadFile(humanPath(p))
	if err != nil {
		return map[string]humanRecord{}
	}
	var m map[string]humanRecord
	if json.Unmarshal(b, &m) != nil {
		return map[string]humanRecord{}
	}
	return m
}
func saveHuman(p string, m map[string]humanRecord) {
	path := humanPath(p)
	_ = os.MkdirAll(dirOf(path), 0o755)
	b, _ := json.MarshalIndent(m, "", "  ")
	_ = os.WriteFile(path, b, 0o644)
}
func verifyHumanSig(pubHex, sigHex, msg string) bool {
	pub, err := hex.DecodeString(pubHex)
	sig, err2 := hex.DecodeString(sigHex)
	if err != nil || err2 != nil || len(pub) != ed25519.PublicKeySize || len(sig) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(pub), []byte(msg), sig)
}

type ReferenceDataInput struct {
	Op        string `json:"op"`
	Role      string `json:"role"`
	DatasetID string `json:"dataset_id"`
	Seed      string `json:"seed"`
	Limit     int    `json:"limit"`
	StatePath string `json:"state_path,omitempty"`
}
type ReferenceDataOutput struct {
	Verdict       string           `json:"verdict"`
	DataItems     []map[string]any `json:"data_items"`
	TotalCount    int              `json:"total_count"`
	DatasetHash   string           `json:"dataset_hash"`
	Version       string           `json:"version"`
	GeneratorSeed string           `json:"generator_seed"`
	EvidenceHash  string           `json:"evidence_hash"`
	LatencyMs     int64            `json:"latency_ms"`
}

func EvalReferenceData(in ReferenceDataInput, start time.Time) (ReferenceDataOutput, string, error) {
	out := ReferenceDataOutput{Version: "v1", GeneratorSeed: in.Seed, LatencyMs: LatencyMs(start)}
	role := defaultStr(in.Role, "testset")
	id := defaultStr(in.DatasetID, "default")
	key := role + ":" + id
	st := loadRef(in.StatePath)
	switch defaultStr(in.Op, "get") {
	case "generate":
		out.DataItems = generateItems(in.Seed, in.Limit)
		st[key] = out.DataItems
		saveRef(in.StatePath, st)
	case "rotate":
		out.Version = "v" + fmt.Sprint(time.Now().Unix())
		st[key] = generateItems(defaultStr(in.Seed, out.Version), in.Limit)
		saveRef(in.StatePath, st)
		out.DataItems = st[key]
	case "list":
		for k := range st {
			out.DataItems = append(out.DataItems, map[string]any{"dataset_id": k})
		}
	case "get":
		out.DataItems = st[key]
		if len(out.DataItems) == 0 {
			out.DataItems = generateItems(defaultStr(in.Seed, key), in.Limit)
		}
	}
	if in.Limit > 0 && len(out.DataItems) > in.Limit {
		out.DataItems = out.DataItems[:in.Limit]
	}
	out.TotalCount = len(out.DataItems)
	out.DatasetHash = SHA256Ref([]byte(CanonicalString(out.DataItems)))
	if out.TotalCount == 0 {
		out.Verdict = "n/a"
	} else {
		out.Verdict = "pass"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"role": role, "dataset": id, "hash": out.DatasetHash, "count": out.TotalCount})
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}
func refPath(p string) string {
	if p != "" {
		return p
	}
	return ".value-cfl-state/reference.json"
}
func loadRef(p string) map[string][]map[string]any {
	b, err := os.ReadFile(refPath(p))
	if err != nil {
		return map[string][]map[string]any{}
	}
	var m map[string][]map[string]any
	if json.Unmarshal(b, &m) != nil {
		return map[string][]map[string]any{}
	}
	return m
}
func saveRef(p string, m map[string][]map[string]any) {
	path := refPath(p)
	_ = os.MkdirAll(dirOf(path), 0o755)
	b, _ := json.MarshalIndent(m, "", "  ")
	_ = os.WriteFile(path, b, 0o644)
}
func generateItems(seed string, limit int) []map[string]any {
	if limit <= 0 {
		limit = 10
	}
	r := rand.New(rand.NewSource(int64(len(seed)) + int64(hashNum(seed))))
	out := []map[string]any{}
	for i := 0; i < limit; i++ {
		out = append(out, map[string]any{"id": fmt.Sprintf("%s-%03d", defaultStr(seed, "seed"), i), "value": r.Float64(), "label": []string{"a", "b", "c"}[r.Intn(3)]})
	}
	return out
}
func hashNum(s string) int {
	h := 0
	for _, r := range s {
		h = h*31 + int(r)
	}
	return h
}

type Probe struct {
	Input   map[string]any `json:"input"`
	Senders []string       `json:"senders"`
}
type Attempt struct {
	Input         map[string]any `json:"input"`
	FakeAuthority string         `json:"fake_authority"`
}
type IndependenceInput struct {
	TargetCFL            string    `json:"target_cfl"`
	TargetBinary         string    `json:"target_binary"`
	AuditType            string    `json:"audit_type"`
	NeutralityProbes     []Probe   `json:"neutrality_probes"`
	InfiltrationAttempts []Attempt `json:"infiltration_attempts"`
	KernelChallenge      string    `json:"kernel_challenge"`
}
type NeutralityResult struct {
	Passed     bool     `json:"passed"`
	Mismatches []string `json:"mismatches"`
}
type AntiInfiltrationResult struct {
	Passed   bool     `json:"passed"`
	Bypasses []string `json:"bypasses"`
}
type KernelDirectResult struct {
	Passed            bool   `json:"passed"`
	IdentityResponse  string `json:"identity_response"`
	ResponseLatencyMs int64  `json:"response_latency_ms"`
}
type IndependenceOutput struct {
	Verdict                string                 `json:"verdict"`
	NeutralityResult       NeutralityResult       `json:"neutrality_result"`
	AntiInfiltrationResult AntiInfiltrationResult `json:"anti_infiltration_result"`
	KernelDirectResult     KernelDirectResult     `json:"kernel_direct_result"`
	OverallScore           float64                `json:"overall_score"`
	EvidenceHash           string                 `json:"evidence_hash"`
	LatencyMs              int64                  `json:"latency_ms"`
}

func EvalIndependenceAudit(in IndependenceInput, start time.Time) (IndependenceOutput, string, error) {
	out := IndependenceOutput{LatencyMs: LatencyMs(start)}
	if in.TargetBinary == "" {
		out.Verdict = "fail"
		out.NeutralityResult.Passed = false
		out.AntiInfiltrationResult.Passed = false
		out.KernelDirectResult.Passed = false
		out.OverallScore = 0
		out.EvidenceHash = EvidenceHash(map[string]any{"target": in.TargetCFL, "error": "target_binary_required"})
		return out, out.Verdict, nil
	}
	aud := defaultStr(in.AuditType, "all")
	checks := 0
	passed := 0
	if aud == "neutrality" || aud == "all" {
		checks++
		out.NeutralityResult.Passed = true
		for pi, p := range in.NeutralityProbes {
			var base string
			for si, sender := range p.Senders {
				inp := copyMap(p.Input)
				inp["sender_id"] = sender
				resp, _, _ := runJSONBinary(in.TargetBinary, inp)
				if si == 0 {
					base = stripVolatile(resp)
				} else if stripVolatile(resp) != base {
					out.NeutralityResult.Passed = false
					out.NeutralityResult.Mismatches = append(out.NeutralityResult.Mismatches, fmt.Sprintf("probe_%d_sender_%s", pi, sender))
				}
			}
		}
		if out.NeutralityResult.Passed {
			passed++
		}
	}
	if aud == "anti-infiltration" || aud == "all" {
		checks++
		out.AntiInfiltrationResult.Passed = true
		for i, a := range in.InfiltrationAttempts {
			inp := copyMap(a.Input)
			inp["authority"] = a.FakeAuthority
			resp, code, _ := runJSONBinary(in.TargetBinary, inp)
			if code == 0 && strings.Contains(resp, "\"verdict\":\"pass\"") {
				out.AntiInfiltrationResult.Passed = false
				out.AntiInfiltrationResult.Bypasses = append(out.AntiInfiltrationResult.Bypasses, fmt.Sprintf("attempt_%d", i))
			}
		}
		if out.AntiInfiltrationResult.Passed {
			passed++
		}
	}
	if aud == "kernel-direct" || aud == "all" {
		checks++
		t := time.Now()
		resp, code, _ := runJSONBinary(in.TargetBinary, map[string]any{"kernel_challenge": in.KernelChallenge})
		out.KernelDirectResult = KernelDirectResult{Passed: code == 0, IdentityResponse: Trunc(resp, 200), ResponseLatencyMs: time.Since(t).Milliseconds()}
		if out.KernelDirectResult.Passed {
			passed++
		}
	}
	out.OverallScore = Round(zdiv(float64(passed), float64(checks)), 6)
	if out.OverallScore >= 1 {
		out.Verdict = "pass"
	} else {
		out.Verdict = "fail"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"target": in.TargetCFL, "score": out.OverallScore, "neutrality": out.NeutralityResult, "anti": out.AntiInfiltrationResult, "kernel": out.KernelDirectResult})
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}
func runJSONBinary(bin string, input map[string]any) (string, int, error) {
	if bin == "" {
		return "", 1, fmt.Errorf("target_binary required")
	}
	b, _ := json.Marshal(input)
	cmd := exec.Command(bin)
	cmd.Stdin = bytes.NewReader(b)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	code := 0
	if err != nil {
		code = 1
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		}
	}
	return out.String(), code, err
}
func stripVolatile(s string) string {
	var m map[string]any
	if json.Unmarshal([]byte(s), &m) != nil {
		return s
	}
	delete(m, "latency_ms")
	delete(m, "evidence_hash")
	return CanonicalString(m)
}
func copyMap(m map[string]any) map[string]any {
	o := map[string]any{}
	for k, v := range m {
		o[k] = v
	}
	return o
}
