package template

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/whiteye8780/specgate/internal/specdef"
	"github.com/whiteye8780/specgate/skills"
	"gopkg.in/yaml.v3"
)

// InitOptions configures `specgate init`.
type InitOptions struct {
	RootDir string
	Profile string
	UI      string
	Force   bool
}

// NewFeatureOptions configures `specgate new <slug>`.
type NewFeatureOptions struct {
	SpecsDir     string
	Slug         string
	Profile      string
	NoStateTable bool
	UIStates     []string
	Force        bool
}

// WriteResult reports created vs skipped files.
type WriteResult struct {
	Created []string
	Skipped []string
}

// InitProject scaffolds specgate.yaml and specs/00_architecture/*.
func InitProject(opts InitOptions) (WriteResult, error) {
	if opts.Profile == "" {
		opts.Profile = specdef.DefaultProfile
	}
	if opts.UI == "" {
		opts.UI = specdef.DefaultUI
	}

	cfgData, err := renderConfigYAML(opts.Profile, opts.UI)
	if err != nil {
		return WriteResult{}, err
	}

	overview, err := renderOverviewMD(opts.Profile)
	if err != nil {
		return WriteResult{}, err
	}

	uiConv, err := renderUIConventionsMD(opts.Profile, opts.UI)
	if err != nil {
		return WriteResult{}, err
	}

	adr, err := renderInitialADR(opts.UI)
	if err != nil {
		return WriteResult{}, err
	}

	archDir := filepath.Join(opts.RootDir, specdef.DefaultSpecsDir, specdef.ArchDirName)
	files := map[string]string{
		filepath.Join(opts.RootDir, specdef.ConfigFileName):                    cfgData,
		filepath.Join(archDir, specdef.OverviewFileName):                       overview,
		filepath.Join(archDir, specdef.UIConventionsFileName):                  uiConv,
		filepath.Join(archDir, specdef.ADRDirName, specdef.InitialADRFileName): adr,
	}

	// Ensure features/ directory also exists.
	if err := os.MkdirAll(filepath.Join(opts.RootDir, specdef.DefaultSpecsDir, specdef.FeaturesDirName), 0o755); err != nil {
		return WriteResult{}, err
	}

	return writeFileSet(files, opts.Force)
}

// CreateFeature scaffolds specs/features/<slug>/*.
func CreateFeature(opts NewFeatureOptions) (WriteResult, error) {
	if err := specdef.ValidateSlug(opts.Slug); err != nil {
		return WriteResult{}, err
	}
	if opts.Profile == "" {
		opts.Profile = specdef.DefaultProfile
	}
	if len(opts.UIStates) == 0 {
		opts.UIStates = specdef.DefaultUIStates
	}

	featureDir := filepath.Join(opts.SpecsDir, specdef.FeaturesDirName, opts.Slug)
	files := map[string]string{}

	specMD, err := renderFeatureSpecMD(opts)
	if err != nil {
		return WriteResult{}, err
	}
	files[filepath.Join(featureDir, specdef.SpecFileName)] = specMD

	if opts.Profile != specdef.ProfileLite {
		uiMD, err := renderFeatureUIMD(opts)
		if err != nil {
			return WriteResult{}, err
		}
		files[filepath.Join(featureDir, specdef.UIFileName)] = uiMD
	}

	schemaYAML, err := renderFeatureSchemaYAML(opts.Slug)
	if err != nil {
		return WriteResult{}, err
	}
	files[filepath.Join(featureDir, specdef.SchemaFileName)] = schemaYAML

	mockYAML := "approved: false\napproved_at: \"\"\nui_sha256: \"\"\nnote: \"Pending stakeholder mock review\"\n"
	files[filepath.Join(featureDir, specdef.MockApprovedFileName)] = mockYAML

	return writeFileSet(files, opts.Force)
}

