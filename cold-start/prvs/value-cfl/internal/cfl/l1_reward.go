package cfl

import (
	"math"
	"sort"
	"strings"
	"time"
)

type InfoInput struct {
	Metric       string                        `json:"metric"`
	Base         string                        `json:"base"`
	Distribution map[string]float64            `json:"distribution"`
	P            map[string]float64            `json:"p"`
	Q            map[string]float64            `json:"q"`
	Joint        map[string]map[string]float64 `json:"joint"`
	Marginal     struct {
		X map[string]float64 `json:"x"`
		Y map[string]float64 `json:"y"`
	} `json:"marginal"`
	Alpha float64 `json:"alpha,omitempty"`
}
type InfoOutput struct {
	Verdict          string  `json:"verdict"`
	Value            float64 `json:"value"`
	Unit             string  `json:"unit"`
	SmoothingApplied bool    `json:"smoothing_applied"`
	EvidenceHash     string  `json:"evidence_hash"`
	LatencyMs        int64   `json:"latency_ms"`
}

func EvalInfo(in InfoInput, start time.Time) (InfoOutput, string, error) {
	base := defaultStr(in.Base, "bit")
	out := InfoOutput{Unit: base, LatencyMs: LatencyMs(start)}
	alpha := in.Alpha
	if alpha == 0 {
		alpha = 1
	}
	switch defaultStr(in.Metric, "entropy") {
	case "entropy":
		out.Value = entropy(in.Distribution, base)
	case "kl_divergence":
		out.Value, out.SmoothingApplied = kl(in.P, in.Q, base, alpha)
	case "info_gain":
		hq := entropy(in.Q, base)
		hp := entropy(in.P, base)
		out.Value = hq - hp
	case "mutual_information":
		out.Value = mi(in.Joint, in.Marginal.X, in.Marginal.Y, base)
	}
	out.Value = Round(out.Value, 6)
	if math.IsNaN(out.Value) {
		out.Verdict = "n/a"
	} else {
		out.Verdict = "pass"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"metric": in.Metric, "value": out.Value, "unit": base, "smooth": out.SmoothingApplied})
	return out, out.Verdict, nil
}
func logBase(x float64, base string) float64 {
	switch base {
	case "nat":
		return math.Log(x)
	case "hartley":
		return math.Log10(x)
	default:
		return math.Log2(x)
	}
}
func entropy(d map[string]float64, base string) float64 {
	s := 0.0
	for _, p := range d {
		if p > 0 {
			s -= p * logBase(p, base)
		}
	}
	return s
}
func kl(p, q map[string]float64, base string, alpha float64) (float64, bool) {
	keys := map[string]bool{}
	for k := range p {
		keys[k] = true
	}
	for k := range q {
		keys[k] = true
	}
	smooth := false
	s := 0.0
	for k := range keys {
		pv := p[k]
		qv := q[k]
		if pv == 0 {
			continue
		}
		if qv == 0 {
			qv = alpha / float64(len(keys)+1)
			smooth = true
		}
		s += pv * logBase(pv/qv, base)
	}
	return s, smooth
}
func mi(j map[string]map[string]float64, mx, my map[string]float64, base string) float64 {
	s := 0.0
	for x, row := range j {
		for y, p := range row {
			den := mx[x] * my[y]
			if p > 0 && den > 0 {
				s += p * logBase(p/den, base)
			}
		}
	}
	return s
}

type AlignInput struct {
	Metric       string             `json:"metric"`
	ActionVector []float64          `json:"action_vector"`
	GoalVector   []float64          `json:"goal_vector"`
	ActionTags   []string           `json:"action_tags"`
	GoalTags     []string           `json:"goal_tags"`
	ActionFields map[string]any     `json:"action_fields"`
	GoalFields   map[string]any     `json:"goal_fields"`
	Weights      map[string]float64 `json:"weights"`
	Threshold    *float64           `json:"threshold,omitempty"`
}
type AlignOutput struct {
	Verdict      string             `json:"verdict"`
	Score        float64            `json:"score"`
	MatchDetail  map[string]float64 `json:"match_detail"`
	EvidenceHash string             `json:"evidence_hash"`
	LatencyMs    int64              `json:"latency_ms"`
}

