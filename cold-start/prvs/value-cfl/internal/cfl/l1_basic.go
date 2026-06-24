package cfl

import (
	"bufio"
	"encoding/json"
	"math"
	"os"
	"strings"
	"time"
)

type BudgetInput struct {
	Op           string  `json:"op"`
	TaskID       string  `json:"task_id"`
	Resource     string  `json:"resource"`
	BudgetCap    float64 `json:"budget_cap"`
	DeltaConsume float64 `json:"delta_consume"`
	StatePath    string  `json:"state_path,omitempty"`
}
type BudgetOutput struct {
	Verdict      string  `json:"verdict"`
	Resource     string  `json:"resource"`
	BudgetCap    float64 `json:"budget_cap"`
	Consumed     float64 `json:"consumed"`
	Remaining    float64 `json:"remaining"`
	UsagePercent float64 `json:"usage_percent"`
	Phase        string  `json:"phase"`
	EvidenceHash string  `json:"evidence_hash"`
}
type budgetState map[string]map[string]BudgetOutput

func EvalBudget(in BudgetInput, start time.Time) (BudgetOutput, string, error) {
	if in.TaskID == "" {
		in.TaskID = "default"
	}
	if in.Resource == "" {
		in.Resource = "custom"
	}
	st := loadBudget(in.StatePath)
	rec := st[in.TaskID][in.Resource]
	rec.Resource = in.Resource
	switch defaultStr(in.Op, "check") {
	case "allocate":
		rec.BudgetCap = in.BudgetCap
		rec.Consumed = 0
	case "consume":
		rec.Consumed += in.DeltaConsume
		if rec.BudgetCap == 0 {
			rec.BudgetCap = in.BudgetCap
		}
	case "reset":
		rec = BudgetOutput{Resource: in.Resource, BudgetCap: in.BudgetCap}
	case "check":
		if rec.Resource == "" {
			rec = BudgetOutput{Resource: in.Resource, BudgetCap: in.BudgetCap}
		}
	}
	rec.Remaining = rec.BudgetCap - rec.Consumed
	if rec.BudgetCap > 0 {
		rec.UsagePercent = Round(rec.Consumed/rec.BudgetCap, 6)
	}
	switch {
	case rec.BudgetCap == 0:
		rec.Verdict = "n/a"
		rec.Phase = "fresh"
	case rec.Consumed > rec.BudgetCap:
		rec.Verdict = "fail"
		rec.Phase = "exceeded"
	case rec.UsagePercent >= 0.8:
		rec.Verdict = "warn"
		rec.Phase = "approaching"
	case rec.Consumed == 0:
		rec.Verdict = "pass"
		rec.Phase = "fresh"
	default:
		rec.Verdict = "pass"
		rec.Phase = "active"
	}
	rec.EvidenceHash = EvidenceHash(map[string]any{"task": in.TaskID, "resource": in.Resource, "cap": rec.BudgetCap, "consumed": rec.Consumed})
	if st[in.TaskID] == nil {
		st[in.TaskID] = map[string]BudgetOutput{}
	}
	st[in.TaskID][in.Resource] = rec
	saveBudget(in.StatePath, st)
	return rec, rec.Verdict, nil
}
func budgetPath(p string) string {
	if p != "" {
		return p
	}
	return ".value-cfl-state/budget.json"
}
func loadBudget(p string) budgetState {
	path := budgetPath(p)
	b, err := os.ReadFile(path)
	if err != nil {
		return budgetState{}
	}
	var st budgetState
	if json.Unmarshal(b, &st) != nil {
		return budgetState{}
	}
	return st
}
func saveBudget(p string, st budgetState) {
	path := budgetPath(p)
	_ = os.MkdirAll(dirOf(path), 0o755)
	b, _ := json.MarshalIndent(st, "", "  ")
	_ = os.WriteFile(path, b, 0o644)
}
func dirOf(p string) string {
	i := len(p) - 1
	for ; i >= 0; i-- {
		if p[i] == '/' {
			break
		}
	}
	if i <= 0 {
		return "."
	}
	return p[:i]
}

