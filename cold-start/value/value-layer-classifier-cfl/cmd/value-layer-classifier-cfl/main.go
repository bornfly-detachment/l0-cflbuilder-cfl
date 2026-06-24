// value-layer-classifier-cfl is a concrete Value CFL for classifying input
// information into L0/L1/L2 with auditable evidence and feedback capture.
//
// Design contract (bornfly, 2026-05-19):
//   - L0 must be deterministic and execution-verifiable; rule_strength = 1.0.
//   - L1 must be falsifiable empirical/statistical/regularity information;
//     rule-hit precision target is >= 95%, so rules are intentionally conservative.
//   - L2 is the safe elimination bucket for subjective, imperative, aesthetic,
//     metaphysical, or insufficiently grounded information.
//   - Pattern CFL and Relation CFL are read-only evidence providers. They do not
//     execute decisions; Value owns the final verdict.
//   - LLM API is optional assist for ambiguous cases only. Value records it and
//     never lets an unverified LLM response create L0.
//   - Every human correction is training gold: append it to state/feedback.jsonl;
//     every mismatch is also appended to CHRONICLE.md.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	classifierVersion = "value-layer-classifier-cfl/v0.2.0"
	defaultAddr       = "127.0.0.1:18224"
	patternCFLRoot    = "/Users/Shared/intelligence-resource-management/runtime/go/p-cfl"
	relationCFLRoot   = "/Users/Shared/intelligence-resource-management/runtime/go/r-cfl"
	patternCFLBinary  = "/Users/Shared/intelligence-resource-management/runtime/go/p-cfl/bin/p-cfl"
)

type Evidence struct {
	Source       string  `json:"source"`
	Kind         string  `json:"kind"`
	Signal       string  `json:"signal"`
	Detail       string  `json:"detail"`
	RuleStrength float64 `json:"rule_strength"`
	Confidence   float64 `json:"confidence,omitempty"` // deprecated compatibility alias; not a probability
}

type LLMAssist struct {
	Enabled    bool    `json:"enabled"`
	Used       bool    `json:"used"`
	Accepted   bool    `json:"accepted"`
	Layer      string  `json:"layer,omitempty"`
	Reason     string  `json:"reason,omitempty"`
	Confidence float64 `json:"confidence,omitempty"`
	Error      string  `json:"error,omitempty"`
}

