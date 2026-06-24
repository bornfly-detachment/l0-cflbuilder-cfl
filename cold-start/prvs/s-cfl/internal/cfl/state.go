package cfl

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// A. Runtime orchestration.
type RuntimeInput struct {
	RuntimeID string `json:"runtime_id"`
	Spec      Spec   `json:"spec"`
	Action    string `json:"action"`
	StateDir  string `json:"state_dir,omitempty"`
}
type Spec struct {
	PCfls []CflRef       `json:"p_cfls"`
	RCfls []CflRef       `json:"r_cfls"`
	VCfls []CflRef       `json:"v_cfls"`
	L2    map[string]any `json:"l2"`
}
type CflRef struct {
	ID      string         `json:"id"`
	Command string         `json:"command,omitempty"`
	Args    []string       `json:"args,omitempty"`
	Meta    map[string]any `json:"meta,omitempty"`
}
type RuntimeOutput struct {
	Verdict   string            `json:"verdict"`
	RuntimeID string            `json:"runtime_id"`
	State     string            `json:"state"`
	CflStatus map[string]string `json:"cfl_status"`
	LatencyMs int64             `json:"latency_ms"`
}

func EvalRuntimeOrchestrator(in RuntimeInput, start time.Time) (RuntimeOutput, string, error) {
	out := RuntimeOutput{RuntimeID: in.RuntimeID, CflStatus: map[string]string{}}
	if in.RuntimeID == "" {
		out.Verdict, out.State, out.LatencyMs = "fail", "dead", latencyMs(start)
		return out, out.Verdict, nil
	}
	path := runtimeStatePath(in.StateDir, in.RuntimeID)
	switch defaultStr(in.Action, "status") {
	case "start":
		out.State = "active"
		for _, id := range runtimeCflIDs(in.Spec) {
			out.CflStatus[id] = "active"
		}
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		b, _ := json.MarshalIndent(out, "", "  ")
		if err := os.WriteFile(path, b, 0o644); err != nil {
			out.Verdict, out.State, out.LatencyMs = "fail", "dead", latencyMs(start)
			return out, out.Verdict, err
		}
	case "status":
		b, err := os.ReadFile(path)
		if err != nil {
			out.Verdict, out.State = "fail", "dead"
			out.LatencyMs = latencyMs(start)
			return out, out.Verdict, nil
		}
		if err := json.Unmarshal(b, &out); err != nil {
			return out, "fail", err
		}
	case "stop":
		b, err := os.ReadFile(path)
		if err == nil {
			_ = json.Unmarshal(b, &out)
		}
		out.RuntimeID = in.RuntimeID
		out.State = "paused"
		if len(out.CflStatus) == 0 {
			out.CflStatus = map[string]string{}
			for _, id := range runtimeCflIDs(in.Spec) {
				out.CflStatus[id] = "paused"
			}
		} else {
			for k := range out.CflStatus {
				out.CflStatus[k] = "paused"
			}
		}
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		b, _ = json.MarshalIndent(out, "", "  ")
		if err := os.WriteFile(path, b, 0o644); err != nil {
			return out, "fail", err
		}
	default:
		out.State = "dead"
		out.Verdict = "fail"
		out.LatencyMs = latencyMs(start)
		return out, out.Verdict, nil
	}
	out.Verdict = "pass"
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

func runtimeStatePath(dir, id string) string {
	if dir == "" {
		dir = ".s-cfl-state"
	}
	return filepath.Join(dir, id+".state.json")
}
func runtimeCflIDs(spec Spec) []string {
	ids := []string{}
	for _, refs := range [][]CflRef{spec.PCfls, spec.RCfls, spec.VCfls} {
		for _, ref := range refs {
			id := ref.ID
			if id == "" {
				id = ref.Command
			}
			if id != "" {
				ids = append(ids, id)
			}
		}
	}
	sort.Strings(ids)
	return ids
}

type StateMachineInput struct {
	StateDef     map[string]map[string]string `json:"state_def"`
	CurrentState string                       `json:"current_state"`
	Event        string                       `json:"event"`
	InstanceID   string                       `json:"instance_id,omitempty"`
}
type StateMachineOutput struct {
	Verdict    string `json:"verdict"`
	NextState  string `json:"next_state,omitempty"`
	Transition string `json:"transition"`
	Reason     string `json:"reason,omitempty"`
	LatencyMs  int64  `json:"latency_ms"`
}

func EvalStateMachine(in StateMachineInput, start time.Time) (StateMachineOutput, string, error) {
	out := StateMachineOutput{Transition: "rejected"}
	if len(in.StateDef) == 0 {
		out.Verdict, out.Reason, out.LatencyMs = "fail", "empty_state_def", latencyMs(start)
		return out, out.Verdict, nil
	}
	events, ok := in.StateDef[in.CurrentState]
	if !ok {
		out.Verdict, out.Reason, out.LatencyMs = "fail", "unknown_current_state", latencyMs(start)
		return out, out.Verdict, nil
	}
	next, ok := events[in.Event]
	if !ok {
		out.Verdict, out.Reason, out.LatencyMs = "fail", "event_not_allowed", latencyMs(start)
		return out, out.Verdict, nil
	}
	out.Verdict = "pass"
	out.NextState = next
	out.Transition = in.CurrentState + "--" + in.Event + "-->" + next
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

// B. Direction and lifecycle.
type FeedbackDirectionInput struct {
	History      []FeedbackPoint `json:"history"`
	Window       int             `json:"window,omitempty"`
	PosThreshold float64         `json:"pos_threshold,omitempty"`
	NegThreshold float64         `json:"neg_threshold,omitempty"`
}
type FeedbackPoint struct {
	Ts      int64    `json:"ts"`
	Verdict string   `json:"verdict"`
	Metric  *float64 `json:"metric,omitempty"`
}
type FeedbackDirectionOutput struct {
	Verdict    string  `json:"verdict"`
	Direction  string  `json:"direction"`
	PassRate   float64 `json:"pass_rate"`
	FailRate   float64 `json:"fail_rate"`
	TrendSlope float64 `json:"trend_slope"`
	SampleSize int     `json:"sample_size"`
	LatencyMs  int64   `json:"latency_ms"`
}

func EvalFeedbackDirection(in FeedbackDirectionInput, start time.Time) (FeedbackDirectionOutput, string, error) {
	pts := append([]FeedbackPoint(nil), in.History...)
	sort.SliceStable(pts, func(i, j int) bool { return pts[i].Ts < pts[j].Ts })
	win := in.Window
	if win <= 0 {
		win = 20
	}
	if len(pts) > win {
		pts = pts[len(pts)-win:]
	}
	out := FeedbackDirectionOutput{SampleSize: len(pts)}
	if len(pts) < 2 {
		out.Verdict, out.Direction, out.LatencyMs = "n/a", "neutral", latencyMs(start)
		return out, out.Verdict, nil
	}
	scores := make([]float64, len(pts))
	pass, fail := 0, 0
	for i, p := range pts {
		scores[i] = pointScore(p)
		switch p.Verdict {
		case "pass", "warn", "approved":
			pass++
		case "fail", "block", "rejected", "timed_out":
			fail++
		}
	}
	out.PassRate = round6(float64(pass) / float64(len(pts)))
	out.FailRate = round6(float64(fail) / float64(len(pts)))
	out.TrendSlope = round6(linearSlope(scores))
	variance := scoreVariance(scores)
	posTh := in.PosThreshold
	if posTh == 0 {
		posTh = 0.6
	}
	negTh := in.NegThreshold
	if negTh == 0 {
		negTh = 0.4
	}
	switch {
	case variance >= 0.25 && out.PassRate > 0.25 && out.FailRate > 0.25:
		out.Direction, out.Verdict = "diverging", "fail"
	case out.PassRate >= posTh && out.TrendSlope >= -0.05:
		out.Direction, out.Verdict = "positive", "pass"
	case out.PassRate <= negTh || out.TrendSlope < -0.05:
		out.Direction, out.Verdict = "negative", "fail"
	default:
		out.Direction, out.Verdict = "neutral", "pass"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

func pointScore(p FeedbackPoint) float64 {
	if p.Metric != nil {
		return clamp01(*p.Metric)
	}
	switch p.Verdict {
	case "pass", "warn", "approved":
		return 1
	case "fail", "block", "rejected", "timed_out":
		return 0
	default:
		return 0.5
	}
}
func linearSlope(xs []float64) float64 {
	n := float64(len(xs))
	if n < 2 {
		return 0
	}
	meanX, meanY := (n-1)/2, 0.0
	for _, y := range xs {
		meanY += y
	}
	meanY /= n
	num, den := 0.0, 0.0
	for i, y := range xs {
		x := float64(i)
		num += (x - meanX) * (y - meanY)
		den += (x - meanX) * (x - meanX)
	}
	if den == 0 {
		return 0
	}
	return num / den
}
func scoreVariance(xs []float64) float64 {
	m := 0.0
	for _, x := range xs {
		m += x
	}
	m /= float64(len(xs))
	v := 0.0
	for _, x := range xs {
		d := x - m
		v += d * d
	}
	return v / float64(len(xs))
}

type ControllabilityInput struct {
	PassRate           float64 `json:"pass_rate"`
	ResourceRemaining  float64 `json:"resource_remaining"`
	ContradictionCount int     `json:"contradiction_count"`
	Window             int     `json:"window,omitempty"`
}
type ControllabilityOutput struct {
	Verdict         string  `json:"verdict"`
	Controllability float64 `json:"controllability"`
	Strategy        string  `json:"strategy"`
	Reason          string  `json:"reason"`
	LatencyMs       int64   `json:"latency_ms"`
}

func EvalControllability(in ControllabilityInput, start time.Time) (ControllabilityOutput, string, error) {
	window := in.Window
	if window <= 0 {
		window = 10
	}
	contr := 1 - clamp01(float64(in.ContradictionCount)/float64(window))
	score := 0.5*clamp01(in.PassRate) + 0.3*clamp01(in.ResourceRemaining) + 0.2*contr
	out := ControllabilityOutput{Controllability: round6(score)}
	switch {
	case score >= 0.8:
		out.Verdict, out.Strategy, out.Reason = "pass", "continue", "controllable"
	case score >= 0.6:
		out.Verdict, out.Strategy, out.Reason = "pass", "slow_down", "control_margin_reduced"
	case score >= 0.4:
		out.Verdict, out.Strategy, out.Reason = "fail", "retry", "unstable_retry_needed"
	case score >= 0.2:
		out.Verdict, out.Strategy, out.Reason = "fail", "escalate_inbox", "uncontrollable_escalation_needed"
	default:
		out.Verdict, out.Strategy, out.Reason = "fail", "trigger_evolution", "runtime_out_of_control"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

type LifecycleInput struct {
	ResourceRemaining float64    `json:"resource_remaining"`
	FailStreak        int        `json:"fail_streak"`
	NegFeedbackRatio  float64    `json:"neg_feedback_ratio"`
	GoalStatus        string     `json:"goal_status"`
	DeathThresholds   Thresholds `json:"death_thresholds,omitempty"`
}
type Thresholds struct {
	ResourceFloor   float64 `json:"resource_floor"`
	FailStreakLimit int     `json:"fail_streak_limit"`
	NegRatioCeiling float64 `json:"neg_ratio_ceiling"`
}
type LifecycleOutput struct {
	Verdict     string `json:"verdict"`
	Lifecycle   string `json:"lifecycle"`
	DeathReason string `json:"death_reason,omitempty"`
	StopReason  string `json:"stop_reason,omitempty"`
	LatencyMs   int64  `json:"latency_ms"`
}

func EvalLifecycleDeath(in LifecycleInput, start time.Time) (LifecycleOutput, string, error) {
	out := LifecycleOutput{}
	if in.GoalStatus == "" {
		out.Verdict, out.Lifecycle, out.LatencyMs = "n/a", "alive", latencyMs(start)
		return out, out.Verdict, nil
	}
	if in.GoalStatus == "completed" || in.GoalStatus == "abandoned" {
		out.Verdict, out.Lifecycle, out.StopReason = "pass", "stopped", "goal_"+in.GoalStatus
		out.LatencyMs = latencyMs(start)
		return out, out.Verdict, nil
	}
	th := in.DeathThresholds
	if th.FailStreakLimit == 0 {
		th.FailStreakLimit = 10
	}
	if th.NegRatioCeiling == 0 {
		th.NegRatioCeiling = 0.8
	}
	switch {
	case in.ResourceRemaining <= th.ResourceFloor:
		out.Verdict, out.Lifecycle, out.DeathReason = "fail", "dead", "resource_exhausted"
	case in.FailStreak >= th.FailStreakLimit:
		out.Verdict, out.Lifecycle, out.DeathReason = "fail", "dead", "fail_streak"
	case in.NegFeedbackRatio >= th.NegRatioCeiling:
		out.Verdict, out.Lifecycle, out.DeathReason = "fail", "dead", "neg_feedback"
	default:
		out.Verdict, out.Lifecycle = "pass", "alive"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

// C. L2 trio engineering.
type ResourcePolicyInput struct {
	ResourceID string  `json:"resource_id"`
	Budget     float64 `json:"budget"`
	Consumed   float64 `json:"consumed"`
	Policy     string  `json:"policy"`
	WarnAt     float64 `json:"warn_at,omitempty"`
}
type ResourcePolicyOutput struct {
	Verdict        string  `json:"verdict"`
	ResourceID     string  `json:"resource_id"`
	RemainingRatio float64 `json:"remaining_ratio"`
	Action         string  `json:"action"`
	LatencyMs      int64   `json:"latency_ms"`
}

func EvalResourcePolicy(in ResourcePolicyInput, start time.Time) (ResourcePolicyOutput, string, error) {
	out := ResourcePolicyOutput{ResourceID: in.ResourceID}
	if in.Budget <= 0 {
		out.Verdict, out.Action, out.RemainingRatio, out.LatencyMs = "fail", "stop", 0, latencyMs(start)
		return out, out.Verdict, nil
	}
	remaining := clamp01((in.Budget - in.Consumed) / in.Budget)
	used := clamp01(in.Consumed / in.Budget)
	warnAt := in.WarnAt
	if warnAt == 0 {
		warnAt = 0.8
	}
	out.RemainingRatio = round6(remaining)
	if in.Consumed >= in.Budget {
		out.Verdict, out.Action = "fail", "stop"
	} else if used >= warnAt {
		out.Verdict, out.Action = "warn", "warn"
	} else {
		out.Verdict, out.Action = "pass", "continue"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

type GoalDecomposeInput struct {
	GoalID        string         `json:"goal_id"`
	GoalKind      string         `json:"goal_kind"`
	GoalParams    map[string]any `json:"goal_params"`
	AvailableCfls []string       `json:"available_cfls"`
}
type GoalDecomposeOutput struct {
	Verdict   string `json:"verdict"`
	GoalID    string `json:"goal_id"`
	Tasks     []Task `json:"tasks"`
	LatencyMs int64  `json:"latency_ms"`
}
type Task struct {
	TaskID       string         `json:"task_id"`
	CflChain     []string       `json:"cfl_chain"`
	Inputs       map[string]any `json:"inputs"`
	Dependencies []string       `json:"dependencies,omitempty"`
}

func EvalGoalDecompose(in GoalDecomposeInput, start time.Time) (GoalDecomposeOutput, string, error) {
	out := GoalDecomposeOutput{GoalID: in.GoalID}
	chains := goalRules(in.GoalKind)
	if len(chains) == 0 {
		out.Verdict, out.LatencyMs = "fail", latencyMs(start)
		return out, out.Verdict, nil
	}
	avail := stringSet(in.AvailableCfls)
	if len(avail) > 0 {
		for _, chain := range chains {
			for _, c := range chain {
				if !avail[c] {
					out.Verdict, out.LatencyMs = "fail", latencyMs(start)
					return out, out.Verdict, nil
				}
			}
		}
	}
	var prev string
	for i, chain := range chains {
		id := taskID(in.GoalID, in.GoalKind, i, chain)
		t := Task{TaskID: id, CflChain: chain, Inputs: in.GoalParams}
		if prev != "" {
			t.Dependencies = []string{prev}
		}
		out.Tasks = append(out.Tasks, t)
		prev = id
	}
	out.Verdict = "pass"
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

func goalRules(kind string) [][]string {
	switch kind {
	case "verify":
		return [][]string{{"l0-v-format-cfl"}, {"l0-v-hash-cfl"}, {"l0-v-signature-cfl"}}
	case "transform":
		return [][]string{{"l0-r-protocol-validate-cfl"}, {"p-cfl"}, {"l0-v-format-cfl"}}
	case "audit":
		return [][]string{{"l0-r-hash-chain-cfl"}, {"l0-r-schema-consistency-cfl"}, {"l0-r-deterministic-tag-cfl"}}
	case "compose":
		return [][]string{{"p-cfl"}, {"l0-r-derivation-link-cfl"}, {"l0-v-correctness-ratio-cfl"}}
	default:
		return nil
	}
}
func taskID(goalID, kind string, i int, chain []string) string {
	return sha256Ref(map[string]any{"goal_id": goalID, "kind": kind, "index": i, "chain": chain})[:24]
}

type ConstitutionInput struct {
	Rules  []Rule         `json:"rules"`
	Action map[string]any `json:"action"`
}
type Rule struct {
	RuleID      string `json:"rule_id"`
	Predicate   string `json:"predicate"`
	OnViolation string `json:"on_violation"`
	Severity    string `json:"severity"`
}
type ConstitutionOutput struct {
	Verdict       string                `json:"verdict"`
	Violations    []ConstitutionFailure `json:"violations"`
	OverallAction string                `json:"overall_action"`
	LatencyMs     int64                 `json:"latency_ms"`
}
type ConstitutionFailure struct {
	RuleID      string `json:"rule_id"`
	Severity    string `json:"severity"`
	OnViolation string `json:"on_violation"`
}

func EvalConstitutionCheck(in ConstitutionInput, start time.Time) (ConstitutionOutput, string, error) {
	out := ConstitutionOutput{OverallAction: "continue"}
	parseErr := false
	for _, r := range in.Rules {
		ok, err := EvalPredicate(in.Action, r.Predicate)
		if err != nil {
			parseErr = true
			out.Violations = append(out.Violations, ConstitutionFailure{RuleID: r.RuleID, Severity: defaultStr(r.Severity, "warning"), OnViolation: "route_to_inbox"})
			continue
		}
		if !ok {
			out.Violations = append(out.Violations, ConstitutionFailure{RuleID: r.RuleID, Severity: defaultStr(r.Severity, "warning"), OnViolation: defaultStr(r.OnViolation, "route_to_inbox")})
		}
	}
	sort.SliceStable(out.Violations, func(i, j int) bool {
		if severityRank(out.Violations[i].Severity) != severityRank(out.Violations[j].Severity) {
			return severityRank(out.Violations[i].Severity) > severityRank(out.Violations[j].Severity)
		}
		return out.Violations[i].RuleID < out.Violations[j].RuleID
	})
	for _, v := range out.Violations {
		if v.OnViolation == "block" || v.Severity == "critical" {
			out.OverallAction = "block"
			break
		}
		out.OverallAction = "route_to_inbox"
	}
	if parseErr {
		out.Verdict = "needs-human"
	} else if len(out.Violations) > 0 {
		out.Verdict = "fail"
	} else {
		out.Verdict = "pass"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}
func severityRank(s string) int {
	switch s {
	case "critical":
		return 2
	case "warning":
		return 1
	default:
		return 0
	}
}

// D. Bidirectional communication.
type TopDownInput struct {
	L2EventID   string         `json:"l2_event_id"`
	EventKind   string         `json:"event_kind"`
	Payload     map[string]any `json:"payload"`
	TargetLayer string         `json:"target_layer"`
	Priority    int            `json:"priority"`
	TtlMs       int64          `json:"ttl_ms"`
}
type TopDownOutput struct {
	Verdict      string         `json:"verdict"`
	MessageID    string         `json:"message_id"`
	DispatchPlan []DispatchStep `json:"dispatch_plan"`
	LatencyMs    int64          `json:"latency_ms"`
}
type DispatchStep struct {
	Target string `json:"target"`
	Order  int    `json:"order"`
}

func EvalTopDown(in TopDownInput, start time.Time) (TopDownOutput, string, error) {
	out := TopDownOutput{MessageID: sha256Ref(in)[:24]}
	if in.L2EventID == "" || (in.TargetLayer != "L1" && in.TargetLayer != "L0") || in.Priority < 0 || in.Priority > 9 || in.TtlMs <= 0 {
		out.Verdict, out.LatencyMs = "fail", latencyMs(start)
		return out, out.Verdict, nil
	}
	targets := dispatchTargets(in.EventKind, in.TargetLayer)
	if len(targets) == 0 {
		out.Verdict, out.LatencyMs = "fail", latencyMs(start)
		return out, out.Verdict, nil
	}
	for i, t := range targets {
		out.DispatchPlan = append(out.DispatchPlan, DispatchStep{Target: t, Order: i + 1})
	}
	out.Verdict = "pass"
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}
func dispatchTargets(kind, layer string) []string {
	if layer == "L1" {
		switch kind {
		case "goal_change":
			return []string{"l1-s-goal-decompose-cfl", "l1-s-runtime-orchestrator-cfl"}
		case "constitution_update":
			return []string{"l1-s-constitution-check-cfl", "l1-s-runtime-orchestrator-cfl"}
		case "resource_adjust":
			return []string{"l1-s-resource-policy-cfl", "l1-s-lifecycle-death-cfl"}
		}
	}
	if layer == "L0" {
		switch kind {
		case "goal_change":
			return []string{"p-cfl", "l0-r-protocol-validate-cfl", "l0-v-format-cfl"}
		case "constitution_update":
			return []string{"l0-r-protocol-validate-cfl", "l0-v-format-cfl"}
		case "resource_adjust":
			return []string{"l0-v-consumption-cfl", "l0-r-append-only-gate-cfl"}
		}
	}
	return nil
}

type BottomUpInput struct {
	Events      []FeedbackEvent `json:"events"`
	Granularity string          `json:"granularity"`
	GroupKey    string          `json:"group_key,omitempty"`
	TopNErrors  int             `json:"top_n_errors,omitempty"`
}
type FeedbackEvent struct {
	Ts      int64    `json:"ts"`
	Origin  string   `json:"origin"`
	Verdict string   `json:"verdict"`
	Metric  *float64 `json:"metric,omitempty"`
	Error   string   `json:"error,omitempty"`
}
type BottomUpOutput struct {
	Verdict   string  `json:"verdict"`
	Summary   Summary `json:"summary"`
	LatencyMs int64   `json:"latency_ms"`
}
type Summary struct {
	Total     int           `json:"total"`
	PassCount int           `json:"pass_count"`
	FailCount int           `json:"fail_count"`
	NACount   int           `json:"na_count"`
	MetricAvg float64       `json:"metric_avg,omitempty"`
	TopErrors []ErrorBucket `json:"top_errors"`
}
type ErrorBucket struct {
	Error string `json:"error"`
	Count int    `json:"count"`
}

func EvalBottomUp(in BottomUpInput, start time.Time) (BottomUpOutput, string, error) {
	out := BottomUpOutput{}
	topN := in.TopNErrors
	if topN <= 0 {
		topN = 5
	}
	errCounts := map[string]int{}
	metricSum, metricN := 0.0, 0
	for _, ev := range in.Events {
		out.Summary.Total++
		switch ev.Verdict {
		case "pass", "warn", "approved":
			out.Summary.PassCount++
		case "fail", "block", "rejected", "timed_out":
			out.Summary.FailCount++
		case "n/a", "needs-human", "pending":
			out.Summary.NACount++
		}
		if ev.Metric != nil {
			metricSum += *ev.Metric
			metricN++
		}
		if ev.Error != "" {
			errCounts[ev.Error]++
		}
	}
	if metricN > 0 {
		out.Summary.MetricAvg = round6(metricSum / float64(metricN))
	}
	for err, count := range errCounts {
		out.Summary.TopErrors = append(out.Summary.TopErrors, ErrorBucket{Error: err, Count: count})
	}
	sort.SliceStable(out.Summary.TopErrors, func(i, j int) bool {
		if out.Summary.TopErrors[i].Count != out.Summary.TopErrors[j].Count {
			return out.Summary.TopErrors[i].Count > out.Summary.TopErrors[j].Count
		}
		return out.Summary.TopErrors[i].Error < out.Summary.TopErrors[j].Error
	})
	if len(out.Summary.TopErrors) > topN {
		out.Summary.TopErrors = out.Summary.TopErrors[:topN]
	}
	switch {
	case out.Summary.Total == 0:
		out.Verdict = "n/a"
	case out.Summary.FailCount > 0:
		out.Verdict = "fail"
	default:
		out.Verdict = "pass"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}

// E. Contradiction handling.
type ContradictionInput struct {
	L2Intent map[string]any `json:"l2_intent"`
	L1State  map[string]any `json:"l1_state"`
	L0State  map[string]any `json:"l0_state"`
}
type ContradictionOutput struct {
	Verdict        string          `json:"verdict"`
	Contradictions []Contradiction `json:"contradictions"`
	LatencyMs      int64           `json:"latency_ms"`
}
type Contradiction struct {
	Kind     string `json:"kind"`
	Severity string `json:"severity"`
	Detail   string `json:"detail"`
	Source   string `json:"source"`
}

func EvalContradictionDetect(in ContradictionInput, start time.Time) (ContradictionOutput, string, error) {
	out := ContradictionOutput{}
	wants := append(asStringSlice(in.L2Intent["requires"]), asStringSlice(in.L2Intent["wants"])...)
	if t, ok := in.L2Intent["target"].(string); ok && t != "" {
		wants = append(wants, t)
	}
	l0Impossible := stringSet(append(asStringSlice(in.L0State["unavailable"]), asStringSlice(in.L0State["impossible_actions"])...))
	for _, w := range wants {
		if l0Impossible[w] {
			out.Contradictions = append(out.Contradictions, Contradiction{Kind: "l2_vs_l0_physical", Severity: "main", Detail: w + " unavailable at L0", Source: "l2_intent.requires/l0_state.unavailable"})
		}
	}
	l1Forbidden := stringSet(append(asStringSlice(in.L1State["forbidden"]), asStringSlice(in.L1State["non_derivable"])...))
	for _, w := range wants {
		if l1Forbidden[w] {
			out.Contradictions = append(out.Contradictions, Contradiction{Kind: "l2_vs_l1_rule", Severity: "main", Detail: w + " forbidden at L1", Source: "l2_intent.requires/l1_state.forbidden"})
		}
	}
	out.Contradictions = append(out.Contradictions, taskConflictContradictions(in.L1State)...)
	sort.SliceStable(out.Contradictions, func(i, j int) bool {
		if contradictionRank(out.Contradictions[i].Severity) != contradictionRank(out.Contradictions[j].Severity) {
			return contradictionRank(out.Contradictions[i].Severity) > contradictionRank(out.Contradictions[j].Severity)
		}
		return out.Contradictions[i].Source < out.Contradictions[j].Source
	})
	if len(out.Contradictions) > 0 {
		out.Verdict = "fail"
	} else {
		out.Verdict = "pass"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}
func taskConflictContradictions(l1 map[string]any) []Contradiction {
	var out []Contradiction
	tasks, ok := l1["tasks"].([]any)
	if !ok {
		return out
	}
	capacity := map[string]float64{}
	if raw, ok := l1["resource_capacity"].(map[string]any); ok {
		for k, v := range raw {
			if f, ok := asFloat(v); ok {
				capacity[k] = f
			}
		}
	}
	usage := map[string]float64{}
	ids := map[string][]string{}
	for _, tv := range tasks {
		t, ok := tv.(map[string]any)
		if !ok {
			continue
		}
		if st, _ := t["status"].(string); st != "" && st != "active" {
			continue
		}
		res, _ := t["resource"].(string)
		if res == "" {
			continue
		}
		demand := 1.0
		if f, ok := asFloat(t["demand"]); ok {
			demand = f
		}
		usage[res] += demand
		ids[res] = append(ids[res], fmt.Sprint(t["id"]))
	}
	for res, total := range usage {
		cap := capacity[res]
		if cap == 0 {
			cap = 1
		}
		if total > cap {
			sort.Strings(ids[res])
			out = append(out, Contradiction{Kind: "l1_task_conflict", Severity: "secondary", Detail: fmt.Sprintf("%s demand %.2f > capacity %.2f", res, total, cap), Source: "l1_state.tasks:" + strings.Join(ids[res], ",")})
		}
	}
	return out
}
func contradictionRank(s string) int {
	if s == "main" {
		return 2
	}
	return 1
}

type InboxRouterInput struct {
	Item             map[string]any `json:"item"`
	ItemKind         string         `json:"item_kind"`
	Severity         string         `json:"severity"`
	SuggestedActions []string       `json:"suggested_actions,omitempty"`
	Origin           string         `json:"origin"`
}
type InboxRouterOutput struct {
	Verdict   string `json:"verdict"`
	EntryID   string `json:"entry_id"`
	InboxPath string `json:"inbox_path"`
	Priority  int    `json:"priority"`
	LatencyMs int64  `json:"latency_ms"`
}

func EvalInboxRouter(in InboxRouterInput, start time.Time) (InboxRouterOutput, string, error) {
	out := InboxRouterOutput{InboxPath: "./inbox/l2-inbox.jsonl"}
	out.EntryID = sha256Ref(map[string]any{"origin": in.Origin, "kind": in.ItemKind, "severity": in.Severity, "item": in.Item, "actions": sortedStrings(in.SuggestedActions)})[:24]
	out.Priority = priorityFor(in.Severity, in.ItemKind)
	if in.Origin == "" || out.Priority < 0 {
		out.Verdict = "fail"
	} else {
		out.Verdict = "pass"
	}
	out.LatencyMs = latencyMs(start)
	return out, out.Verdict, nil
}
func priorityFor(severity, kind string) int {
	base := map[string]int{"critical": 8, "warning": 5, "info": 2}[severity]
	if base == 0 && severity != "info" {
		return -1
	}
	bonus := map[string]int{"contradiction": 1, "uncontrollable": 1, "human_decision": 0, "constitution_violation": 1}[kind]
	if bonus == 0 && kind != "human_decision" {
		if kind != "contradiction" && kind != "uncontrollable" && kind != "constitution_violation" {
			return -1
		}
	}
	return clampInt(base+bonus, 0, 9)
}
