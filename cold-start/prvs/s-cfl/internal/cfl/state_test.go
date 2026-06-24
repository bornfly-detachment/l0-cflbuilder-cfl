package cfl

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestRuntimeOrchestratorStateLifecycle(t *testing.T) {
	dir := t.TempDir()
	in := RuntimeInput{RuntimeID: "rt1", StateDir: dir, Action: "start", Spec: Spec{PCfls: []CflRef{{ID: "p-cfl"}}, RCfls: []CflRef{{ID: "r-cfl"}}, VCfls: []CflRef{{ID: "v-cfl"}}}}
	out, verdict, err := EvalRuntimeOrchestrator(in, time.Now())
	if err != nil || verdict != "pass" || out.State != "active" || len(out.CflStatus) != 3 {
		t.Fatalf("start got %#v %s %v", out, verdict, err)
	}
	status, verdict, err := EvalRuntimeOrchestrator(RuntimeInput{RuntimeID: "rt1", StateDir: dir, Action: "status"}, time.Now())
	if err != nil || verdict != "pass" || status.State != "active" || status.CflStatus["p-cfl"] != "active" {
		t.Fatalf("status got %#v %s %v", status, verdict, err)
	}
	stopped, verdict, err := EvalRuntimeOrchestrator(RuntimeInput{RuntimeID: "rt1", StateDir: dir, Action: "stop"}, time.Now())
	if err != nil || verdict != "pass" || stopped.State != "paused" || stopped.CflStatus["r-cfl"] != "paused" {
		t.Fatalf("stop got %#v %s %v", stopped, verdict, err)
	}
}

func TestStateMachine(t *testing.T) {
	def := map[string]map[string]string{"idle": {"start": "active"}, "active": {"finish": "done"}}
	out, verdict, err := EvalStateMachine(StateMachineInput{StateDef: def, CurrentState: "idle", Event: "start"}, time.Now())
	if err != nil || verdict != "pass" || out.NextState != "active" || out.Transition != "idle--start-->active" {
		t.Fatalf("state transition got %#v %s %v", out, verdict, err)
	}
	out, verdict, _ = EvalStateMachine(StateMachineInput{StateDef: def, CurrentState: "idle", Event: "finish"}, time.Now())
	if verdict != "fail" || out.Reason != "event_not_allowed" {
		t.Fatalf("invalid event got %#v", out)
	}
}

func TestFeedbackDirection(t *testing.T) {
	hist := []FeedbackPoint{{Ts: 1, Verdict: "pass"}, {Ts: 2, Verdict: "pass"}, {Ts: 3, Verdict: "pass"}}
	out, verdict, err := EvalFeedbackDirection(FeedbackDirectionInput{History: hist}, time.Now())
	if err != nil || verdict != "pass" || out.Direction != "positive" || out.PassRate != 1 {
		t.Fatalf("positive got %#v %s %v", out, verdict, err)
	}
	hist = []FeedbackPoint{{Ts: 1, Verdict: "pass"}, {Ts: 2, Verdict: "fail"}, {Ts: 3, Verdict: "pass"}, {Ts: 4, Verdict: "fail"}}
	out, verdict, _ = EvalFeedbackDirection(FeedbackDirectionInput{History: hist}, time.Now())
	if verdict != "fail" || out.Direction != "diverging" {
		t.Fatalf("diverging got %#v", out)
	}
	out, verdict, _ = EvalFeedbackDirection(FeedbackDirectionInput{History: hist[:1]}, time.Now())
	if verdict != "n/a" || out.SampleSize != 1 {
		t.Fatalf("insufficient got %#v", out)
	}
}

func TestControllabilityAndLifecycle(t *testing.T) {
	ctrl, verdict, err := EvalControllability(ControllabilityInput{PassRate: 1, ResourceRemaining: 1, ContradictionCount: 0}, time.Now())
	if err != nil || verdict != "pass" || ctrl.Strategy != "continue" || ctrl.Controllability != 1 {
		t.Fatalf("ctrl pass got %#v %s %v", ctrl, verdict, err)
	}
	ctrl, verdict, _ = EvalControllability(ControllabilityInput{PassRate: 0, ResourceRemaining: 0, ContradictionCount: 10}, time.Now())
	if verdict != "fail" || ctrl.Strategy != "trigger_evolution" {
		t.Fatalf("ctrl fail got %#v", ctrl)
	}
	life, verdict, err := EvalLifecycleDeath(LifecycleInput{ResourceRemaining: 0, FailStreak: 0, NegFeedbackRatio: 0, GoalStatus: "running"}, time.Now())
	if err != nil || verdict != "fail" || life.Lifecycle != "dead" || life.DeathReason != "resource_exhausted" {
		t.Fatalf("life death got %#v %s %v", life, verdict, err)
	}
	life, verdict, _ = EvalLifecycleDeath(LifecycleInput{ResourceRemaining: 0, GoalStatus: "completed"}, time.Now())
	if verdict != "pass" || life.Lifecycle != "stopped" || life.StopReason != "goal_completed" {
		t.Fatalf("life stopped got %#v", life)
	}
}