type PatternRecord struct {
	Scope       string         `json:"scope"`
	Text        string         `json:"text,omitempty"`
	PatternRef  string         `json:"pattern_ref"`
	ContentHash string         `json:"content_hash,omitempty"`
	PrevHash    string         `json:"prev_hash,omitempty"`
	RecordHash  string         `json:"record_hash,omitempty"`
	Verdict     string         `json:"verdict"`
	From        map[string]any `json:"from,omitempty"`
	When        int64          `json:"when,omitempty"`
	Where       map[string]any `json:"where,omitempty"`
	What        any            `json:"what,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	Error       string         `json:"error,omitempty"`
}

type RelationEdge struct {
	FromPattern  string  `json:"from_pattern"`
	ToPattern    string  `json:"to_pattern"`
	Kind         string  `json:"kind"`
	Detail       string  `json:"detail"`
	RuleStrength float64 `json:"rule_strength"`
	Confidence   float64 `json:"confidence,omitempty"` // deprecated compatibility alias; not a probability
}

type SegmentVerdict struct {
	Text         string        `json:"text"`
	Pattern      PatternRecord `json:"pattern"`
	Layer        string        `json:"layer"`
	Reason       string        `json:"reason"`
	RuleStrength float64       `json:"rule_strength"`
	Confidence   float64       `json:"confidence,omitempty"` // deprecated compatibility alias; not a probability
	Evidence     []Evidence    `json:"evidence"`
	LLMAssist    *LLMAssist    `json:"llm_assist,omitempty"`
}

type Verdict struct {
	At                time.Time        `json:"at"`
	Runtime           string           `json:"runtime"`
	ClassifierVersion string           `json:"classifier_version"`
	InputBytes        int              `json:"input_bytes"`
	InputSHA          string           `json:"input_sha256"`
	InputExcerpt      string           `json:"input_excerpt"`
	InputPattern      PatternRecord    `json:"input_pattern"`
	Relations         []RelationEdge   `json:"relations"`
	Segments          []SegmentVerdict `json:"segments"`
	LayerCount        map[string]int   `json:"layer_count"`
}

type FeedbackRequest struct {
	Input    string            `json:"input"`
	Expected []ExpectedSegment `json:"expected"`
	Note     string            `json:"note,omitempty"`
	Operator string            `json:"operator,omitempty"`
}

type ExpectedSegment struct {
	Text  string `json:"text"`
	Layer string `json:"layer"`
}

type FeedbackEntry struct {
	At         time.Time         `json:"at"`
	InputSHA   string            `json:"input_sha256"`
	Input      string            `json:"input"`
	Predicted  Verdict           `json:"predicted"`
	Expected   []ExpectedSegment `json:"expected"`
	Mismatches []Mismatch        `json:"mismatches"`
	Note       string            `json:"note,omitempty"`
	Operator   string            `json:"operator,omitempty"`
}

type Mismatch struct {
	Text      string `json:"text"`
	Predicted string `json:"predicted"`
	Expected  string `json:"expected"`
	Reason    string `json:"reason"`
}

type QualificationCandidate struct {
	CaseID           string            `json:"case_id"`
	LayerFocus       string            `json:"layer_focus"`
	Source           map[string]string `json:"source"`
	Input            string            `json:"input"`
	ExpectedBehavior string            `json:"expected_behavior"`
	MustInclude      []string          `json:"must_include"`
	MustNotInclude   []string          `json:"must_not_include"`
	AdmissionWeight  string            `json:"admission_weight"`
	Note             string            `json:"note,omitempty"`
	Operator         string            `json:"operator,omitempty"`
}

type llmClient struct {
	endpoint string
	apiKey   string
	client   *http.Client
}

type patternBuilder struct {
	bin      string
	storeDir string
}

type storedPatternView struct {
	From        map[string]any `json:"from"`
	When        int64          `json:"when"`
	Where       map[string]any `json:"where"`
	What        any            `json:"what"`
	ContentHash string         `json:"content_hash"`
	PrevHash    string         `json:"prev_hash,omitempty"`
	RecordHash  string         `json:"record_hash"`
	Metadata    map[string]any `json:"metadata"`
}

type pCFLResponse struct {
	Verdict    string             `json:"verdict"`
	Error      string             `json:"error,omitempty"`
	PatternRef string             `json:"pattern_ref,omitempty"`
	RecordHash string             `json:"record_hash,omitempty"`
	PrevHash   string             `json:"prev_hash,omitempty"`
	Metadata   map[string]any     `json:"metadata,omitempty"`
	Pattern    *storedPatternView `json:"pattern,omitempty"`
	Output     any                `json:"output,omitempty"`
}

func newPatternBuilder() patternBuilder {
	return patternBuilder{
		bin:      getenv("VALUE_LAYER_PATTERN_CFL_BIN", patternCFLBinary),
		storeDir: getenv("VALUE_LAYER_PATTERN_STORE", filepath.Join("state", "pattern-store")),
	}
}

func (b patternBuilder) buildInputAndSegments(ctx context.Context, input string, segments []string, inputSHA string) (PatternRecord, []PatternRecord, []RelationEdge) {
	inputPattern := b.encode(ctx, "input", input, map[string]any{"kind": "value-layer-input", "input_sha256": inputSHA})
	segmentPatterns := make([]PatternRecord, 0, len(segments))
	relations := []RelationEdge{}
	for i, seg := range segments {
		sp := b.encode(ctx, fmt.Sprintf("segment:%d", i), seg, map[string]any{"kind": "value-layer-segment", "segment_index": i, "input_sha256": inputSHA, "parent_pattern_ref": inputPattern.PatternRef})
		segmentPatterns = append(segmentPatterns, sp)
		relations = append(relations, RelationEdge{FromPattern: inputPattern.PatternRef, ToPattern: sp.PatternRef, Kind: "contains_segment", Detail: fmt.Sprintf("input pattern contains segment %d", i), RuleStrength: 1})
		relations = append(relations, semanticRelationEdges(inputPattern, sp, seg)...)
		if i > 0 {
			relations = append(relations, RelationEdge{FromPattern: segmentPatterns[i-1].PatternRef, ToPattern: sp.PatternRef, Kind: "temporal_order", Detail: "sentence order in original input", RuleStrength: 1})
		}
	}
	return inputPattern, segmentPatterns, relations
}

func semanticRelationEdges(input PatternRecord, segment PatternRecord, text string) []RelationEdge {
	edges := []RelationEdge{}
	add := func(kind, detail string, conf float64) {
		edges = append(edges, RelationEdge{FromPattern: segment.PatternRef, ToPattern: input.PatternRef, Kind: kind, Detail: detail, RuleStrength: conf})
	}
	if ok, reason, _ := classifyL0(text); ok {
		add("deterministic_candidate", reason, 1)
	}
	if blockers := l2BlockerEvidence(text); len(blockers) > 0 {
		parts := make([]string, 0, len(blockers))
		for _, b := range blockers {
			parts = append(parts, b.Signal)
		}
		add("l2_blocker_relation", strings.Join(parts, ","), 0.95)
	}
	if ok, reason, _ := classifyL1(text); ok {
		add("l1_falsifiable_relation", reason, 0.95)
	}
	if len(edges) == 0 {
		add("unresolved_relation", "no Pattern/Relation evidence strong enough for L0/L1", 0.7)
	}
	return edges
}

func (b patternBuilder) encode(ctx context.Context, scope, text string, metadata map[string]any) PatternRecord {
	if b.bin == "" {
		return fallbackPattern(scope, text, "p-cfl binary not configured")
	}
	from := map[string]any{
		"type": "human",
	}
	where := map[string]any{
		"project": "value-layer-classifier-cfl",
		"session": "classification",
	}
	what := map[string]any{
		"text":  text,
		"scope": scope,
	}
	meta := map[string]any{"constructed_by": "value-layer-classifier-cfl", "input_channel": "human-ui-or-api"}
	for k, v := range metadata {
		meta[k] = v
	}
	payload := map[string]any{
		"api":               "encode",
		"store_dir":         b.storeDir,
		"input":             what,
		"from":              from,
		"where":             where,
		"metadata":          meta,
		"entropy_threshold": 0.01,
	}
	req, _ := json.Marshal(payload)
	cmd := exec.CommandContext(ctx, b.bin)
	cmd.Stdin = bytes.NewReader(req)
	out, err := cmd.CombinedOutput()
	var resp pCFLResponse
	if json.Unmarshal(out, &resp) != nil || resp.PatternRef == "" || err != nil || resp.Verdict != "pass" {
		detail := strings.TrimSpace(string(out))
		if err != nil {
			detail = err.Error() + ": " + detail
		}
		if resp.Error != "" {
			detail = resp.Error
		}
		return fallbackPattern(scope, text, detail)
	}
	rec := PatternRecord{Scope: scope, Text: text, PatternRef: resp.PatternRef, ContentHash: resp.PatternRef, PrevHash: resp.PrevHash, RecordHash: resp.RecordHash, Verdict: resp.Verdict, From: from, Where: where, What: what, Metadata: resp.Metadata}
	if decoded := b.decode(ctx, resp.PatternRef); decoded.Pattern != nil {
		rec.From = decoded.Pattern.From
		rec.When = decoded.Pattern.When
		rec.Where = decoded.Pattern.Where
		rec.What = decoded.Pattern.What
		rec.ContentHash = decoded.Pattern.ContentHash
		rec.PrevHash = decoded.Pattern.PrevHash
		rec.RecordHash = decoded.Pattern.RecordHash
		rec.Metadata = decoded.Pattern.Metadata
	}
	return rec
}

func (b patternBuilder) decode(ctx context.Context, ref string) pCFLResponse {
	payload := map[string]any{"api": "decode", "store_dir": b.storeDir, "pattern_ref": ref}
	req, _ := json.Marshal(payload)
	cmd := exec.CommandContext(ctx, b.bin)
	cmd.Stdin = bytes.NewReader(req)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return pCFLResponse{Verdict: "fail", Error: err.Error() + ": " + strings.TrimSpace(string(out))}
	}
	var resp pCFLResponse
	if json.Unmarshal(out, &resp) != nil {
		return pCFLResponse{Verdict: "fail", Error: strings.TrimSpace(string(out))}
	}
	return resp
}

func fallbackPattern(scope, text, errDetail string) PatternRecord {
	h := sha256.Sum256([]byte(scope + "\x00" + text))
	return PatternRecord{Scope: scope, Text: text, PatternRef: "sha256:fallback:" + hex.EncodeToString(h[:]), ContentHash: "sha256:fallback:" + hex.EncodeToString(h[:]), Verdict: "fallback", From: map[string]any{"type": "fallback"}, Where: map[string]any{"project": "value-layer-classifier-cfl"}, What: map[string]any{"text": text, "scope": scope}, Metadata: map[string]any{"qualification": "candidate", "origin": "fallback"}, Error: errDetail}
}

func patternConstructionEvidence(p PatternRecord) Evidence {
	conf := 1.0
	signal := "pattern_ref_constructed"
	detail := "input was encoded through Pattern CFL before Value judgement"
	if p.Verdict != "pass" {
		conf = 0.4
		signal = "pattern_ref_fallback"
		detail = "Pattern CFL encode failed; local fallback ref used: " + p.Error
	}
	return Evidence{Source: "Pattern CFL", Kind: "pattern_construction", Signal: signal, Detail: detail, RuleStrength: conf}
}

func relationEvidenceForSegment(edges []RelationEdge, p PatternRecord) []Evidence {
	out := []Evidence{}
	for _, e := range edges {
		if e.ToPattern == p.PatternRef || e.FromPattern == p.PatternRef {
			out = append(out, Evidence{Source: "Relation CFL adapter", Kind: "pattern_relation", Signal: e.Kind, Detail: e.Detail, RuleStrength: e.RuleStrength})
		}
	}
	return out
}

// sentence-boundary splitter. ASCII punctuation splits only when followed by
// whitespace/end so src/foo.go, URLs and decimals are not broken.
var sentenceSplit = regexp.MustCompile(`[。！？．；\n\r]+|[.!?;]+(?:\s+|$)`)

func segmentText(s string) []string {
	parts := sentenceSplit.Split(s, -1)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// L0: deterministic/verifiable exact patterns.
var (
	mathEqRE    = regexp.MustCompile(`^\s*(-?\d+(?:\.\d+)?)\s*([+\-*/])\s*(-?\d+(?:\.\d+)?)\s*=\s*(-?\d+(?:\.\d+)?)\s*$`)
	pureNumRE   = regexp.MustCompile(`^\s*-?\d+(?:\.\d+)?\s*$`)
	hashRE      = regexp.MustCompile(`^sha(1|256|512):[0-9a-fA-F]{20,128}$`)
	boolRE      = regexp.MustCompile(`^(true|false|是|否|yes|no)$`)
	jsonShapeRE = regexp.MustCompile(`^\s*(\{.*\}|\[.*\])\s*$`)
)

func classifyL0(s string) (bool, string, []Evidence) {
	t := strings.TrimSpace(s)
	ev := []Evidence{}
	if m := mathEqRE.FindStringSubmatch(t); m != nil {
		a, _ := strconv.ParseFloat(m[1], 64)
		b, _ := strconv.ParseFloat(m[3], 64)
		c, _ := strconv.ParseFloat(m[4], 64)
		var got float64
		switch m[2] {
		case "+":
			got = a + b
		case "-":
			got = a - b
		case "*":
			got = a * b
		case "/":
			if b == 0 {
				return false, "", nil
			}
			got = a / b
		}
		ok := math.Abs(got-c) <= 1e-9
		detail := fmt.Sprintf("executed arithmetic: got=%v expected=%v", got, c)
		ev = append(ev, Evidence{Source: "Relation CFL adapter", Kind: "deterministic_relation", Signal: "arithmetic_equality", Detail: detail, RuleStrength: 1})
		ev = append(ev, Evidence{Source: "Value execution", Kind: "l0_verification", Signal: map[bool]string{true: "verified", false: "refuted"}[ok], Detail: "deterministic equality is L0 even when false", RuleStrength: 1})
		if ok {
			return true, fmt.Sprintf("math equality verified: %v %s %v = %v", a, m[2], b, c), ev
		}
		return true, fmt.Sprintf("math equality refuted: %v %s %v = %v (got %v) — still L0 deterministic", a, m[2], b, c, got), ev
	}
	if pureNumRE.MatchString(t) {
		return true, "pure number (deterministic value)", []Evidence{{Source: "Pattern CFL adapter", Kind: "syntax_pattern", Signal: "pure_number", Detail: "single numeric token", RuleStrength: 1}}
	}
	if hashRE.MatchString(t) {
		return true, "hash format (deterministic byte signature)", []Evidence{{Source: "Pattern CFL adapter", Kind: "syntax_pattern", Signal: "hash_signature", Detail: "sha-prefixed hex signature", RuleStrength: 1}}
	}
	if boolRE.MatchString(strings.ToLower(t)) {
		return true, "boolean literal (deterministic truth token)", []Evidence{{Source: "Pattern CFL adapter", Kind: "syntax_pattern", Signal: "boolean_literal", Detail: "closed boolean vocabulary", RuleStrength: 1}}
	}
	if jsonShapeRE.MatchString(t) && json.Valid([]byte(t)) {
		return true, "valid JSON shape (deterministic syntax only)", []Evidence{{Source: "Pattern CFL adapter", Kind: "syntax_pattern", Signal: "json_valid", Detail: "JSON parser accepted the exact bytes", RuleStrength: 1}}
	}
	return false, "", nil
}

// Pattern/Relation L1 signals. Conservative by design: high precision beats recall.
var (
	metricTerm    = regexp.MustCompile(`(?i)(性能|延迟|吞吐|速度|响应|内存|CPU|磁盘|网络|成本|价格|准确率|命中率|成功率|失败率|转化率|留存|retention|conversion|latency|throughput|qps|rps|p99|p95|p50|token|tokens?|ROI|收益|错误率|覆盖率)`)
	comparativeCN = regexp.MustCompile(`.+(比|快于|慢于|大于|小于|多于|少于|早于|晚于|高于|低于|优于|劣于).+`)
	comparativeEN = regexp.MustCompile(`(?i)\b(faster|slower|larger|smaller|higher|lower|better|worse|cheaper|more|less|greater|fewer)\s+than\b`)
	comparativeOp = regexp.MustCompile(`(^|\s|[A-Za-z_])\w*\s*(>=|<=|>|<)\s*\w+`)
	numericUnit   = regexp.MustCompile(`(?i)\d+(\.\d+)?\s*(ms|s|min|hour|day|MB|GB|KB|TB|B|%|QPS|RPS|req/s|MB/s|GB/s|个|次|倍|times|users|requests|errors|tokens?)`)
	percentile    = regexp.MustCompile(`(?i)\bp(50|90|95|99)\b[^\d]{0,8}\d+`)
	unitNumeric   = regexp.MustCompile(`(?i)\b(QPS|RPS|p99|p95|p50|latency|延迟|命中率|准确率|成功率|失败率|转化率|retention|tokens?)\b[^\d]{0,12}\d+(\.\d+)?`)
	statsTerm     = regexp.MustCompile(`(?i)(占比|概率|频率|平均|中位数|百分位|增长率|下降率|命中率|准确率|成功率|失败率|延迟|吞吐|uptime|downtime|probability|frequency|average|mean|median|percentile|growth|throughput|latency|hit ?rate|success ?rate|failure ?rate|correlation|variance)`)
	evidenceTerm  = regexp.MustCompile(`(?i)(测试|实验|测量|日志|样本|数据|benchmark|ab test|a/b|experiment|measured|observed|dataset|log)`)
	// Non-metric but still falsifiable factual information: identity,
	// provenance, location, existence, authorship, version, publication, file/path.
	factualRelation = regexp.MustCompile(`(?i)(是|属于|来自|位于|存在|包含|拥有|出生于|创建于|发布于|由.+创建|版本(是|为)|路径(是|为)|文件(是|为)|is|are|belongs to|located in|exists|created by|published in|version is)`)
	factualEntity   = regexp.MustCompile(`(?i)(人|人类|碳基|生命|城市|国家|公司|组织|项目|仓库|文件|路径|版本|日期|作者|API|模型|runtime|CFL|GitHub|中国|北京|上海|human|carbon|life|city|country|company|repo|repository|file|path|version|author|model)`)
)

var (
	imperativeCN = regexp.MustCompile(`^(把|做|让|写|实现|拆|改|修|加|删|建|创建|生成|搞|评估|判断|分析|给出|输出)`)
	imperativeEN = regexp.MustCompile(`(?i)^(make|build|refactor|create|implement|design|fix|add|remove|delete|please|let's|evaluate|judge|analyze|output)\b`)
	aestheticCN  = regexp.MustCompile(`(优雅|漂亮|清晰|简洁|优美|不够好|更好的|最佳|完美|难看|舒服|高级)`)
	aestheticEN  = regexp.MustCompile(`(?i)\b(elegant|clean|beautiful|nice|intuitive|user-friendly|optimal|ideal|ugly|premium)\b`)
	subjectiveCN = regexp.MustCompile(`(觉得|认为|喜欢|应该|想要|希望|相信|讨厌|建议|感觉|可能|大概|也许)`)
	subjectiveEN = regexp.MustCompile(`(?i)\b(feel|think|believe|should|ought|prefer|like|hate|want|wish|suggest|maybe|probably|possibly)\b`)
)

func l2BlockerEvidence(s string) []Evidence {
	ev := []Evidence{}
	if imperativeCN.MatchString(s) || imperativeEN.MatchString(s) {
		ev = append(ev, Evidence{Source: "Relation CFL adapter", Kind: "speech_act", Signal: "imperative", Detail: "instruction/request rather than information claim", RuleStrength: 0.95})
	}
	if aestheticCN.MatchString(s) || aestheticEN.MatchString(s) {
		ev = append(ev, Evidence{Source: "Pattern CFL adapter", Kind: "subjective_pattern", Signal: "aesthetic_judgement", Detail: "aesthetic predicate is not falsifiable without a Value definition", RuleStrength: 0.95})
	}
	if subjectiveCN.MatchString(s) || subjectiveEN.MatchString(s) {
		ev = append(ev, Evidence{Source: "Pattern CFL adapter", Kind: "subjective_pattern", Signal: "belief_preference_modal", Detail: "subjective/modal marker blocks high-precision L1", RuleStrength: 0.95})
	}
	return ev
}

func classifyL1(s string) (bool, string, []Evidence) {
	ev := []Evidence{}
	hasMetric := metricTerm.MatchString(s)
	hasNumeric := numericUnit.MatchString(s) || percentile.MatchString(s) || unitNumeric.MatchString(s)
	hasComparison := comparativeCN.MatchString(s) || comparativeEN.MatchString(s) || comparativeOp.MatchString(s)
	hasStats := statsTerm.MatchString(s)
	hasEvidence := evidenceTerm.MatchString(s)
	hasFactual := factualRelation.MatchString(s) && factualEntity.MatchString(s)

	if hasNumeric {
		ev = append(ev, Evidence{Source: "Pattern CFL adapter", Kind: "measurement_pattern", Signal: "numeric_unit", Detail: "number + unit/percent/percentile pattern", RuleStrength: 0.97})
	}
	if hasComparison {
		ev = append(ev, Evidence{Source: "Relation CFL adapter", Kind: "relation_pattern", Signal: "comparative_relation", Detail: "A compared with B", RuleStrength: 0.96})
	}
	if hasMetric {
		ev = append(ev, Evidence{Source: "Pattern CFL adapter", Kind: "domain_pattern", Signal: "measurable_metric", Detail: "metric vocabulary makes the claim falsifiable", RuleStrength: 0.96})
	}
	if hasStats {
		ev = append(ev, Evidence{Source: "Relation CFL adapter", Kind: "statistical_relation", Signal: "regularity_claim", Detail: "statistical/regularity vocabulary", RuleStrength: 0.95})
	}
	if hasEvidence {
		ev = append(ev, Evidence{Source: "Pattern CFL adapter", Kind: "evidence_pattern", Signal: "evidence_reference", Detail: "explicit test/log/sample/dataset marker", RuleStrength: 0.95})
	}
	if hasFactual {
		ev = append(ev, Evidence{Source: "Relation CFL adapter", Kind: "factual_relation", Signal: "identity_provenance_existence", Detail: "non-metric but externally falsifiable factual relation", RuleStrength: 0.95})
	}

	switch {
	case hasNumeric && (hasMetric || hasStats || hasComparison || hasEvidence):
		return true, "numeric measurable claim — L1 falsifiable by data", ev
	case hasComparison && hasMetric:
		return true, "comparative relation over measurable metric — L1", ev
	case hasStats && (hasMetric || hasNumeric || hasEvidence):
		return true, "statistical/regularity claim with measurable grounding — L1", ev
	case hasFactual:
		return true, "externally falsifiable factual relation — L1", ev
	default:
		return false, "", nil
	}
}

func newLLMClientFromEnv() *llmClient {
	ep := strings.TrimSpace(os.Getenv("VALUE_LAYER_LLM_URL"))
	if ep == "" {
		return nil
	}
	return &llmClient{endpoint: ep, apiKey: os.Getenv("VALUE_LAYER_LLM_API_KEY"), client: &http.Client{Timeout: 20 * time.Second}}
}

func (c *llmClient) classify(ctx context.Context, seg string, evidence []Evidence) LLMAssist {
	assist := LLMAssist{Enabled: true, Used: true}
	payload := map[string]any{
		"task":     "classify one information segment into L0/L1/L2; return JSON {layer, confidence, reason}; never call subjective preference L1 unless metric/evidence makes it falsifiable",
		"segment":  seg,
		"evidence": evidence,
		"layer_contract": map[string]string{
			"L0": "deterministic/execution-verifiable exact information",
			"L1": "falsifiable empirical/statistical/regularity information with measurable grounding",
			"L2": "subjective/imperative/aesthetic/ambiguous/default",
		},
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(b))
	if err != nil {
		assist.Error = err.Error()
		return assist
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		assist.Error = err.Error()
		return assist
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		assist.Error = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(rb)))
		return assist
	}
	layer, conf, reason := parseLLMResponse(rb)
	assist.Layer = layer
	assist.Confidence = conf
	assist.Reason = reason
	if layer == "" {
		assist.Error = "could not parse layer from LLM response"
	}
	return assist
}

