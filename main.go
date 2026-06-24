package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type rules struct {
	BuilderName                string              `json:"builder_name"`
	BuilderLayer               string              `json:"builder_layer"`
	UnsupportedTargetLayers    []string            `json:"unsupported_target_layers"`
	MaxL2SubjectiveLines       int                 `json:"max_l2_subjective_lines"`
	MaxPatternCoreValueChars   int                 `json:"max_pattern_core_value_chars"`
	MaxL2RatioPercent          int                 `json:"max_l2_ratio_percent"`
	L2AnnotationRequired       bool                `json:"l2_annotation_required"`
	L2SubjectiveMarkers        []string            `json:"l2_subjective_markers"`
	MaxSameFailureAttempts     int                 `json:"max_same_failure_attempts"`
	MaxFeedbackSilenceSeconds  int                 `json:"max_feedback_silence_seconds"`
	ThreeLayerPerFileTimeout   int                 `json:"three_layer_information_per_file_timeout_seconds"`
	RequiredFailureFeedbackDir string              `json:"required_failure_feedback_direction"`
	TimeoutBugAnalysisRequired []string            `json:"timeout_bug_analysis_required"`
	ThreeLayerInformationCFL   valueCFL            `json:"three_layer_information_classifier_cfl"`
	HumanEvidenceFiles         []string            `json:"human_evidence_files"`
	RelationDependencyFile     string              `json:"relation_dependency_file"`
	ThreeLayerInformationRoots []string            `json:"three_layer_information_check_roots"`
	RequiredFiles              []string            `json:"required_files"`
	RequiredDirs               []string            `json:"required_dirs"`
	RequiredRepos              []requiredRepo      `json:"required_repositories"`
	SourceConstraints          []string            `json:"source_constraints"`
	RequiredSourceConstraints  []string            `json:"required_source_constraints"`
	RequiredRelationClasses    []relationClassRule `json:"required_relation_classes"`
	RequiredBackendInfraCFLs   []backendInfraRule  `json:"required_backend_infra_cfls"`
	RequiredUXAIToDBLoop       loopRule            `json:"required_ux_ai_db_loop"`
}

type valueCFL struct {
	Path    string `json:"path"`
	Command string `json:"command"`
}

type requiredRepo struct {
	Path   string `json:"path"`
	Origin string `json:"origin"`
}

type relationClassRule struct {
	Class          string   `json:"class"`
	RequiredTokens []string `json:"required_tokens"`
}

type backendInfraRule struct {
	Role           string   `json:"role"`
	CFLID          string   `json:"cfl_id"`
	Path           string   `json:"path"`
	RequiredFiles  []string `json:"required_files"`
	RequiredTokens []string `json:"required_tokens"`
}

type loopRule struct {
	Name           string   `json:"name"`
	SourceFiles    []string `json:"source_files"`
	RequiredTokens []string `json:"required_tokens"`
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "verify":
		err = runVerify(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "cflbuilder-l0:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: cflbuilder-l0 verify [--root .] [--rules rules/constitution.json]")
}

func runVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	root := fs.String("root", ".", "CFLbuilder-L0 workspace root")
	rulesPath := fs.String("rules", "rules/constitution.json", "machine-readable constitution rules")
	if err := fs.Parse(args); err != nil {
		return err
	}

	workspace, err := filepath.Abs(*root)
	if err != nil {
		return err
	}
	cfg, err := readRules(filepath.Join(workspace, *rulesPath))
	if err != nil {
		return err
	}

	var problems []string
	problems = append(problems, checkBuilderLayerBoundary(cfg)...)
	problems = append(problems, runInternalRelationExecutor(workspace, cfg)...)
	problems = append(problems, checkRequiredFiles(workspace, cfg.RequiredFiles)...)
	problems = append(problems, checkRequiredDirs(workspace, cfg.RequiredDirs)...)
	problems = append(problems, checkRequiredSourceConstraintDeclarations(cfg.SourceConstraints, cfg.RequiredSourceConstraints)...)
	problems = append(problems, checkSourceConstraints(cfg.SourceConstraints)...)
	problems = append(problems, checkRequiredRelationClasses(workspace, cfg.RequiredRelationClasses)...)
	problems = append(problems, checkRequiredBackendInfraCFLs(cfg.RequiredBackendInfraCFLs)...)
	problems = append(problems, checkRequiredLoopTokens(workspace, cfg.RequiredUXAIToDBLoop)...)
	problems = append(problems, checkRepos(workspace, cfg.RequiredRepos)...)
	problems = append(problems, checkPatternCoreValues(workspace, cfg.MaxPatternCoreValueChars)...)
	problems = append(problems, checkThreeLayerInformationBudget(workspace, cfg)...)
	problems = append(problems, checkHumanEvidence5W(workspace, cfg.HumanEvidenceFiles)...)
	problems = append(problems, checkSelfCFLStructure(workspace)...)

	if len(problems) > 0 {
		sort.Strings(problems)
		for _, problem := range problems {
			fmt.Fprintln(os.Stderr, "-", problem)
		}
		if err := writeInboxChecklist(workspace, problems); err != nil {
			return err
		}
		fmt.Printf("CFLbuilder-L0 feedback checklist written: %s (%d problem(s))\n", filepath.Join("Relation", "cfl", "inbox-checklist.json"), len(problems))
		return nil
	}

	if err := writeInboxChecklist(workspace, nil); err != nil {
		return err
	}
	fmt.Println("CFLbuilder-L0 constitution verified")
	return nil
}

