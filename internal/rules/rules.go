package rules

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/whiteye8780/specgate/internal/config"
	"github.com/whiteye8780/specgate/internal/mock"
	"github.com/whiteye8780/specgate/internal/parser"
	"github.com/whiteye8780/specgate/internal/specdef"
)

type emitFunc func(ruleID, file string, line int, msg, hint string)

var (
	undecidedWordRes = func() []*regexp.Regexp {
		res := make([]*regexp.Regexp, 0, len(specdef.UndecidedWordTokens))
		for _, tok := range specdef.UndecidedWordTokens {
			res = append(res, regexp.MustCompile(`\b`+regexp.QuoteMeta(tok)+`\b`))
		}
		return res
	}()
)

// SG001: overview.md must contain a ## Non-Goals heading with at least 1 bullet item.
func checkSG001(scope *LintScope, emit emitFunc) {
	if !scope.CheckArch {
		return
	}
	if scope.OverviewDoc == nil {
		emit(
			specdef.RuleSG001,
			scope.OverviewPath,
			1,
			"overview.md not found",
			"Run `specgate init` or create specs/00_architecture/overview.md with a `## Non-Goals` section.",
		)
		return
	}
	for _, sec := range scope.OverviewDoc.Sections {
		if sec.Heading.Level == 2 && specdef.MatchAlias(sec.Heading.Title, specdef.HeadingAliasesNonGoals) {
			if len(sec.BulletItems) == 0 {
				emit(
					specdef.RuleSG001,
					scope.OverviewDoc.Path,
					sec.Heading.Line,
					fmt.Sprintf("section `## %s` has no bullet items", sec.Heading.Title),
					"Add at least one bullet item (e.g. `- No mobile native app in v1`) under `## Non-Goals`.",
				)
			}
			return
		}
	}
	emit(
		specdef.RuleSG001,
		scope.OverviewDoc.Path,
		1,
		"missing `## Non-Goals` section in overview.md",
		"Add a `## Non-Goals` heading with at least one bullet item listing explicit out-of-scope items.",
	)
}

// SG002: No undecided markers (TBD, TODO, ???, 未定) or empty table cells in Markdown specs.
func checkSG002(scope *LintScope, emit emitFunc) {
	for _, doc := range scope.AllMarkdown {
		// Check non-code text spans for undecided tokens.
		reportedLine := map[string]bool{}
		for _, span := range doc.TextSpans {
			for i, re := range undecidedWordRes {
				if re.MatchString(span.Text) {
					tok := specdef.UndecidedWordTokens[i]
					key := fmt.Sprintf("%d:%s", span.Line, tok)
					if !reportedLine[key] {
						reportedLine[key] = true
						emit(
							specdef.RuleSG002,
							doc.Path,
							span.Line,
							fmt.Sprintf("undecided placeholder %q found", tok),
							"Replace undecided placeholders with concrete decisions before proceeding.",
						)
					}
				}
			}
			for _, tok := range specdef.UndecidedRawTokens {
				if strings.Contains(span.Text, tok) {
					key := fmt.Sprintf("%d:%s", span.Line, tok)
					if !reportedLine[key] {
						reportedLine[key] = true
						emit(
							specdef.RuleSG002,
							doc.Path,
							span.Line,
							fmt.Sprintf("undecided placeholder %q found", tok),
							"Replace undecided placeholders with concrete decisions before proceeding.",
						)
					}
				}
			}
		}

		// Check empty table cells.
		for _, tbl := range doc.Tables {
			for _, row := range tbl.Rows {
				for colIdx, cell := range row.Cells {
					if strings.TrimSpace(cell) == "" {
						colName := fmt.Sprintf("column %d", colIdx+1)
						if colIdx < len(tbl.Headers) && tbl.Headers[colIdx] != "" {
							colName = fmt.Sprintf("column %q", tbl.Headers[colIdx])
						}
						emit(
							specdef.RuleSG002,
							doc.Path,
							row.Line,
							fmt.Sprintf("empty table cell in %s", colName),
							"Fill the cell with a concrete value, or use `-` or `N/A` if intentionally empty.",
						)
					}
				}
			}
		}
	}
}