func parseLLMResponse(rb []byte) (string, float64, string) {
	var direct struct {
		Layer      string  `json:"layer"`
		Confidence float64 `json:"confidence"`
		Reason     string  `json:"reason"`
	}
	if json.Unmarshal(rb, &direct) == nil && normalizeLayer(direct.Layer) != "" {
		return normalizeLayer(direct.Layer), direct.Confidence, direct.Reason
	}
	var openAI struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			Text string `json:"text"`
		} `json:"choices"`
	}
	if json.Unmarshal(rb, &openAI) == nil && len(openAI.Choices) > 0 {
		content := openAI.Choices[0].Message.Content
		if content == "" {
			content = openAI.Choices[0].Text
		}
		start := strings.Index(content, "{")
		end := strings.LastIndex(content, "}")
		if start >= 0 && end > start {
			return parseLLMResponse([]byte(content[start : end+1]))
		}
	}
	return "", 0, ""
}

func normalizeLayer(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	switch s {
	case "L0", "0", "LEVEL0":
		return "L0"
	case "L1", "1", "LEVEL1":
		return "L1"
	case "L2", "2", "LEVEL2":
		return "L2"
	default:
		return ""
	}
}

func classifySegment(ctx context.Context, seg string, pattern PatternRecord, relations []RelationEdge, llm *llmClient) SegmentVerdict {
	v := SegmentVerdict{Text: seg, Pattern: pattern}
	baseEvidence := append([]Evidence{patternConstructionEvidence(pattern)}, relationEvidenceForSegment(relations, pattern)...)
	if ok, r, ev := classifyL0(seg); ok {
		v.Layer, v.Reason, v.RuleStrength, v.Evidence = "L0", r, 1.0, append(baseEvidence, ev...)
		return v
	}

	blockers := l2BlockerEvidence(seg)
	if len(blockers) > 0 {
		v.Layer = "L2"
		v.Reason = "L2 blocker: subjective/imperative/aesthetic signal prevents high-precision L1"
		v.RuleStrength = 0.95
		v.Evidence = append(baseEvidence, blockers...)
		return v
	}

	if ok, r, ev := classifyL1(seg); ok {
		v.Layer, v.Reason, v.RuleStrength, v.Evidence = "L1", r, 0.96, append(baseEvidence, ev...)
		return v
	}

	ev := append(baseEvidence, Evidence{Source: "Value elimination", Kind: "default", Signal: "insufficient_l0_l1_grounding", Detail: "no deterministic L0 proof and no high-precision L1 evidence", RuleStrength: 0.7})
	if llm != nil {
		assist := llm.classify(ctx, seg, ev)
		v.LLMAssist = &assist
		// LLM can recover L1 recall only when confident. It cannot create L0.
		if assist.Error == "" && assist.Layer == "L1" && assist.Confidence >= 0.95 {
			assist.Accepted = true
			v.Layer = "L1"
			v.Reason = "LLM-assisted L1 accepted: high-confidence falsifiable relation not covered by current Pattern/Relation rules"
			v.RuleStrength = math.Min(assist.Confidence, 0.95)
			v.Evidence = append(ev, Evidence{Source: "LLM assist", Kind: "semantic_pattern", Signal: "accepted_l1_recall", Detail: assist.Reason, RuleStrength: assist.Confidence})
			return v
		}
		if assist.Error == "" && assist.Layer == "L2" && assist.Confidence >= 0.8 {
			assist.Accepted = true
			v.Layer = "L2"
			v.Reason = "LLM-assisted L2 accepted; no high-precision L0/L1 evidence"
			v.RuleStrength = math.Min(assist.Confidence, 0.9)
			v.Evidence = append(ev, Evidence{Source: "LLM assist", Kind: "semantic_pattern", Signal: "accepted_l2", Detail: assist.Reason, RuleStrength: assist.Confidence})
			return v
		}
	} else {
		v.LLMAssist = &LLMAssist{Enabled: false, Used: false, Error: "VALUE_LAYER_LLM_URL not configured"}
	}

	v.Layer = "L2"
	v.Reason = "elimination default — preserve precision; collect correction if this should be L1"
	v.RuleStrength = 0.7
	v.Evidence = ev
	return v
}