func readRules(path string) (rules, error) {
	var cfg rules
	body, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read rules: %w", err)
	}
	if err := json.Unmarshal(body, &cfg); err != nil {
		return cfg, fmt.Errorf("parse rules: %w", err)
	}
	if cfg.MaxL2SubjectiveLines <= 0 {
		return cfg, errors.New("rules: max_l2_subjective_lines must be positive")
	}
	if cfg.BuilderName == "" {
		return cfg, errors.New("rules: builder_name is required")
	}
	if cfg.BuilderLayer == "" {
		return cfg, errors.New("rules: builder_layer is required")
	}
	if cfg.MaxPatternCoreValueChars <= 0 {
		return cfg, errors.New("rules: max_pattern_core_value_chars must be positive")
	}
	if cfg.MaxL2RatioPercent <= 0 || cfg.MaxL2RatioPercent > 100 {
		return cfg, errors.New("rules: max_l2_ratio_percent must be between 1 and 100")
	}
	if cfg.ThreeLayerPerFileTimeout <= 0 {
		return cfg, errors.New("rules: three_layer_information_per_file_timeout_seconds must be positive")
	}
	if cfg.RelationDependencyFile == "" {
		return cfg, errors.New("rules: relation_dependency_file is required")
	}
	if len(cfg.RequiredSourceConstraints) == 0 {
		return cfg, errors.New("rules: required_source_constraints is required")
	}
	for _, path := range cfg.RequiredSourceConstraints {
		if strings.TrimSpace(path) == "" {
			return cfg, errors.New("rules: required_source_constraints contains an empty path")
		}
	}
	if len(cfg.RequiredRelationClasses) == 0 {
		return cfg, errors.New("rules: required_relation_classes is required")
	}
	for _, class := range cfg.RequiredRelationClasses {
		if strings.TrimSpace(class.Class) == "" {
			return cfg, errors.New("rules: required_relation_classes contains an empty class")
		}
		if len(class.RequiredTokens) == 0 {
			return cfg, fmt.Errorf("rules: relation class %s has no required_tokens", class.Class)
		}
		for _, token := range class.RequiredTokens {
			if strings.TrimSpace(token) == "" {
				return cfg, fmt.Errorf("rules: relation class %s contains an empty required token", class.Class)
			}
		}
	}
	if len(cfg.RequiredBackendInfraCFLs) == 0 {
		return cfg, errors.New("rules: required_backend_infra_cfls is required")
	}
	for _, infra := range cfg.RequiredBackendInfraCFLs {
		if strings.TrimSpace(infra.Role) == "" || strings.TrimSpace(infra.CFLID) == "" || strings.TrimSpace(infra.Path) == "" {
			return cfg, errors.New("rules: required_backend_infra_cfls entries require role, cfl_id, and path")
		}
		if len(infra.RequiredFiles) == 0 {
			return cfg, fmt.Errorf("rules: backend infra %s has no required_files", infra.CFLID)
		}
		if len(infra.RequiredTokens) == 0 {
			return cfg, fmt.Errorf("rules: backend infra %s has no required_tokens", infra.CFLID)
		}
	}
	if strings.TrimSpace(cfg.RequiredUXAIToDBLoop.Name) == "" {
		return cfg, errors.New("rules: required_ux_ai_db_loop.name is required")
	}
	if len(cfg.RequiredUXAIToDBLoop.SourceFiles) == 0 {
		return cfg, errors.New("rules: required_ux_ai_db_loop.source_files is required")
	}
	if len(cfg.RequiredUXAIToDBLoop.RequiredTokens) == 0 {
		return cfg, errors.New("rules: required_ux_ai_db_loop.required_tokens is required")
	}
	return cfg, nil
}