func TestResourcePolicyGoalAndConstitution(t *testing.T) {
	res, verdict, err := EvalResourcePolicy(ResourcePolicyInput{ResourceID: "tokens", Budget: 100, Consumed: 85, Policy: "hard_limit"}, time.Now())
	if err != nil || verdict != "warn" || res.Action != "warn" || res.RemainingRatio != 0.15 {
		t.Fatalf("resource warn got %#v %s %v", res, verdict, err)
	}
	res, verdict, _ = EvalResourcePolicy(ResourcePolicyInput{ResourceID: "tokens", Budget: 100, Consumed: 100, Policy: "hard_limit"}, time.Now())
	if verdict != "fail" || res.Action != "stop" {
		t.Fatalf("resource stop got %#v", res)
	}
	available := []string{"l0-v-format-cfl", "l0-v-hash-cfl", "l0-v-signature-cfl"}
	goal, verdict, err := EvalGoalDecompose(GoalDecomposeInput{GoalID: "g1", GoalKind: "verify", GoalParams: map[string]any{"target": "x"}, AvailableCfls: available}, time.Now())
	if err != nil || verdict != "pass" || len(goal.Tasks) != 3 || len(goal.Tasks[1].Dependencies) != 1 {
		t.Fatalf("goal got %#v %s %v", goal, verdict, err)
	}
	goal, verdict, _ = EvalGoalDecompose(GoalDecomposeInput{GoalID: "g1", GoalKind: "unknown"}, time.Now())
	if verdict != "fail" || len(goal.Tasks) != 0 {
		t.Fatalf("unknown goal got %#v", goal)
	}
	constitution, verdict, err := EvalConstitutionCheck(ConstitutionInput{Action: map[string]any{"target": "L1", "safe": true}, Rules: []Rule{{RuleID: "target", Predicate: "action.target == 'L0_only'", OnViolation: "block", Severity: "critical"}, {RuleID: "safe", Predicate: "action.safe == true", OnViolation: "route_to_inbox", Severity: "warning"}}}, time.Now())
	if err != nil || verdict != "fail" || constitution.OverallAction != "block" || len(constitution.Violations) != 1 || constitution.Violations[0].RuleID != "target" {
		t.Fatalf("constitution got %#v %s %v", constitution, verdict, err)
	}
}

func TestTopDownBottomUp(t *testing.T) {
	top, verdict, err := EvalTopDown(TopDownInput{L2EventID: "e1", EventKind: "goal_change", TargetLayer: "L1", Priority: 8, TtlMs: 1000, Payload: map[string]any{"goal": "verify"}}, time.Now())
	if err != nil || verdict != "pass" || len(top.DispatchPlan) != 2 || top.DispatchPlan[0].Target != "l1-s-goal-decompose-cfl" {
		t.Fatalf("topdown got %#v %s %v", top, verdict, err)
	}
	top, verdict, _ = EvalTopDown(TopDownInput{L2EventID: "e1", EventKind: "goal_change", TargetLayer: "L1", Priority: 8, TtlMs: 0}, time.Now())
	if verdict != "fail" || len(top.DispatchPlan) != 0 {
		t.Fatalf("topdown ttl fail got %#v", top)
	}
	m1, m2 := 0.8, 0.4
	bottom, verdict, err := EvalBottomUp(BottomUpInput{TopNErrors: 1, Events: []FeedbackEvent{{Ts: 1, Origin: "a", Verdict: "pass", Metric: &m1}, {Ts: 2, Origin: "b", Verdict: "fail", Metric: &m2, Error: "boom"}, {Ts: 3, Origin: "c", Verdict: "fail", Error: "boom"}}}, time.Now())
	if err != nil || verdict != "fail" || bottom.Summary.Total != 3 || bottom.Summary.FailCount != 2 || bottom.Summary.MetricAvg != 0.6 || bottom.Summary.TopErrors[0].Count != 2 {
		t.Fatalf("bottomup got %#v %s %v", bottom, verdict, err)
	}
}

func TestContradictionAndInbox(t *testing.T) {
	out, verdict, err := EvalContradictionDetect(ContradictionInput{L2Intent: map[string]any{"requires": []any{"gpu", "unsafe_write"}}, L0State: map[string]any{"unavailable": []any{"gpu"}}, L1State: map[string]any{"forbidden": []any{"unsafe_write"}, "resource_capacity": map[string]any{"tokens": 1.0}, "tasks": []any{map[string]any{"id": "a", "resource": "tokens", "demand": 1.0, "status": "active"}, map[string]any{"id": "b", "resource": "tokens", "demand": 1.0, "status": "active"}}}}, time.Now())
	if err != nil || verdict != "fail" || len(out.Contradictions) != 3 || out.Contradictions[0].Severity != "main" {
		t.Fatalf("contradictions got %#v %s %v", out, verdict, err)
	}
	inbox, verdict, err := EvalInboxRouter(InboxRouterInput{Origin: "l1-s-contradiction-detect-cfl", ItemKind: "contradiction", Severity: "critical", Item: map[string]any{"kind": "l2_vs_l0"}, SuggestedActions: []string{"route", "pause"}}, time.Now())
	if err != nil || verdict != "pass" || inbox.Priority != 9 || inbox.EntryID == "" || inbox.InboxPath == "" {
		t.Fatalf("inbox got %#v %s %v", inbox, verdict, err)
	}
}

func TestCLIJSON(t *testing.T) {
	payload := []byte(`{"state_def":{"idle":{"start":"active"}},"current_state":"idle","event":"start"}`)
	cmd := exec.Command("go", "run", "./cmd/l1-s-state-machine-cfl")
	cmd.Dir = "../.."
	cmd.Env = append(os.Environ(), "GOCACHE=/private/tmp/s-cfl-go-cache")
	cmd.Stdin = bytes.NewReader(payload)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go run failed: %v output=%s", err, out)
	}
	var resp StateMachineOutput
	if err := json.Unmarshal(out, &resp); err != nil || resp.Verdict != "pass" || resp.NextState != "active" {
		t.Fatalf("bad cli json err=%v out=%s resp=%#v", err, out, resp)
	}
}
