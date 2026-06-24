package cfl

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type PatternSourceLevel struct {
	Verdict       string `json:"verdict"`
	Level         string `json:"level"`
	Qualification string `json:"qualification"`
	Evidence      string `json:"evidence"`
	SourceKind    string `json:"source_kind"`
}

type LLMHookCall struct {
	Provider   string         `json:"provider,omitempty"`
	ModelID    string         `json:"model_id,omitempty"`
	Prompt     string         `json:"prompt,omitempty"`
	PromptHash string         `json:"prompt_hash,omitempty"`
	Request    map[string]any `json:"request,omitempty"`
}

type PatternGateInput struct {
	Pattern         map[string]any `json:"pattern,omitempty"`
	From            any            `json:"from,omitempty"`
	Where           map[string]any `json:"where,omitempty"`
	What            any            `json:"what,omitempty"`
	Source          string         `json:"source,omitempty"`
	Hook            string         `json:"hook,omitempty"`
	LLMCall         *LLMHookCall   `json:"llm_call,omitempty"`
	RequireFull     bool           `json:"require_full,omitempty"`
	AllowConcretize bool           `json:"allow_concretize,omitempty"`
}

type PatternIssue struct {
	Field    string `json:"field"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type PatternConcretizationChange struct {
	Field  string `json:"field"`
	Before any    `json:"before,omitempty"`
	After  any    `json:"after"`
	Reason string `json:"reason"`
}

type PatternGateOutput struct {
	Verdict                  string                        `json:"verdict"`
	HookAction               string                        `json:"hook_action"`
	Level                    string                        `json:"level"`
	Qualification            string                        `json:"qualification"`
	SourceEvidence           string                        `json:"source_evidence"`
	PatternValid             bool                          `json:"pattern_valid"`
	Issues                   []PatternIssue                `json:"issues,omitempty"`
	ConcretizedPattern       map[string]any                `json:"concretized_pattern"`
	InformationConcreteDelta []PatternConcretizationChange `json:"information_concrete_delta"`
	PermissionDelta          map[string]any                `json:"permission_delta"`
	Feedback                 string                        `json:"feedback"`
	EvidenceHash             string                        `json:"evidence_hash"`
	LatencyMs                int64                         `json:"latency_ms"`
}

func EvalPatternGate(in PatternGateInput, start time.Time) (PatternGateOutput, string, error) {
	pattern := cloneMap(in.Pattern)
	changes := []PatternConcretizationChange{}
	issues := []PatternIssue{}
	if pattern == nil {
		pattern = map[string]any{}
	}
	if pattern["from"] == nil && in.From != nil {
		pattern["from"] = in.From
		changes = append(changes, PatternConcretizationChange{"from", nil, in.From, "lifted_top_level_from_into_pattern"})
	}
	if pattern["where"] == nil && in.Where != nil {
		pattern["where"] = cloneMap(in.Where)
		changes = append(changes, PatternConcretizationChange{"where", nil, in.Where, "lifted_top_level_where_into_pattern"})
	}
	if pattern["what"] == nil && in.What != nil {
		pattern["what"] = in.What
		changes = append(changes, PatternConcretizationChange{"what", nil, in.What, "lifted_top_level_what_into_pattern"})
	}
	if pattern["what"] == nil && in.LLMCall != nil && in.LLMCall.Prompt != "" {
		pattern["what"] = map[string]any{"llm_prompt": in.LLMCall.Prompt, "provider": in.LLMCall.Provider, "model_id": in.LLMCall.ModelID}
		changes = append(changes, PatternConcretizationChange{"what", nil, pattern["what"], "hooked_llm_prompt_as_pattern_what"})
	}
	if pattern["from"] == nil && in.Source != "" {
		pattern["from"] = in.Source
		changes = append(changes, PatternConcretizationChange{"from", nil, in.Source, "source_string_promoted_to_pattern_from"})
	}
	if pattern["from"] == nil && in.LLMCall != nil {
		from := map[string]any{"type": "model", "model_id": in.LLMCall.ModelID, "prompt_hash": in.LLMCall.PromptHash, "call_ts": time.Now().UTC().Unix()}
		if from["model_id"] == "" {
			from["model_id"] = in.LLMCall.Provider
		}
		pattern["from"] = from
		changes = append(changes, PatternConcretizationChange{"from", nil, from, "llm_call_promoted_to_model_source"})
	}
	if pattern["when"] == nil && !in.RequireFull {
		now := time.Now().UTC().UnixNano()
		pattern["when"] = now
		changes = append(changes, PatternConcretizationChange{"when", nil, now, "runtime_injected_observation_time"})
	}
	if pattern["metadata"] == nil {
		pattern["metadata"] = map[string]any{}
	}

	from := pattern["from"]
	level := ClassifyPatternSource(from)
	if level.Verdict == "needs-human" && in.Source != "" {
		level = ClassifyPatternSource(in.Source)
	}

	if from == nil {
		issues = append(issues, PatternIssue{"from", "error", "pattern.from required"})
	}
	if pattern["what"] == nil {
		issues = append(issues, PatternIssue{"what", "error", "pattern.what required"})
	}
	if pattern["where"] == nil {
		issues = append(issues, PatternIssue{"where", "error", "pattern.where required"})
	} else if where, ok := pattern["where"].(map[string]any); ok {
		if strings.TrimSpace(fmt.Sprint(where["project"])) == "" {
			issues = append(issues, PatternIssue{"where.project", "error", "pattern.where.project required"})
		}
	} else {
		issues = append(issues, PatternIssue{"where", "error", "pattern.where must be object"})
	}
	if pattern["when"] == nil {
		issues = append(issues, PatternIssue{"when", boolSeverity(in.RequireFull), "pattern.when missing"})
	}
	if level.Verdict != "pass" {
		issues = append(issues, PatternIssue{"from", "warning", "source level requires human review"})
	}

	metadata, _ := pattern["metadata"].(map[string]any)
	metadata["value_level"] = level.Level
	metadata["value_qualification"] = level.Qualification
	metadata["value_source_evidence"] = level.Evidence
	metadata["value_hook"] = defaultStr(in.Hook, "pattern-gate")
	pattern["metadata"] = metadata
	changes = append(changes,
		PatternConcretizationChange{"metadata.value_level", nil, level.Level, "source_level_classified_by_value"},
		PatternConcretizationChange{"metadata.value_qualification", nil, level.Qualification, "qualification_assigned_by_value"},
	)

	hasError := false
	for _, issue := range issues {
		if issue.Severity == "error" {
			hasError = true
			break
		}
	}
	verdict := "pass"
	action := "allow"
	feedback := "positive"
	if hasError {
		verdict = "fail"
		action = "block"
		feedback = "negative"
	} else if level.Verdict != "pass" {
		verdict = "needs-human"
		action = "hold"
		feedback = "neutral"
	}
	out := PatternGateOutput{
		Verdict:                  verdict,
		HookAction:               action,
		Level:                    level.Level,
		Qualification:            level.Qualification,
		SourceEvidence:           level.Evidence,
		PatternValid:             !hasError,
		Issues:                   issues,
		ConcretizedPattern:       pattern,
		InformationConcreteDelta: changes,
		PermissionDelta:          map[string]any{"llm_call": action, "pattern_write": action},
		Feedback:                 feedback,
		LatencyMs:                LatencyMs(start),
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"verdict": out.Verdict, "level": out.Level, "pattern": out.ConcretizedPattern, "issues": out.Issues, "delta": out.InformationConcreteDelta})
	return out, verdict, nil
}

func ClassifyPatternSource(src any) PatternSourceLevel {
	kind, raw, layer := normalizePatternSource(src)
	out := PatternSourceLevel{Verdict: "pass", Level: "unknown", Qualification: "candidate", SourceKind: kind, Evidence: "source:" + raw}
	switch kind {
	case "local-system", "binary-exec", "local-file", "non-api-data":
		out.Level = "L0"
		out.Qualification = "internal"
		out.Evidence = "matched_rule:l0_source:" + kind
	case "cfl-validated", "v-check":
		out.Level = "L1"
		out.Qualification = "candidate"
		out.Evidence = "matched_rule:l1_validated_source:" + kind
	case "cfl":
		if layer == "L0" || layer == "L1" || layer == "L2" {
			out.Level = layer
			out.Evidence = "matched_rule:cfl_declared_layer:" + layer
		} else {
			out.Verdict = "needs-human"
			out.Level = "unknown"
			out.Evidence = "matched_rule:cfl_missing_layer"
		}
	case "model", "llm-api", "human", "bornfly", "subjective-text":
		out.Level = "L2"
		out.Qualification = "candidate"
		out.Evidence = "matched_rule:l2_subjective_or_model_source:" + kind
	default:
		out.Verdict = "needs-human"
		out.Level = "unknown"
		out.Qualification = "unknown"
		out.Evidence = "matched_rule:unknown_source:" + raw
	}
	return out
}

func normalizePatternSource(src any) (kind, raw, layer string) {
	switch v := src.(type) {
	case string:
		raw = strings.TrimSpace(v)
		kind = raw
		if strings.HasPrefix(raw, "llm-api:") {
			kind = "llm-api"
		} else if strings.HasPrefix(raw, "human:") {
			kind = "human"
		} else if strings.HasPrefix(raw, "cfl-validated:") {
			kind = "cfl-validated"
		} else if raw == "subjective-text" {
			kind = "subjective-text"
		}
	case map[string]any:
		rawBytes, _ := json.Marshal(v)
		raw = string(rawBytes)
		kind = strings.TrimSpace(fmt.Sprint(v["type"]))
		layer = strings.TrimSpace(fmt.Sprint(v["layer"]))
		if kind == "" && v["model_id"] != nil {
			kind = "model"
		}
	case map[string]string:
		rawBytes, _ := json.Marshal(v)
		raw = string(rawBytes)
		kind = strings.TrimSpace(v["type"])
		layer = strings.TrimSpace(v["layer"])
	default:
		raw = fmt.Sprint(src)
		kind = raw
	}
	if raw == "" {
		raw = "<empty>"
	}
	return kind, raw, layer
}

func cloneMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := map[string]any{}
	for k, v := range in {
		if m, ok := v.(map[string]any); ok {
			out[k] = cloneMap(m)
		} else {
			out[k] = v
		}
	}
	return out
}

func boolSeverity(strict bool) string {
	if strict {
		return "error"
	}
	return "warning"
}