func checkBuilderLayerBoundary(cfg rules) []string {
	var problems []string
	if cfg.BuilderName != "CFLbuilder-L0" {
		problems = append(problems, "builder_name must be CFLbuilder-L0")
	}
	if cfg.BuilderLayer != "L0" {
		problems = append(problems, "builder_layer must be L0")
	}
	rejects := map[string]bool{}
	for _, layer := range cfg.UnsupportedTargetLayers {
		rejects[layer] = true
		if layer == "L0" {
			problems = append(problems, "unsupported_target_layers must not include L0")
		}
	}
	if !rejects["L1"] || !rejects["L2"] {
		problems = append(problems, "unsupported_target_layers must explicitly reject L1 and L2")
	}
	return problems
}

type relationDependencyFlow struct {
	Kind              string                 `json:"kind"`
	Executor          string                 `json:"executor"`
	MaxRuntimeSeconds int                    `json:"max_runtime_seconds"`
	Steps             []relationExecutorStep `json:"steps"`
}

type relationExecutorStep struct {
	ID               string         `json:"id"`
	RID              string         `json:"rid"`
	CFLID            string         `json:"cfl_id"`
	Phase            string         `json:"phase"`
	Relation         string         `json:"relation"`
	CWD              string         `json:"cwd"`
	Command          []string       `json:"command"`
	TimeoutSeconds   int            `json:"timeout_seconds"`
	RequiredVerdicts []string       `json:"required_verdicts"`
	StdinJSON        map[string]any `json:"stdin_json"`
}

type relationExecutorTrace struct {
	Kind        string                       `json:"kind"`
	Executor    string                       `json:"executor"`
	GeneratedAt string                       `json:"generated_at"`
	Results     []relationExecutorStepResult `json:"results"`
}

type relationExecutorStepResult struct {
	ID      string `json:"id"`
	RID     string `json:"rid"`
	CFLID   string `json:"cfl_id"`
	Phase   string `json:"phase"`
	Verdict string `json:"verdict"`
	Error   string `json:"error,omitempty"`
}

func runInternalRelationExecutor(root string, cfg rules) []string {
	var problems []string
	flow, err := readRelationDependencyFlow(filepath.Join(root, cfg.RelationDependencyFile))
	if err != nil {
		return append(problems, "relation dependency flow unreadable: "+err.Error())
	}
	problems = append(problems, validateRelationDependencyFlow(flow)...)
	if len(problems) > 0 {
		return problems
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(flow.MaxRuntimeSeconds)*time.Second)
	defer cancel()
	var results []relationExecutorStepResult
	for idx, step := range flow.Steps {
		if err := ctx.Err(); err != nil {
			problems = append(problems, fmt.Sprintf("relation executor timeout before step %d %s: %v", idx, step.ID, err))
			break
		}
		result, problem := runRelationExecutorStep(ctx, root, step)
		results = append(results, result)
		if problem != "" {
			problems = append(problems, problem)
		}
	}
	if err := writeRelationExecutorTrace(root, flow.Executor, results); err != nil {
		problems = append(problems, "relation executor trace write failed: "+err.Error())
	}
	return problems
}

func readRelationDependencyFlow(path string) (relationDependencyFlow, error) {
	var flow relationDependencyFlow
	body, err := os.ReadFile(path)
	if err != nil {
		return flow, err
	}
	if err := json.Unmarshal(body, &flow); err != nil {
		return flow, err
	}
	return flow, nil
}

func validateRelationDependencyFlow(flow relationDependencyFlow) []string {
	var problems []string
	if flow.Executor != "cflbuilder-l0-internal-relation-executor" {
		problems = append(problems, "relation dependency flow executor must be cflbuilder-l0-internal-relation-executor")
	}
	if flow.MaxRuntimeSeconds <= 0 || flow.MaxRuntimeSeconds > 60 {
		problems = append(problems, "relation dependency flow max_runtime_seconds must be 1..60")
	}
	if len(flow.Steps) == 0 {
		problems = append(problems, "relation dependency flow has no steps")
	}
	seen := map[string]bool{}
	for i, step := range flow.Steps {
		prefix := fmt.Sprintf("relation dependency step %d", i)
		if step.ID == "" {
			problems = append(problems, prefix+" missing id")
		}
		if seen[step.ID] {
			problems = append(problems, "relation dependency duplicate step id: "+step.ID)
		}
		seen[step.ID] = true
		if !strings.HasPrefix(step.RID, "rid:cflbuilder-l0.") {
			problems = append(problems, prefix+" missing cflbuilder-l0 rid")
		}
		if step.CFLID == "" || step.Phase == "" || step.Relation == "" {
			problems = append(problems, prefix+" missing cfl_id/phase/relation")
		}
		if len(step.Command) == 0 {
			problems = append(problems, prefix+" missing command")
		}
		if step.TimeoutSeconds <= 0 || step.TimeoutSeconds > 60 {
			problems = append(problems, prefix+" timeout_seconds must be 1..60")
		}
		if len(step.RequiredVerdicts) == 0 {
			problems = append(problems, prefix+" missing required_verdicts")
		}
		if step.StdinJSON == nil {
			problems = append(problems, prefix+" missing stdin_json")
		}
	}
	return problems
}

