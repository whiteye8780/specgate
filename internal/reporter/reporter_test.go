package reporter_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/whiteye8780/specgate/internal/reporter"
	"github.com/whiteye8780/specgate/internal/rules"
)

func TestFormatOutputs(t *testing.T) {
	diags := []rules.Diagnostic{
		{
			File:     "specs/00_architecture/overview.md",
			Line:     1,
			Severity: "error",
			RuleID:   "SG001",
			Message:  "missing Non-Goals",
			Hint:     "Add Non-Goals",
		},
	}

	var textBuf bytes.Buffer
	if err := reporter.Format(&textBuf, "text", diags); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(textBuf.String(), "SG001") || !strings.Contains(textBuf.String(), "1 error(s)") {
		t.Fatalf("unexpected text output:\n%s", textBuf.String())
	}

	var jsonBuf bytes.Buffer
	if err := reporter.Format(&jsonBuf, "json", nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(jsonBuf.String(), `"total": 0`) {
		t.Fatalf("unexpected json output:\n%s", jsonBuf.String())
	}

	var sarifBuf bytes.Buffer
	if err := reporter.FormatWithVersion(&sarifBuf, "sarif", "v0.2.0", diags); err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(sarifBuf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid SARIF JSON: %v", err)
	}
	s := sarifBuf.String()
	for _, want := range []string{`"version": "v0.2.0"`, `"informationUri"`, `"helpUri"`, `"uriBaseId": "%SRCROOT%"`} {
		if !strings.Contains(s, want) {
			t.Errorf("SARIF missing %s:\n%s", want, s)
		}
	}

	if err := reporter.Format(&bytes.Buffer{}, "xml", diags); err == nil {
		t.Fatalf("expected error for unsupported format")
	}
}
