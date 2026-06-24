package cfl

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type TemporalInput struct {
	Events      []TemporalEvent `json:"events"`
	Strict      *bool           `json:"strict"`
	ToleranceMs int64           `json:"tolerance_ms"`
}
type TemporalEvent struct {
	ID string `json:"id"`
	Ts int64  `json:"ts"`
}
type TemporalViolation struct {
	Index  int    `json:"index"`
	ID     string `json:"id"`
	Reason string `json:"reason"`
	PrevTs int64  `json:"prev_ts"`
	CurTs  int64  `json:"cur_ts"`
}
type TemporalOutput struct {
	Verdict    string              `json:"verdict"`
	Violations []TemporalViolation `json:"violations"`
	EventCount int                 `json:"event_count"`
	LatencyMs  int64               `json:"latency_ms"`
}

func EvalTemporalOrder(in TemporalInput, start time.Time) (TemporalOutput, string, error) {
	strict := boolDefault(in.Strict, true)
	out := TemporalOutput{EventCount: len(in.Events)}
	for i := 1; i < len(in.Events); i++ {
		prev, cur := in.Events[i-1], in.Events[i]
		if cur.Ts+in.ToleranceMs < prev.Ts {
			out.Violations = append(out.Violations, TemporalViolation{Index: i, ID: cur.ID, Reason: "backdate", PrevTs: prev.Ts, CurTs: cur.Ts})
			continue
		}
		if strict && cur.Ts == prev.Ts {
			out.Violations = append(out.Violations, TemporalViolation{Index: i, ID: cur.ID, Reason: "duplicate_ts", PrevTs: prev.Ts, CurTs: cur.Ts})
		}
	}
	out.Verdict = "pass"
	if len(out.Violations) > 0 {
		out.Verdict = "fail"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

type HashChainInput struct {
	Records      []map[string]any `json:"records"`
	HashKey      string           `json:"hash_key"`
	PrevKey      string           `json:"prev_key"`
	GenesisEmpty *bool            `json:"genesis_empty"`
}
type HashChainViolation struct {
	Index        int    `json:"index"`
	Reason       string `json:"reason"`
	ExpectedPrev string `json:"expected_prev,omitempty"`
	ActualPrev   string `json:"actual_prev,omitempty"`
	ExpectedSelf string `json:"expected_self,omitempty"`
	ActualSelf   string `json:"actual_self,omitempty"`
}
type HashChainOutput struct {
	Verdict    string               `json:"verdict"`
	Violations []HashChainViolation `json:"violations"`
	Count      int                  `json:"count"`
	LatencyMs  int64                `json:"latency_ms"`
}

func EvalHashChain(in HashChainInput, start time.Time) (HashChainOutput, string, error) {
	hashKey := defaultStr(in.HashKey, "self_hash")
	prevKey := defaultStr(in.PrevKey, "prev_hash")
	genesisEmpty := boolDefault(in.GenesisEmpty, true)
	out := HashChainOutput{Count: len(in.Records)}
	prev := ""
	for i, rec := range in.Records {
		actualPrev := asString(rec[prevKey])
		if i == 0 && genesisEmpty {
			if actualPrev != "" {
				out.Violations = append(out.Violations, HashChainViolation{Index: i, Reason: "prev_mismatch", ExpectedPrev: "", ActualPrev: actualPrev})
			}
		} else if actualPrev != prev {
			out.Violations = append(out.Violations, HashChainViolation{Index: i, Reason: "prev_mismatch", ExpectedPrev: prev, ActualPrev: actualPrev})
		}
		actualSelf := asString(rec[hashKey])
		without := map[string]any{}
		for k, v := range rec {
			if k != hashKey {
				without[k] = v
			}
		}
		expectedSelf := sha256Ref(canonicalBytes(without))
		if actualSelf != expectedSelf {
			out.Violations = append(out.Violations, HashChainViolation{Index: i, Reason: "self_hash_wrong", ExpectedSelf: expectedSelf, ActualSelf: actualSelf})
		}
		prev = actualSelf
	}
	out.Verdict = "pass"
	if len(out.Violations) > 0 {
		out.Verdict = "fail"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

type CausalInput struct {
	Events []CausalEvent `json:"events"`
}
type CausalEvent struct {
	ID      string   `json:"id"`
	Parents []string `json:"parents"`
	Ts      int64    `json:"ts,omitempty"`
}
type CausalViolation struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
	Detail string `json:"detail"`
}
type CausalOutput struct {
	Verdict    string            `json:"verdict"`
	TopoOrder  []string          `json:"topo_order,omitempty"`
	Violations []CausalViolation `json:"violations"`
	EventCount int               `json:"event_count"`
	LatencyMs  int64             `json:"latency_ms"`
}

func EvalCausalLink(in CausalInput, start time.Time) (CausalOutput, string, error) {
	out := CausalOutput{EventCount: len(in.Events)}
	byID := map[string]CausalEvent{}
	for _, ev := range in.Events {
		byID[ev.ID] = ev
	}
	children := map[string][]string{}
	indeg := map[string]int{}
	for _, ev := range in.Events {
		indeg[ev.ID] = 0
	}
	for _, ev := range in.Events {
		for _, p := range ev.Parents {
			if p == ev.ID {
				out.Violations = append(out.Violations, CausalViolation{ID: ev.ID, Reason: "self_parent", Detail: p})
				continue
			}
			pev, ok := byID[p]
			if !ok {
				out.Violations = append(out.Violations, CausalViolation{ID: ev.ID, Reason: "missing_parent", Detail: p})
				continue
			}
			if pev.Ts != 0 && ev.Ts != 0 && pev.Ts > ev.Ts {
				out.Violations = append(out.Violations, CausalViolation{ID: ev.ID, Reason: "ts_inversion", Detail: p})
			}
			children[p] = append(children[p], ev.ID)
			indeg[ev.ID]++
		}
	}
	for k := range children {
		sort.Strings(children[k])
	}
	var ready []string
	for id, d := range indeg {
		if d == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	var topo []string
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		topo = append(topo, id)
		for _, ch := range children[id] {
			indeg[ch]--
			if indeg[ch] == 0 {
				ready = append(ready, ch)
				sort.Strings(ready)
			}
		}
	}
	if len(topo) != len(in.Events) {
		for _, id := range sortedMapKeys(indeg) {
			if indeg[id] > 0 {
				out.Violations = append(out.Violations, CausalViolation{ID: id, Reason: "cycle", Detail: "node remains after topological sort"})
			}
		}
	}
	out.Verdict = "pass"
	if len(out.Violations) > 0 {
		out.Verdict = "fail"
	} else {
		out.TopoOrder = topo
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

func sortedMapKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

type GateInput struct {
	NewEvent Event     `json:"new_event"`
	Tail     TailState `json:"tail"`
	Strict   *bool     `json:"strict"`
	KnownIDs []string  `json:"known_ids,omitempty"`
}
type Event struct {
	ID       string `json:"id"`
	Ts       int64  `json:"ts"`
	PrevHash string `json:"prev_hash"`
	SelfHash string `json:"self_hash"`
}
type TailState struct {
	LastTs       int64  `json:"last_ts"`
	LastSelfHash string `json:"last_self_hash"`
	Empty        bool   `json:"empty"`
}
type GateOutput struct {
	Verdict   string   `json:"verdict"`
	Reasons   []string `json:"reasons"`
	LatencyMs int64    `json:"latency_ms"`
}

func EvalAppendOnlyGate(in GateInput, start time.Time) (GateOutput, string, error) {
	strict := boolDefault(in.Strict, true)
	out := GateOutput{}
	if in.Tail.Empty {
		if in.NewEvent.PrevHash != "" {
			out.Reasons = append(out.Reasons, "prev_hash_mismatch")
		}
	} else {
		if strict && in.NewEvent.Ts <= in.Tail.LastTs {
			out.Reasons = append(out.Reasons, "ts_not_advance")
		}
		if !strict && in.NewEvent.Ts < in.Tail.LastTs {
			out.Reasons = append(out.Reasons, "ts_not_advance")
		}
		if in.NewEvent.PrevHash != in.Tail.LastSelfHash {
			out.Reasons = append(out.Reasons, "prev_hash_mismatch")
		}
	}
	if stringSet(in.KnownIDs)[in.NewEvent.ID] {
		out.Reasons = append(out.Reasons, "id_duplicate")
	}
	out.Verdict = "pass"
	if len(out.Reasons) > 0 {
		out.Verdict = "fail"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

type SpatialInput struct {
	SubjectFrom string `json:"subject_from"`
	ObjectFrom  string `json:"object_from"`
	Action      string `json:"action,omitempty"`
}
type SpatialOutput struct {
	Verdict      string `json:"verdict"`
	SubjectLevel string `json:"subject_level"`
	ObjectLevel  string `json:"object_level"`
	Reason       string `json:"reason"`
	LatencyMs    int64  `json:"latency_ms"`
}

func EvalSpatialEmbed(in SpatialInput, start time.Time) (SpatialOutput, string, error) {
	sl, sn := inferLevel(in.SubjectFrom)
	ol, on := inferLevel(in.ObjectFrom)
	out := SpatialOutput{SubjectLevel: sl, ObjectLevel: ol}
	if sn < 0 || on < 0 {
		out.Verdict = "deny"
		out.Reason = "unknown_level"
	} else if on > sn {
		out.Verdict = "deny"
		out.Reason = "object_level_exceeds_subject_level"
	} else {
		out.Verdict = "allow"
		out.Reason = "subject_level_covers_object_level"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

func inferLevel(from string) (string, int) {
	s := strings.ToLower(strings.TrimSpace(from))
	switch {
	case s == "":
		return "unknown", -1
	case strings.Contains(s, "cfl-validated:l0") || strings.Contains(s, "transformed:l0"):
		return "L0(transformed)", 0
	case strings.Contains(s, "cfl-validated:l1") || strings.Contains(s, "transformed:l1"):
		return "L1(transformed)", 1
	case strings.Contains(s, "cfl-validated:l2") || strings.Contains(s, "transformed:l2"):
		return "L2_candidate(transformed)", 2
	case strings.Contains(s, "l2") || strings.Contains(s, "constitution") || strings.Contains(s, "bornfly"):
		return "L2_candidate", 2
	case strings.Contains(s, "l1") || strings.Contains(s, "module") || strings.Contains(s, "goal") || strings.Contains(s, "resource"):
		return "L1", 1
	case strings.Contains(s, "l0") || strings.Contains(s, "sensor") || strings.Contains(s, "event") || strings.Contains(s, "raw"):
		return "L0", 0
	default:
		return "unknown", -1
	}
}

type DerivationInput struct {
	Steps      []Step `json:"steps"`
	ChainStyle string `json:"chain_style"`
}
type Step struct {
	Operator       string         `json:"operator"`
	Input          string         `json:"input"`
	ExpectedOutput string         `json:"expected_output"`
	Args           map[string]any `json:"args,omitempty"`
}
type DerivationOutput struct {
	Verdict     string       `json:"verdict"`
	StepResults []StepResult `json:"step_results"`
	FailedAt    int          `json:"failed_at"`
	LatencyMs   int64        `json:"latency_ms"`
}
type StepResult struct {
	Index        int    `json:"index"`
	Operator     string `json:"operator"`
	Pass         bool   `json:"pass"`
	ActualOutput string `json:"actual_output,omitempty"`
}

func EvalDerivationLink(in DerivationInput, start time.Time) (DerivationOutput, string, error) {
	style := defaultStr(in.ChainStyle, "linked")
	out := DerivationOutput{FailedAt: -1}
	var prev []byte
	for i, st := range in.Steps {
		inp, err := base64.StdEncoding.DecodeString(st.Input)
		if err != nil || len(inp) > 1<<20 {
			out.StepResults = append(out.StepResults, StepResult{Index: i, Operator: st.Operator, Pass: false, ActualOutput: "decode_input_error"})
			if out.FailedAt == -1 {
				out.FailedAt = i
			}
			continue
		}
		if style == "linked" && i > 0 && !bytes.Equal(inp, prev) {
			out.StepResults = append(out.StepResults, StepResult{Index: i, Operator: st.Operator, Pass: false, ActualOutput: base64.StdEncoding.EncodeToString(prev)})
			if out.FailedAt == -1 {
				out.FailedAt = i
			}
			prev = inp
			continue
		}
		actual, err := applyOperator(st.Operator, inp)
		if err != nil {
			out.StepResults = append(out.StepResults, StepResult{Index: i, Operator: st.Operator, Pass: false, ActualOutput: "operator_error:" + err.Error()})
			if out.FailedAt == -1 {
				out.FailedAt = i
			}
			prev = actual
			continue
		}
		exp, err := base64.StdEncoding.DecodeString(st.ExpectedOutput)
		pass := err == nil && bytes.Equal(actual, exp)
		res := StepResult{Index: i, Operator: st.Operator, Pass: pass}
		if !pass {
			res.ActualOutput = base64.StdEncoding.EncodeToString(actual)
			if out.FailedAt == -1 {
				out.FailedAt = i
			}
		}
		out.StepResults = append(out.StepResults, res)
		prev = actual
	}
	out.Verdict = "pass"
	if out.FailedAt != -1 {
		out.Verdict = "fail"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

func applyOperator(op string, input []byte) ([]byte, error) {
	switch op {
	case "sha256":
		h := sha256.Sum256(input)
		return h[:], nil
	case "sha512":
		h := sha512.Sum512(input)
		return h[:], nil
	case "base64", "base64-encode":
		return []byte(base64.StdEncoding.EncodeToString(input)), nil
	case "base64-decode":
		return base64.StdEncoding.DecodeString(string(input))
	case "json-canon", "json-canonicalize":
		var v any
		if err := json.Unmarshal(input, &v); err != nil {
			return nil, err
		}
		return canonicalBytes(v), nil
	default:
		return nil, fmt.Errorf("unsupported operator %q", op)
	}
}

type ProtocolInput struct {
	Protocol string         `json:"protocol"`
	Payload  map[string]any `json:"payload"`
	Required []string       `json:"required,omitempty"`
}
type ProtocolOutput struct {
	Verdict    string   `json:"verdict"`
	Protocol   string   `json:"protocol"`
	Violations []string `json:"violations"`
	LatencyMs  int64    `json:"latency_ms"`
}

func EvalProtocolValidate(in ProtocolInput, start time.Time) (ProtocolOutput, string, error) {
	out := ProtocolOutput{Protocol: in.Protocol}
	for _, req := range in.Required {
		if _, ok := getPath(in.Payload, req); !ok {
			out.Violations = append(out.Violations, "missing_required:"+req)
		}
	}
	switch in.Protocol {
	case "http":
		code, ok := asInt(in.Payload["status_code"])
		if !ok || code < 100 || code > 599 {
			out.Violations = append(out.Violations, "invalid_status_code")
		}
		if _, ok := in.Payload["headers"].(map[string]any); !ok {
			out.Violations = append(out.Violations, "headers_not_object")
		}
	case "json", "cfl-stdin-json":
		if raw, ok := in.Payload["raw"].(string); ok {
			if !json.Valid([]byte(raw)) {
				out.Violations = append(out.Violations, "invalid_json")
			}
		} else if in.Protocol == "cfl-stdin-json" && len(in.Payload) == 0 {
			out.Violations = append(out.Violations, "empty_payload")
		}
	case "jsonl":
		raw, ok := in.Payload["raw"].(string)
		if !ok {
			out.Violations = append(out.Violations, "raw_required")
		} else {
			for i, line := range strings.Split(raw, "\n") {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				if !json.Valid([]byte(line)) {
					out.Violations = append(out.Violations, fmt.Sprintf("invalid_jsonl_line:%d", i+1))
				}
			}
		}
	default:
		out.Violations = append(out.Violations, "unsupported_protocol")
	}
	out.Verdict = "pass"
	if len(out.Violations) > 0 {
		out.Verdict = "fail"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

type SchemaInput struct {
	Records     []SchemaRecord `json:"records"`
	CompatPairs []CompatPair   `json:"compat_pairs,omitempty"`
}
type SchemaRecord struct {
	CflID      string   `json:"cfl_id"`
	SchemaName string   `json:"schema_name"`
	Fields     []string `json:"fields"`
	Required   []string `json:"required,omitempty"`
}
type CompatPair struct {
	Producer string `json:"producer"`
	Consumer string `json:"consumer"`
}
type SchemaViolation struct {
	Kind         string   `json:"kind"`
	SchemaName   string   `json:"schema_name,omitempty"`
	MissingHere  []string `json:"missing_here,omitempty"`
	ExtraHere    []string `json:"extra_here,omitempty"`
	ProducerName string   `json:"producer,omitempty"`
	ConsumerName string   `json:"consumer,omitempty"`
}
type SchemaOutput struct {
	Verdict    string            `json:"verdict"`
	Violations []SchemaViolation `json:"violations"`
	LatencyMs  int64             `json:"latency_ms"`
}

func EvalSchemaConsistency(in SchemaInput, start time.Time) (SchemaOutput, string, error) {
	out := SchemaOutput{}
	byName := map[string][]SchemaRecord{}
	for _, r := range in.Records {
		byName[r.SchemaName] = append(byName[r.SchemaName], r)
	}
	fieldSet := map[string]map[string]bool{}
	reqSet := map[string]map[string]bool{}
	for _, name := range sortedSchemaNames(byName) {
		recs := byName[name]
		base := stringSet(recs[0].Fields)
		fieldSet[name] = base
		req := stringSet(recs[0].Required)
		if len(req) == 0 {
			req = base
		}
		reqSet[name] = req
		for _, r := range recs[1:] {
			cur := stringSet(r.Fields)
			missing := setDiff(base, cur)
			extra := setDiff(cur, base)
			if len(missing) > 0 || len(extra) > 0 {
				out.Violations = append(out.Violations, SchemaViolation{Kind: "schema_drift", SchemaName: name, MissingHere: missing, ExtraHere: extra})
			}
		}
	}
	for _, p := range in.CompatPairs {
		prod, okp := fieldSet[p.Producer]
		cons, okc := reqSet[p.Consumer]
		if !okp || !okc {
			continue
		}
		missing := setDiff(cons, prod)
		if len(missing) > 0 {
			out.Violations = append(out.Violations, SchemaViolation{Kind: "compat_break", MissingHere: missing, ProducerName: p.Producer, ConsumerName: p.Consumer})
		}
	}
	out.Verdict = "pass"
	if len(out.Violations) > 0 {
		out.Verdict = "fail"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

func sortedSchemaNames(m map[string][]SchemaRecord) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

type DeterministicInput struct {
	RelationKind string         `json:"relation_kind"`
	Source       string         `json:"source"`
	Operator     string         `json:"operator,omitempty"`
	Args         map[string]any `json:"args,omitempty"`
}
type DeterministicOutput struct {
	Tag       string `json:"tag"`
	Verdict   string `json:"verdict"`
	Reason    string `json:"reason"`
	LatencyMs int64  `json:"latency_ms"`
}

func EvalDeterministicTag(in DeterministicInput, start time.Time) (DeterministicOutput, string, error) {
	src := strings.ToLower(in.Source)
	op := strings.ToLower(in.Operator)
	kind := strings.ToLower(in.RelationKind)
	out := DeterministicOutput{Tag: "unknown", Verdict: "needs-human", Reason: "no_rule_matched"}
	switch {
	case strings.HasPrefix(src, "llm-api:") || src == "llm-api" || src == "subjective-text":
		out = DeterministicOutput{Tag: "nondeterministic", Verdict: "pass", Reason: "source_nondeterministic"}
	case src == "binary-exec" || src == "local-file" || src == "cfl" || strings.HasPrefix(src, "cfl:"):
		out = DeterministicOutput{Tag: "deterministic", Verdict: "pass", Reason: "source_deterministic"}
	case kind == "statistical":
		out = DeterministicOutput{Tag: "statistical", Verdict: "pass", Reason: "relation_kind_statistical"}
	case kind == "subjective":
		out = DeterministicOutput{Tag: "nondeterministic", Verdict: "pass", Reason: "relation_kind_subjective"}
	case deterministicOperator(op):
		out = DeterministicOutput{Tag: "deterministic", Verdict: "pass", Reason: "operator_deterministic"}
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

func deterministicOperator(op string) bool {
	switch op {
	case "sha256", "sha512", "ed25519-verify", "base64", "base64-encode", "base64-decode", "json-canon", "json-canonicalize":
		return true
	}
	return false
}

type StatisticalInput struct {
	Samples    []float64 `json:"samples"`
	Samples2   []float64 `json:"samples2,omitempty"`
	Categories []string  `json:"categories,omitempty"`
	Claim      Claim     `json:"claim"`
}
type Claim struct {
	Kind      string             `json:"kind"`
	Target    float64            `json:"target,omitempty"`
	Epsilon   float64            `json:"epsilon,omitempty"`
	Threshold float64            `json:"threshold,omitempty"`
	Expected  map[string]float64 `json:"expected,omitempty"`
}
type StatisticalOutput struct {
	Verdict     string  `json:"verdict"`
	Kind        string  `json:"kind"`
	ActualValue float64 `json:"actual_value,omitempty"`
	Detail      string  `json:"detail,omitempty"`
	SampleSize  int     `json:"sample_size"`
	LatencyMs   int64   `json:"latency_ms"`
}

func EvalStatisticalLaw(in StatisticalInput, start time.Time) (StatisticalOutput, string, error) {
	kind := defaultStr(in.Claim.Kind, "mean_convergence")
	out := StatisticalOutput{Kind: kind, SampleSize: len(in.Samples)}
	if kind == "frequency_distribution" {
		out.SampleSize = len(in.Categories)
	}
	if out.SampleSize < 30 {
		out.Verdict = "n/a"
		out.Detail = "sample_size_below_30"
		out.LatencyMs = latencyMs(start)
		return out, out.Verdict, nil
	}
	eps := in.Claim.Epsilon
	if eps == 0 {
		eps = 1e-9
	}
	switch kind {
	case "mean_convergence":
		actual := mean(in.Samples)
		out.ActualValue = round6(actual)
		if math.Abs(actual-in.Claim.Target) <= eps {
			out.Verdict = "pass"
		} else {
			out.Verdict = "fail"
			out.Detail = "mean_outside_epsilon"
		}
	case "pearson_correlation":
		if len(in.Samples) != len(in.Samples2) || len(in.Samples) < 2 {
			out.Verdict = "n/a"
			out.Detail = "invalid_pair_samples"
			break
		}
		actual := pearson(in.Samples, in.Samples2)
		out.ActualValue = round6(actual)
		if actual >= in.Claim.Threshold {
			out.Verdict = "pass"
		} else {
			out.Verdict = "fail"
			out.Detail = "correlation_below_threshold"
		}
	case "frequency_distribution":
		actual := frequencies(in.Categories)
		maxDev := 0.0
		keys := map[string]bool{}
		for k := range in.Claim.Expected {
			keys[k] = true
		}
		for k := range actual {
			keys[k] = true
		}
		for k := range keys {
			d := math.Abs(actual[k] - in.Claim.Expected[k])
			if d > maxDev {
				maxDev = d
			}
		}
		out.ActualValue = round6(maxDev)
		if maxDev <= eps {
			out.Verdict = "pass"
		} else {
			out.Verdict = "fail"
			out.Detail = "frequency_deviation_above_epsilon"
		}
	default:
		out.Verdict = "n/a"
		out.Detail = "unsupported_claim"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

func mean(xs []float64) float64 {
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}
func pearson(a, b []float64) float64 {
	ma, mb := mean(a), mean(b)
	num, da, db := 0.0, 0.0, 0.0
	for i := range a {
		x := a[i] - ma
		y := b[i] - mb
		num += x * y
		da += x * x
		db += y * y
	}
	return num / math.Sqrt(da*db)
}
func frequencies(xs []string) map[string]float64 {
	out := map[string]float64{}
	for _, x := range xs {
		out[x]++
	}
	for k, v := range out {
		out[k] = v / float64(len(xs))
	}
	return out
}