// SG003: Required YAML frontmatter keys (id, status, profile) must exist and match allowed values.
func checkSG003(scope *LintScope, emit emitFunc) {
	for _, doc := range scope.AllMarkdown {
		if !scope.FrontmatterSet[doc.Path] {
			continue
		}
		fm := doc.Frontmatter
		if !fm.Present {
			emit(
				specdef.RuleSG003,
				doc.Path,
				1,
				"missing YAML frontmatter",
				"Add YAML frontmatter at top of file with `id`, `status`, and `profile` keys.",
			)
			continue
		}
		if fm.ParseErr != nil {
			emit(
				specdef.RuleSG003,
				doc.Path,
				1,
				fmt.Sprintf("invalid YAML frontmatter: %v", fm.ParseErr),
				"Fix YAML syntax inside the `---` frontmatter block.",
			)
			continue
		}

		if val := fm.Values[specdef.FMKeyID]; val == "" {
			line := fm.Lines[specdef.FMKeyID]
			if line == 0 {
				line = 1
			}
			emit(
				specdef.RuleSG003,
				doc.Path,
				line,
				"frontmatter key `id` is missing or empty",
				"Set a unique non-empty `id` in YAML frontmatter (e.g. `id: feat-example`).",
			)
		}

		statusVal := fm.Values[specdef.FMKeyStatus]
		if statusVal == "" {
			line := fm.Lines[specdef.FMKeyStatus]
			if line == 0 {
				line = 1
			}
			emit(
				specdef.RuleSG003,
				doc.Path,
				line,
				"frontmatter key `status` is missing or empty",
				fmt.Sprintf("Set `status` to one of: %s.", strings.Join(specdef.AllowedStatuses, ", ")),
			)
		} else if !specdef.ContainsString(specdef.AllowedStatuses, statusVal) {
			emit(
				specdef.RuleSG003,
				doc.Path,
				fm.Lines[specdef.FMKeyStatus],
				fmt.Sprintf("invalid frontmatter `status`: %q", statusVal),
				fmt.Sprintf("Use one of: %s.", strings.Join(specdef.AllowedStatuses, ", ")),
			)
		}

		profileVal := fm.Values[specdef.FMKeyProfile]
		if profileVal == "" {
			line := fm.Lines[specdef.FMKeyProfile]
			if line == 0 {
				line = 1
			}
			emit(
				specdef.RuleSG003,
				doc.Path,
				line,
				"frontmatter key `profile` is missing or empty",
				fmt.Sprintf("Set `profile` to one of: %s.", strings.Join(specdef.AllowedProfiles, ", ")),
			)
		} else if !specdef.ContainsString(specdef.AllowedProfiles, profileVal) {
			emit(
				specdef.RuleSG003,
				doc.Path,
				fm.Lines[specdef.FMKeyProfile],
				fmt.Sprintf("invalid frontmatter `profile`: %q", profileVal),
				fmt.Sprintf("Use one of: %s.", strings.Join(specdef.AllowedProfiles, ", ")),
			)
		}
	}
}

// SG004: UI5 state matrix must define all configured ui_states rows.
func checkSG004(cfg *config.Config, scope *LintScope, emit emitFunc) {
	for _, f := range scope.Features {
		uiDoc := f.UIFile()
		if uiDoc == nil {
			emit(
				specdef.RuleSG004,
				filepath.Join(f.Dir, specdef.UIFileName),
				1,
				"UI specification file not found",
				"Create ui.md (or include UI sections in spec.md for lite profile) with a `## UI States` table.",
			)
			continue
		}

		tbl := findUIStatesTable(uiDoc)
		if tbl == nil {
			emit(
				specdef.RuleSG004,
				uiDoc.Path,
				1,
				"missing UI States matrix table",
				fmt.Sprintf("Add a `## %s` section with a Markdown table defining rows for: %s.", specdef.HeadingUIStates, strings.Join(cfg.UIStates, ", ")),
			)
			continue
		}

		present := map[string]bool{}
		for _, row := range tbl.Rows {
			if len(row.Cells) > 0 {
				present[strings.ToLower(strings.TrimSpace(row.Cells[0]))] = true
			}
		}

		var missing []string
		for _, st := range cfg.UIStates {
			if !present[strings.ToLower(strings.TrimSpace(st))] {
				missing = append(missing, st)
			}
		}
		if len(missing) > 0 {
			emit(
				specdef.RuleSG004,
				uiDoc.Path,
				tbl.Line,
				fmt.Sprintf("UI States matrix is missing required state(s): %s", strings.Join(missing, ", ")),
				"Add a row for each missing UI state in the UI States table.",
			)
		}
	}
}