func runRelationExecutorStep(ctx context.Context, root string, step relationExecutorStep) (relationExecutorStepResult, string) {
	result := relationExecutorStepResult{ID: step.ID, RID: step.RID, CFLID: step.CFLID, Phase: step.Phase}
	body, err := json.Marshal(step.StdinJSON)
	if err != nil {
		result.Error = err.Error()
		return result, "relation executor step payload encode failed: " + step.ID + ": " + err.Error()
	}
	stepCtx, cancel := context.WithTimeout(ctx, time.Duration(step.TimeoutSeconds)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(stepCtx, step.Command[0], step.Command[1:]...)
	cmd.Dir = filepath.Join(root, step.CWD)
	cmd.Stdin = bytes.NewReader(body)
	out, err := cmd.CombinedOutput()
	if stepCtx.Err() != nil {
		result.Error = stepCtx.Err().Error()
		return result, fmt.Sprintf("relation executor step timeout: %s rid=%s cfl=%s", step.ID, step.RID, step.CFLID)
	}
	trimmed := bytes.TrimSpace(out)
	if err != nil {
		result.Error = string(trimmed)
		return result, fmt.Sprintf("relation executor step failed: %s rid=%s cfl=%s output=%s", step.ID, step.RID, step.CFLID, string(trimmed))
	}
	var verdict struct {
		Verdict string `json:"verdict"`
	}
	if err := json.Unmarshal(trimmed, &verdict); err != nil {
		result.Error = err.Error()
		return result, fmt.Sprintf("relation executor step returned invalid JSON: %s rid=%s output=%s", step.ID, step.RID, string(trimmed))
	}
	result.Verdict = verdict.Verdict
	if !containsString(step.RequiredVerdicts, verdict.Verdict) {
		return result, fmt.Sprintf("relation executor step verdict rejected: %s rid=%s cfl=%s verdict=%s", step.ID, step.RID, step.CFLID, verdict.Verdict)
	}
	return result, ""
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func writeRelationExecutorTrace(root, executor string, results []relationExecutorStepResult) error {
	path := filepath.Join(root, "State", "runtime", "relation-executor-trace.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body, err := json.MarshalIndent(relationExecutorTrace{
		Kind:        "cflbuilder-l0_relation_executor_trace",
		Executor:    executor,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Results:     append([]relationExecutorStepResult(nil), results...),
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(body, '\n'), 0o644)
}

func checkRequiredFiles(root string, files []string) []string {
	var problems []string
	for _, file := range files {
		path := filepath.Join(root, file)
		info, err := os.Stat(path)
		if err != nil {
			problems = append(problems, "missing required file: "+file)
			continue
		}
		if info.IsDir() {
			problems = append(problems, "required file is a directory: "+file)
		}
	}
	return problems
}

func checkRequiredDirs(root string, dirs []string) []string {
	var problems []string
	for _, dir := range dirs {
		path := filepath.Join(root, dir)
		info, err := os.Stat(path)
		if err != nil {
			problems = append(problems, "missing required directory: "+dir)
			continue
		}
		if !info.IsDir() {
			problems = append(problems, "required directory is a file: "+dir)
		}
	}
	return problems
}

func checkSourceConstraints(paths []string) []string {
	var problems []string
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			problems = append(problems, "missing source constraint: "+path)
			continue
		}
		if info.IsDir() {
			problems = append(problems, "source constraint is a directory: "+path)
		}
	}
	return problems
}

func checkRequiredSourceConstraintDeclarations(declared, required []string) []string {
	var problems []string
	declaredSet := map[string]bool{}
	for _, path := range declared {
		declaredSet[path] = true
	}
	for _, path := range required {
		if !declaredSet[path] {
			problems = append(problems, "missing required source constraint declaration: "+path)
		}
	}
	return problems
}

