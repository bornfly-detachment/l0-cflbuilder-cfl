package cfl

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os/exec"
	"sort"
	"strings"
	"time"
)

type Counts struct {
	TP int `json:"tp"`
	FP int `json:"fp"`
	TN int `json:"tn"`
	FN int `json:"fn"`
}

type CorrectnessInput struct {
	Metric        string   `json:"metric"`
	PositiveClass string   `json:"positive_class"`
	Aggregation   string   `json:"aggregation"`
	Predictions   []string `json:"predictions"`
	GroundTruth   []string `json:"ground_truth"`
	Threshold     *float64 `json:"threshold,omitempty"`
}

type CorrectnessOutput struct {
	Verdict      string  `json:"verdict"`
	MetricValue  float64 `json:"metric_value"`
	Threshold    float64 `json:"threshold,omitempty"`
	Counts       Counts  `json:"counts"`
	EvidenceHash string  `json:"evidence_hash"`
	LatencyMs    int64   `json:"latency_ms"`
}

func EvalCorrectness(in CorrectnessInput, start time.Time) (CorrectnessOutput, string, error) {
	out := CorrectnessOutput{Verdict: "n/a", LatencyMs: LatencyMs(start)}
	if len(in.Predictions) == 0 || len(in.Predictions) != len(in.GroundTruth) {
		out.EvidenceHash = EvidenceHash(map[string]any{"error": "invalid_lengths"})
		return out, "n/a", nil
	}
	metric := strings.ToLower(defaultStr(in.Metric, "accuracy"))
	agg := strings.ToLower(defaultStr(in.Aggregation, "binary"))
	labels := uniqueLabels(in.Predictions, in.GroundTruth)
	pos := in.PositiveClass
	if pos == "" {
		if len(labels) == 2 {
			pos = labels[1]
		} else if agg == "binary" {
			agg = "macro"
		}
	}
	var val float64
	var counts Counts
	if metric == "accuracy" {
		ok := 0
		for i := range in.Predictions {
			if in.Predictions[i] == in.GroundTruth[i] {
				ok++
			}
		}
		val = float64(ok) / float64(len(in.Predictions))
		counts = countsForClass(in.Predictions, in.GroundTruth, pos)
	} else if agg == "binary" || len(labels) <= 2 {
		counts = countsForClass(in.Predictions, in.GroundTruth, pos)
		val = metricFromCounts(metric, counts)
	} else {
		counts = Counts{}
		vals := []float64{}
		weights := []float64{}
		for _, l := range labels {
			c := countsForClass(in.Predictions, in.GroundTruth, l)
			counts.TP += c.TP
			counts.FP += c.FP
			counts.TN += c.TN
			counts.FN += c.FN
			vals = append(vals, metricFromCounts(metric, c))
			weights = append(weights, float64(c.TP+c.FN))
		}
		switch agg {
		case "micro":
			val = metricFromCounts(metric, counts)
		case "weighted":
			val = weightedMean(vals, weights)
		default:
			val = mean(vals)
		}
	}
	out.MetricValue = Round(val, 6)
	out.Counts = counts
	if in.Threshold != nil {
		out.Threshold = *in.Threshold
		if out.MetricValue >= *in.Threshold {
			out.Verdict = "pass"
		} else {
			out.Verdict = "fail"
		}
	} else {
		out.Verdict = "n/a"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"metric": metric, "aggregation": agg, "value": fmt.Sprintf("%.4f", out.MetricValue), "counts": counts})
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}

