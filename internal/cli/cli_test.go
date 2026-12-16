package cli_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/whiteye8780/specgate/internal/cli"
)

func runCLI(t *testing.T, workdir string, args ...string) (string, string, error) {
	t.Helper()
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(workdir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origDir) }()

	cmd := cli.NewRootCmd()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestEndToEndLifecycle(t *testing.T) {
	dir := t.TempDir()

	// 1. init
	out, _, err := runCLI(t, dir, "init", "--profile", "standard", "--ui", "shadcn")
	if err != nil {
		t.Fatalf("init failed: %v", err)
	}
	if !strings.Contains(out, "specgate.yaml") {
		t.Fatalf("expected specgate.yaml in init output, got:\n%s", out)
	}

	// Re-running init without --force must skip existing files.
	out2, _, err := runCLI(t, dir, "init")
	if err != nil {
		t.Fatalf("second init failed: %v", err)
	}
	if !strings.Contains(out2, "skipped") {
		t.Fatalf("expected skipped files without --force, got:\n%s", out2)
	}

	// 2. new feature (standard)
	_, _, err = runCLI(t, dir, "new", "user-profile")
	if err != nil {
		t.Fatalf("new user-profile failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "specs/features/user-profile/ui.md")); err != nil {
		t.Fatalf("expected ui.md in standard profile: %v", err)
	}

	// 3. new feature (lite + --no-state-table)
	_, _, err = runCLI(t, dir, "new", "quick-note", "--profile", "lite", "--no-state-table")
	if err != nil {
		t.Fatalf("new quick-note failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "specs/features/quick-note/ui.md")); !os.IsNotExist(err) {
		t.Fatalf("expected no ui.md in lite profile")
	}

	// 4. lint --stage mock should pass on freshly generated templates!
	out, _, err = runCLI(t, dir, "lint", "--stage", "mock")
	if err != nil {
		t.Fatalf("lint --stage mock failed on generated templates: %v\n%s", err, out)
	}

	// 5. lint --stage dev should fail (ExitError Code 1) before approve-mock.
	_, _, err = runCLI(t, dir, "lint", "--stage", "dev")
	var exitErr *cli.ExitError
	if !errors.As(err, &exitErr) || exitErr.Code != 1 {
		t.Fatalf("expected ExitError(1) before approve-mock, got: %v", err)
	}

	// 6. approve-mock both features
	for _, slug := range []string{"user-profile", "quick-note"} {
		out, _, err = runCLI(t, dir, "approve-mock", slug, "--note", "Looks great")
		if err != nil {
			t.Fatalf("approve-mock %s failed: %v", slug, err)
		}
		if !strings.Contains(out, "ui_sha256:") {
			t.Fatalf("expected ui_sha256 in output, got:\n%s", out)
		}
	}

	// 7. lint --stage dev now passes!
	out, _, err = runCLI(t, dir, "lint", "--stage", "dev")
	if err != nil {
		t.Fatalf("lint --stage dev failed after approve-mock: %v\n%s", err, out)
	}

	// 8. lint --format json & sarif
	jsonOut, _, err := runCLI(t, dir, "lint", "--stage", "dev", "--format", "json")
	if err != nil {
		t.Fatalf("lint --format json failed: %v", err)
	}
	var parsedJSON map[string]any
	if err := json.Unmarshal([]byte(jsonOut), &parsedJSON); err != nil {
		t.Fatalf("invalid json output: %v\n%s", err, jsonOut)
	}

	sarifOut, _, err := runCLI(t, dir, "lint", "--stage", "dev", "--format", "sarif")
	if err != nil {
		t.Fatalf("lint --format sarif failed: %v", err)
	}
	var parsedSARIF struct {
		Version string `json:"version"`
		Runs    []any  `json:"runs"`
	}
	if err := json.Unmarshal([]byte(sarifOut), &parsedSARIF); err != nil {
		t.Fatalf("invalid sarif output: %v\n%s", err, sarifOut)
	}
	if parsedSARIF.Version != "2.1.0" || len(parsedSARIF.Runs) != 1 {
		t.Fatalf("unexpected SARIF structure: %+v", parsedSARIF)
	}

	// 9. bundle --tokens --out
	bundleFile := filepath.Join(dir, "bundle.md")
	_, stderr, err := runCLI(t, dir, "bundle", "user-profile", "--out", bundleFile, "--tokens")
	if err != nil {
		t.Fatalf("bundle failed: %v", err)
	}
	if !strings.Contains(stderr, "tokens") {
		t.Fatalf("expected token stats on stderr, got: %q", stderr)
	}
	bData, err := os.ReadFile(bundleFile)
	if err != nil {
		t.Fatalf("read bundle file: %v", err)
	}
	if !strings.Contains(string(bData), "overview.md") || !strings.Contains(string(bData), "user-profile/ui.md") {
		t.Fatalf("bundle missing expected files:\n%s", string(bData))
	}

	// 10. sync-rules --target all (and idempotency with existing content)
	existingGemini := "# My Custom Rules\nKeep code clean.\n"
	if err := os.WriteFile(filepath.Join(dir, "GEMINI.md"), []byte(existingGemini), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err = runCLI(t, dir, "sync-rules", "--target", "all")
	if err != nil {
		t.Fatalf("sync-rules failed: %v", err)
	}
	// Run twice to verify idempotency.
	_, _, err = runCLI(t, dir, "sync-rules", "--target", "all")
	if err != nil {
		t.Fatalf("second sync-rules failed: %v", err)
	}
	gBytes, err := os.ReadFile(filepath.Join(dir, "GEMINI.md"))
	if err != nil {
		t.Fatal(err)
	}
	gStr := string(gBytes)
	if !strings.Contains(gStr, "My Custom Rules") {
		t.Fatalf("sync-rules overwrote existing GEMINI.md content")
	}
	if strings.Count(gStr, "<!-- specgate:start -->") != 1 {
		t.Fatalf("sync-rules was not idempotent, found %d start markers", strings.Count(gStr, "<!-- specgate:start -->"))
	}
	if !strings.Contains(gStr, "Option-First Clarification with Trade-Offs") || !strings.Contains(gStr, "Pros, Cons") {
		t.Fatalf("expected Option-First Clarification with Trade-Offs rule in synced GEMINI.md, got:\n%s", gStr)
	}
	if !strings.Contains(gStr, "Human-Readable Mock Review & Approval") {
		t.Fatalf("expected Human-Readable Mock Review & Approval rule in synced GEMINI.md, got:\n%s", gStr)
	}
	if !strings.Contains(gStr, "Deterministic Code Verification") {
		t.Fatalf("expected Deterministic Code Verification rule in synced GEMINI.md, got:\n%s", gStr)
	}
	if !strings.Contains(gStr, "Scope Isolation") || !strings.Contains(gStr, "TASKS.md") {
		t.Fatalf("expected Scope Isolation and TASKS.md rule in synced GEMINI.md, got:\n%s", gStr)
	}
	if !strings.Contains(gStr, "Visual Craft & Anti-AI-Slop") {
		t.Fatalf("expected Visual Craft & Anti-AI-Slop rule in synced GEMINI.md, got:\n%s", gStr)
	}
	for _, f := range []string{"AGENTS.md", "CLAUDE.md", ".cursor/rules/specgate.mdc"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatalf("expected %s to be created: %v", f, err)
		}
	}
}

func TestLintStrictFailsOnWarning(t *testing.T) {
	dir := t.TempDir()
	_, _, err := runCLI(t, dir, "init")
	if err != nil {
		t.Fatal(err)
	}
	// Remove ADR to trigger SG012 (default severity: warn).
	_ = os.Remove(filepath.Join(dir, "specs/00_architecture/adr/0001-tech-stack.md"))

	// Without --strict: warning exits 0.
	_, _, err = runCLI(t, dir, "lint")
	if err != nil {
		t.Fatalf("expected exit 0 for warning without --strict, got: %v", err)
	}

	// With --strict: warning exits 1.
	_, _, err = runCLI(t, dir, "lint", "--strict")
	var exitErr *cli.ExitError
	if !errors.As(err, &exitErr) || exitErr.Code != 1 {
		t.Fatalf("expected ExitError(1) with --strict on warning, got: %v", err)
	}
}
