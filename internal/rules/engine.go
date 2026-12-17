package rules

import (
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/whiteye8780/specgate/internal/config"
	"github.com/whiteye8780/specgate/internal/logging"
	"github.com/whiteye8780/specgate/internal/parser"
	"github.com/whiteye8780/specgate/internal/specdef"
)

// Diagnostic represents a single lint finding.
type Diagnostic struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Severity string `json:"severity"`
	RuleID   string `json:"rule_id"`
	Message  string `json:"message"`
	Hint     string `json:"hint"`
}

// FeatureScope holds loaded artifacts for a single feature slice.
type FeatureScope struct {
	Slug       string
	Dir        string
	SpecDoc    *parser.MarkdownDoc
	UIDoc      *parser.MarkdownDoc // nil in lite profile
	SchemaPath string
	SchemaDoc  *parser.SchemaDoc
	SchemaErr  error
	MockPath   string
}

// UIFile returns the MarkdownDoc containing UI tables (ui.md if present, else spec.md).
func (f *FeatureScope) UIFile() *parser.MarkdownDoc {
	if f.UIDoc != nil {
		return f.UIDoc
	}
	return f.SpecDoc
}

// IsReadyForDev returns true if either spec.md or ui.md has frontmatter status: ready-for-dev.
func (f *FeatureScope) IsReadyForDev() bool {
	if f.SpecDoc != nil && f.SpecDoc.Frontmatter.Values[specdef.FMKeyStatus] == specdef.StatusReadyForDev {
		return true
	}
	if f.UIDoc != nil && f.UIDoc.Frontmatter.Values[specdef.FMKeyStatus] == specdef.StatusReadyForDev {
		return true
	}
	return false
}

// LintScope holds all discovered files to validate.
type LintScope struct {
	BaseDir           string
	CheckArch         bool
	ArchDir           string
	OverviewPath      string
	OverviewDoc       *parser.MarkdownDoc
	UIConventionsPath string
	UIConventionsDoc  *parser.MarkdownDoc
	ADRDir            string
	AllMarkdown       []*parser.MarkdownDoc
	FrontmatterSet    map[string]bool // paths requiring frontmatter (SG003)
	Features          []*FeatureScope
}

// Lint runs all applicable SpecGate rules against targetPath for the given stage.
func Lint(cfg *config.Config, baseDir, targetPath, stage string) ([]Diagnostic, error) {
	return LintWithLogger(cfg, baseDir, targetPath, stage, nil)
}