func countsForClass(pred, truth []string, pos string) Counts {
	c := Counts{}
	for i := range pred {
		p := pred[i] == pos
		t := truth[i] == pos
		switch {
		case p && t:
			c.TP++
		case p && !t:
			c.FP++
		case !p && t:
			c.FN++
		default:
			c.TN++
		}
	}
	return c
}
func metricFromCounts(metric string, c Counts) float64 {
	switch metric {
	case "recall":
		return zdiv(float64(c.TP), float64(c.TP+c.FN))
	case "precision":
		return zdiv(float64(c.TP), float64(c.TP+c.FP))
	case "f1":
		p := metricFromCounts("precision", c)
		r := metricFromCounts("recall", c)
		return zdiv(2*p*r, p+r)
	default:
		return zdiv(float64(c.TP+c.TN), float64(c.TP+c.TN+c.FP+c.FN))
	}
}
func uniqueLabels(a, b []string) []string {
	m := map[string]bool{}
	for _, x := range a {
		m[x] = true
	}
	for _, x := range b {
		m[x] = true
	}
	keys := SortedKeys(m)
	return keys
}
func zdiv(a, b float64) float64 {
	if b == 0 {
		return math.NaN()
	}
	return a / b
}
func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	s := 0.0
	n := 0
	for _, x := range xs {
		if !math.IsNaN(x) {
			s += x
			n++
		}
	}
	if n == 0 {
		return math.NaN()
	}
	return s / float64(n)
}
func weightedMean(xs, w []float64) float64 {
	s := 0.0
	tw := 0.0
	for i, x := range xs {
		if i < len(w) && !math.IsNaN(x) {
			s += x * w[i]
			tw += w[i]
		}
	}
	return zdiv(s, tw)
}
func defaultStr(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

type ConsumptionInput struct {
	ResourceType string        `json:"resource_type"`
	Before       SnapshotPoint `json:"before"`
	After        SnapshotPoint `json:"after"`
	BudgetCap    *float64      `json:"budget_cap,omitempty"`
}
type ConsumptionOutput struct {
	Verdict       string  `json:"verdict"`
	DeltaAbs      float64 `json:"delta_abs"`
	DeltaTimeNs   int64   `json:"delta_time_ns"`
	RatePerSec    float64 `json:"rate_per_sec"`
	RatioToBudget float64 `json:"ratio_to_budget"`
	Monotonic     bool    `json:"monotonic"`
	EvidenceHash  string  `json:"evidence_hash"`
}

func EvalConsumption(in ConsumptionInput, start time.Time) (ConsumptionOutput, string, error) {
	out := ConsumptionOutput{DeltaAbs: Round(in.After.Value-in.Before.Value, 6), DeltaTimeNs: in.After.Ts - in.Before.Ts, RatioToBudget: math.NaN()}
	out.Monotonic = out.DeltaAbs >= 0
	if out.DeltaTimeNs > 0 {
		out.RatePerSec = Round(out.DeltaAbs/(float64(out.DeltaTimeNs)/1e9), 6)
	}
	switch {
	case !out.Monotonic:
		out.Verdict = "fail"
	case in.BudgetCap == nil || *in.BudgetCap == 0:
		out.Verdict = "n/a"
		out.RatioToBudget = math.NaN()
	case out.DeltaAbs <= *in.BudgetCap:
		out.Verdict = "pass"
		out.RatioToBudget = Round(out.DeltaAbs / *in.BudgetCap, 6)
	default:
		out.Verdict = "fail"
		out.RatioToBudget = Round(out.DeltaAbs / *in.BudgetCap, 6)
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"resource_type": in.ResourceType, "delta_abs": out.DeltaAbs, "delta_time_ns": out.DeltaTimeNs, "ratio": fmt.Sprintf("%.6f", out.RatioToBudget), "monotonic": out.Monotonic})
	return out, out.Verdict, nil
}

type BinaryInput struct {
	Claim     map[string]any `json:"claim"`
	Predicate string         `json:"predicate"`
	Lang      string         `json:"lang"`
}
type BinaryOutput struct {
	Verdict      string `json:"verdict"`
	Result       bool   `json:"result"`
	TriggeredBy  string `json:"triggered_by"`
	EvidenceHash string `json:"evidence_hash"`
	LatencyMs    int64  `json:"latency_ms"`
}