func checkRequiredRelationClasses(root string, classes []relationClassRule) []string {
	var problems []string
	path := filepath.Join(root, "Relation", "pattern.md")
	body, err := os.ReadFile(path)
	if err != nil {
		return append(problems, "cannot read Relation/pattern.md for required Relation classes: "+err.Error())
	}
	text := string(body)
	for _, class := range classes {
		for _, token := range class.RequiredTokens {
			if !strings.Contains(text, token) {
				problems = append(problems, fmt.Sprintf("Relation/pattern.md missing required token for %s: %s", class.Class, token))
			}
		}
	}
	return problems
}

func checkRequiredBackendInfraCFLs(infraRules []backendInfraRule) []string {
	var problems []string
	roles := map[string]bool{}
	for _, infra := range infraRules {
		roles[infra.Role] = true
		info, err := os.Stat(infra.Path)
		if err != nil {
			problems = append(problems, "missing backend infra CFL: "+infra.CFLID+" path="+infra.Path)
			continue
		}
		if !info.IsDir() {
			problems = append(problems, "backend infra CFL path is not a directory: "+infra.CFLID+" path="+infra.Path)
			continue
		}
		var combined strings.Builder
		for _, file := range infra.RequiredFiles {
			path := filepath.Join(infra.Path, file)
			body, err := os.ReadFile(path)
			if err != nil {
				problems = append(problems, "backend infra CFL missing required file: "+infra.CFLID+" "+file)
				continue
			}
			combined.Write(body)
			combined.WriteByte('\n')
		}
		text := combined.String()
		for _, token := range infra.RequiredTokens {
			if !strings.Contains(text, token) {
				problems = append(problems, fmt.Sprintf("backend infra CFL %s missing required token: %s", infra.CFLID, token))
			}
		}
	}
	for _, role := range []string{"persistent_storage", "communication", "permission_control"} {
		if !roles[role] {
			problems = append(problems, "missing backend infra role: "+role)
		}
	}
	return problems
}

func checkRequiredLoopTokens(root string, loop loopRule) []string {
	var problems []string
	var combined strings.Builder
	for _, file := range loop.SourceFiles {
		path := filepath.Join(root, file)
		body, err := os.ReadFile(path)
		if err != nil {
			problems = append(problems, "UX-AI-DB loop source unreadable: "+file)
			continue
		}
		combined.Write(body)
		combined.WriteByte('\n')
	}
	text := combined.String()
	for _, token := range loop.RequiredTokens {
		if !strings.Contains(text, token) {
			problems = append(problems, fmt.Sprintf("UX-AI-DB loop %s missing required token: %s", loop.Name, token))
		}
	}
	return problems
}

func checkRepos(root string, repos []requiredRepo) []string {
	var problems []string
	for _, repo := range repos {
		configPath := filepath.Join(root, repo.Path, ".git", "config")
		body, err := os.ReadFile(configPath)
		if err != nil {
			problems = append(problems, "missing git config for repo: "+repo.Path)
			continue
		}
		if !bytes.Contains(body, []byte(repo.Origin)) {
			problems = append(problems, "repo origin mismatch: "+repo.Path)
		}
	}
	return problems
}

func checkPatternCoreValues(root string, maxChars int) []string {
	var problems []string
	filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(entry.Name(), "pattern.md") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		value, ok, err := readPatternCoreValue(path)
		if err != nil {
			problems = append(problems, "cannot read pattern core value: "+rel)
			return nil
		}
		if !ok {
			problems = append(problems, "pattern.md missing core value: "+rel)
			return nil
		}
		if chars := len([]rune(value)); chars > maxChars {
			problems = append(problems, fmt.Sprintf("pattern core value exceeds %d chars: %s has %d", maxChars, rel, chars))
		}
		return nil
	})
	return problems
}

func checkSelfCFLStructure(root string) []string {
	var problems []string
	prvseDirs := []string{"Pattern", "Relation", "Value", "State", "Evolution"}
	for _, dir := range prvseDirs {
		if _, err := os.Stat(filepath.Join(root, dir, "pattern.md")); err != nil {
			problems = append(problems, "missing PRVSE pattern.md: "+dir+"/pattern.md")
		}
	}
	secondLevel := []string{
		"Pattern/contract",
		"Relation/human",
		"Relation/cfl",
		"Relation/chronicle",
		"Value/checklist",
		"State/agent-loop",
		"State/runtime",
		"Evolution/feedback",
	}
	for _, dir := range secondLevel {
		name := filepath.Base(dir) + ".md"
		if _, err := os.Stat(filepath.Join(root, dir, name)); err != nil {
			problems = append(problems, "missing second-level same-name md: "+dir+"/"+name)
		}
	}
	return problems
}