// LintWithLogger runs all applicable SpecGate rules against targetPath and logs progress to logger.
func LintWithLogger(cfg *config.Config, baseDir, targetPath, stage string, logger *slog.Logger) ([]Diagnostic, error) {
	if logger == nil {
		logger = logging.Discard()
	}
	if !specdef.ContainsString(specdef.AllowedStages, stage) {
		return nil, fmt.Errorf("invalid stage %q (allowed: %v)", stage, specdef.AllowedStages)
	}
	if cfg == nil {
		cfg = config.Default()
	}

	scope, err := LoadScope(baseDir, targetPath)
	if err != nil {
		return nil, err
	}
	logger.Debug("loaded lint scope",
		"stage", stage,
		"target", targetPath,
		"features", len(scope.Features),
		"markdown_files", len(scope.AllMarkdown),
		"check_arch", scope.CheckArch,
	)

	var diags []Diagnostic
	emit := func(ruleID, file string, line int, msg, hint string) {
		sev := cfg.EffectiveSeverity(ruleID)
		if sev == specdef.SeverityOff {
			return
		}
		if line < 1 {
			line = 1
		}
		rel := file
		if r, err := filepath.Rel(baseDir, file); err == nil && !strings.HasPrefix(r, "..") {
			rel = filepath.ToSlash(r)
		} else {
			rel = filepath.ToSlash(file)
		}
		diags = append(diags, Diagnostic{
			File:     rel,
			Line:     line,
			Severity: sev,
			RuleID:   ruleID,
			Message:  msg,
			Hint:     hint,
		})
	}

	shouldRun := func(ruleID string) bool {
		if cfg.EffectiveSeverity(ruleID) == specdef.SeverityOff {
			return false
		}
		meta, ok := specdef.RuleMetaByID(ruleID)
		if !ok {
			return false
		}
		return meta.AppliesToStage(stage)
	}

	if shouldRun(specdef.RuleSG001) {
		checkSG001(scope, emit)
	}
	if shouldRun(specdef.RuleSG002) {
		checkSG002(scope, emit)
	}
	if shouldRun(specdef.RuleSG003) {
		checkSG003(scope, emit)
	}
	if shouldRun(specdef.RuleSG004) {
		checkSG004(cfg, scope, emit)
	}
	if shouldRun(specdef.RuleSG005) {
		checkSG005(scope, emit)
	}
	if shouldRun(specdef.RuleSG006) {
		checkSG006(scope, emit)
	}
	if shouldRun(specdef.RuleSG007) {
		checkSG007(scope, emit)
	}
	if shouldRun(specdef.RuleSG008) {
		checkSG008(scope, emit)
	}
	if shouldRun(specdef.RuleSG009) {
		checkSG009(scope, emit)
	}
	if shouldRun(specdef.RuleSG010) {
		checkSG010(scope, emit)
	}
	// SG011 runs on --stage dev OR when a feature has frontmatter status: ready-for-dev.
	if cfg.EffectiveSeverity(specdef.RuleSG011) != specdef.SeverityOff {
		checkSG011(scope, stage, emit)
	}
	if shouldRun(specdef.RuleSG012) {
		checkSG012(scope, emit)
	}
	if shouldRun(specdef.RuleSG013) {
		checkSG013(scope, emit)
	}

	sort.Slice(diags, func(i, j int) bool {
		if diags[i].File != diags[j].File {
			return diags[i].File < diags[j].File
		}
		if diags[i].Line != diags[j].Line {
			return diags[i].Line < diags[j].Line
		}
		return diags[i].RuleID < diags[j].RuleID
	})

	logger.Debug("lint completed", "stage", stage, "diagnostics", len(diags))
	return diags, nil
}

