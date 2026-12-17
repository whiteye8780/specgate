package specdef_test

import (
	"testing"

	"github.com/whiteye8780/specgate/internal/specdef"
)

func TestValidateSlug(t *testing.T) {
	valid := []string{"a", "task-board", "feat1", "v2-checkout-flow"}
	for _, s := range valid {
		if err := specdef.ValidateSlug(s); err != nil {
			t.Errorf("ValidateSlug(%q) unexpected error: %v", s, err)
		}
	}

	invalid := []string{
		"",
		"../escape",
		"../../etc/passwd",
		"foo/bar",
		"foo\\bar",
		"-leading-dash",
		"UpperCase",
		"has_underscore",
		"has space",
	}
	for _, s := range invalid {
		if err := specdef.ValidateSlug(s); err == nil {
			t.Errorf("ValidateSlug(%q) expected error, got nil", s)
		}
	}
}

func TestRuleMetaAndHelpers(t *testing.T) {
	meta, ok := specdef.RuleMetaByID(specdef.RuleSG001)
	if !ok || meta.ID != "SG001" {
		t.Fatalf("RuleMetaByID(SG001) failed: %+v, ok=%v", meta, ok)
	}
	if _, ok := specdef.RuleMetaByID("SG999"); ok {
		t.Fatalf("RuleMetaByID(SG999) expected false")
	}
	if !meta.AppliesToStage(specdef.StageSpec) || !meta.AppliesToStage(specdef.StageDev) {
		t.Fatalf("SG001 should apply to spec and dev stages")
	}
	sg011, _ := specdef.RuleMetaByID(specdef.RuleSG011)
	if sg011.AppliesToStage(specdef.StageMock) || !sg011.AppliesToStage(specdef.StageDev) {
		t.Fatalf("SG011 should apply only to dev stage")
	}
	if !specdef.MatchAlias("  非ゴール ", specdef.HeadingAliasesNonGoals) {
		t.Errorf("MatchAlias failed for Japanese alias")
	}
	if specdef.RuleHelpURI("SG001") != "https://github.com/whiteye8780/specgate/blob/main/docs/rules/SG001.md" {
		t.Errorf("unexpected RuleHelpURI: %s", specdef.RuleHelpURI("SG001"))
	}
}
