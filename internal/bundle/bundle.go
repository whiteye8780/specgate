package bundle

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/whiteye8780/specgate/internal/specdef"
)

// Result contains the bundled Markdown output and basic size metrics.
type Result struct {
	Content      string
	Chars        int
	ApproxTokens int
	Files        []string
}

// Build collects 00_architecture summary files and all files in specs/features/<slug>/
// into a single Markdown context bundle for AI coding agents.
func Build(specsDir, slug string) (Result, error) {
	if err := specdef.ValidateSlug(slug); err != nil {
		return Result{}, err
	}
	featureDir := filepath.Join(specsDir, specdef.FeaturesDirName, slug)
	if info, err := os.Stat(featureDir); err != nil || !info.IsDir() {
		return Result{}, fmt.Errorf("feature directory not found: %s", featureDir)
	}

	var buf strings.Builder
	var included []string

	fmt.Fprintf(&buf, "# SpecGate Context Bundle: %s\n\n", slug)

	// 1. Architecture context summary (overview.md, ui-conventions.md, latest ADRs).
	archDir := filepath.Join(specsDir, specdef.ArchDirName)
	archFiles := []string{
		filepath.Join(archDir, specdef.OverviewFileName),
		filepath.Join(archDir, specdef.UIConventionsFileName),
	}

	buf.WriteString("## Architecture Context\n\n")
	for _, p := range archFiles {
		if data, err := os.ReadFile(p); err == nil {
			rel, _ := filepath.Rel(specsDir, p)
			rel = filepath.ToSlash(rel)
			included = append(included, rel)
			fmt.Fprintf(&buf, "### File: %s\n\n%s\n\n", rel, strings.TrimSpace(string(data)))
		}
	}

	// Include ADR filenames and first heading as compact summary.
	adrDir := filepath.Join(archDir, specdef.ADRDirName)
	if entries, err := os.ReadDir(adrDir); err == nil {
		var adrLines []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
				p := filepath.Join(adrDir, e.Name())
				title := firstHeading(p)
				if title == "" {
					title = e.Name()
				}
				rel := filepath.ToSlash(filepath.Join(specdef.ArchDirName, specdef.ADRDirName, e.Name()))
				included = append(included, rel)
				adrLines = append(adrLines, fmt.Sprintf("- `%s`: %s", e.Name(), title))
			}
		}
		if len(adrLines) > 0 {
			sort.Strings(adrLines)
			buf.WriteString("### Architecture Decision Records (Summary)\n\n")
			buf.WriteString(strings.Join(adrLines, "\n") + "\n\n")
		}
	}

	// 2. Feature slice files in deterministic order.
	buf.WriteString("## Feature Specification\n\n")
	ordered := []string{
		specdef.SpecFileName,
		specdef.UIFileName,
		specdef.SchemaFileName,
		specdef.MockApprovedFileName,
	}
	for _, name := range ordered {
		p := filepath.Join(featureDir, name)
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		rel, _ := filepath.Rel(specsDir, p)
		rel = filepath.ToSlash(rel)
		included = append(included, rel)
		if strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
			fmt.Fprintf(&buf, "### File: %s\n\n```yaml\n%s\n```\n\n", rel, strings.TrimSpace(string(data)))
		} else {
			fmt.Fprintf(&buf, "### File: %s\n\n%s\n\n", rel, strings.TrimSpace(string(data)))
		}
	}

	content := buf.String()
	chars := utf8.RuneCountInString(content)
	// Rough heuristic: ~3.5 chars per token across mixed EN/JA Markdown.
	approxTokens := (chars*10 + 34) / 35

	return Result{
		Content:      content,
		Chars:        chars,
		ApproxTokens: approxTokens,
		Files:        included,
	}, nil
}

func firstHeading(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "#") {
			return strings.TrimSpace(strings.TrimLeft(t, "#"))
		}
	}
	return ""
}