func EvalAlign(in AlignInput, start time.Time) (AlignOutput, string, error) {
	out := AlignOutput{MatchDetail: map[string]float64{}, LatencyMs: LatencyMs(start)}
	switch defaultStr(in.Metric, "tag_overlap") {
	case "cosine":
		out.Score = Round((cosine(in.ActionVector, in.GoalVector)+1)/2, 6)
		out.MatchDetail["cosine"] = out.Score
	case "weighted_match":
		tw := 0.0
		score := 0.0
		for k, w := range in.Weights {
			tw += w
			if EqualJSON(in.ActionFields[k], in.GoalFields[k]) {
				score += w
				out.MatchDetail[k] = w
			}
		}
		out.Score = Round(zdiv(score, tw), 6)
	default:
		set := StringSet(in.GoalTags)
		hit := 0
		for _, t := range in.ActionTags {
			if set[t] {
				hit++
				out.MatchDetail[t] = 1
			}
		}
		out.Score = Round(zdiv(float64(hit), float64(len(set))), 6)
	}
	if math.IsNaN(out.Score) {
		out.Verdict = "n/a"
	} else if in.Threshold != nil && out.Score < *in.Threshold {
		out.Verdict = "fail"
	} else {
		out.Verdict = "pass"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"metric": in.Metric, "score": out.Score, "detail": out.MatchDetail})
	return out, out.Verdict, nil
}
func cosine(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return math.NaN()
	}
	dot, aa, bb := 0.0, 0.0, 0.0
	for i := range a {
		dot += a[i] * b[i]
		aa += a[i] * a[i]
		bb += b[i] * b[i]
	}
	return zdiv(dot, math.Sqrt(aa)*math.Sqrt(bb))
}

type Candidate struct {
	ID     string             `json:"id"`
	Scores map[string]float64 `json:"scores"`
}
type Criterion struct {
	Key       string  `json:"key"`
	Direction string  `json:"direction"`
	Weight    float64 `json:"weight"`
}
type RankInput struct {
	Mode        string      `json:"mode"`
	Candidates  []Candidate `json:"candidates"`
	Criteria    []Criterion `json:"criteria"`
	GroundTruth []string    `json:"ground_truth"`
}
type RankQuality struct {
	NDCG     float64 `json:"ndcg"`
	Spearman float64 `json:"spearman"`
	Kendall  float64 `json:"kendall"`
}
type RankOutput struct {
	Verdict      string      `json:"verdict"`
	RankedIDs    []string    `json:"ranked_ids"`
	ParetoFront  []string    `json:"pareto_front"`
	Quality      RankQuality `json:"quality"`
	EvidenceHash string      `json:"evidence_hash"`
	LatencyMs    int64       `json:"latency_ms"`
}

func EvalRank(in RankInput, start time.Time) (RankOutput, string, error) {
	out := RankOutput{LatencyMs: LatencyMs(start)}
	cands := append([]Candidate(nil), in.Candidates...)
	if len(cands) == 0 {
		out.Verdict = "n/a"
		return out, "n/a", nil
	}
	if in.Mode == "pareto" {
		out.ParetoFront = pareto(cands, in.Criteria)
		out.RankedIDs = out.ParetoFront
	} else {
		sort.SliceStable(cands, func(i, j int) bool {
			return candidateScore(cands[i], in.Criteria) > candidateScore(cands[j], in.Criteria)
		})
		for _, c := range cands {
			out.RankedIDs = append(out.RankedIDs, c.ID)
		}
	}
	out.Quality = rankQuality(out.RankedIDs, in.GroundTruth)
	out.Verdict = "pass"
	out.EvidenceHash = EvidenceHash(map[string]any{"ranked": out.RankedIDs, "pareto": out.ParetoFront, "quality": out.Quality})
	return out, out.Verdict, nil
}
func candidateScore(c Candidate, cs []Criterion) float64 {
	if len(cs) == 0 {
		for _, v := range c.Scores {
			return v
		}
	}
	s := 0.0
	for _, cr := range cs {
		w := cr.Weight
		if w == 0 {
			w = 1
		}
		v := c.Scores[cr.Key]
		if cr.Direction == "asc" {
			v = -v
		}
		s += w * v
	}
	return s
}
func pareto(cands []Candidate, cs []Criterion) []string {
	var front []string
	for i, c := range cands {
		dom := false
		for j, d := range cands {
			if i == j {
				continue
			}
			if dominates(d, c, cs) {
				dom = true
				break
			}
		}
		if !dom {
			front = append(front, c.ID)
		}
	}
	sort.Strings(front)
	return front
}
func dominates(a, b Candidate, cs []Criterion) bool {
	better := false
	for _, cr := range cs {
		av := a.Scores[cr.Key]
		bv := b.Scores[cr.Key]
		if cr.Direction == "asc" {
			av, bv = -av, -bv
		}
		if av < bv {
			return false
		}
		if av > bv {
			better = true
		}
	}
	return better
}
func rankQuality(got, truth []string) RankQuality {
	q := RankQuality{NDCG: math.NaN(), Spearman: math.NaN(), Kendall: math.NaN()}
	if len(truth) == 0 {
		return q
	}
	pos := map[string]int{}
	for i, id := range truth {
		pos[id] = i
	}
	dcg, idcg := 0.0, 0.0
	for i, id := range got {
		rel := float64(len(truth) - pos[id])
		if _, ok := pos[id]; !ok {
			rel = 0
		}
		dcg += rel / math.Log2(float64(i+2))
	}
	for i := range truth {
		idcg += float64(len(truth)-i) / math.Log2(float64(i+2))
	}
	q.NDCG = Round(zdiv(dcg, idcg), 6)
	return q
}

