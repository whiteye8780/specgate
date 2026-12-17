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

func TestSlugTraversalRejected(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := runCLI(t, dir, "init"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"new", "../../../escape"},
		{"approve-mock", "../escape"},
		{"bundle", "../escape"},
	} {
		if _, _, err := runCLI(t, dir, args...); err == nil {
			t.Errorf("expected error for %v, got nil", args)
		}
	}
}

func TestSyncRulesResolvesProjectRootFromSubdir(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := runCLI(t, dir, "init"); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "specs", "00_architecture")
	if _, _, err := runCLI(t, sub, "sync-rules", "--target", "claude"); err != nil {
		t.Fatalf("sync-rules from subdir failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "CLAUDE.md")); err != nil {
		t.Fatalf("expected CLAUDE.md at project root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sub, "CLAUDE.md")); !os.IsNotExist(err) {
		t.Fatalf("CLAUDE.md must not be created inside subdir")
	}
}

func TestConfigUnknownFieldRejected(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := runCLI(t, dir, "init"); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(dir, "specgate.yaml")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, append(data, []byte("\nunknown_typo: 1\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := runCLI(t, dir, "lint"); err == nil {
		t.Fatalf("expected error for unknown key in specgate.yaml")
	}
}

func TestSyncSkillsAndSyncRulesWithSkills(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := runCLI(t, dir, "init"); err != nil {
		t.Fatal(err)
	}

	// 1. sync-skills from a subdirectory resolves project root.
	sub := filepath.Join(dir, "specs", "00_architecture")
	out, _, err := runCLI(t, sub, "sync-skills", "--target", "claude")
	if err != nil {
		t.Fatalf("sync-skills failed: %v", err)
	}
	if !strings.Contains(out, "synced: .claude/skills/specgate-workflow/SKILL.md") {
		t.Fatalf("unexpected sync-skills output:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude", "skills", "specgate-workflow", "SKILL.md")); err != nil {
		t.Fatalf("expected SKILL.md at project root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sub, ".claude", "skills", "specgate-workflow", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("SKILL.md must not be created inside subdir")
	}

	// 2. sync-rules without --with-skills must not create other skill dirs.
	if _, _, err := runCLI(t, dir, "sync-rules", "--target", "agents"); err != nil {
		t.Fatalf("sync-rules without --with-skills failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents", "skills", "specgate-workflow", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("sync-rules without --with-skills should not create skill files")
	}

	// 3. sync-rules --with-skills --target all creates both rules and skills.
	out, _, err = runCLI(t, dir, "sync-rules", "--target", "all", "--with-skills")
	if err != nil {
		t.Fatalf("sync-rules --with-skills failed: %v", err)
	}
	for _, rel := range []string{
		"GEMINI.md",
		"AGENTS.md",
		"CLAUDE.md",
		".cursor/rules/specgate.mdc",
		".gemini/skills/specgate-workflow/SKILL.md",
		".agents/skills/specgate-workflow/SKILL.md",
		".claude/skills/specgate-workflow/SKILL.md",
		".cursor/skills/specgate-workflow/SKILL.md",
	} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("expected %s to exist after sync-rules --with-skills: %v", rel, err)
		}
		if !strings.Contains(out, "synced: "+rel) {
			t.Fatalf("expected stdout to report synced: %s, got:\n%s", rel, out)
		}
	}
}

func TestLoggingFlagsAndStdoutIsolation(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := runCLI(t, dir, "init"); err != nil {
		t.Fatal(err)
	}

	// --verbose + --format json: stdout must remain valid JSON while logs go to stderr.
	stdout, stderr, err := runCLI(t, dir, "lint", "--format", "json", "--verbose")
	if err != nil {
		t.Fatalf("lint failed: %v\nstderr:\n%s", err, stderr)
	}
	var lintPayload map[string]any
	if err := json.Unmarshal([]byte(stdout), &lintPayload); err != nil {
		t.Fatalf("stdout polluted by logs: %v\nstdout:\n%s", err, stdout)
	}
	if !strings.Contains(stderr, "loaded lint scope") {
		t.Fatalf("expected debug log on stderr, got:\n%s", stderr)
	}

	// --log-format=json + SPECGATE_LOG_LEVEL=debug: stderr lines must be valid JSON.
	t.Setenv("SPECGATE_LOG_LEVEL", "debug")
	stdout, stderr, err = runCLI(t, dir, "lint", "--format", "json", "--log-format", "json")
	if err != nil {
		t.Fatalf("lint with env log level failed: %v", err)
	}
	if err := json.Unmarshal([]byte(stdout), &lintPayload); err != nil {
		t.Fatalf("stdout polluted by json logs: %v\nstdout:\n%s", err, stdout)
	}
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	if len(lines) == 0 || lines[0] == "" {
		t.Fatalf("expected json log lines on stderr")
	}
	for _, line := range lines {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("invalid json log line %q: %v", line, err)
		}
	}
}

func TestLoggingValidationAndQuietMode(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := runCLI(t, dir, "init"); err != nil {
		t.Fatal(err)
	}

	// --verbose and --quiet together must fail with ErrKindValidation.
	_, _, err := runCLI(t, dir, "lint", "--verbose", "--quiet")
	if !errors.Is(err, cli.ErrKindValidation) {
		t.Fatalf("expected ErrKindValidation for --verbose --quiet, got: %v", err)
	}

	// Invalid --log-level must fail with ErrKindValidation.
	_, _, err = runCLI(t, dir, "lint", "--log-level", "trace")
	if !errors.Is(err, cli.ErrKindValidation) {
		t.Fatalf("expected ErrKindValidation for invalid --log-level, got: %v", err)
	}

	// --quiet suppresses auxiliary stdout/stderr output on commands like new.
	stdout, stderr, err := runCLI(t, dir, "new", "quiet-feature", "--quiet")
	if err != nil {
		t.Fatalf("new --quiet failed: %v", err)
	}
	if stdout != "" || stderr != "" {
		t.Fatalf("expected empty stdout/stderr in quiet mode, got stdout=%q stderr=%q", stdout, stderr)
	}

	// Broken specgate.yaml classifies as ErrKindConfig.
	if err := os.WriteFile(filepath.Join(dir, "specgate.yaml"), []byte("version: 999\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err = runCLI(t, dir, "lint")
	if !errors.Is(err, cli.ErrKindConfig) {
		t.Fatalf("expected ErrKindConfig for invalid config, got: %v", err)
	}
}