type threeLayerInformationVerdict struct {
	Segments []struct {
		Text  string `json:"text"`
		Layer string `json:"layer"`
	} `json:"segments"`
	LayerCount map[string]int `json:"layer_count"`
}

type threeLayerInformationClient struct {
	baseURL string
	client  *http.Client
}

func checkThreeLayerInformationBudget(root string, cfg rules) []string {
	var problems []string
	if cfg.ThreeLayerInformationCFL.Path == "" {
		return append(problems, "rules: three_layer_information_classifier_cfl.path is required")
	}
	if cfg.ThreeLayerInformationCFL.Command == "" {
		return append(problems, "rules: three_layer_information_classifier_cfl.command is required")
	}
	if cfg.L2AnnotationRequired && len(cfg.L2SubjectiveMarkers) == 0 {
		return append(problems, "rules: l2_subjective_markers is required when l2_annotation_required is true")
	}

	files := collectThreeLayerInformationCheckedFiles(root, cfg.ThreeLayerInformationRoots)
	if len(files) == 0 {
		return append(problems, "three-layer information check found no source files")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(max(60, cfg.MaxFeedbackSilenceSeconds))*time.Second)
	defer cancel()
	threeLayerInformation, cleanup, err := startThreeLayerInformationClassifierRuntime(ctx, root, cfg.ThreeLayerInformationCFL)
	if err != nil {
		return append(problems, "three-layer information classifier CFL unavailable: "+err.Error())
	}
	defer cleanup()

	checked := 0
	for _, path := range files {
		if err := ctx.Err(); err != nil {
			problems = append(problems, fmt.Sprintf("three-layer information check timeout after %d second(s): checked %d/%d files; follow timeout bug analysis", max(60, cfg.MaxFeedbackSilenceSeconds), checked, len(files)))
			return problems
		}
		rel, _ := filepath.Rel(root, path)
		body, err := os.ReadFile(path)
		if err != nil {
			problems = append(problems, "three-layer information check cannot read file: "+rel)
			continue
		}
		if len(bytes.TrimSpace(body)) == 0 {
			continue
		}
		fileCtx, fileCancel := context.WithTimeout(ctx, time.Duration(cfg.ThreeLayerPerFileTimeout)*time.Second)
		verdict, err := threeLayerInformation.classifyThreeLayerInformationWithTimeout(fileCtx, body)
		fileCancel()
		if err != nil {
			problems = append(problems, "three-layer information classifier failed for "+rel+": "+err.Error())
			if ctx.Err() != nil {
				problems = append(problems, fmt.Sprintf("three-layer information check timeout after %d second(s): checked %d/%d files; follow timeout bug analysis", max(60, cfg.MaxFeedbackSilenceSeconds), checked, len(files)))
				return problems
			}
			continue
		}
		checked++
		problems = append(problems, checkThreeLayerInformationVerdict(rel, string(body), verdict, cfg.MaxL2RatioPercent, cfg.L2AnnotationRequired, cfg.L2SubjectiveMarkers, cfg.MaxL2SubjectiveLines)...)
	}
	return problems
}

func collectThreeLayerInformationCheckedFiles(root string, checkRoots []string) []string {
	var files []string
	if len(checkRoots) == 0 {
		checkRoots = []string{"."}
	}
	exts := map[string]bool{
		".go":   true,
		".json": true,
		".md":   true,
	}
	seen := map[string]bool{}
	for _, checkRoot := range checkRoots {
		start := filepath.Join(root, checkRoot)
		filepath.WalkDir(start, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if entry.IsDir() {
				switch entry.Name() {
				case ".git", "bin", "cold-start", "state":
					return filepath.SkipDir
				}
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			if rel == filepath.Join("Relation", "cfl", "inbox-checklist.json") {
				return nil
			}
			if strings.HasPrefix(rel, filepath.Join("State", "runtime")+string(os.PathSeparator)) && !strings.EqualFold(filepath.Ext(path), ".md") {
				return nil
			}
			if exts[strings.ToLower(filepath.Ext(path))] && !seen[path] {
				seen[path] = true
				files = append(files, path)
			}
			return nil
		})
	}
	sort.Strings(files)
	return files
}

