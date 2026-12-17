package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestExecuteCmdPanicRecovery(t *testing.T) {
	newPanicCmd := func(args ...string) (*cobra.Command, *bytes.Buffer) {
		root := NewRootCmd()
		var stderr bytes.Buffer
		root.SetErr(&stderr)
		root.AddCommand(&cobra.Command{
			Use: "boom",
			RunE: func(cmd *cobra.Command, _ []string) error {
				panic("simulated crash")
			},
		})
		root.SetArgs(args)
		return root, &stderr
	}

	// Normal mode: exits 2 with concise error message, no stack trace.
	cmd, stderr := newPanicCmd("boom")
	code := executeCmd(cmd)
	if code != 2 {
		t.Fatalf("expected exit code 2 on panic, got %d", code)
	}
	out := stderr.String()
	if !strings.Contains(out, "internal panic: simulated crash") {
		t.Fatalf("expected panic message on stderr, got %q", out)
	}
	if strings.Contains(out, "goroutine ") {
		t.Fatalf("did not expect stack trace without --verbose, got %q", out)
	}

	// Verbose mode: exits 2 and includes stack trace.
	cmdV, stderrV := newPanicCmd("boom", "--verbose")
	codeV := executeCmd(cmdV)
	if codeV != 2 {
		t.Fatalf("expected exit code 2 on panic with --verbose, got %d", codeV)
	}
	if !strings.Contains(stderrV.String(), "goroutine ") {
		t.Fatalf("expected stack trace with --verbose, got %q", stderrV.String())
	}
}