type ObservationField struct {
	Name     string `json:"name"`
	JsonPath string `json:"json_path"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}
type PerceiverInput struct {
	EventSource       string           `json:"event_source"`
	SourceFormat      string           `json:"source_format"`
	Events            []map[string]any `json:"events,omitempty"`
	ObservationSchema struct {
		Fields []ObservationField `json:"fields"`
	} `json:"observation_schema"`
	Window struct {
		Mode    string `json:"mode"`
		StartTs int64  `json:"start_ts"`
		EndTs   int64  `json:"end_ts"`
		N       int    `json:"n"`
	} `json:"window"`
}
type PerceiverOutput struct {
	Verdict           string           `json:"verdict"`
	Observations      []map[string]any `json:"observations"`
	TotalCount        int              `json:"total_count"`
	MissingCount      int              `json:"missing_count"`
	CompletenessRatio float64          `json:"completeness_ratio"`
	EvidenceHash      string           `json:"evidence_hash"`
	LatencyMs         int64            `json:"latency_ms"`
}

func EvalPerceiver(in PerceiverInput, start time.Time) (PerceiverOutput, string, error) {
	raws := in.Events
	if len(raws) == 0 && in.EventSource != "" && in.EventSource != "stdin" {
		var err error
		raws, err = readEvents(in.EventSource, in.SourceFormat)
		if err != nil {
			return PerceiverOutput{Verdict: "fail", LatencyMs: LatencyMs(start)}, "fail", err
		}
	}
	raws = applyWindow(raws, in.Window.Mode, in.Window.StartTs, in.Window.EndTs, in.Window.N)
	out := PerceiverOutput{TotalCount: len(raws), LatencyMs: LatencyMs(start)}
	for _, ev := range raws {
		obs := map[string]any{}
		missing := false
		for _, f := range in.ObservationSchema.Fields {
			path := defaultStr(f.JsonPath, f.Name)
			val, ok := GetPath(ev, path)
			if !ok {
				if f.Required {
					missing = true
				}
				continue
			}
			if f.Type != "" && !typeMatches(val, f.Type) {
				if f.Required {
					missing = true
				}
				continue
			}
			obs[f.Name] = val
		}
		if missing {
			out.MissingCount++
		} else {
			out.Observations = append(out.Observations, obs)
		}
	}
	if out.TotalCount > 0 {
		out.CompletenessRatio = Round(float64(len(out.Observations))/float64(out.TotalCount), 6)
	}
	switch {
	case out.TotalCount == 0:
		out.Verdict = "fail"
	case out.MissingCount == 0:
		out.Verdict = "pass"
	default:
		out.Verdict = "partial"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"total": out.TotalCount, "observed": len(out.Observations), "missing": out.MissingCount})
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}
func readEvents(path, format string) ([]map[string]any, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var arr []map[string]any
	if defaultStr(format, "jsonl") == "json-array" {
		err = json.Unmarshal(b, &arr)
		return arr, err
	}
	scan := bufio.NewScanner(strings.NewReader(string(b)))
	for scan.Scan() {
		var m map[string]any
		if err := json.Unmarshal(scan.Bytes(), &m); err == nil {
			arr = append(arr, m)
		}
	}
	return arr, scan.Err()
}
func applyWindow(raws []map[string]any, mode string, start, end int64, n int) []map[string]any {
	switch mode {
	case "last_n":
		if n > 0 && len(raws) > n {
			return raws[len(raws)-n:]
		}
	case "time_range":
		out := []map[string]any{}
		for _, m := range raws {
			ts, _ := AsFloat(m["ts"])
			if int64(ts) >= start && (end == 0 || int64(ts) <= end) {
				out = append(out, m)
			}
		}
		return out
	}
	return raws
}

type EvalRule struct {
	ID        string  `json:"id"`
	Predicate string  `json:"predicate"`
	Weight    float64 `json:"weight"`
	Score     float64 `json:"score"`
}
type EvaluatorInput struct {
	Observations []map[string]any `json:"observations"`
	Rules        []EvalRule       `json:"rules"`
	Aggregation  string           `json:"aggregation"`
	Threshold    *float64         `json:"threshold,omitempty"`
}
type PerObservationScore struct {
	Index        int      `json:"index"`
	MatchedRules []string `json:"matched_rules"`
	Score        float64  `json:"score"`
}
type Distribution struct {
	Mean   float64 `json:"mean"`
	Max    float64 `json:"max"`
	Min    float64 `json:"min"`
	Stddev float64 `json:"stddev"`
}
type EvaluatorOutput struct {
	Verdict        string                `json:"verdict"`
	PerObservation []PerObservationScore `json:"per_observation"`
	AggregateScore float64               `json:"aggregate_score"`
	Distribution   Distribution          `json:"distribution"`
	EvidenceHash   string                `json:"evidence_hash"`
	LatencyMs      int64                 `json:"latency_ms"`
}

func EvalEvaluator(in EvaluatorInput, start time.Time) (EvaluatorOutput, string, error) {
	out := EvaluatorOutput{LatencyMs: LatencyMs(start)}
	if len(in.Observations) == 0 || len(in.Rules) == 0 {
		out.Verdict = "n/a"
		out.EvidenceHash = EvidenceHash("empty")
		return out, "n/a", nil
	}
	scores := []float64{}
	for i, obs := range in.Observations {
		po := PerObservationScore{Index: i}
		for _, r := range in.Rules {
			pr, err := EvalPredicate(obs, r.Predicate)
			if err == nil && pr.Result {
				po.MatchedRules = append(po.MatchedRules, r.ID)
				w := r.Weight
				if w == 0 {
					w = 1
				}
				po.Score += w * r.Score
			}
		}
		po.Score = Round(po.Score, 6)
		out.PerObservation = append(out.PerObservation, po)
		scores = append(scores, po.Score)
	}
	out.AggregateScore = Round(aggregate(scores, defaultStr(in.Aggregation, "mean")), 6)
	out.Distribution = dist(scores)
	if in.Threshold != nil {
		if out.AggregateScore >= *in.Threshold {
			out.Verdict = "pass"
		} else {
			out.Verdict = "fail"
		}
	} else {
		out.Verdict = "n/a"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"per": out.PerObservation, "agg": out.AggregateScore})
	out.LatencyMs = LatencyMs(start)
	return out, out.Verdict, nil
}
func aggregate(xs []float64, mode string) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	switch mode {
	case "max":
		m := xs[0]
		for _, x := range xs {
			if x > m {
				m = x
			}
		}
		return m
	case "min":
		m := xs[0]
		for _, x := range xs {
			if x < m {
				m = x
			}
		}
		return m
	case "weighted_sum":
		s := 0.0
		for _, x := range xs {
			s += x
		}
		return s
	default:
		return mean(xs)
	}
}
func dist(xs []float64) Distribution {
	d := Distribution{Mean: mean(xs), Max: math.Inf(-1), Min: math.Inf(1)}
	for _, x := range xs {
		if x > d.Max {
			d.Max = x
		}
		if x < d.Min {
			d.Min = x
		}
	}
	s := 0.0
	for _, x := range xs {
		s += (x - d.Mean) * (x - d.Mean)
	}
	if len(xs) > 0 {
		d.Stddev = math.Sqrt(s / float64(len(xs)))
	}
	d.Mean = Round(d.Mean, 6)
	d.Max = Round(d.Max, 6)
	d.Min = Round(d.Min, 6)
	d.Stddev = Round(d.Stddev, 6)
	return d
}

type DeviationInput struct {
	DeviationType string             `json:"deviation_type"`
	Current       map[string]float64 `json:"current"`
	Reference     map[string]float64 `json:"reference"`
	Operator      string             `json:"operator"`
	Threshold     float64            `json:"threshold"`
	NormType      string             `json:"norm_type"`
	WarnThreshold float64            `json:"warn_threshold"`
	FailThreshold float64            `json:"fail_threshold"`
}
type DeviationOutput struct {
	Verdict      string             `json:"verdict"`
	Magnitude    float64            `json:"magnitude"`
	Direction    string             `json:"direction"`
	PerDimension map[string]float64 `json:"per_dimension"`
	Severity     string             `json:"severity"`
	EvidenceHash string             `json:"evidence_hash"`
}

func EvalDeviation(in DeviationInput, start time.Time) (DeviationOutput, string, error) {
	out := DeviationOutput{PerDimension: map[string]float64{}, Severity: "normal"}
	keysMap := map[string]bool{}
	for k := range in.Current {
		keysMap[k] = true
	}
	for k := range in.Reference {
		keysMap[k] = true
	}
	keys := SortedKeys(keysMap)
	sum := 0.0
	for _, k := range keys {
		d := in.Current[k] - in.Reference[k]
		out.PerDimension[k] = Round(d, 6)
		sum += d
	}
	out.Magnitude = Round(calcMagnitude(out.PerDimension, keys, defaultStr(in.NormType, "euclidean"), in.Current, in.Reference), 6)
	if sum > 0 {
		out.Direction = "positive"
	} else if sum < 0 {
		out.Direction = "negative"
	} else {
		out.Direction = "zero"
	}
	warn := in.WarnThreshold
	if warn == 0 {
		warn = in.Threshold
	}
	fail := in.FailThreshold
	if fail == 0 {
		fail = warn
	}
	if in.DeviationType == "threshold_trigger" {
		hit := compare(out.Magnitude, defaultStr(in.Operator, ">"), in.Threshold)
		if hit {
			out.Verdict = "fail"
			out.Severity = "alert"
		} else {
			out.Verdict = "pass"
		}
	} else {
		switch {
		case fail > 0 && out.Magnitude >= fail:
			out.Verdict = "fail"
			out.Severity = "critical"
		case warn > 0 && out.Magnitude >= warn:
			out.Verdict = "warn"
			out.Severity = "approaching"
		default:
			out.Verdict = "pass"
		}
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"magnitude": out.Magnitude, "per": out.PerDimension, "severity": out.Severity})
	return out, out.Verdict, nil
}
func calcMagnitude(per map[string]float64, keys []string, norm string, current, ref map[string]float64) float64 {
	switch norm {
	case "manhattan":
		s := 0.0
		for _, k := range keys {
			s += math.Abs(per[k])
		}
		return s
	case "cosine":
		dot, ac, bc := 0.0, 0.0, 0.0
		for _, k := range keys {
			dot += current[k] * ref[k]
			ac += current[k] * current[k]
			bc += ref[k] * ref[k]
		}
		if ac == 0 || bc == 0 {
			return 1
		}
		return 1 - dot/(math.Sqrt(ac)*math.Sqrt(bc))
	default:
		s := 0.0
		for _, k := range keys {
			s += per[k] * per[k]
		}
		return math.Sqrt(s)
	}
}
func compare(a float64, op string, b float64) bool {
	switch op {
	case ">":
		return a > b
	case "<":
		return a < b
	case "==":
		return math.Abs(a-b) < 1e-9
	case "!=":
		return math.Abs(a-b) >= 1e-9
	case ">=":
		return a >= b
	case "<=":
		return a <= b
	default:
		return a > b
	}
}