func withCompatibilityRelations(edges []RelationEdge) []RelationEdge {
	for i := range edges {
		edges[i].Confidence = edges[i].RuleStrength
	}
	return edges
}

func withCompatibilityScores(v SegmentVerdict) SegmentVerdict {
	v.Confidence = v.RuleStrength
	for i := range v.Evidence {
		v.Evidence[i].Confidence = v.Evidence[i].RuleStrength
	}
	return v
}

func classifyInputWithLLM(ctx context.Context, input string, llm *llmClient) Verdict {
	h := sha256.Sum256([]byte(input))
	excerpt := input
	if len(excerpt) > 240 {
		excerpt = excerpt[:240] + "..."
	}
	inputSHA := "sha256:" + hex.EncodeToString(h[:])
	segments := segmentText(input)
	inputPattern, segmentPatterns, relations := newPatternBuilder().buildInputAndSegments(ctx, input, segments, inputSHA)
	verdicts := make([]SegmentVerdict, 0, len(segments))
	counts := map[string]int{"L0": 0, "L1": 0, "L2": 0}
	for i, s := range segments {
		pattern := PatternRecord{Scope: fmt.Sprintf("segment:%d", i), Text: s, PatternRef: "", Verdict: "missing"}
		if i < len(segmentPatterns) {
			pattern = segmentPatterns[i]
		}
		v := classifySegment(ctx, s, pattern, relations, llm)
		verdicts = append(verdicts, withCompatibilityScores(v))
		counts[v.Layer]++
	}
	return Verdict{
		At: time.Now().UTC(), Runtime: "value-layer-classifier-cfl", ClassifierVersion: classifierVersion,
		InputBytes: len(input), InputSHA: inputSHA, InputExcerpt: excerpt,
		InputPattern: inputPattern, Relations: withCompatibilityRelations(relations), Segments: verdicts, LayerCount: counts,
	}
}

