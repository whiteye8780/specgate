package bundle_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/whiteye8780/specgate/internal/bundle"
)

func TestBuildBundle(t *testing.T) {
	specsDir := t.TempDir()
	archDir := filepath.Join(specsDir, "00_architecture")
	adrDir := filepath.Join(archDir, "adr")
	featDir := filepath.Join(specsDir, "features", "demo")
	for _, d := range []string{adrDir, featDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(archDir, "overview.md"), []byte("# Overview\n"), 0o644)
	_ = os.WriteFile(filepath.Join(adrDir, "0001-stack.md"), []byte("# ADR 0001: Go\n"), 0o644)
	_ = os.WriteFile(filepath.Join(featDir, "spec.md"), []byte("# Feature Spec\n"), 0o644)
	_ = os.WriteFile(filepath.Join(featDir, "schema.yaml"), []byte("type: object\n"), 0o644)

	res, err := bundle.Build(specsDir, "demo")
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	if res.Chars == 0 || res.ApproxTokens == 0 {
		t.Fatalf("expected non-zero char and token counts")
	}
	if !strings.Contains(res.Content, "ADR 0001: Go") || !strings.Contains(res.Content, "```yaml") {
		t.Fatalf("unexpected bundle content:\n%s", res.Content)
	}
}

func TestBuildRejectsInvalidSlugAndMissingFeature(t *testing.T) {
	specsDir := t.TempDir()
	if _, err := bundle.Build(specsDir, "../escape"); err == nil {
		t.Fatalf("expected error for traversal slug")
	}
	if _, err := bundle.Build(specsDir, "nonexistent"); err == nil {
		t.Fatalf("expected error for missing feature directory")
	}
}