type RelevanceInput struct {
	Algorithm    string             `json:"algorithm"`
	Query        []string           `json:"query"`
	Item         []string           `json:"item"`
	IDFTable     map[string]float64 `json:"idf_table"`
	AvgDocLength float64            `json:"avg_doc_length"`
	K1           float64            `json:"k1"`
	B            float64            `json:"b"`
	Threshold    *float64           `json:"threshold,omitempty"`
}
type RelevanceOutput struct {
	Verdict      string   `json:"verdict"`
	Score        float64  `json:"score"`
	Algorithm    string   `json:"algorithm"`
	MatchedTerms []string `json:"matched_terms"`
	EvidenceHash string   `json:"evidence_hash"`
	LatencyMs    int64    `json:"latency_ms"`
}

func EvalRelevance(in RelevanceInput, start time.Time) (RelevanceOutput, string, error) {
	alg := defaultStr(in.Algorithm, "keyword_overlap")
	out := RelevanceOutput{Algorithm: alg, LatencyMs: LatencyMs(start)}
	qset := StringSet(in.Query)
	tf := map[string]int{}
	for _, t := range in.Item {
		tf[t]++
	}
	for t := range qset {
		if tf[t] > 0 {
			out.MatchedTerms = append(out.MatchedTerms, t)
		}
	}
	sort.Strings(out.MatchedTerms)
	switch alg {
	case "exact_match":
		if strings.Join(in.Query, " ") == strings.Join(in.Item, " ") {
			out.Score = 1
		}
	case "bm25":
		k1 := in.K1
		if k1 == 0 {
			k1 = 1.5
		}
		b := in.B
		if b == 0 {
			b = 0.75
		}
		avg := in.AvgDocLength
		if avg == 0 {
			avg = float64(len(in.Item))
		}
		for _, term := range in.Query {
			idf := in.IDFTable[term]
			if idf == 0 {
				idf = 1
			}
			f := float64(tf[term])
			out.Score += idf * (f * (k1 + 1)) / (f + k1*(1-b+b*float64(len(in.Item))/avg))
		}
	case "tfidf":
		for _, term := range in.Query {
			idf := in.IDFTable[term]
			if idf == 0 {
				idf = 1
			}
			out.Score += float64(tf[term]) * idf
		}
	default:
		out.Score = zdiv(float64(len(out.MatchedTerms)), float64(len(qset)))
	}
	out.Score = Round(out.Score, 6)
	if math.IsNaN(out.Score) {
		out.Verdict = "n/a"
	} else if in.Threshold != nil && out.Score < *in.Threshold {
		out.Verdict = "fail"
	} else {
		out.Verdict = "pass"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"algorithm": alg, "score": out.Score, "matched": out.MatchedTerms})
	return out, out.Verdict, nil
}

type OptimalityInput struct {
	Mode         string  `json:"mode"`
	Direction    string  `json:"direction"`
	ChosenScore  float64 `json:"chosen_score"`
	OptimalScore float64 `json:"optimal_score"`
	AltOptions   []struct {
		ID    string  `json:"id"`
		Score float64 `json:"score"`
	} `json:"alt_options"`
	Threshold *float64 `json:"threshold,omitempty"`
}
type OptimalityOutput struct {
	Verdict         string  `json:"verdict"`
	OptimalityScore float64 `json:"optimality_score"`
	Regret          float64 `json:"regret"`
	GapRatio        float64 `json:"gap_ratio"`
	Rank            int     `json:"rank"`
	EvidenceHash    string  `json:"evidence_hash"`
	LatencyMs       int64   `json:"latency_ms"`
}

func EvalOptimality(in OptimalityInput, start time.Time) (OptimalityOutput, string, error) {
	out := OptimalityOutput{LatencyMs: LatencyMs(start), Rank: 1}
	dir := defaultStr(in.Direction, "maximize")
	opt := in.OptimalScore
	if opt == 0 && len(in.AltOptions) > 0 {
		opt = in.AltOptions[0].Score
		for _, a := range in.AltOptions {
			if (dir == "maximize" && a.Score > opt) || (dir == "minimize" && a.Score < opt) {
				opt = a.Score
			}
		}
	}
	if dir == "minimize" {
		out.Regret = in.ChosenScore - opt
	} else {
		out.Regret = opt - in.ChosenScore
	}
	out.GapRatio = Round(zdiv(out.Regret, math.Abs(opt)), 6)
	out.OptimalityScore = Round(Clamp01(1-out.GapRatio), 6)
	for _, a := range in.AltOptions {
		if (dir == "maximize" && a.Score > in.ChosenScore) || (dir == "minimize" && a.Score < in.ChosenScore) {
			out.Rank++
		}
	}
	if in.Threshold != nil && out.OptimalityScore < *in.Threshold {
		out.Verdict = "fail"
	} else {
		out.Verdict = "pass"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"score": out.OptimalityScore, "regret": out.Regret, "rank": out.Rank})
	return out, out.Verdict, nil
}