// SyncRules creates or idempotently updates AI agent rule files.
func SyncRules(rootDir, target string) ([]string, error) {
	type ruleTarget struct {
		key  string
		path string
		mdc  bool
	}
	allTargets := []ruleTarget{
		{key: "gemini", path: "GEMINI.md"},
		{key: "agents", path: "AGENTS.md"},
		{key: "claude", path: "CLAUDE.md"},
		{key: "cursor", path: filepath.Join(".cursor", "rules", "specgate.mdc"), mdc: true},
	}

	var selected []ruleTarget
	for _, rt := range allTargets {
		if target == "all" || target == rt.key {
			selected = append(selected, rt)
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("invalid target %q (allowed: gemini, agents, claude, cursor, all)", target)
	}

	var updated []string
	for _, rt := range selected {
		full := filepath.Join(rootDir, rt.path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return nil, err
		}
		block := renderAgentRuleBlock()
		if err := upsertMarkedBlock(full, block, rt.mdc); err != nil {
			return nil, err
		}
		updated = append(updated, filepath.ToSlash(rt.path))
	}
	return updated, nil
}

// SyncSkills creates or idempotently updates embedded AI agent skill files.
func SyncSkills(rootDir, target string) ([]string, error) {
	type skillTarget struct {
		key  string
		path string
	}
	allTargets := []skillTarget{
		{key: "gemini", path: filepath.Join(".gemini", "skills", "specgate-workflow", "SKILL.md")},
		{key: "agents", path: filepath.Join(".agents", "skills", "specgate-workflow", "SKILL.md")},
		{key: "claude", path: filepath.Join(".claude", "skills", "specgate-workflow", "SKILL.md")},
		{key: "cursor", path: filepath.Join(".cursor", "skills", "specgate-workflow", "SKILL.md")},
	}

	var selected []skillTarget
	for _, st := range allTargets {
		if target == "all" || target == st.key {
			selected = append(selected, st)
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("invalid target %q (allowed: gemini, agents, claude, cursor, all)", target)
	}

	var updated []string
	for _, st := range selected {
		full := filepath.Join(rootDir, st.path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(full, []byte(skills.SpecGateWorkflowSKILL), 0o644); err != nil {
			return nil, err
		}
		updated = append(updated, filepath.ToSlash(st.path))
	}
	return updated, nil
}

func upsertMarkedBlock(path, block string, isCursorMDC bool) error {
	wrapped := specdef.RuleMarkerStart + "\n" + block + "\n" + specdef.RuleMarkerEnd
	existingBytes, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			content := wrapped + "\n"
			if isCursorMDC {
				content = "---\ndescription: SpecGate specification quality gate rules\nalwaysApply: true\n---\n\n" + content
			}
			return os.WriteFile(path, []byte(content), 0o644)
		}
		return err
	}

	existing := string(existingBytes)
	startIdx := strings.Index(existing, specdef.RuleMarkerStart)
	endIdx := strings.Index(existing, specdef.RuleMarkerEnd)
	if startIdx >= 0 && endIdx > startIdx {
		before := existing[:startIdx]
		after := existing[endIdx+len(specdef.RuleMarkerEnd):]
		updated := before + wrapped + after
		return os.WriteFile(path, []byte(updated), 0o644)
	}

	if !strings.HasSuffix(existing, "\n") {
		existing += "\n"
	}
	updated := existing + "\n" + wrapped + "\n"
	return os.WriteFile(path, []byte(updated), 0o644)
}

func writeFileSet(files map[string]string, force bool) (WriteResult, error) {
	var res WriteResult
	for path, content := range files {
		if !force {
			if _, err := os.Stat(path); err == nil {
				res.Skipped = append(res.Skipped, path)
				continue
			}
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return res, err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return res, err
		}
		res.Created = append(res.Created, path)
	}
	return res, nil
}

func renderConfigYAML(profile, ui string) (string, error) {
	cfg := struct {
		Version  int               `yaml:"version"`
		SpecsDir string            `yaml:"specs_dir"`
		Profile  string            `yaml:"profile"`
		UI       string            `yaml:"ui"`
		UIStates []string          `yaml:"ui_states"`
		Rules    map[string]string `yaml:"rules"`
	}{
		Version:  specdef.ConfigVersion,
		SpecsDir: specdef.DefaultSpecsDir,
		Profile:  profile,
		UI:       ui,
		UIStates: specdef.DefaultUIStates,
		Rules: map[string]string{
			specdef.RuleSG010: specdef.SeverityWarn,
			specdef.RuleSG012: specdef.SeverityWarn,
			specdef.RuleSG013: specdef.SeverityWarn,
		},
	}
	b, err := yaml.Marshal(cfg)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func renderOverviewMD(profile string) (string, error) {
	const tmpl = `---
{{.FMKeyID}}: arch-overview
{{.FMKeyStatus}}: {{.StatusDraft}}
{{.FMKeyProfile}}: {{.Profile}}
---

# System Overview

## {{.HeadingPurpose}}
Describe the core problem this service solves and the primary user value.

## {{.HeadingNonGoals}}
- Out-of-scope item 1 (explicitly excluded from v1)

## {{.HeadingSystemBoundary}}
` + "```mermaid" + `
C4Context
  Person(user, "End User", "Primary user of the web service")
  System(app, "Web Application", "Core system")
  Rel(user, app, "Uses via HTTPS")
` + "```" + `
`
	return execTmpl(tmpl, map[string]any{
		"FMKeyID":               specdef.FMKeyID,
		"FMKeyStatus":           specdef.FMKeyStatus,
		"FMKeyProfile":          specdef.FMKeyProfile,
		"StatusDraft":           specdef.StatusDraft,
		"Profile":               profile,
		"HeadingPurpose":        specdef.HeadingPurpose,
		"HeadingNonGoals":       specdef.HeadingNonGoals,
		"HeadingSystemBoundary": specdef.HeadingSystemBoundary,
	})
}

func renderUIConventionsMD(profile, ui string) (string, error) {
	const tmpl = `---
{{.FMKeyID}}: arch-ui-conventions
{{.FMKeyStatus}}: {{.StatusDraft}}
{{.FMKeyProfile}}: {{.Profile}}
---

# UI Conventions

## Component Library
- Library: {{.UI}}
- Avoid inventing custom primitive components when a library component exists.

## Common Layout & Responsive Targets
- Desktop: 1280px+
- Tablet: 768px - 1279px
- Mobile: 375px - 767px

## {{.HeadingVisualGuardrails}}
- **Color Discipline**: Limit palette to neutral base/surface tokens, 1 primary accent color, and semantic status colors (success, warning, destructive). Avoid generic purple/blue gradients or decorative multi-color badges.
- **Typography & Spacing**: Establish clear type hierarchy (display/heading/body/caption), consistent 4px/8px spacing rhythm, unified border radius, and subtle elevation without heavy drop-shadows.
- **AI-Slop Anti-Patterns**: Do not wrap every list item in identical bordered cards with generic icons. Prioritize whitespace, alignment, and information density appropriate to the workflow.
- **Micro-Interactions**: Define crisp hover, focus-visible, disabled, and transition states consistently across all interactive controls.
`
	return execTmpl(tmpl, map[string]any{
		"FMKeyID":                 specdef.FMKeyID,
		"FMKeyStatus":             specdef.FMKeyStatus,
		"FMKeyProfile":            specdef.FMKeyProfile,
		"StatusDraft":             specdef.StatusDraft,
		"Profile":                 profile,
		"UI":                      ui,
		"HeadingVisualGuardrails": specdef.HeadingVisualGuardrails,
	})
}

func renderInitialADR(ui string) (string, error) {
	const tmpl = `# ADR 0001: Initial Tech Stack

## Status
Accepted

## Context
Define the baseline frontend/backend stack before feature specifications are written.

## Decision
- UI Library: {{.UI}}
- API Contract: OpenAPI 3.1 / JSON Schema per feature slice

## Consequences
- All feature UI specs must adhere to ` + "`ui-conventions.md`" + `.
`
	return execTmpl(tmpl, map[string]any{"UI": ui})
}

func renderFeatureSpecMD(opts NewFeatureOptions) (string, error) {
	modelName := slugToModelName(opts.Slug)
	const tmpl = `---
{{.FMKeyID}}: feat-{{.Slug}}
{{.FMKeyStatus}}: {{.StatusDraft}}
{{.FMKeyProfile}}: {{.Profile}}
---

# Feature: {{.Slug}}

## {{.HeadingBehavior}}
` + "```gherkin" + `
Feature: {{.Slug}}

  Scenario: Primary happy path
    Given the user opens the {{.Slug}} screen
    When the user submits valid input
    Then the {{.Model}} is saved and displayed

  @error
  Scenario: Reject invalid input
    Given the user opens the {{.Slug}} screen
    When the user submits missing required fields
    Then a 400 validation error message is displayed
` + "```" + `
{{if not .NoStateTable}}
## {{.HeadingStateTransitions}}

| Current \ Event | Activate | Complete |
| :--- | :--- | :--- |
| Draft | Active | 409 Conflict |
| Active | N/A | Completed |
| Completed | Forbidden | N/A |
{{end}}{{if .IsLite}}
## {{.HeadingScreenItems}}

| {{.ColItem}} | {{.ColDataRef}} | {{.ColConstraints}} | {{.ColAction}} |
| :--- | :--- | :--- | :--- |
| Name | {{.Model}}.name | Required, max 100 chars | Text input |
| Submit Button | - | Disabled while loading | Submit form |

## {{.HeadingUIStates}}

| {{.ColState}} | {{.ColBehavior}} |
| :--- | :--- |
{{range .UIStates}}| {{.}} | Describe {{.}} state rendering and user action |
{{end}}{{end}}`
	return execTmpl(tmpl, map[string]any{
		"FMKeyID":                 specdef.FMKeyID,
		"FMKeyStatus":             specdef.FMKeyStatus,
		"FMKeyProfile":            specdef.FMKeyProfile,
		"StatusDraft":             specdef.StatusDraft,
		"Profile":                 opts.Profile,
		"Slug":                    opts.Slug,
		"Model":                   modelName,
		"NoStateTable":            opts.NoStateTable,
		"IsLite":                  opts.Profile == specdef.ProfileLite,
		"HeadingBehavior":         specdef.HeadingBehavior,
		"HeadingStateTransitions": specdef.HeadingStateTransitions,
		"HeadingScreenItems":      specdef.HeadingScreenItems,
		"HeadingUIStates":         specdef.HeadingUIStates,
		"ColItem":                 specdef.ColItem,
		"ColDataRef":              specdef.ColDataRef,
		"ColConstraints":          specdef.ColConstraints,
		"ColAction":               specdef.ColAction,
		"ColState":                specdef.ColState,
		"ColBehavior":             specdef.ColBehavior,
		"UIStates":                opts.UIStates,
	})
}

func renderFeatureUIMD(opts NewFeatureOptions) (string, error) {
	modelName := slugToModelName(opts.Slug)
	const tmpl = `---
{{.FMKeyID}}: feat-{{.Slug}}-ui
{{.FMKeyStatus}}: {{.StatusDraft}}
{{.FMKeyProfile}}: {{.Profile}}
---

# UI Specification: {{.Slug}}

## {{.HeadingScreenItems}}

| {{.ColItem}} | {{.ColDataRef}} | {{.ColConstraints}} | {{.ColAction}} |
| :--- | :--- | :--- | :--- |
| Name | {{.Model}}.name | Required, max 100 chars | Text input |
| Submit Button | - | Disabled while loading | Submit form |

## {{.HeadingUIStates}}

| {{.ColState}} | {{.ColBehavior}} |
| :--- | :--- |
{{range .UIStates}}| {{.}} | Describe {{.}} state rendering and user action |
{{end}}`
	return execTmpl(tmpl, map[string]any{
		"FMKeyID":            specdef.FMKeyID,
		"FMKeyStatus":        specdef.FMKeyStatus,
		"FMKeyProfile":       specdef.FMKeyProfile,
		"StatusDraft":        specdef.StatusDraft,
		"Profile":            opts.Profile,
		"Slug":               opts.Slug,
		"Model":              modelName,
		"HeadingScreenItems": specdef.HeadingScreenItems,
		"HeadingUIStates":    specdef.HeadingUIStates,
		"ColItem":            specdef.ColItem,
		"ColDataRef":         specdef.ColDataRef,
		"ColConstraints":     specdef.ColConstraints,
		"ColAction":          specdef.ColAction,
		"ColState":           specdef.ColState,
		"ColBehavior":        specdef.ColBehavior,
		"UIStates":           opts.UIStates,
	})
}

func renderFeatureSchemaYAML(slug string) (string, error) {
	modelName := slugToModelName(slug)
	const tmpl = `openapi: "3.1.0"
components:
  schemas:
    {{.Model}}:
      type: object
      required:
        - id
        - name
      properties:
        id:
          type: string
          format: uuid
        name:
          type: string
          maxLength: 100
`
	return execTmpl(tmpl, map[string]any{"Model": modelName})
}

func renderAgentRuleBlock() string {
	return `## SpecGate Quality Gate Rules

Before implementing any feature in this repository, you MUST follow these rules:

1. **No Guessing / No Hallucination**: Never invent undocumented fields, states, or behaviors. If the spec is ambiguous or missing details, stop and ask or update the spec first.
2. **Option-First Clarification with Trade-Offs (No Open-Ended Prompts)**: When asking the user to clarify requirements, pick a tech stack, or confirm spec details, **do NOT ask open-ended free-text questions or bare option lists without context**. Before presenting the choices, briefly display each option's **Pros, Cons, and Impact on downstream design/implementation** (e.g., via a concise comparison table or bullet points) so the user and developer stay aligned on the consequences. Then present concrete choices with the **recommended option first** (using your interactive choice/question UI tool if available, or numbered options otherwise).
3. **Cover All 5 UI States**: Every UI feature must explicitly handle ` + "`Normal`" + `, ` + "`Empty`" + `, ` + "`Loading`" + `, ` + "`Error`" + `, and ` + "`Boundary`" + ` states as specified in ` + "`ui.md`" + ` (or ` + "`spec.md`" + ` in lite profile).
4. **Human-Readable Mock Review & Approval**: Do NOT ask the user about internal CLI checks or files (` + "`specgate lint`" + `, ` + "`specgate approve-mock`" + `, ` + "`mock-approved.yaml`" + `, etc.). Instead, show a concrete UI mock/preview or plain-language summary of the screen and its 5 states, and ask the user to approve the design. Only **after** the user approves, run ` + "`specgate approve-mock <slug>`" + ` yourself before starting production implementation.
5. **Silent Pre-Implementation Gate**: Before writing application code, run ` + "`specgate lint --stage dev`" + ` yourself and confirm **0 errors** (only surface actionable design gaps to the user, never raw gate mechanics). If a ` + "`WARN`" + ` appears, follow its hint—ask the user with choices rather than inventing specs, or set the rule to ` + "`off`" + ` in ` + "`specgate.yaml`" + ` when not applicable.
6. **Deterministic Code Verification (No LLM-Only Review)**: After writing or modifying application code, never rely solely on LLM reading. Always run the project's deterministic static analysis, type-checking, dependency inspection, and test tools for the target stack (e.g., Python: ` + "`ruff`" + `, ` + "`mypy`" + `, ` + "`pytest`" + `, ` + "`pydeps`" + `; TypeScript/JS: ` + "`tsc`" + `, ` + "`eslint`" + `, unit tests; Rust: ` + "`cargo check`" + `, ` + "`cargo clippy`" + `, ` + "`cargo test`" + `; Go: ` + "`go vet`" + `, ` + "`go test`" + `) and verify passing output before reporting completion.
7. **Scope Isolation (Never Mix Bugfixes with New Features)**: If the user requests a new feature or out-of-scope enhancement while a bugfix or current task is in progress, **do NOT implement or design it in the same pass**. Record the idea in ` + "`TASKS.md`" + ` as a next-phase backlog item, and recommend finishing and verifying the current bugfix first before starting a separate feature slice (` + "`specgate new <slug>`" + `).
8. **Visual Craft & Anti-AI-Slop**: Follow the ` + "`Visual & Craft Guardrails`" + ` in ` + "`specs/00_architecture/ui-conventions.md`" + ` (color discipline, typography/spacing rhythm, anti-patterns, micro-interactions) to avoid generic AI-generated layouts. If dedicated UI/UX design skills (e.g., UI/UX Pro Max, Taste, Stitch) are installed in the workspace, apply them alongside these guardrails.`
}

func slugToModelName(slug string) string {
	parts := strings.FieldsFunc(slug, func(r rune) bool {
		return r == '-' || r == '_' || r == ' '
	})
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	if b.Len() == 0 {
		return "Item"
	}
	return b.String()
}

func execTmpl(src string, data any) (string, error) {
	t, err := template.New("specgate").Parse(src)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
