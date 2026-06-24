package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadPatternCoreValue(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pattern.md")
	err := os.WriteFile(path, []byte("# Pattern\n\n核心价值：验证CFL构建规则是否可执行\n"), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	got, ok, err := readPatternCoreValue(path)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected core value")
	}
	if got != "验证CFL构建规则是否可执行" {
		t.Fatalf("unexpected core value: %q", got)
	}
}

func TestCheckPatternCoreValuesRejectsLongValue(t *testing.T) {
	dir := t.TempDir()
	body := "核心价值：" + strings.Repeat("长", 101) + "\n"
	if err := os.WriteFile(filepath.Join(dir, "pattern.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	problems := checkPatternCoreValues(dir, 100)
	if len(problems) != 1 {
		t.Fatalf("expected one problem, got %d: %v", len(problems), problems)
	}
}

func TestWriteInboxChecklist(t *testing.T) {
	dir := t.TempDir()
	problems := []string{"a failed", "b failed"}
	if err := writeInboxChecklist(dir, problems); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "Relation", "cfl", "inbox-checklist.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Direction    string   `json:"direction"`
		ProblemCount int      `json:"problem_count"`
		Problems     []string `json:"problems"`
	}
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if got.Direction != "bottom_up" || got.ProblemCount != 2 || len(got.Problems) != 2 {
		t.Fatalf("unexpected checklist: %+v", got)
	}
}

func TestReadRulesAcceptsRepositoryConstitution(t *testing.T) {
	cfg, err := readRules(filepath.Join("rules", "constitution.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.RequiredSourceConstraints) < 4 {
		t.Fatalf("expected June authority source constraints, got %d", len(cfg.RequiredSourceConstraints))
	}
	if len(cfg.RequiredRelationClasses) != 3 {
		t.Fatalf("expected three Relation classes, got %d", len(cfg.RequiredRelationClasses))
	}
	if len(cfg.RequiredBackendInfraCFLs) != 3 {
		t.Fatalf("expected three backend infra CFLs, got %d", len(cfg.RequiredBackendInfraCFLs))
	}
	if cfg.RequiredUXAIToDBLoop.Name == "" || len(cfg.RequiredUXAIToDBLoop.RequiredTokens) == 0 {
		t.Fatalf("expected UX-AI-DB loop rule, got %+v", cfg.RequiredUXAIToDBLoop)
	}
}

func TestValidateRelationDependencyFlowRequiresExecutorAndSteps(t *testing.T) {
	problems := validateRelationDependencyFlow(relationDependencyFlow{})
	if len(problems) == 0 {
		t.Fatal("expected invalid empty flow")
	}
}

func TestValidateRelationDependencyFlowAcceptsRelationDefinedDependency(t *testing.T) {
	flow := relationDependencyFlow{
		Executor:          "cflbuilder-l0-internal-relation-executor",
		MaxRuntimeSeconds: 60,
		Steps: []relationExecutorStep{{
			ID:               "pattern-bootstrap",
			RID:              "rid:cflbuilder-l0.relation.dependency.pattern-bootstrap",
			CFLID:            "p-cfl",
			Phase:            "Pattern",
			Relation:         "same_level_dependency",
			CWD:              "cold-start/prvs/p-cfl",
			Command:          []string{"go", "run", "."},
			TimeoutSeconds:   5,
			RequiredVerdicts: []string{"pass"},
			StdinJSON:        map[string]any{"api": "measure_info_density", "input": "Pattern evidence"},
		}},
	}
	if problems := validateRelationDependencyFlow(flow); len(problems) != 0 {
		t.Fatalf("expected valid flow, got %v", problems)
	}
}

func TestCheckRequiredSourceConstraintDeclarations(t *testing.T) {
	required := []string{"/authority/prvse.md", "/authority/relation.md"}
	declared := []string{"/authority/prvse.md"}
	problems := checkRequiredSourceConstraintDeclarations(declared, required)
	if len(problems) != 1 || !strings.Contains(problems[0], "/authority/relation.md") {
		t.Fatalf("expected missing relation authority, got %v", problems)
	}
}

func TestCheckRequiredRelationClasses(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "Relation"), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "# Relation\n\n- cfl_dependency\n- data_lineage\n- rooted_in_human_original\n"
	if err := os.WriteFile(filepath.Join(dir, "Relation", "pattern.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	classes := []relationClassRule{
		{Class: "cfl_repository_relation", RequiredTokens: []string{"cfl_dependency"}},
		{Class: "spacetime_relation", RequiredTokens: []string{"data_lineage"}},
		{Class: "l2_processing_relation", RequiredTokens: []string{"rooted_in_human_original"}},
	}
	if problems := checkRequiredRelationClasses(dir, classes); len(problems) != 0 {
		t.Fatalf("expected no relation class problems, got %v", problems)
	}
}

func TestCheckRequiredRelationClassesRejectsMissingToken(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "Relation"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Relation", "pattern.md"), []byte("# Relation\n\n- cfl_dependency\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	classes := []relationClassRule{{Class: "spacetime_relation", RequiredTokens: []string{"data_lineage"}}}
	problems := checkRequiredRelationClasses(dir, classes)
	if len(problems) != 1 || !strings.Contains(problems[0], "data_lineage") {
		t.Fatalf("expected missing data_lineage problem, got %v", problems)
	}
}

func TestCheckRequiredBackendInfraCFLs(t *testing.T) {
	dir := t.TempDir()
	infraPath := filepath.Join(dir, "postgres-state-cfl")
	for _, subdir := range []string{"Pattern", "Relation"} {
		if err := os.MkdirAll(filepath.Join(infraPath, subdir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"Pattern/pattern.md":  "# Pattern\nPostgreSQL\n",
		"Relation/pattern.md": "# Relation\n",
		"postgres.go":         "func RuntimeContracts() { _ = \"egonetics_cfl\" }\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(infraPath, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rules := []backendInfraRule{{
		Role:           "persistent_storage",
		CFLID:          "postgres-state-cfl",
		Path:           infraPath,
		RequiredFiles:  []string{"Pattern/pattern.md", "Relation/pattern.md", "postgres.go"},
		RequiredTokens: []string{"PostgreSQL", "RuntimeContracts", "egonetics_cfl"},
	}, {
		Role:           "communication",
		CFLID:          "nats-jetstream-cfl",
		Path:           infraPath,
		RequiredFiles:  []string{"Pattern/pattern.md"},
		RequiredTokens: []string{"PostgreSQL"},
	}, {
		Role:           "permission_control",
		CFLID:          "openfga-relation-auth-cfl",
		Path:           infraPath,
		RequiredFiles:  []string{"Pattern/pattern.md"},
		RequiredTokens: []string{"PostgreSQL"},
	}}
	if problems := checkRequiredBackendInfraCFLs(rules); len(problems) != 0 {
		t.Fatalf("expected no backend infra problems, got %v", problems)
	}
}

func TestCheckRequiredBackendInfraCFLsRejectsMissingRole(t *testing.T) {
	problems := checkRequiredBackendInfraCFLs([]backendInfraRule{})
	if len(problems) != 3 {
		t.Fatalf("expected three missing role problems, got %d: %v", len(problems), problems)
	}
}

func TestCheckRequiredLoopTokens(t *testing.T) {
	dir := t.TempDir()
	body := "UX 人话 -> Runtime Agent -> l0-model-api-cfl -> 受控 SQL -> PostgreSQL -> Pattern-grounded Relation"
	if err := os.WriteFile(filepath.Join(dir, "loop.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	loop := loopRule{
		Name:           "ux_ai_db",
		SourceFiles:    []string{"loop.md"},
		RequiredTokens: []string{"UX 人话", "l0-model-api-cfl", "受控 SQL", "PostgreSQL", "Pattern-grounded Relation"},
	}
	if problems := checkRequiredLoopTokens(dir, loop); len(problems) != 0 {
		t.Fatalf("expected no loop problems, got %v", problems)
	}
}

func TestCheckRequiredLoopTokensRejectsMissingToken(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "loop.md"), []byte("UX 人话 only"), 0o644); err != nil {
		t.Fatal(err)
	}
	loop := loopRule{Name: "ux_ai_db", SourceFiles: []string{"loop.md"}, RequiredTokens: []string{"PostgreSQL"}}
	problems := checkRequiredLoopTokens(dir, loop)
	if len(problems) != 1 || !strings.Contains(problems[0], "PostgreSQL") {
		t.Fatalf("expected missing PostgreSQL problem, got %v", problems)
	}
}

func TestCheckThreeLayerInformationVerdictRejectsL2RatioAndMissingMarker(t *testing.T) {
	verdict := threeLayerInformationVerdict{LayerCount: map[string]int{"L0": 1, "L1": 1, "L2": 2}}
	problems := checkThreeLayerInformationVerdict("x.md", "subjective text", verdict, 30, true, []string{"L2主观信息"}, 200)
	if len(problems) != 2 {
		t.Fatalf("expected ratio and marker problems, got %d: %v", len(problems), problems)
	}
}

func TestCheckThreeLayerInformationVerdictAcceptsMarkedLowL2(t *testing.T) {
	verdict := threeLayerInformationVerdict{LayerCount: map[string]int{"L0": 7, "L1": 2, "L2": 1}}
	problems := checkThreeLayerInformationVerdict("x.md", "L2主观信息: subjective text", verdict, 30, true, []string{"L2主观信息"}, 200)
	if len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}

func TestCheckHumanEvidence5W(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "Relation", "human"), 0o755); err != nil {
		t.Fatal(err)
	}
	record := `{"who":"user","when":"2026-05-26T03:11:53+08:00","where":{"workspace":"test"},"what_raw":"原话","why":"test","source":"thread"}`
	if err := os.WriteFile(filepath.Join(dir, "Relation", "human", "human-input-evidence.jsonl"), []byte(record+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	problems := checkHumanEvidence5W(dir, []string{"Relation/human/human-input-evidence.jsonl"})
	if len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}
