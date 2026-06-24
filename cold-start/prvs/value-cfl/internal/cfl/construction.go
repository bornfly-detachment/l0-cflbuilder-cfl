package cfl

import (
	"fmt"
	"time"
)

type ConstructionConstitutionInput struct {
	MaxMarkdownLines           int      `json:"max_markdown_lines"`
	MaxPatternCoreValueChars   int      `json:"max_pattern_core_value_chars"`
	MaxSameFailureAttempts     int      `json:"max_same_failure_attempts"`
	MaxFeedbackSilenceSeconds  int      `json:"max_feedback_silence_seconds"`
	RequiredFailureFeedbackDir string   `json:"required_failure_feedback_direction"`
	TimeoutBugAnalysisRequired []string `json:"timeout_bug_analysis_required"`
}

type ConstructionViolation struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

type ConstructionConstitutionOutput struct {
	Verdict    string                  `json:"verdict"`
	LatencyMs  int64                   `json:"latency_ms"`
	Violations []ConstructionViolation `json:"violations,omitempty"`
	Evidence   string                  `json:"evidence_hash"`
}

func EvalConstructionConstitution(in ConstructionConstitutionInput, start time.Time) (ConstructionConstitutionOutput, string, error) {
	out := ConstructionConstitutionOutput{LatencyMs: LatencyMs(start)}

	if in.MaxMarkdownLines != 200 {
		out.Violations = append(out.Violations, ConstructionViolation{"max_markdown_lines", "markdown line limit must be exactly 200"})
	}
	if in.MaxPatternCoreValueChars != 100 {
		out.Violations = append(out.Violations, ConstructionViolation{"max_pattern_core_value_chars", "Pattern core value limit must be exactly 100 characters"})
	}
	if in.MaxSameFailureAttempts != 3 {
		out.Violations = append(out.Violations, ConstructionViolation{"max_same_failure_attempts", "same failure must bottom-up feedback on third attempt"})
	}
	if in.RequiredFailureFeedbackDir != "bottom_up" {
		out.Violations = append(out.Violations, ConstructionViolation{"required_failure_feedback_direction", "third repeated failure must feedback bottom_up"})
	}
	if in.MaxFeedbackSilenceSeconds != 60 {
		out.Violations = append(out.Violations, ConstructionViolation{"max_feedback_silence_seconds", "feedback silence limit must be exactly 60 seconds"})
	}
	requiredTimeoutReasons := []string{"network", "control_component_fault"}
	for _, reason := range requiredTimeoutReasons {
		if !containsString(in.TimeoutBugAnalysisRequired, reason) {
			out.Violations = append(out.Violations, ConstructionViolation{"timeout_bug_analysis_required", fmt.Sprintf("timeout analysis must include %s", reason)})
		}
	}

	out.Evidence = EvidenceHash(in)
	if len(out.Violations) > 0 {
		out.Verdict = "fail"
		return out, "fail", nil
	}
	out.Verdict = "pass"
	return out, "pass", nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