// SG005: Screen items & actions table must have required columns and at least 1 row.
func checkSG005(scope *LintScope, emit emitFunc) {
	for _, f := range scope.Features {
		uiDoc := f.UIFile()
		if uiDoc == nil {
			continue
		}
		tbl := findScreenItemsTable(uiDoc)
		if tbl == nil {
			emit(
				specdef.RuleSG005,
				uiDoc.Path,
				1,
				"missing Screen Items & Actions table",
				fmt.Sprintf("Add a `## %s` section with a table containing columns: %s, %s, %s, %s.",
					specdef.HeadingScreenItems, specdef.ColItem, specdef.ColDataRef, specdef.ColConstraints, specdef.ColAction),
			)
			continue
		}

		missingCols := missingScreenItemColumns(tbl.Headers)
		if len(missingCols) > 0 {
			emit(
				specdef.RuleSG005,
				uiDoc.Path,
				tbl.Line,
				fmt.Sprintf("Screen Items table is missing required column(s): %s", strings.Join(missingCols, ", ")),
				"Ensure the table header includes Item, DataRef, Constraints, and Action (or their Japanese aliases).",
			)
		}
		if len(tbl.Rows) == 0 {
			emit(
				specdef.RuleSG005,
				uiDoc.Path,
				tbl.Line,
				"Screen Items table has no data rows",
				"Add at least one screen item or action row to the table.",
			)
		}
	}
}

// SG006: spec.md gherkin block must have >= 2 scenarios and >= 1 error case.
func checkSG006(scope *LintScope, emit emitFunc) {
	for _, f := range scope.Features {
		if f.SpecDoc == nil {
			emit(
				specdef.RuleSG006,
				filepath.Join(f.Dir, specdef.SpecFileName),
				1,
				"spec.md not found",
				"Create spec.md with a ```gherkin block containing at least 2 scenarios including an error case.",
			)
			continue
		}

		var allScenarios []parser.GherkinScenario
		firstBlockLine := 1
		hasGherkin := false
		for _, cb := range f.SpecDoc.CodeBlocks {
			if cb.Language == "gherkin" {
				if !hasGherkin {
					firstBlockLine = cb.Line
					hasGherkin = true
				}
				allScenarios = append(allScenarios, parser.ParseGherkin(cb.Content, cb.Line)...)
			}
		}

		if !hasGherkin {
			emit(
				specdef.RuleSG006,
				f.SpecDoc.Path,
				1,
				"no ```gherkin code block found in spec.md",
				"Add a ```gherkin block under `## Behavior` with at least 2 scenarios (including 1 `@error` case).",
			)
			continue
		}

		if len(allScenarios) < 2 {
			emit(
				specdef.RuleSG006,
				f.SpecDoc.Path,
				firstBlockLine,
				fmt.Sprintf("expected at least 2 Gherkin scenarios, found %d", len(allScenarios)),
				"Add both happy-path and error-path scenarios in the ```gherkin block.",
			)
		}

		hasError := false
		for _, sc := range allScenarios {
			if sc.IsErrorScenario() {
				hasError = true
				break
			}
		}
		if !hasError {
			emit(
				specdef.RuleSG006,
				f.SpecDoc.Path,
				firstBlockLine,
				"no error scenario found in ```gherkin block",
				"Tag at least one scenario with `@error` or describe an explicit error expectation in a `Then` step.",
			)
		}
	}
}

