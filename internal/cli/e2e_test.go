package cli_test

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/whiteye8780/specgate/internal/rules"
)

func buildSpecGateBinary(t *testing.T) (binPath string, repoRoot string) {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve caller path")
	}
	repoRoot = filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	binName := "specgate"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath = filepath.Join(t.TempDir(), binName)
	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")

	cmd := exec.Command(goBin, "build", "-o", binPath, "./cmd/specgate")
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s", err, string(out))
	}
	return binPath, repoRoot
}

func TestE2EDogfoodTaskManagerExample(t *testing.T) {
	binPath, repoRoot := buildSpecGateBinary(t)
	exampleDir := filepath.Join(repoRoot, "examples", "task-manager")

	cmd := exec.Command(binPath, "lint", exampleDir, "--stage", "dev", "--strict")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("expected exit 0 on examples/task-manager, got %v\n%s", err, string(out))
	}
	if !strings.Contains(string(out), "0 issues found") {
		t.Fatalf("unexpected output:\n%s", string(out))
	}
}

func TestE2EInvalidFixtures(t *testing.T) {
	binPath, repoRoot := buildSpecGateBinary(t)
	invalidDir := filepath.Join(repoRoot, "testdata", "invalid")

	cmd := exec.Command(binPath, "lint", invalidDir, "--stage", "dev", "--format", "json")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected exit code 1 on testdata/invalid, got exit 0:\n%s", string(out))
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %v\n%s", err, string(out))
	}

	var report struct {
		Summary struct {
			Errors   int `json:"errors"`
			Warnings int `json:"warnings"`
			Total    int `json:"total"`
		} `json:"summary"`
		Diagnostics []rules.Diagnostic `json:"diagnostics"`
	}
	if err := json.Unmarshal(out, &report); err != nil {
		t.Fatalf("failed to parse JSON output: %v\n%s", err, string(out))
	}

	type expectation struct {
		file   string
		line   int
		ruleID string
	}
	expected := []expectation{
		{file: "specs/00_architecture/adr", line: 1, ruleID: "SG012"},
		{file: "specs/00_architecture/overview.md", line: 1, ruleID: "SG001"},
		{file: "specs/00_architecture/overview.md", line: 3, ruleID: "SG003"},
		{file: "specs/00_architecture/overview.md", line: 10, ruleID: "SG002"},
		{file: "specs/00_architecture/overview.md", line: 12, ruleID: "SG010"},
		{file: "specs/features/broken-checkout/mock-approved.yaml", line: 1, ruleID: "SG011"},
		{file: "specs/features/broken-checkout/spec.md", line: 10, ruleID: "SG006"},
		{file: "specs/features/broken-checkout/spec.md", line: 22, ruleID: "SG007"},
		{file: "specs/features/broken-checkout/ui.md", line: 13, ruleID: "SG009"},
		{file: "specs/features/broken-checkout/ui.md", line: 14, ruleID: "SG002"},
		{file: "specs/features/broken-checkout/ui.md", line: 18, ruleID: "SG004"},
	}

	for _, exp := range expected {
		found := false
		for _, d := range report.Diagnostics {
			if d.File == exp.file && d.Line == exp.line && d.RuleID == exp.ruleID {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected diagnostic %+v not found in %+v", exp, report.Diagnostics)
		}
	}
}

func TestE2EExitCode2OnUsageAndConfigError(t *testing.T) {
	binPath, _ := buildSpecGateBinary(t)

	cmd := exec.Command(binPath, "lint", "--stage", "bogus")
	out, err := cmd.CombinedOutput()
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 2 {
		t.Fatalf("expected exit code 2 for invalid stage, got %v\n%s", err, string(out))
	}

	cmd2 := exec.Command(binPath, "lint", "/nonexistent-specgate-path")
	out2, err2 := cmd2.CombinedOutput()
	exitErr2, ok := err2.(*exec.ExitError)
	if !ok || exitErr2.ExitCode() != 2 {
		t.Fatalf("expected exit code 2 for missing target path, got %v\n%s", err2, string(out2))
	}
}
