package specdef

import (
	"fmt"
	"regexp"
	"strings"
)

// Config and directory defaults.
const (
	ConfigVersion   = 1
	ConfigFileName  = "specgate.yaml"
	DefaultSpecsDir = "specs"
	DefaultProfile  = ProfileStandard
	DefaultUI       = "shadcn"

	ArchDirName           = "00_architecture"
	ADRDirName            = "adr"
	FeaturesDirName       = "features"
	OverviewFileName      = "overview.md"
	UIConventionsFileName = "ui-conventions.md"
	InitialADRFileName    = "0001-tech-stack.md"
	SpecFileName          = "spec.md"
	UIFileName            = "ui.md"
	MockApprovedFileName  = "mock-approved.yaml"
	SchemaFileName        = "schema.yaml"
)

// Profiles.
const (
	ProfileLite     = "lite"
	ProfileStandard = "standard"
)

// Status values for YAML frontmatter.
const (
	StatusDraft        = "draft"
	StatusReview       = "review"
	StatusMockApproved = "mock-approved"
	StatusReadyForDev  = "ready-for-dev"
	StatusDone         = "done"
)

// Lint stages.
const (
	StageSpec = "spec"
	StageMock = "mock"
	StageDev  = "dev"
)

// Severity levels.
const (
	SeverityError = "error"
	SeverityWarn  = "warn"
	SeverityOff   = "off"
)

// Frontmatter required keys.
const (
	FMKeyID      = "id"
	FMKeyStatus  = "status"
	FMKeyProfile = "profile"
)

// Canonical Markdown section headings (shared between templates and linter).
const (
	HeadingPurpose          = "Purpose"
	HeadingNonGoals         = "Non-Goals"
	HeadingSystemBoundary   = "System Boundary"
	HeadingBehavior         = "Behavior"
	HeadingStateTransitions = "State Transitions"
	HeadingScreenItems      = "Screen Items & Actions"
	HeadingUIStates         = "UI States"
	HeadingVisualGuardrails = "Visual & Craft Guardrails"
)

// Canonical table column names (shared between templates and linter).
const (
	ColItem        = "Item"
	ColDataRef     = "DataRef"
	ColConstraints = "Constraints"
	ColAction      = "Action"
	ColState       = "State"
	ColBehavior    = "Display / Behavior"
)

// Sync-rules idempotent block markers.
const (
	RuleMarkerStart = "<!-- specgate:start -->"
	RuleMarkerEnd   = "<!-- specgate:end -->"
)

// Rule IDs.
const (
	RuleSG001 = "SG001"
	RuleSG002 = "SG002"
	RuleSG003 = "SG003"
	RuleSG004 = "SG004"
	RuleSG005 = "SG005"
	RuleSG006 = "SG006"
	RuleSG007 = "SG007"
	RuleSG008 = "SG008"
	RuleSG009 = "SG009"
	RuleSG010 = "SG010"
	RuleSG011 = "SG011"
	RuleSG012 = "SG012"
	RuleSG013 = "SG013"
)

// RuleMeta describes static metadata for a built-in lint rule.
type RuleMeta struct {
	ID              string
	DefaultSeverity string
	Stages          []string // empty or all three means all stages
	Summary         string
}