func startThreeLayerInformationClassifierRuntime(ctx context.Context, root string, cfl valueCFL) (*threeLayerInformationClient, func(), error) {
	addr, err := freeLocalAddr()
	if err != nil {
		return nil, nil, err
	}
	runCtx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(runCtx, "go", "run", cfl.Command)
	cmd.Dir = filepath.Join(root, cfl.Path)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = io.Discard
	cmd.Env = append(os.Environ(),
		"VALUE_LAYER_ADDR="+addr,
		"VALUE_LAYER_AUDIT="+os.DevNull,
		"VALUE_LAYER_FEEDBACK="+os.DevNull,
		"VALUE_LAYER_QUALIFICATION_CANDIDATES="+os.DevNull,
		"VALUE_LAYER_CHRONICLE="+filepath.Join(root, "Relation", "chronicle", "value-layer-chronicle.md"),
		"VALUE_LAYER_PATTERN_CFL_BIN=/usr/bin/false",
	)
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, nil, err
	}
	cleanup := func() {
		cancel()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		go func() { _ = cmd.Wait() }()
	}
	client := &threeLayerInformationClient{
		baseURL: "http://" + addr,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
	if err := waitForThreeLayerInformationClassifier(ctx, client); err != nil {
		cleanup()
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, nil, fmt.Errorf("%w: %s", err, msg)
		}
		return nil, nil, err
	}
	return client, cleanup, nil
}

func freeLocalAddr() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer ln.Close()
	return ln.Addr().String(), nil
}

func waitForThreeLayerInformationClassifier(ctx context.Context, c *threeLayerInformationClient) error {
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
		resp, err := c.client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
	return errors.New("health check timeout")
}

func (c *threeLayerInformationClient) classifyThreeLayerInformationWithTimeout(ctx context.Context, body []byte) (threeLayerInformationVerdict, error) {
	type result struct {
		verdict threeLayerInformationVerdict
		err     error
	}
	ch := make(chan result, 1)
	go func() {
		verdict, err := c.classifyThreeLayerInformation(ctx, body)
		ch <- result{verdict: verdict, err: err}
	}()
	select {
	case got := <-ch:
		return got.verdict, got.err
	case <-ctx.Done():
		return threeLayerInformationVerdict{}, ctx.Err()
	}
}