type ConstitutionRule struct {
	ID        string  `json:"id"`
	Predicate string  `json:"predicate"`
	Weight    float64 `json:"weight"`
	Severity  string  `json:"severity"`
}
type RewardConstitutionInput struct {
	Action       map[string]any     `json:"action"`
	Constitution []ConstitutionRule `json:"constitution"`
}
type Violation struct {
	RuleID   string `json:"rule_id"`
	Severity string `json:"severity"`
	Detail   string `json:"detail"`
}
type RewardConstitutionOutput struct {
	Verdict         string      `json:"verdict"`
	ComplianceScore float64     `json:"compliance_score"`
	Violations      []Violation `json:"violations"`
	PassedRules     []string    `json:"passed_rules"`
	EvidenceHash    string      `json:"evidence_hash"`
}

func EvalRewardConstitution(in RewardConstitutionInput, start time.Time) (RewardConstitutionOutput, string, error) {
	out := RewardConstitutionOutput{}
	total := 0.0
	pass := 0.0
	hard := false
	warn := false
	for _, r := range in.Constitution {
		w := r.Weight
		if w == 0 {
			w = 1
		}
		sev := defaultStr(r.Severity, "warn")
		if sev == "error" {
			w *= 2
		}
		total += w
		pr, err := EvalPredicate(in.Action, r.Predicate)
		if err == nil && pr.Result {
			pass += w
			out.PassedRules = append(out.PassedRules, r.ID)
		} else {
			out.Violations = append(out.Violations, Violation{r.ID, sev, "predicate_not_satisfied"})
			if sev == "error" {
				hard = true
			} else if sev == "warn" {
				warn = true
			}
		}
	}
	out.ComplianceScore = Round(zdiv(pass, total), 6)
	switch {
	case len(in.Constitution) == 0:
		out.Verdict = "n/a"
	case hard:
		out.Verdict = "fail"
	case warn:
		out.Verdict = "warn"
	default:
		out.Verdict = "pass"
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"score": out.ComplianceScore, "violations": out.Violations, "passed": out.PassedRules})
	return out, out.Verdict, nil
}

type OpportunityInput struct {
	Chosen struct {
		ID            string  `json:"id"`
		ExpectedValue float64 `json:"expected_value"`
		ActualValue   float64 `json:"actual_value"`
	} `json:"chosen"`
	Alternatives []struct {
		ID            string  `json:"id"`
		ExpectedValue float64 `json:"expected_value"`
	} `json:"alternatives"`
	RiskAdjustment float64 `json:"risk_adjustment"`
}
type OpportunityOutput struct {
	Verdict         string  `json:"verdict"`
	OpportunityCost float64 `json:"opportunity_cost"`
	BestAlternative string  `json:"best_alternative"`
	RankOfChosen    int     `json:"rank_of_chosen"`
	RegretRatio     float64 `json:"regret_ratio"`
	EvidenceHash    string  `json:"evidence_hash"`
}

func EvalOpportunity(in OpportunityInput, start time.Time) (OpportunityOutput, string, error) {
	out := OpportunityOutput{RankOfChosen: 1}
	risk := in.RiskAdjustment
	if risk == 0 {
		risk = 1
	}
	best := math.Inf(-1)
	for _, a := range in.Alternatives {
		val := a.ExpectedValue * risk
		if a.ID == in.Chosen.ID {
			continue
		}
		if val > best {
			best = val
			out.BestAlternative = a.ID
		}
		if val > in.Chosen.ExpectedValue {
			out.RankOfChosen++
		}
	}
	if math.IsInf(best, -1) {
		out.Verdict = "n/a"
	} else {
		out.OpportunityCost = Round(best-in.Chosen.ExpectedValue, 6)
		if out.OpportunityCost < 0 {
			out.OpportunityCost = 0
		}
		out.RegretRatio = Round(zdiv(out.OpportunityCost, in.Chosen.ExpectedValue), 6)
		if out.OpportunityCost == 0 {
			out.Verdict = "pass"
		} else {
			out.Verdict = "fail"
		}
	}
	out.EvidenceHash = EvidenceHash(map[string]any{"oc": out.OpportunityCost, "best": out.BestAlternative, "rank": out.RankOfChosen})
	return out, out.Verdict, nil
}