var (
	DefaultUIStates = []string{"Normal", "Empty", "Loading", "Error", "Boundary"}

	AllowedProfiles   = []string{ProfileLite, ProfileStandard}
	AllowedUI         = []string{"shadcn", "mui", "tailwind", "custom"}
	AllowedStatuses   = []string{StatusDraft, StatusReview, StatusMockApproved, StatusReadyForDev, StatusDone}
	AllowedStages     = []string{StageSpec, StageMock, StageDev}
	AllowedSeverities = []string{SeverityError, SeverityWarn, SeverityOff}

	HeadingAliasesNonGoals         = []string{HeadingNonGoals, "非ゴール"}
	HeadingAliasesBehavior         = []string{HeadingBehavior, "振る舞い"}
	HeadingAliasesStateTransitions = []string{HeadingStateTransitions, "状態遷移", "状態遷移表"}
	HeadingAliasesScreenItems      = []string{HeadingScreenItems, "画面項目・操作インベントリ", "画面項目・操作"}
	HeadingAliasesUIStates         = []string{HeadingUIStates, "UI5状態マトリクス", "UI状態"}
	HeadingAliasesVisualGuardrails = []string{HeadingVisualGuardrails, "ビジュアル・クラフト規約", "デザイン規律"}

	ColAliasesItem        = []string{ColItem, "項目", "画面項目"}
	ColAliasesDataRef     = []string{ColDataRef, "データ参照"}
	ColAliasesConstraints = []string{ColConstraints, "制約", "バリデーション"}
	ColAliasesAction      = []string{ColAction, "操作", "アクション"}
	ColAliasesState       = []string{ColState, "状態"}

	UndecidedWordTokens = []string{"TBD", "TODO"}
	UndecidedRawTokens  = []string{"???", "未定"}

	DataRefSkipValues = []string{"-", "none", "n/a"}

	ValidMermaidHeaders = []string{
		"flowchart",
		"graph",
		"sequenceDiagram",
		"stateDiagram",
		"stateDiagram-v2",
		"erDiagram",
		"classDiagram",
		"gantt",
		"pie",
		"journey",
		"gitGraph",
		"mindmap",
		"timeline",
		"C4Context",
		"C4Container",
		"C4Component",
		"C4Dynamic",
		"C4Deployment",
		"quadrantChart",
		"requirementDiagram",
		"sankey-beta",
		"xychart-beta",
		"block-beta",
		"packet-beta",
		"architecture-beta",
	}

	AllRules = []RuleMeta{
		{ID: RuleSG001, DefaultSeverity: SeverityError, Stages: []string{StageSpec, StageMock, StageDev}, Summary: "overview.md must contain a Non-Goals heading with at least one bullet item"},
		{ID: RuleSG002, DefaultSeverity: SeverityError, Stages: []string{StageSpec, StageMock, StageDev}, Summary: "No undecided markers (TBD, TODO, ???, 未定) or empty table cells in specs"},
		{ID: RuleSG003, DefaultSeverity: SeverityError, Stages: []string{StageSpec, StageMock, StageDev}, Summary: "Required YAML frontmatter keys (id, status, profile) must exist and match allowed values"},
		{ID: RuleSG004, DefaultSeverity: SeverityError, Stages: []string{StageSpec, StageMock, StageDev}, Summary: "UI states matrix must define all configured ui_states rows"},
		{ID: RuleSG005, DefaultSeverity: SeverityError, Stages: []string{StageSpec, StageMock, StageDev}, Summary: "Screen items & actions table must have required columns and at least one row"},
		{ID: RuleSG006, DefaultSeverity: SeverityError, Stages: []string{StageSpec, StageMock, StageDev}, Summary: "spec.md gherkin block must have at least 2 scenarios including at least 1 error case"},
		{ID: RuleSG007, DefaultSeverity: SeverityError, Stages: []string{StageSpec, StageMock, StageDev}, Summary: "State transition table cells must all specify a target state or explicit prohibition"},
		{ID: RuleSG008, DefaultSeverity: SeverityError, Stages: []string{StageMock, StageDev}, Summary: "schema.yaml must be valid YAML and parseable as OpenAPI 3.x or JSON Schema"},
		{ID: RuleSG009, DefaultSeverity: SeverityError, Stages: []string{StageMock, StageDev}, Summary: "DataRef values (Model.field) in screen items table must exist in schema.yaml"},
		{ID: RuleSG010, DefaultSeverity: SeverityWarn, Stages: []string{StageSpec, StageMock, StageDev}, Summary: "Mermaid blocks must be non-empty and start with a valid diagram declaration"},
		{ID: RuleSG011, DefaultSeverity: SeverityError, Stages: []string{StageDev}, Summary: "mock-approved.yaml must be approved with matching ui_sha256 before dev stage"},
		{ID: RuleSG012, DefaultSeverity: SeverityWarn, Stages: []string{StageSpec, StageMock, StageDev}, Summary: "specs/00_architecture/adr/ must contain at least one .md file"},
		{ID: RuleSG013, DefaultSeverity: SeverityWarn, Stages: []string{StageSpec, StageMock, StageDev}, Summary: "ui-conventions.md must define Visual & Craft Guardrails (Color, Typography/Spacing, Anti-Patterns)"},
	}
)

// RuleMetaByID looks up metadata for a rule ID.
func RuleMetaByID(id string) (RuleMeta, bool) {
	for _, m := range AllRules {
		if m.ID == id {
			return m, true
		}
	}
	return RuleMeta{}, false
}

// AppliesToStage reports whether a rule runs in the given stage.
func (m RuleMeta) AppliesToStage(stage string) bool {
	for _, s := range m.Stages {
		if s == stage {
			return true
		}
	}
	return false
}

// ContainsString checks if target is in slice (case-sensitive).
func ContainsString(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

// MatchAlias checks if text matches any alias (trimmed, case-insensitive).
func MatchAlias(text string, aliases []string) bool {
	norm := strings.TrimSpace(text)
	for _, a := range aliases {
		if strings.EqualFold(norm, a) {
			return true
		}
	}
	return false
}

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidateSlug checks that a feature slug is safe and kebab-case lowercase.
func ValidateSlug(slug string) error {
	if !slugPattern.MatchString(slug) {
		return fmt.Errorf("invalid feature slug %q: must match ^[a-z0-9][a-z0-9-]*$", slug)
	}
	return nil
}

// RuleHelpURI returns the documentation URL for a built-in rule ID.
func RuleHelpURI(id string) string {
	return "https://github.com/whiteye8780/specgate/blob/main/docs/rules/" + id + ".md"
}