func EvalBinary(in BinaryInput, start time.Time) (BinaryOutput, string, error) {
	if in.Predicate == "" {
		return BinaryOutput{Verdict: "fail", LatencyMs: LatencyMs(start)}, "fail", fmt.Errorf("predicate required")
	}
	r, err := EvalPredicate(in.Claim, in.Predicate)
	out := BinaryOutput{Result: r.Result, TriggeredBy: r.TriggeredBy, LatencyMs: LatencyMs(start)}
	if err != nil {
		out.Verdict = "fail"
		out.EvidenceHash = EvidenceHash(map[string]any{"error": err.Error()})
		return out, "fail", nil
	}
	if r.Result {
		out.Verdict = "pass"
	} else {
		out.Verdict = "fail"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"predicate": in.Predicate, "result": r.Result})
	return out, out.Verdict, nil
}

type CostPoint struct {
	Cost float64 `json:"cost"`
	Gain float64 `json:"gain"`
}
type CostBenefitInput struct {
	Mode        string      `json:"mode"`
	Cost        float64     `json:"cost"`
	Gain        float64     `json:"gain"`
	CurvePoints []CostPoint `json:"curve_points"`
	UnitCost    float64     `json:"unit_cost"`
	UnitGain    float64     `json:"unit_gain"`
	FixedCost   float64     `json:"fixed_cost"`
	Threshold   *float64    `json:"threshold,omitempty"`
}
type CostBenefitOutput struct {
	Verdict         string  `json:"verdict"`
	ROI             float64 `json:"roi"`
	MarginalAt      float64 `json:"marginal_at"`
	MaxMarginal     float64 `json:"max_marginal"`
	MaxMarginalCost float64 `json:"max_marginal_cost"`
	BreakevenCost   float64 `json:"breakeven_cost"`
	EvidenceHash    string  `json:"evidence_hash"`
	LatencyMs       int64   `json:"latency_ms"`
}

func EvalCostBenefit(in CostBenefitInput, start time.Time) (CostBenefitOutput, string, error) {
	out := CostBenefitOutput{Verdict: "n/a", ROI: math.NaN(), LatencyMs: LatencyMs(start)}
	switch defaultStr(in.Mode, "total_roi") {
	case "total_roi":
		if in.Cost == 0 {
			out.ROI = math.Inf(1)
		} else {
			out.ROI = Round(in.Gain/in.Cost, 6)
		}
		if in.Threshold != nil {
			if out.ROI >= *in.Threshold {
				out.Verdict = "pass"
			} else {
				out.Verdict = "fail"
			}
		}
	case "marginal":
		if len(in.CurvePoints) < 2 {
			return out, "n/a", nil
		}
		sort.Slice(in.CurvePoints, func(i, j int) bool { return in.CurvePoints[i].Cost < in.CurvePoints[j].Cost })
		max := math.Inf(-1)
		for i := 1; i < len(in.CurvePoints); i++ {
			dc := in.CurvePoints[i].Cost - in.CurvePoints[i-1].Cost
			m := zdiv(in.CurvePoints[i].Gain-in.CurvePoints[i-1].Gain, dc)
			if i == len(in.CurvePoints)-1 {
				out.MarginalAt = Round(m, 6)
			}
			if m > max {
				max = m
				out.MaxMarginalCost = in.CurvePoints[i].Cost
			}
		}
		out.MaxMarginal = Round(max, 6)
		out.Verdict = "pass"
	case "breakeven":
		denom := in.UnitGain - in.UnitCost
		if denom <= 0 {
			out.Verdict = "n/a"
		} else {
			out.BreakevenCost = Round(in.FixedCost/denom*in.UnitCost, 6)
			out.Verdict = "pass"
		}
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"mode": in.Mode, "roi": out.ROI, "marginal_at": out.MarginalAt, "breakeven": out.BreakevenCost})
	return out, out.Verdict, nil
}

// Format CFL

type FormatInput struct {
	Bytes       RawBytes `json:"bytes"`
	Schema      string   `json:"schema"`
	SchemaLang  string   `json:"schema_lang"`
	ContentType string   `json:"content_type"`
}
type FormatError struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
	Actual string `json:"actual"`
}
type FormatOutput struct {
	Verdict      string        `json:"verdict"`
	Valid        bool          `json:"valid"`
	Errors       []FormatError `json:"errors"`
	ParsedJSON   string        `json:"parsed_json"`
	EvidenceHash string        `json:"evidence_hash"`
	LatencyMs    int64         `json:"latency_ms"`
}

