package template_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/whiteye8780/specgate/internal/template"
)

func TestCreateFeatureRejectsTraversalSlug(t *testing.T) {
	specsDir := t.TempDir()
	_, err := template.CreateFeature(template.NewFeatureOptions{
		SpecsDir: specsDir,
		Slug:     "../../escape",
	})
	if err == nil {
		t.Fatalf("expected error for path traversal slug")
	}
}

func TestInitAndSyncRulesIdempotent(t *testing.T) {
	root := t.TempDir()
	res, err := template.InitProject(template.InitOptions{
		RootDir: root,
		Profile: "standard",
		UI:      "tailwind",
	})
	if err != nil {
		t.Fatalf("InitProject failed: %v", err)
	}
	if len(res.Created) == 0 {
		t.Fatalf("expected created files")
	}

	updated, err := template.SyncRules(root, "cursor")
	if err != nil {
		t.Fatalf("SyncRules failed: %v", err)
	}
	if len(updated) != 1 || updated[0] != ".cursor/rules/specgate.mdc" {
		t.Fatalf("unexpected updated targets: %v", updated)
	}
	mdc, err := os.ReadFile(filepath.Join(root, ".cursor/rules/specgate.mdc"))
	if err != nil || !strings.Contains(string(mdc), "alwaysApply: true") {
		t.Fatalf("expected cursor frontmatter in specgate.mdc: %v", err)
	}

	if _, err := template.SyncRules(root, "invalid-target"); err == nil {
		t.Fatalf("expected error for invalid sync-rules target")
	}
}

func TestSyncSkillsIdempotentAndTargets(t *testing.T) {
	root := t.TempDir()

	updated, err := template.SyncSkills(root, "all")
	if err != nil {
		t.Fatalf("SyncSkills(all) failed: %v", err)
	}
	expected := []string{
		".gemini/skills/specgate-workflow/SKILL.md",
		".agents/skills/specgate-workflow/SKILL.md",
		".claude/skills/specgate-workflow/SKILL.md",
		".cursor/skills/specgate-workflow/SKILL.md",
	}
	if len(updated) != len(expected) {
		t.Fatalf("expected %d synced skills, got %d: %v", len(expected), len(updated), updated)
	}
	for i, rel := range expected {
		if updated[i] != rel {
			t.Fatalf("updated[%d] = %q, want %q", i, updated[i], rel)
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		content := string(data)
		if !strings.Contains(content, "name: specgate-workflow") || !strings.Contains(content, "specgate lint --stage dev") {
			t.Fatalf("unexpected SKILL.md content in %s", rel)
		}
	}

	// Second run is idempotent.
	if _, err := template.SyncSkills(root, "agents"); err != nil {
		t.Fatalf("second SyncSkills(agents) failed: %v", err)
	}

	if _, err := template.SyncSkills(root, "invalid-target"); err == nil {
		t.Fatalf("expected error for invalid sync-skills target")
	}
}