func compareFeedback(v Verdict, expected []ExpectedSegment) []Mismatch {
	mismatches := []Mismatch{}
	n := len(expected)
	if len(v.Segments) < n {
		n = len(v.Segments)
	}
	for i := 0; i < n; i++ {
		exp := normalizeLayer(expected[i].Layer)
		if exp == "" {
			continue
		}
		if v.Segments[i].Layer != exp {
			text := expected[i].Text
			if text == "" {
				text = v.Segments[i].Text
			}
			mismatches = append(mismatches, Mismatch{Text: text, Predicted: v.Segments[i].Layer, Expected: exp, Reason: v.Segments[i].Reason})
		}
	}
	if len(expected) != len(v.Segments) {
		mismatches = append(mismatches, Mismatch{Text: "<segment-count>", Predicted: strconv.Itoa(len(v.Segments)), Expected: strconv.Itoa(len(expected)), Reason: "human expected segment count differs from runtime segmentation"})
	}
	return mismatches
}

func qualificationCandidatesFromFeedback(entry FeedbackEntry) []QualificationCandidate {
	candidates := []QualificationCandidate{}
	for _, m := range entry.Mismatches {
		if m.Text == "<segment-count>" {
			continue
		}
		seed := entry.InputSHA + "|" + m.Text + "|" + m.Expected + "|" + m.Predicted
		h := sha256.Sum256([]byte(seed))
		digest := hex.EncodeToString(h[:])[:12]
		at := entry.At.Format("2006_01_02")
		candidates = append(candidates, QualificationCandidate{
			CaseID:     fmt.Sprintf("feedback_%s_%s", at, digest),
			LayerFocus: m.Expected,
			Source: map[string]string{
				"kind": "feedback",
				"ref":  fmt.Sprintf("state/feedback.jsonl#%s", entry.InputSHA),
			},
			Input:            m.Text,
			ExpectedBehavior: fmt.Sprintf("correct runtime mismatch: predicted=%s expected=%s", m.Predicted, m.Expected),
			MustInclude:      []string{m.Expected},
			MustNotInclude:   []string{m.Predicted},
			AdmissionWeight:  "major",
			Note:             entry.Note,
			Operator:         entry.Operator,
		})
	}
	return candidates
}