// LoadScope discovers architecture docs, feature slices, and Markdown files under targetPath.
func LoadScope(baseDir, targetPath string) (*LintScope, error) {
	info, err := os.Stat(targetPath)
	if err != nil {
		return nil, fmt.Errorf("target path %s: %w", targetPath, err)
	}

	scope := &LintScope{
		BaseDir:        baseDir,
		FrontmatterSet: map[string]bool{},
	}

	if !info.IsDir() {
		if strings.HasSuffix(strings.ToLower(targetPath), ".md") {
			doc, err := parser.ParseMarkdownFile(targetPath)
			if err != nil {
				return nil, err
			}
			scope.AllMarkdown = append(scope.AllMarkdown, doc)
			if requiresFrontmatter(targetPath) {
				scope.FrontmatterSet[targetPath] = true
			}
			if filepath.Base(targetPath) == specdef.OverviewFileName {
				scope.CheckArch = true
				scope.OverviewPath = targetPath
				scope.OverviewDoc = doc
			} else if filepath.Base(targetPath) == specdef.UIConventionsFileName {
				scope.CheckArch = true
				scope.UIConventionsPath = targetPath
				scope.UIConventionsDoc = doc
			}
		}
		return scope, nil
	}

	// Determine whether targetPath is:
	// 1. A specs root (contains 00_architecture/ or features/)
	// 2. The 00_architecture/ directory itself
	// 3. The features/ directory itself
	// 4. A single feature directory (contains spec.md)
	archCandidate := filepath.Join(targetPath, specdef.ArchDirName)
	featuresCandidate := filepath.Join(targetPath, specdef.FeaturesDirName)

	if isDir(archCandidate) || isDir(featuresCandidate) {
		scope.CheckArch = true
		scope.ArchDir = archCandidate
		scope.OverviewPath = filepath.Join(archCandidate, specdef.OverviewFileName)
		scope.UIConventionsPath = filepath.Join(archCandidate, specdef.UIConventionsFileName)
		scope.ADRDir = filepath.Join(archCandidate, specdef.ADRDirName)
		if isDir(featuresCandidate) {
			entries, err := os.ReadDir(featuresCandidate)
			if err != nil {
				return nil, err
			}
			for _, e := range entries {
				if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
					f, err := loadFeature(filepath.Join(featuresCandidate, e.Name()))
					if err != nil {
						return nil, err
					}
					scope.Features = append(scope.Features, f)
				}
			}
		}
	} else if filepath.Base(targetPath) == specdef.ArchDirName {
		scope.CheckArch = true
		scope.ArchDir = targetPath
		scope.OverviewPath = filepath.Join(targetPath, specdef.OverviewFileName)
		scope.UIConventionsPath = filepath.Join(targetPath, specdef.UIConventionsFileName)
		scope.ADRDir = filepath.Join(targetPath, specdef.ADRDirName)
	} else if filepath.Base(targetPath) == specdef.FeaturesDirName {
		entries, err := os.ReadDir(targetPath)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				f, err := loadFeature(filepath.Join(targetPath, e.Name()))
				if err != nil {
					return nil, err
				}
				scope.Features = append(scope.Features, f)
			}
		}
	} else if fileExists(filepath.Join(targetPath, specdef.SpecFileName)) {
		f, err := loadFeature(targetPath)
		if err != nil {
			return nil, err
		}
		scope.Features = append(scope.Features, f)
	} else {
		// Empty or unrecognized specs dir: still check architecture expectations.
		scope.CheckArch = true
		scope.ArchDir = archCandidate
		scope.OverviewPath = filepath.Join(archCandidate, specdef.OverviewFileName)
		scope.ADRDir = filepath.Join(archCandidate, specdef.ADRDirName)
	}

	// Collect all Markdown files under targetPath.
	parsedByPath := map[string]*parser.MarkdownDoc{}
	for _, f := range scope.Features {
		if f.SpecDoc != nil {
			parsedByPath[f.SpecDoc.Path] = f.SpecDoc
		}
		if f.UIDoc != nil {
			parsedByPath[f.UIDoc.Path] = f.UIDoc
		}
	}

	err = filepath.WalkDir(targetPath, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != targetPath {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		doc, ok := parsedByPath[path]
		if !ok {
			var err error
			doc, err = parser.ParseMarkdownFile(path)
			if err != nil {
				return err
			}
			parsedByPath[path] = doc
		}
		scope.AllMarkdown = append(scope.AllMarkdown, doc)
		if requiresFrontmatter(path) {
			scope.FrontmatterSet[path] = true
		}
		if scope.OverviewPath != "" && filepath.Clean(path) == filepath.Clean(scope.OverviewPath) {
			scope.OverviewDoc = doc
		}
		if scope.UIConventionsPath != "" && filepath.Clean(path) == filepath.Clean(scope.UIConventionsPath) {
			scope.UIConventionsDoc = doc
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return scope, nil
}

func loadFeature(dir string) (*FeatureScope, error) {
	f := &FeatureScope{
		Slug:       filepath.Base(dir),
		Dir:        dir,
		SchemaPath: filepath.Join(dir, specdef.SchemaFileName),
		MockPath:   filepath.Join(dir, specdef.MockApprovedFileName),
	}

	specPath := filepath.Join(dir, specdef.SpecFileName)
	if fileExists(specPath) {
		doc, err := parser.ParseMarkdownFile(specPath)
		if err != nil {
			return nil, err
		}
		f.SpecDoc = doc
	}

	uiPath := filepath.Join(dir, specdef.UIFileName)
	if fileExists(uiPath) {
		doc, err := parser.ParseMarkdownFile(uiPath)
		if err != nil {
			return nil, err
		}
		f.UIDoc = doc
	}

	if fileExists(f.SchemaPath) {
		f.SchemaDoc, f.SchemaErr = parser.ParseSchemaFile(f.SchemaPath)
	} else {
		f.SchemaErr = os.ErrNotExist
	}

	return f, nil
}

func requiresFrontmatter(path string) bool {
	base := filepath.Base(path)
	parent := filepath.Base(filepath.Dir(path))
	if parent == specdef.ADRDirName {
		return false
	}
	switch base {
	case specdef.OverviewFileName, specdef.UIConventionsFileName, specdef.SpecFileName, specdef.UIFileName:
		return true
	default:
		return false
	}
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