// SG007: If a State Transitions table exists, all cells must specify a target state or explicit prohibition.
func checkSG007(scope *LintScope, emit emitFunc) {
	ambiguous := map[string]bool{"": true, "-": true, "—": true, "–": true, "?": true}
	for _, f := range scope.Features {
		if f.SpecDoc == nil {
			continue
		}
		for _, sec := range f.SpecDoc.Sections {
			if !specdef.MatchAlias(sec.Heading.Title, specdef.HeadingAliasesStateTransitions) {
				continue
			}
			for _, tbl := range sec.Tables {
				for _, row := range tbl.Rows {
					for colIdx, cell := range row.Cells {
						val := strings.TrimSpace(cell)
						if ambiguous[val] {
							colName := fmt.Sprintf("column %d", colIdx+1)
							if colIdx < len(tbl.Headers) && tbl.Headers[colIdx] != "" {
								colName = fmt.Sprintf("column %q", tbl.Headers[colIdx])
							}
							emit(
								specdef.RuleSG007,
								f.SpecDoc.Path,
								row.Line,
								fmt.Sprintf("ambiguous or empty state transition cell in %s (%q)", colName, val),
								"Specify a target state name or an explicit prohibition such as `N/A`, `409`, or `Forbidden`.",
							)
						}
					}
				}
			}
		}
	}
}

// SG008: schema.yaml must be valid YAML and parseable as OpenAPI 3.x or JSON Schema.
func checkSG008(scope *LintScope, emit emitFunc) {
	for _, f := range scope.Features {
		if f.SchemaErr != nil {
			if errors.Is(f.SchemaErr, os.ErrNotExist) {
				emit(
					specdef.RuleSG008,
					f.SchemaPath,
					1,
					"schema.yaml not found",
					"Create schema.yaml with OpenAPI 3.x (`components.schemas`) or JSON Schema (`properties`/`$defs`).",
				)
			} else {
				emit(
					specdef.RuleSG008,
					f.SchemaPath,
					1,
					fmt.Sprintf("invalid schema.yaml: %v", f.SchemaErr),
					"Ensure schema.yaml is valid YAML containing OpenAPI 3.x `components.schemas` or JSON Schema `properties`/`$defs`.",
				)
			}
		}
	}
}

// SG009: DataRef values (Model.field) in Screen Items table must exist in schema.yaml.
func checkSG009(scope *LintScope, emit emitFunc) {
	for _, f := range scope.Features {
		if f.SchemaDoc == nil {
			// SG008 already reports missing/invalid schema.yaml.
			continue
		}
		uiDoc := f.UIFile()
		if uiDoc == nil {
			continue
		}
		tbl := findScreenItemsTable(uiDoc)
		if tbl == nil {
			continue
		}
		dataRefCol := findColumnIndex(tbl.Headers, specdef.ColAliasesDataRef)
		if dataRefCol < 0 {
			continue
		}

		for _, row := range tbl.Rows {
			if dataRefCol >= len(row.Cells) {
				continue
			}
			raw := strings.TrimSpace(row.Cells[dataRefCol])
			if raw == "" || isDataRefSkipped(raw) {
				continue
			}
			// Support comma-separated refs if multiple fields are listed in one cell.
			refs := strings.Split(raw, ",")
			for _, part := range refs {
				ref := strings.TrimSpace(strings.Trim(part, "`"))
				if ref == "" || isDataRefSkipped(ref) {
					continue
				}
				if !strings.Contains(ref, ".") {
					emit(
						specdef.RuleSG009,
						uiDoc.Path,
						row.Line,
						fmt.Sprintf("invalid DataRef format %q (expected `Model.field`)", ref),
						"Use `Model.field` format matching schema.yaml, or `-` / `none` if not bound to schema data.",
					)
					continue
				}
				if !f.SchemaDoc.HasDataRef(ref) {
					emit(
						specdef.RuleSG009,
						uiDoc.Path,
						row.Line,
						fmt.Sprintf("DataRef %q does not exist in schema.yaml", ref),
						"Define the model/field in schema.yaml or fix the DataRef name to match.",
					)
				}
			}
		}
	}
}

