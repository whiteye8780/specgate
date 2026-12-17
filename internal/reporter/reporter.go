package reporter

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/whiteye8780/specgate/internal/rules"
	"github.com/whiteye8780/specgate/internal/specdef"
)

// Format writes diagnostics in the requested format (text, json, sarif).
func Format(w io.Writer, format string, diags []rules.Diagnostic) error {
	return FormatWithVersion(w, format, "", diags)
}

// FormatWithVersion writes diagnostics in the requested format with tool version metadata.
func FormatWithVersion(w io.Writer, format, version string, diags []rules.Diagnostic) error {
	switch strings.ToLower(format) {
	case "", "text":
		return writeText(w, diags)
	case "json":
		return writeJSON(w, diags)
	case "sarif":
		return writeSARIF(w, version, diags)
	default:
		return fmt.Errorf("unsupported output format %q (allowed: text, json, sarif)", format)
	}
}

func writeText(w io.Writer, diags []rules.Diagnostic) error {
	if len(diags) == 0 {
		_, err := fmt.Fprintln(w, "SpecGate: 0 issues found.")
		return err
	}
	errCount, warnCount := 0, 0
	for _, d := range diags {
		if d.Severity == specdef.SeverityError {
			errCount++
		} else if d.Severity == specdef.SeverityWarn {
			warnCount++
		}
		if _, err := fmt.Fprintf(w, "%s:%d [%s] %s: %s\n", d.File, d.Line, strings.ToUpper(d.Severity), d.RuleID, d.Message); err != nil {
			return err
		}
		if d.Hint != "" {
			if _, err := fmt.Fprintf(w, "  hint: %s\n", d.Hint); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w, "\nSummary: %d error(s), %d warning(s)\n", errCount, warnCount)
	return err
}

func writeJSON(w io.Writer, diags []rules.Diagnostic) error {
	if diags == nil {
		diags = []rules.Diagnostic{}
	}
	errCount, warnCount := 0, 0
	for _, d := range diags {
		if d.Severity == specdef.SeverityError {
			errCount++
		} else if d.Severity == specdef.SeverityWarn {
			warnCount++
		}
	}
	payload := struct {
		Summary struct {
			Errors   int `json:"errors"`
			Warnings int `json:"warnings"`
			Total    int `json:"total"`
		} `json:"summary"`
		Diagnostics []rules.Diagnostic `json:"diagnostics"`
	}{
		Diagnostics: diags,
	}
	payload.Summary.Errors = errCount
	payload.Summary.Warnings = warnCount
	payload.Summary.Total = len(diags)

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}

// SARIF v2.1.0 minimal compliant structures.
type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version,omitempty"`
	InformationURI string      `json:"informationUri"`
	Rules          []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID               string       `json:"id"`
	ShortDescription sarifMessage `json:"shortDescription"`
	HelpURI          string       `json:"helpUri,omitempty"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifMessage    `json:"message"`
	Locations []sarifLocation `json:"locations"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysicalLocation `json:"physicalLocation"`
}

type sarifPhysicalLocation struct {
	ArtifactLocation sarifArtifactLocation `json:"artifactLocation"`
	Region           sarifRegion           `json:"region"`
}

type sarifArtifactLocation struct {
	URI       string `json:"uri"`
	URIBaseID string `json:"uriBaseId,omitempty"`
}

type sarifRegion struct {
	StartLine int `json:"startLine"`
}

func writeSARIF(w io.Writer, version string, diags []rules.Diagnostic) error {
	sarifRules := make([]sarifRule, 0, len(specdef.AllRules))
	for _, r := range specdef.AllRules {
		sarifRules = append(sarifRules, sarifRule{
			ID:               r.ID,
			ShortDescription: sarifMessage{Text: r.Summary},
			HelpURI:          specdef.RuleHelpURI(r.ID),
		})
	}

	results := make([]sarifResult, 0, len(diags))
	for _, d := range diags {
		level := "warning"
		if d.Severity == specdef.SeverityError {
			level = "error"
		}
		msg := d.Message
		if d.Hint != "" {
			msg = fmt.Sprintf("%s (Hint: %s)", d.Message, d.Hint)
		}
		line := d.Line
		if line < 1 {
			line = 1
		}
		results = append(results, sarifResult{
			RuleID:  d.RuleID,
			Level:   level,
			Message: sarifMessage{Text: msg},
			Locations: []sarifLocation{
				{
					PhysicalLocation: sarifPhysicalLocation{
						ArtifactLocation: sarifArtifactLocation{
							URI:       d.File,
							URIBaseID: "%SRCROOT%",
						},
						Region: sarifRegion{StartLine: line},
					},
				},
			},
		})
	}

	log := sarifLog{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs: []sarifRun{
			{
				Tool: sarifTool{
					Driver: sarifDriver{
						Name:           "SpecGate",
						Version:        version,
						InformationURI: "https://github.com/whiteye8780/specgate",
						Rules:          sarifRules,
					},
				},
				Results: results,
			},
		},
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(log)
}
