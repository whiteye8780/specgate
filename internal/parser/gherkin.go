package parser

import (
	"regexp"
	"strings"
)

// GherkinStep represents a single Given/When/Then/And/But step.
type GherkinStep struct {
	Keyword string
	Text    string
	Line    int
}

// GherkinScenario represents a Scenario or Scenario Outline in a gherkin block.
type GherkinScenario struct {
	Name  string
	Line  int
	Tags  []string
	Steps []GherkinStep
}

var httpErrorCodeRe = regexp.MustCompile(`\b[45]\d{2}\b`)

// ParseGherkin parses a Gherkin code block content into scenarios with 1-based line numbers.
// startLine is the line number of the opening ```gherkin fence.
func ParseGherkin(content string, startLine int) []GherkinScenario {
	lines := strings.Split(content, "\n")
	var scenarios []GherkinScenario
	var pendingTags []string
	var current *GherkinScenario

	for idx, raw := range lines {
		lineNum := startLine + 1 + idx
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if strings.HasPrefix(trimmed, "@") {
			for _, tok := range strings.Fields(trimmed) {
				if strings.HasPrefix(tok, "@") {
					pendingTags = append(pendingTags, tok)
				}
			}
			continue
		}

		if name, ok := parseScenarioHeader(trimmed); ok {
			if current != nil {
				scenarios = append(scenarios, *current)
			}
			tags := make([]string, len(pendingTags))
			copy(tags, pendingTags)
			pendingTags = nil
			current = &GherkinScenario{
				Name: name,
				Line: lineNum,
				Tags: tags,
			}
			continue
		}

		if current != nil {
			if kw, rest, ok := parseStep(trimmed); ok {
				current.Steps = append(current.Steps, GherkinStep{
					Keyword: kw,
					Text:    rest,
					Line:    lineNum,
				})
			}
		} else {
			// Feature / Background / Rule resets dangling tags only if it's Feature/Background.
			if strings.HasPrefix(trimmed, "Feature:") || strings.HasPrefix(trimmed, "機能:") ||
				strings.HasPrefix(trimmed, "Background:") || strings.HasPrefix(trimmed, "背景:") {
				pendingTags = nil
			}
		}
	}

	if current != nil {
		scenarios = append(scenarios, *current)
	}
	return scenarios
}

func parseScenarioHeader(line string) (string, bool) {
	prefixes := []string{
		"Scenario Outline:",
		"Scenario Template:",
		"Scenario:",
		"シナリオアウトライン:",
		"シナリオ:",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(line, p) {
			return strings.TrimSpace(strings.TrimPrefix(line, p)), true
		}
	}
	return "", false
}

func parseStep(line string) (string, string, bool) {
	keywords := []string{"Given ", "When ", "Then ", "And ", "But ", "前提 ", "もし ", "ならば ", "かつ ", "しかし "}
	for _, kw := range keywords {
		if strings.HasPrefix(line, kw) {
			return strings.TrimSpace(kw), strings.TrimSpace(strings.TrimPrefix(line, kw)), true
		}
	}
	return "", "", false
}

// IsErrorScenario returns true if the scenario has an @error tag or an explicit error expectation in a Then step.
func (s GherkinScenario) IsErrorScenario() bool {
	for _, tag := range s.Tags {
		if strings.EqualFold(tag, "@error") {
			return true
		}
	}
	inThen := false
	for _, step := range s.Steps {
		switch step.Keyword {
		case "Then", "ならば":
			inThen = true
		case "Given", "When", "前提", "もし":
			inThen = false
		}
		if inThen && hasErrorExpectation(step.Text) {
			return true
		}
	}
	return false
}

func hasErrorExpectation(text string) bool {
	lower := strings.ToLower(text)
	keywords := []string{"error", "fail", "reject", "invalid", "forbidden", "unauthorized", "conflict", "エラー", "失敗", "拒否"}
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return httpErrorCodeRe.MatchString(text)
}