// SG010: Mermaid blocks must be non-empty and start with a valid diagram declaration.
func checkSG010(scope *LintScope, emit emitFunc) {
	for _, doc := range scope.AllMarkdown {
		for _, cb := range doc.CodeBlocks {
			if cb.Language != "mermaid" {
				continue
			}
			firstLine := firstMeaningfulMermaidLine(cb.Content)
			if firstLine == "" {
				emit(
					specdef.RuleSG010,
					doc.Path,
					cb.Line,
					"empty ```mermaid code block",
					"Add a valid Mermaid diagram (e.g. `flowchart TD`, `sequenceDiagram`, `C4Context`).",
				)
				continue
			}
			if !hasValidMermaidHeader(firstLine) {
				emit(
					specdef.RuleSG010,
					doc.Path,
					cb.Line,
					fmt.Sprintf("mermaid block starts with unrecognized declaration %q", firstLine),
					"Start the diagram with a valid Mermaid keyword such as `flowchart`, `sequenceDiagram`, `stateDiagram-v2`, `erDiagram`, or `C4Context`.",
				)
			}
		}
	}
}

// SG011: mock-approved.yaml must have approved: true and matching ui_sha256 at --stage dev or status: ready-for-dev.
func checkSG011(scope *LintScope, stage string, emit emitFunc) {
	for _, f := range scope.Features {
		if stage != specdef.StageDev && !f.IsReadyForDev() {
			continue
		}
		approval, err := mock.ReadApproval(f.MockPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				emit(
					specdef.RuleSG011,
					f.MockPath,
					1,
					"mock-approved.yaml not found",
					fmt.Sprintf("Run `specgate approve-mock %s` after stakeholders approve the UI mock.", f.Slug),
				)
			} else {
				emit(
					specdef.RuleSG011,
					f.MockPath,
					1,
					fmt.Sprintf("failed to parse mock-approved.yaml: %v", err),
					fmt.Sprintf("Regenerate approval with `specgate approve-mock %s`.", f.Slug),
				)
			}
			continue
		}
		if !approval.Approved {
			emit(
				specdef.RuleSG011,
				f.MockPath,
				1,
				"mock is not approved (`approved: true` required)",
				fmt.Sprintf("Run `specgate approve-mock %s` once the UI mock is approved.", f.Slug),
			)
			continue
		}
		targetUI, err := mock.TargetUIFile(f.Dir)
		if err != nil {
			emit(
				specdef.RuleSG011,
				f.MockPath,
				1,
				fmt.Sprintf("cannot locate UI spec to verify hash: %v", err),
				"Ensure ui.md (or spec.md in lite profile) exists in the feature directory.",
			)
			continue
		}
		actualHash, err := mock.HashFile(targetUI)
		if err != nil {
			emit(
				specdef.RuleSG011,
				f.MockPath,
				1,
				fmt.Sprintf("cannot hash UI spec: %v", err),
				"Check file permissions on the UI specification file.",
			)
			continue
		}
		if approval.UISHA256 == "" || !strings.EqualFold(approval.UISHA256, actualHash) {
			emit(
				specdef.RuleSG011,
				f.MockPath,
				1,
				fmt.Sprintf("UI spec changed since mock approval (recorded %q, actual %q)", approval.UISHA256, actualHash),
				fmt.Sprintf("Re-review the updated mock and run `specgate approve-mock %s`.", f.Slug),
			)
		}
	}
}

// SG012: specs/00_architecture/adr/ must contain at least one .md file.
func checkSG012(scope *LintScope, emit emitFunc) {
	if !scope.CheckArch || scope.ADRDir == "" {
		return
	}
	entries, err := os.ReadDir(scope.ADRDir)
	if err != nil {
		emit(
			specdef.RuleSG012,
			scope.ADRDir,
			1,
			"ADR directory not found",
			"Create specs/00_architecture/adr/ with at least one Architecture Decision Record (e.g. 0001-tech-stack.md).",
		)
		return
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			return
		}
	}
	emit(
		specdef.RuleSG012,
		scope.ADRDir,
		1,
		"no ADR Markdown files found in specs/00_architecture/adr/",
		"Add at least one ADR file (e.g. 0001-tech-stack.md) recording key architectural decisions.",
	)
}