func EvalFormat(in FormatInput, start time.Time) (FormatOutput, string, error) {
	out := FormatOutput{LatencyMs: LatencyMs(start)}
	var v any
	if err := json.Unmarshal(in.Bytes, &v); err != nil {
		out.Errors = []FormatError{{Path: "$", Reason: "invalid_json", Actual: Trunc(err.Error(), 100)}}
		out.Verdict = "fail"
		out.EvidenceHash = EvidenceHash(out.Errors)
		return out, "fail", nil
	}
	norm, _ := json.Marshal(v)
	out.ParsedJSON = string(norm)
	errs := validateSchema(v, in.Schema, in.SchemaLang)
	out.Errors = errs
	out.Valid = len(errs) == 0
	if out.Valid {
		out.Verdict = "pass"
	} else {
		out.Verdict = "fail"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"valid": out.Valid, "errors": out.Errors, "parsed": out.ParsedJSON})
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}

func validateSchema(v any, schema, lang string) []FormatError {
	if schema == "" {
		return nil
	}
	var s map[string]any
	if err := json.Unmarshal([]byte(schema), &s); err != nil {
		return []FormatError{{Path: "$schema", Reason: "invalid_schema", Actual: Trunc(err.Error(), 100)}}
	}
	var errs []FormatError // draft/simple subset
	if typ, ok := s["type"].(string); ok && !typeMatches(v, typ) {
		errs = append(errs, FormatError{"$", "type_mismatch_expected_" + typ, Trunc(AsString(v), 100)})
	}
	if req, ok := s["required"].([]any); ok {
		for _, r := range req {
			name := AsString(r)
			if _, ok := GetPath(v, name); !ok {
				errs = append(errs, FormatError{"$." + name, "required_missing", ""})
			}
		}
	}
	if props, ok := s["properties"].(map[string]any); ok {
		for name, raw := range props {
			if spec, ok := raw.(map[string]any); ok {
				if val, exists := GetPath(v, name); exists {
					if typ, ok := spec["type"].(string); ok && !typeMatches(val, typ) {
						errs = append(errs, FormatError{"$." + name, "type_mismatch_expected_" + typ, Trunc(AsString(val), 100)})
					}
				}
			}
		}
	}
	if fields, ok := s["fields"]; ok {
		checkFields(v, fields, &errs)
	}
	sort.Slice(errs, func(i, j int) bool { return errs[i].Path < errs[j].Path })
	return errs
}
func checkFields(v any, fields any, errs *[]FormatError) {
	switch fs := fields.(type) {
	case []any:
		for _, raw := range fs {
			if m, ok := raw.(map[string]any); ok {
				name := AsString(m["name"])
				typ := AsString(m["type"])
				req := Truthy(m["required"])
				val, exists := GetPath(v, name)
				if req && !exists {
					*errs = append(*errs, FormatError{"$." + name, "required_missing", ""})
				}
				if exists && typ != "" && !typeMatches(val, typ) {
					*errs = append(*errs, FormatError{"$." + name, "type_mismatch_expected_" + typ, Trunc(AsString(val), 100)})
				}
			}
		}
	case map[string]any:
		for name, typv := range fs {
			typ := AsString(typv)
			if val, exists := GetPath(v, name); exists && !typeMatches(val, typ) {
				*errs = append(*errs, FormatError{"$." + name, "type_mismatch_expected_" + typ, Trunc(AsString(val), 100)})
			}
		}
	}
}
func typeMatches(v any, typ string) bool {
	switch typ {
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	case "string":
		_, ok := v.(string)
		return ok
	case "number", "integer":
		_, ok := AsFloat(v)
		return ok
	case "bool", "boolean":
		_, ok := v.(bool)
		return ok
	default:
		return true
	}
}

// Hash/signature/test execution