func appendQualificationCandidates(path string, entry FeedbackEntry, mu *sync.Mutex) error {
	candidates := qualificationCandidatesFromFeedback(entry)
	for _, c := range candidates {
		if err := appendJSONL(path, c, mu); err != nil {
			return err
		}
	}
	return nil
}

func appendJSONL(path string, v any, mu *sync.Mutex) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(append(b, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

func appendChronicleFailure(path string, entry FeedbackEntry, mu *sync.Mutex) error {
	if len(entry.Mismatches) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString("\n## " + entry.At.Format("2006-01-02 15:04:05Z07:00") + " 分层预测失败样本\n\n")
	b.WriteString("- input_sha: `" + entry.InputSHA + "`\n")
	if entry.Operator != "" {
		b.WriteString("- operator: " + entry.Operator + "\n")
	}
	if entry.Note != "" {
		b.WriteString("- note: " + entry.Note + "\n")
	}
	b.WriteString("\n| text | predicted | expected | reason |\n|---|---:|---:|---|\n")
	for _, m := range entry.Mismatches {
		b.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n", mdCell(m.Text), m.Predicted, m.Expected, mdCell(m.Reason)))
	}
	b.WriteString("\nLesson: 这不是垃圾日志；这是 Pattern/Relation/Value 下一轮训练与规则修正的 RL 经验。\n")
	mu.Lock()
	defer mu.Unlock()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(b.String())
	return err
}

func mdCell(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 180 {
		s = s[:180] + "..."
	}
	return s
}

const indexHTML = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>Value Layer Classifier CFL</title>
<style>
:root{color-scheme:dark}body{font-family:ui-sans-serif,-apple-system,BlinkMacSystemFont,"PingFang SC",sans-serif;background:#050711;color:#e8edf3;margin:0;padding:24px;max-width:1240px;margin:auto}h1{font-size:19px;color:#fb7185;margin:0 0 6px}.sub{color:#94a3b8;font-size:12px;line-height:1.65;margin-bottom:16px}textarea{width:100%;height:150px;background:#0c1020;color:#e8edf3;border:1px solid #2a3344;border-radius:10px;padding:12px;font:13px/1.5 ui-monospace,monospace;box-sizing:border-box}button{background:#fb7185;color:#050711;border:0;padding:9px 14px;border-radius:8px;font-weight:800;cursor:pointer;margin:8px 6px 0 0}.ghost{background:#1e293b;color:#e8edf3}.panel,.verdict{margin-top:16px;padding:14px;border:1px solid #2a3344;border-radius:10px;background:#0c1020}.grid{display:grid;grid-template-columns:1fr 1fr;gap:12px}.step-title{font-size:12px;letter-spacing:.1em;text-transform:uppercase;color:#a78bd8;margin-bottom:8px}.seg{padding:10px;margin-top:8px;border-radius:8px;background:#111827;border:1px solid #1f2937}.seg-text{font:12px/1.45 ui-monospace,monospace;word-break:break-all;margin-bottom:6px}.layer{display:inline-block;padding:2px 9px;border-radius:5px;font-weight:900;font-size:11px;letter-spacing:.08em}.L0{background:#2bc9a0;color:#021410}.L1{background:#8b62b8;color:white}.L2{background:#d4614e;color:white}.conf,.muted{color:#94a3b8;font-size:11px}.reason{color:#cbd5e1;font-size:12px;margin-top:4px}.ev{color:#7a8599;font-size:11px;margin-top:4px}.hash,.mono{color:#94a3b8;font:11px ui-monospace,monospace;word-break:break-all}.correction button{padding:4px 8px;font-size:11px}table{width:100%;border-collapse:collapse;font-size:11px}th,td{border-top:1px solid #1f2937;padding:6px;text-align:left;vertical-align:top}th{color:#94a3b8;font-weight:700}td{color:#cbd5e1}.pill{display:inline-block;border:1px solid #334155;border-radius:999px;padding:2px 7px;color:#cbd5e1;background:#111827}.trace-json{white-space:pre-wrap;background:#050711;border:1px solid #1f2937;border-radius:8px;padding:10px;max-height:260px;overflow:auto}.small{font-size:10px}.ok{color:#2bc9a0}.bad{color:#fb7185}@media(max-width:900px){.grid{grid-template-columns:1fr}}
</style></head>
<body><h1>Value Layer Classifier CFL · Pattern → Relation → Value</h1>
<p class="sub"><b style="color:#2bc9a0">L0</b> = deterministic / execution-verifiable. <b style="color:#a78bd8">L1</b> = externally falsifiable factual / empirical / statistical relation. <b style="color:#fb7185">L2</b> = subjective / imperative / ambiguous / default.<br>本页现在展示完整过程依据：切分后的 Pattern、from/when/where/what/metadata、ContentHash/PrevHash/RecordHash、Relation graph、Value evidence。Value 不直接裁决裸文本。</p>
<form id="f"><textarea id="t" placeholder="例：我是人，我是碳基生命。北京是中国城市。GoFiber 性能比 Echo 好。2+2=4。"></textarea><br><button>Classify + Trace</button><button type="button" class="ghost" onclick="submitFeedback()">Submit correction to Chronicle</button></form>
<div id="out"></div><div class="panel"><b>Recent verdicts</b><div id="recent" class="muted">loading...</div></div>
<script>
let last=null, expected=[];
function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,function(c){return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c];});}
function shortRef(s){s=String(s||''); return s.length>26?s.slice(0,23)+'…':s;}
function counts(c){return ['L0','L1','L2'].filter(function(k){return (c[k]||0)>0;}).map(function(k){return '<span class="layer '+k+'">'+k+'×'+c[k]+'</span>';}).join(' ');}
function jsonBlock(x){return '<pre class="trace-json mono">'+esc(JSON.stringify(x,null,2))+'</pre>';}
function patternTable(v){let rows=[]; rows.push({idx:'input',text:v.input_excerpt,pattern:v.input_pattern}); (v.segments||[]).forEach(function(s,i){rows.push({idx:'segment '+i,text:s.text,pattern:s.pattern});}); return '<table><thead><tr><th>scope</th><th>text / source</th><th>from</th><th>when</th><th>where</th><th>what</th><th>metadata</th><th>content_hash</th><th>prev_hash</th><th>record_hash</th><th>verdict</th></tr></thead><tbody>'+rows.map(function(r){let p=r.pattern||{}; return '<tr><td><span class="pill">'+esc(r.idx)+'</span></td><td>'+esc(r.text)+'</td><td class="mono">'+esc(JSON.stringify(p.from||{}))+'</td><td class="mono">'+esc(p.when||'')+'</td><td class="mono">'+esc(JSON.stringify(p.where||{}))+'</td><td class="mono">'+esc(JSON.stringify(p.what||{}))+'</td><td class="mono">'+esc(JSON.stringify(p.metadata||{}))+'</td><td class="mono" title="'+esc(p.content_hash||p.pattern_ref)+'">'+esc(shortRef(p.content_hash||p.pattern_ref))+'</td><td class="mono" title="'+esc(p.prev_hash)+'">'+esc(shortRef(p.prev_hash))+'</td><td class="mono" title="'+esc(p.record_hash)+'">'+esc(shortRef(p.record_hash))+'</td><td>'+esc(p.verdict)+'</td></tr>';}).join('')+'</tbody></table>';}
function relationTable(v){let rel=v.relations||[]; if(!rel.length)return '<div class="muted">no relations</div>'; return '<table><thead><tr><th>#</th><th>kind</th><th>from</th><th>to</th><th>detail</th><th>rule_strength</th></tr></thead><tbody>'+rel.map(function(r,i){return '<tr><td>'+i+'</td><td><span class="pill">'+esc(r.kind)+'</span></td><td class="mono" title="'+esc(r.from_pattern)+'">'+esc(shortRef(r.from_pattern))+'</td><td class="mono" title="'+esc(r.to_pattern)+'">'+esc(shortRef(r.to_pattern))+'</td><td>'+esc(r.detail)+'</td><td>'+Number(r.rule_strength||0).toFixed(2)+'</td></tr>';}).join('')+'</tbody></table>';}
function splitTable(v){return '<table><thead><tr><th>#</th><th>segment text</th><th>pattern scope</th><th>layer</th></tr></thead><tbody>'+(v.segments||[]).map(function(s,i){return '<tr><td>'+i+'</td><td>'+esc(s.text)+'</td><td class="mono">'+esc((s.pattern||{}).scope)+'</td><td><span class="layer '+s.layer+'">'+s.layer+'</span></td></tr>';}).join('')+'</tbody></table>';}
function evidenceList(seg){return (seg.evidence||[]).map(function(e){return '<div class="ev"><b>'+esc(e.source)+'</b> / '+esc(e.kind)+' / '+esc(e.signal)+' · rule_strength='+Number(e.rule_strength||0).toFixed(2)+'<br>'+esc(e.detail)+'</div>';}).join('');}
function segHTML(seg,i){expected[i]=expected[i]||{text:seg.text,layer:seg.layer}; let buttons=['L0','L1','L2'].map(function(k){return '<button type="button" class="'+k+'" onclick="setExpected('+i+',\''+k+'\')">'+k+'</button>';}).join(''); let llm=seg.llm_assist?'<div class="ev">LLM: '+(seg.llm_assist.enabled?'enabled':'off')+' '+(seg.llm_assist.error?esc(seg.llm_assist.error):'')+'</div>':''; return '<div class="seg"><div class="seg-text">'+esc(seg.text)+'</div><span class="layer '+seg.layer+'">'+seg.layer+'</span><span class="conf"> rule_strength='+Number(seg.rule_strength||0).toFixed(2)+'</span><div class="reason">'+esc(seg.reason)+'</div><div class="ev mono">PatternRef: '+esc((seg.pattern||{}).pattern_ref)+'</div>'+evidenceList(seg)+llm+'<details><summary class="muted">segment raw JSON</summary>'+jsonBlock(seg)+'</details><div class="correction muted">纠正为：'+buttons+'</div></div>';}
function setExpected(i,k){ if(last&&last.segments[i]){ expected[i]={text:last.segments[i].text,layer:k}; } }
function traceHTML(v){return '<div class="verdict"><div>'+counts(v.layer_count)+' <span class="conf">'+v.segments.length+' segments · '+v.input_bytes+'B · '+esc(v.classifier_version)+'</span></div><div class="hash">'+esc(v.input_sha256)+'</div><div class="grid"><div class="panel"><div class="step-title">1. Segment split</div>'+splitTable(v)+'</div><div class="panel"><div class="step-title">2. Pattern construction format</div>'+patternTable(v)+'</div></div><div class="panel"><div class="step-title">3. Pattern Relation graph</div>'+relationTable(v)+'</div><div class="panel"><div class="step-title">4. Value verdicts with evidence</div>'+v.segments.map(segHTML).join('')+'</div><details class="panel"><summary class="step-title">Full raw trace JSON</summary>'+jsonBlock(v)+'</details></div>';}
async function classify(text){let r=await fetch('/classify',{method:'POST',body:text}); if(!r.ok)throw new Error(await r.text()); return r.json();}
async function recent(){try{let r=await fetch('/recent'); let d=await r.json(); document.getElementById('recent').innerHTML=d.length?d.slice().reverse().map(function(v){return '<div class="seg-text">'+counts(v.layer_count)+' · '+new Date(v.at).toLocaleTimeString()+' · '+esc(v.input_excerpt)+'</div>';}).join(''):'empty';}catch(e){}}
document.getElementById('f').addEventListener('submit',async function(e){e.preventDefault(); let t=document.getElementById('t').value.trim(); if(!t)return; expected=[]; last=await classify(t); document.getElementById('out').innerHTML=traceHTML(last); recent();});
async function submitFeedback(){if(!last)return alert('先 classify'); let input=document.getElementById('t').value.trim(); let r=await fetch('/feedback',{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify({input:input,expected:expected,note:'browser correction'})}); let d=await r.json(); alert('saved; mismatches='+(d.mismatches?d.mismatches.length:0));}
recent(); setInterval(recent,5000);
</script></body></html>`

func main() {
	addr := getenv("VALUE_LAYER_ADDR", defaultAddr)
	auditPath := getenv("VALUE_LAYER_AUDIT", filepath.Join("state", "layer-verdicts.jsonl"))
	feedbackPath := getenv("VALUE_LAYER_FEEDBACK", filepath.Join("state", "feedback.jsonl"))
	qualificationCandidatePath := getenv("VALUE_LAYER_QUALIFICATION_CANDIDATES", filepath.Join("state", "qualification-candidates.jsonl"))
	chroniclePath := getenv("VALUE_LAYER_CHRONICLE", "CHRONICLE.md")
	llm := newLLMClientFromEnv()
	var fileMu sync.Mutex

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(indexHTML))
	})
	mux.HandleFunc("/classify", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		input := strings.TrimRight(string(body), " \r\n\t")
		if input == "" {
			http.Error(w, "empty input", 400)
			return
		}
		v := classifyInputWithLLM(r.Context(), input, llm)
		_ = appendJSONL(auditPath, v, &fileMu)
		writeJSON(w, 200, v)
	})
	mux.HandleFunc("/feedback", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405)
			return
		}
		var req FeedbackRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		req.Input = strings.TrimSpace(req.Input)
		if req.Input == "" {
			http.Error(w, "empty input", 400)
			return
		}
		v := classifyInputWithLLM(r.Context(), req.Input, llm)
		entry := FeedbackEntry{At: time.Now().UTC(), InputSHA: v.InputSHA, Input: req.Input, Predicted: v, Expected: req.Expected, Mismatches: compareFeedback(v, req.Expected), Note: req.Note, Operator: req.Operator}
		if err := appendJSONL(feedbackPath, entry, &fileMu); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if err := appendChronicleFailure(chroniclePath, entry, &fileMu); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if err := appendQualificationCandidates(qualificationCandidatePath, entry, &fileMu); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, 200, entry)
	})
	mux.HandleFunc("/recent", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, readRecent(auditPath, 20)) })
	mux.HandleFunc("/capabilities", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"runtime": "value-layer-classifier-cfl", "version": classifierVersion, "pattern_cfl_root": patternCFLRoot, "pattern_cfl_binary": patternCFLBinary, "pattern_store": newPatternBuilder().storeDir, "relation_cfl_root": relationCFLRoot, "llm_assist_configured": llm != nil, "llm_env": "VALUE_LAYER_LLM_URL", "score_semantics": "rule_strength, not calibrated probability", "qualification_cases": "qualification/cases.jsonl", "qualification_candidates": qualificationCandidatePath})
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "runtime": "value-layer-classifier-cfl", "version": classifierVersion})
	})

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() {
		fmt.Fprintf(os.Stderr, "value-layer-classifier-cfl: http://%s audit=%s feedback=%s qualification_candidates=%s llm=%v\n", addr, auditPath, feedbackPath, qualificationCandidatePath, llm != nil)
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "server error: %v\n", err)
			cancel()
		}
	}()
	<-ctx.Done()
	shut, done := context.WithTimeout(context.Background(), 5*time.Second)
	defer done()
	_ = srv.Shutdown(shut)
}

func getenv(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func readRecent(path string, n int) []Verdict {
	data, err := os.ReadFile(path)
	if err != nil {
		return []Verdict{}
	}
	lines := bytes.Split(data, []byte{'\n'})
	out := []Verdict{}
	for i := len(lines) - 1; i >= 0 && len(out) < n; i-- {
		if len(lines[i]) == 0 {
			continue
		}
		var v Verdict
		if json.Unmarshal(lines[i], &v) == nil {
			out = append(out, v)
		}
	}
	return out
}