// SG013: ui-conventions.md must define Visual & Craft Guardrails with at least one bullet item.
func checkSG013(scope *LintScope, emit emitFunc) {
	if !scope.CheckArch || scope.UIConventionsDoc == nil {
		return
	}
	for _, sec := range scope.UIConventionsDoc.Sections {
		if sec.Heading.Level == 2 && specdef.MatchAlias(sec.Heading.Title, specdef.HeadingAliasesVisualGuardrails) {
			if len(sec.BulletItems) == 0 {
				emit(
					specdef.RuleSG013,
					scope.UIConventionsDoc.Path,
					sec.Heading.Line,
					fmt.Sprintf("section `## %s` has no bullet items", sec.Heading.Title),
					"Define Color Discipline, Typography & Spacing, and AI-Slop Anti-Patterns under `## Visual & Craft Guardrails` (or set `SG013: off` in specgate.yaml for headless/CLI projects).",
				)
			}
			return
		}
	}
	emit(
		specdef.RuleSG013,
		scope.UIConventionsDoc.Path,
		1,
		fmt.Sprintf("missing `## %s` section in ui-conventions.md", specdef.HeadingVisualGuardrails),
		"Add `## Visual & Craft Guardrails` (Color Discipline, Typography & Spacing, Anti-Patterns) in ui-conventions.md, or set `SG013: off` in specgate.yaml for headless/CLI projects.",
	)
}

// --- Helper functions ---

func findUIStatesTable(doc *parser.MarkdownDoc) *parser.Table {
	for i := range doc.Sections {
		if specdef.MatchAlias(doc.Sections[i].Heading.Title, specdef.HeadingAliasesUIStates) && len(doc.Sections[i].Tables) > 0 {
			return &doc.Sections[i].Tables[0]
		}
	}
	for i := range doc.Tables {
		if len(doc.Tables[i].Headers) > 0 && specdef.MatchAlias(doc.Tables[i].Headers[0], specdef.ColAliasesState) {
			return &doc.Tables[i]
		}
	}
	return nil
}

func findScreenItemsTable(doc *parser.MarkdownDoc) *parser.Table {
	for i := range doc.Sections {
		if specdef.MatchAlias(doc.Sections[i].Heading.Title, specdef.HeadingAliasesScreenItems) && len(doc.Sections[i].Tables) > 0 {
			return &doc.Sections[i].Tables[0]
		}
	}
	// Fallback: match any table that has at least 2 of the expected columns.
	for i := range doc.Tables {
		if 4-len(missingScreenItemColumns(doc.Tables[i].Headers)) >= 2 {
			return &doc.Tables[i]
		}
	}
	return nil
}

func missingScreenItemColumns(headers []string) []string {
	type req struct {
		name    string
		aliases []string
	}
	required := []req{
		{specdef.ColItem, specdef.ColAliasesItem},
		{specdef.ColDataRef, specdef.ColAliasesDataRef},
		{specdef.ColConstraints, specdef.ColAliasesConstraints},
		{specdef.ColAction, specdef.ColAliasesAction},
	}
	var missing []string
	for _, r := range required {
		if findColumnIndex(headers, r.aliases) < 0 {
			missing = append(missing, r.name)
		}
	}
	return missing
}

func findColumnIndex(headers []string, aliases []string) int {
	for i, h := range headers {
		if specdef.MatchAlias(h, aliases) {
			return i
		}
	}
	return -1
}

func isDataRefSkipped(val string) bool {
	norm := strings.ToLower(strings.TrimSpace(strings.Trim(val, "`")))
	for _, skip := range specdef.DataRefSkipValues {
		if norm == skip {
			return true
		}
	}
	return false
}

func firstMeaningfulMermaidLine(content string) string {
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		return line
	}
	return ""
}

func hasValidMermaidHeader(firstLine string) bool {
	fields := strings.Fields(firstLine)
	if len(fields) == 0 {
		return false
	}
	token := fields[0]
	for _, h := range specdef.ValidMermaidHeaders {
		if token == h || strings.HasPrefix(firstLine, h+" ") || strings.HasPrefix(firstLine, h+"(") || strings.HasPrefix(firstLine, h+"\t") {
			return true
		}
	}
	return false
}