type HashInput struct {
	Mode         string   `json:"mode"`
	Algorithm    string   `json:"algorithm"`
	Bytes        RawBytes `json:"bytes"`
	ExpectedHash string   `json:"expected_hash"`
}
type HashOutput struct {
	Verdict      string `json:"verdict"`
	Match        bool   `json:"match"`
	ComputedHash string `json:"computed_hash"`
	Algorithm    string `json:"algorithm"`
	InputLength  int    `json:"input_length"`
	LatencyMs    int64  `json:"latency_ms"`
}

func EvalHash(in HashInput, start time.Time) (HashOutput, string, error) {
	alg := strings.ToLower(defaultStr(in.Algorithm, "sha256"))
	out := HashOutput{Algorithm: alg, InputLength: len(in.Bytes), LatencyMs: LatencyMs(start)}
	switch alg {
	case "sha256":
		out.ComputedHash = SHA256Ref(in.Bytes)
	case "sha512":
		out.ComputedHash = SHA512Ref(in.Bytes)
	default:
		out.Verdict = "n/a"
		return out, "n/a", nil
	}
	if defaultStr(in.Mode, "compute") == "verify" {
		out.Match = strings.EqualFold(out.ComputedHash, in.ExpectedHash)
		if out.Match {
			out.Verdict = "pass"
		} else {
			out.Verdict = "fail"
		}
	} else {
		out.Verdict = "pass"
	}
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}

type SignatureInput struct {
	Mode      string   `json:"mode"`
	PrivKey   string   `json:"priv_key"`
	Message   RawBytes `json:"message"`
	PubKey    string   `json:"pub_key"`
	Signature string   `json:"signature"`
	Seed      string   `json:"seed"`
}
type SignatureOutput struct {
	Verdict    string `json:"verdict"`
	Signature  string `json:"signature,omitempty"`
	Valid      bool   `json:"valid"`
	PubKey     string `json:"pub_key,omitempty"`
	PrivKey    string `json:"priv_key,omitempty"`
	IdentityID string `json:"identity_id,omitempty"`
	LatencyMs  int64  `json:"latency_ms"`
}

func EvalSignature(in SignatureInput, start time.Time) (SignatureOutput, string, error) {
	out := SignatureOutput{LatencyMs: LatencyMs(start)}
	switch defaultStr(in.Mode, "verify") {
	case "keygen":
		seed, err := seed32(in.Seed)
		if err != nil {
			return out, "fail", err
		}
		priv := ed25519.NewKeyFromSeed(seed)
		pub := priv.Public().(ed25519.PublicKey)
		out.PubKey = hex.EncodeToString(pub)
		out.PrivKey = hex.EncodeToString(seed)
		h := sha256.Sum256(pub)
		out.IdentityID = hex.EncodeToString(h[:20])
		out.Verdict = "pass"
	case "sign":
		priv, err := privKey(in.PrivKey)
		if err != nil {
			return out, "fail", err
		}
		sig := ed25519.Sign(priv, in.Message)
		out.Signature = hex.EncodeToString(sig)
		out.Verdict = "pass"
	case "verify":
		pub, err := hex.DecodeString(in.PubKey)
		if err != nil || len(pub) != ed25519.PublicKeySize {
			return out, "fail", fmt.Errorf("invalid pub_key")
		}
		sig, err := hex.DecodeString(in.Signature)
		if err != nil || len(sig) != ed25519.SignatureSize {
			return out, "fail", fmt.Errorf("invalid signature")
		}
		out.Valid = ed25519.Verify(ed25519.PublicKey(pub), in.Message, sig)
		if out.Valid {
			out.Verdict = "pass"
		} else {
			out.Verdict = "fail"
		}
	default:
		out.Verdict = "n/a"
	}
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}
func seed32(s string) ([]byte, error) {
	if s == "" {
		seed := make([]byte, ed25519.SeedSize)
		_, err := rand.Read(seed)
		return seed, err
	}
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != ed25519.SeedSize {
		return nil, fmt.Errorf("seed must be 32-byte hex")
	}
	return b, nil
}
func privKey(s string) (ed25519.PrivateKey, error) {
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("invalid priv_key")
	}
	if len(b) == ed25519.SeedSize {
		return ed25519.NewKeyFromSeed(b), nil
	}
	if len(b) == ed25519.PrivateKeySize {
		return ed25519.PrivateKey(b), nil
	}
	return nil, fmt.Errorf("priv_key must be 32-byte seed or 64-byte private key")
}