func (c *threeLayerInformationClient) classifyThreeLayerInformation(ctx context.Context, body []byte) (threeLayerInformationVerdict, error) {
	var verdict threeLayerInformationVerdict
	// The upstream CFL currently exposes /classify. CFLbuilder-L0's boundary names
	// this operation as three-layer information classification.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/classify", bytes.NewReader(body))
	if err != nil {
		return verdict, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return verdict, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return verdict, fmt.Errorf("status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	if err := json.Unmarshal(respBody, &verdict); err != nil {
		return verdict, err
	}
	return verdict, nil
}

func checkThreeLayerInformationVerdict(relPath, body string, verdict threeLayerInformationVerdict, maxL2RatioPercent int, annotationRequired bool, markers []string, maxL2SubjectiveLines int) []string {
	var problems []string
	total := 0
	for _, layer := range []string{"L0", "L1", "L2"} {
		total += verdict.LayerCount[layer]
	}
	if total == 0 && len(verdict.Segments) > 0 {
		for _, segment := range verdict.Segments {
			if segment.Layer == "L0" || segment.Layer == "L1" || segment.Layer == "L2" {
				verdict.LayerCount[segment.Layer]++
				total++
			}
		}
	}
	if total == 0 {
		return append(problems, "three-layer information classifier returned no L0/L1/L2 segments: "+relPath)
	}
	l2 := verdict.LayerCount["L2"]
	ratio := float64(l2) * 100 / float64(total)
	if ratio > float64(maxL2RatioPercent) {
		problems = append(problems, fmt.Sprintf("L2 ratio exceeds %d%%: %s has %.1f%% (%d/%d)", maxL2RatioPercent, relPath, ratio, l2, total))
	}
	// The 200 cap is on L2 subjective volume, not total length: reference /
	// constitution docs may be long (low L2), only subjective sprawl is capped.
	if maxL2SubjectiveLines > 0 && l2 > maxL2SubjectiveLines {
		problems = append(problems, fmt.Sprintf("L2 subjective lines exceed %d: %s has %d", maxL2SubjectiveLines, relPath, l2))
	}
	if annotationRequired && l2 > 0 && !containsAny(body, markers) {
		problems = append(problems, "L2 subjective information is not explicitly marked: "+relPath)
	}
	return problems
}

func containsAny(body string, markers []string) bool {
	for _, marker := range markers {
		if marker != "" && strings.Contains(body, marker) {
			return true
		}
	}
	return false
}

type humanEvidence struct {
	Who     string         `json:"who"`
	When    string         `json:"when"`
	Where   map[string]any `json:"where"`
	WhatRaw string         `json:"what_raw"`
	Why     string         `json:"why"`
	Source  string         `json:"source"`
}

func checkHumanEvidence5W(root string, files []string) []string {
	var problems []string
	for _, file := range files {
		path := filepath.Join(root, file)
		body, err := os.ReadFile(path)
		if err != nil {
			problems = append(problems, "missing human evidence file: "+file)
			continue
		}
		lines := bytes.Split(body, []byte{'\n'})
		records := 0
		for idx, rawLine := range lines {
			line := bytes.TrimSpace(rawLine)
			if len(line) == 0 {
				continue
			}
			records++
			var evidence humanEvidence
			if err := json.Unmarshal(line, &evidence); err != nil {
				problems = append(problems, fmt.Sprintf("human evidence invalid JSON: %s line %d", file, idx+1))
				continue
			}
			problems = append(problems, validateHumanEvidence(file, idx+1, evidence)...)
		}
		if records == 0 {
			problems = append(problems, "human evidence file has no records: "+file)
		}
	}
	return problems
}

func validateHumanEvidence(file string, line int, evidence humanEvidence) []string {
	var problems []string
	prefix := fmt.Sprintf("human evidence missing 5W: %s line %d ", file, line)
	if strings.TrimSpace(evidence.Who) == "" {
		problems = append(problems, prefix+"who")
	}
	if strings.TrimSpace(evidence.When) == "" {
		problems = append(problems, prefix+"when")
	} else if _, err := time.Parse(time.RFC3339, evidence.When); err != nil {
		problems = append(problems, fmt.Sprintf("human evidence timestamp is not RFC3339: %s line %d", file, line))
	}
	if len(evidence.Where) == 0 {
		problems = append(problems, prefix+"where")
	}
	if strings.TrimSpace(evidence.WhatRaw) == "" {
		problems = append(problems, prefix+"what_raw")
	}
	if strings.TrimSpace(evidence.Why) == "" {
		problems = append(problems, prefix+"why")
	}
	if strings.TrimSpace(evidence.Source) == "" {
		problems = append(problems, prefix+"source")
	}
	return problems
}

func writeInboxChecklist(root string, problems []string) error {
	type inboxChecklist struct {
		Kind         string   `json:"kind"`
		RID          string   `json:"rid"`
		Direction    string   `json:"direction"`
		Target       string   `json:"target"`
		GeneratedAt  string   `json:"generated_at"`
		ProblemCount int      `json:"problem_count"`
		Problems     []string `json:"problems"`
	}
	path := filepath.Join(root, "Relation", "cfl", "inbox-checklist.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("write inbox checklist: %w", err)
	}
	body, err := json.MarshalIndent(inboxChecklist{
		Kind:         "cflbuilder-l0_feedback_checklist",
		RID:          "rid:cflbuilder-l0.relation.cfl.inbox",
		Direction:    "bottom_up",
		Target:       "responsible_cfl_or_human_owner",
		GeneratedAt:  time.Now().UTC().Format(time.RFC3339),
		ProblemCount: len(problems),
		Problems:     append([]string(nil), problems...),
	}, "", "  ")
	if err != nil {
		return fmt.Errorf("write inbox checklist: %w", err)
	}
	body = append(body, '\n')
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return fmt.Errorf("write inbox checklist: %w", err)
	}
	return nil
}

func readPatternCoreValue(path string) (string, bool, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return "", false, err
	}
	for _, line := range strings.Split(string(body), "\n") {
		key, value, ok := splitField(line)
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "核心价值", "core_value", "core value":
			return strings.TrimSpace(value), true, nil
		}
	}
	return "", false, nil
}

func splitField(line string) (string, string, bool) {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "-")
	line = strings.TrimSpace(line)
	line = strings.Trim(line, "*")
	line = strings.TrimSpace(line)
	for _, sep := range []string{"：", ":"} {
		if idx := strings.Index(line, sep); idx >= 0 {
			return strings.TrimSpace(line[:idx]), strings.TrimSpace(line[idx+len(sep):]), true
		}
	}
	return "", "", false
}

func countLines(path string) (int, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	if len(body) == 0 {
		return 0, nil
	}
	lines := bytes.Count(body, []byte{'\n'})
	if body[len(body)-1] != '\n' {
		lines++
	}
	return lines, nil
}
