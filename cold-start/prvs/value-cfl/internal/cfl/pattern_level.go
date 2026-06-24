package cfl

import (
	"strings"
	"time"
)

type PatternLevelInput struct {
	From string `json:"from"`
}

type PatternLevelOutput struct {
	Verdict      string `json:"verdict"`
	Level        string `json:"level"`
	OriginalFrom string `json:"original_from"`
	Evidence     string `json:"evidence"`
	LatencyMs    int64  `json:"latency_ms"`
}

func EvalPatternLevel(in PatternLevelInput, start time.Time) (PatternLevelOutput, string, error) {
	from := strings.TrimSpace(in.From)
	classified := ClassifyPatternSource(from)
	out := PatternLevelOutput{
		Verdict:      classified.Verdict,
		Level:        classified.Level,
		OriginalFrom: in.From,
		Evidence:     classified.Evidence,
		LatencyMs:    LatencyMs(start),
	}
	return out, out.Verdict, nil
}