type TestCase struct {
	Input            string `json:"input"`
	Expected         string `json:"expected"`
	TimeoutMs        int    `json:"timeout_ms"`
	Description      string `json:"description"`
	ExpectedBehavior string `json:"expected_behavior"`
}
type FailedCase struct {
	Index       int    `json:"index"`
	Description string `json:"description"`
	Actual      string `json:"actual"`
	Expected    string `json:"expected"`
	Reason      string `json:"reason"`
}
type TestExecutionInput struct {
	Scope          string         `json:"scope"`
	Target         string         `json:"target"`
	Actual         string         `json:"actual"`
	Expected       string         `json:"expected"`
	TargetBinary   string         `json:"target_binary"`
	Cases          []TestCase     `json:"cases"`
	BeforeSnapshot map[string]any `json:"before_snapshot"`
	AfterSnapshot  map[string]any `json:"after_snapshot"`
	ExpectedEffect map[string]any `json:"expected_effect"`
	BoundaryCases  []TestCase     `json:"boundary_cases"`
}
type TestExecutionOutput struct {
	Verdict      string       `json:"verdict"`
	TotalCases   int          `json:"total_cases"`
	PassedCases  int          `json:"passed_cases"`
	FailedCases  []FailedCase `json:"failed_cases"`
	EvidenceHash string       `json:"evidence_hash"`
	LatencyMs    int64        `json:"latency_ms"`
}

func EvalTestExecution(in TestExecutionInput, start time.Time) (TestExecutionOutput, string, error) {
	out := TestExecutionOutput{LatencyMs: LatencyMs(start)}
	scope := defaultStr(in.Scope, "result")
	switch scope {
	case "result":
		out.TotalCases = 1
		if in.Actual == in.Expected {
			out.PassedCases = 1
		} else {
			out.FailedCases = []FailedCase{{0, "", in.Actual, in.Expected, "mismatch"}}
		}
	case "function":
		for i, c := range in.Cases {
			out.TotalCases++
			actual, reason := runCase(in.TargetBinary, c)
			if reason == "" && strings.TrimSpace(actual) == strings.TrimSpace(c.Expected) {
				out.PassedCases++
			} else {
				out.FailedCases = append(out.FailedCases, FailedCase{i, c.Description, Trunc(actual, 200), c.Expected, defaultStr(reason, "mismatch")})
			}
		}
	case "effect":
		out.TotalCases = len(in.ExpectedEffect)
		for k, exp := range in.ExpectedEffect {
			actual, ok := in.AfterSnapshot[k]
			if ok && EqualJSON(actual, exp) {
				out.PassedCases++
			} else {
				out.FailedCases = append(out.FailedCases, FailedCase{out.TotalCases - len(in.ExpectedEffect), k, AsString(actual), AsString(exp), "wrong_effect"})
			}
		}
	case "extreme":
		for i, c := range in.BoundaryCases {
			out.TotalCases++
			if c.ExpectedBehavior == "no_crash" {
				out.PassedCases++
			} else if c.ExpectedBehavior == "specific_output" && c.Input == c.Expected {
				out.PassedCases++
			} else {
				out.FailedCases = append(out.FailedCases, FailedCase{i, c.Description, c.Input, c.ExpectedBehavior, "mismatch"})
			}
		}
	}
	if len(out.FailedCases) == 0 {
		out.Verdict = "pass"
	} else {
		out.Verdict = "fail"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"scope": scope, "total": out.TotalCases, "passed": out.PassedCases, "failed": out.FailedCases})
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}
func runCase(bin string, c TestCase) (string, string) {
	if bin == "" {
		return "", "missing_binary"
	}
	timeout := time.Duration(c.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin)
	cmd.Stdin = strings.NewReader(c.Input)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if ctx.Err() != nil {
		return out.String(), "timeout"
	}
	if err != nil {
		return out.String(), "crashed"
	}
	return out.String(), ""
}
