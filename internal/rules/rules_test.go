package rules_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/whiteye8780/specgate/internal/config"
	"github.com/whiteye8780/specgate/internal/mock"
	"github.com/whiteye8780/specgate/internal/rules"
	"github.com/whiteye8780/specgate/internal/specdef"
)

// scaffoldValidWorkspace creates a fully passing spec workspace in t.TempDir().
func scaffoldValidWorkspace(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"specs/00_architecture/overview.md": `---
id: arch-overview
status: review
profile: standard
---

# System Overview

## Purpose
Manage team tasks cleanly.

## Non-Goals
- Native mobile apps in v1
- Offline sync

## System Boundary
` + "```mermaid\nC4Context\n  Person(user, \"User\")\n  System(app, \"TaskApp\")\n  Rel(user, app, \"Uses\")\n```" + `
`,
		"specs/00_architecture/ui-conventions.md": `---
id: arch-ui-conventions
status: review
profile: standard
---

# UI Conventions
Use shadcn/ui components.

## Visual & Craft Guardrails
- Color Discipline: Neutral surfaces with 1 primary accent.
- Anti-Patterns: Avoid uniform card wrapping and decorative gradients.
`,
		"specs/00_architecture/adr/0001-tech-stack.md": `# ADR 0001: Tech Stack
Decision: Use Go and React.
`,
		"specs/features/tasks/spec.md": `---
id: feat-tasks
status: mock-approved
profile: standard
---

# Tasks Feature

## Behavior
` + "```gherkin\nFeature: Task Management\n\n  Scenario: Create a task successfully\n    Given the user is on the task page\n    When the user enters title \"Write tests\" and submits\n    Then the task appears in the list\n\n  @error\n  Scenario: Reject empty title\n    Given the user is on the task page\n    When the user submits an empty title\n    Then a 400 validation error is shown\n```" + `

## State Transitions

| Current \ Action | Start | Complete |
| :--- | :--- | :--- |
| Todo | InProgress | 409 Conflict |
| InProgress | N/A | Done |
| Done | Forbidden | N/A |
`,
		"specs/features/tasks/ui.md": `---
id: feat-tasks-ui
status: mock-approved
profile: standard
---

# Tasks UI

## Screen Items & Actions

| Item | DataRef | Constraints | Action |
| :--- | :--- | :--- | :--- |
| Task Title | Task.title | Required, max 120 chars | Input text |
| Status Badge | Task.status | Enum: todo/done | Display only |
| Submit Button | - | Disabled while loading | POST /tasks |

## UI States

| State | Display / Behavior |
| :--- | :--- |
| Normal | Shows list of tasks |
| Empty | Shows empty state illustration and CTA |
| Loading | Shows skeleton rows |
| Error | Shows error banner with Retry button |
| Boundary | Truncates 120-char titles with ellipsis |
`,
		"specs/features/tasks/schema.yaml": `openapi: "3.1.0"
components:
  schemas:
    Task:
      type: object
      properties:
        id:
          type: string
        title:
          type: string
        status:
          type: string
`,
	})

	// Approve mock so dev stage also passes cleanly.
	featDir := filepath.Join(root, "specs/features/tasks")
	if _, _, err := mock.ApproveFeature(featDir, "initial approval"); err != nil {
		t.Fatalf("ApproveFeature failed: %v", err)
	}
	return root
}

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
}

func hasRule(diags []rules.Diagnostic, ruleID string) bool {
	for _, d := range diags {
		if d.RuleID == ruleID {
			return true
		}
	}
	return false
}

func TestValidWorkspacePassesAllStages(t *testing.T) {
	root := scaffoldValidWorkspace(t)
	cfg := config.Default()
	for _, stage := range specdef.AllowedStages {
		diags, err := rules.Lint(cfg, root, filepath.Join(root, "specs"), stage)
		if err != nil {
			t.Fatalf("stage %s returned error: %v", stage, err)
		}
		if len(diags) != 0 {
			t.Fatalf("stage %s expected 0 diagnostics, got %+v", stage, diags)
		}
	}
}

func TestAllCoreRulesTableDriven(t *testing.T) {
	tests := []struct {
		name         string
		ruleID       string
		stage        string
		mutate       func(t *testing.T, root string, cfg *config.Config)
		wantViolated bool
	}{
		// --- SG001 ---
		{
			name:         "SG001 OK: Non-Goals with bullet",
			ruleID:       specdef.RuleSG001,
			stage:        specdef.StageSpec,
			mutate:       func(t *testing.T, root string, cfg *config.Config) {},
			wantViolated: false,
		},
		{
			name:   "SG001 NG: Non-Goals heading missing",
			ruleID: specdef.RuleSG001,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/00_architecture/overview.md": "---\nid: arch-overview\nstatus: review\nprofile: standard\n---\n# Overview\n## Purpose\nOnly purpose.\n",
				})
			},
			wantViolated: true,
		},
		{
			name:   "SG001 NG: Non-Goals has no bullets",
			ruleID: specdef.RuleSG001,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/00_architecture/overview.md": "---\nid: arch-overview\nstatus: review\nprofile: standard\n---\n# Overview\n## Non-Goals\nJust a paragraph, no bullet.\n",
				})
			},
			wantViolated: true,
		},

		// --- SG002 ---
		{
			name:   "SG002 OK: TODO inside fenced code block and inline code is ignored",
			ruleID: specdef.RuleSG002,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/00_architecture/ui-conventions.md": "---\nid: arch-ui\nstatus: review\nprofile: standard\n---\nUse `TODO` as status enum.\n```txt\nTBD ??? 未定\n```\n",
				})
			},
			wantViolated: false,
		},
		{
			name:   "SG002 NG: TBD in prose",
			ruleID: specdef.RuleSG002,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/00_architecture/ui-conventions.md": "---\nid: arch-ui\nstatus: review\nprofile: standard\n---\nBreakpoint is TBD.\n",
				})
			},
			wantViolated: true,
		},
		{
			name:   "SG002 NG: 未定 in prose",
			ruleID: specdef.RuleSG002,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/00_architecture/ui-conventions.md": "---\nid: arch-ui\nstatus: review\nprofile: standard\n---\n配色は未定です。\n",
				})
			},
			wantViolated: true,
		},
		{
			name:   "SG002 NG: empty table cell",
			ruleID: specdef.RuleSG002,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/ui.md": `---
id: feat-tasks-ui
status: mock-approved
profile: standard
---
## Screen Items & Actions
| Item | DataRef | Constraints | Action |
| :--- | :--- | :--- | :--- |
| Task Title | Task.title | | Input |

## UI States
| State | Display / Behavior |
| :--- | :--- |
| Normal | ok |
| Empty | ok |
| Loading | ok |
| Error | ok |
| Boundary | ok |
`,
				})
			},
			wantViolated: true,
		},

		// --- SG003 ---
		{
			name:         "SG003 OK: ADR without frontmatter is allowed",
			ruleID:       specdef.RuleSG003,
			stage:        specdef.StageSpec,
			mutate:       func(t *testing.T, root string, cfg *config.Config) {},
			wantViolated: false,
		},
		{
			name:   "SG003 NG: missing frontmatter in ui-conventions.md",
			ruleID: specdef.RuleSG003,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/00_architecture/ui-conventions.md": "# No Frontmatter\n",
				})
			},
			wantViolated: true,
		},
		{
			name:   "SG003 NG: invalid status value",
			ruleID: specdef.RuleSG003,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/00_architecture/ui-conventions.md": "---\nid: arch-ui\nstatus: bogus\nprofile: standard\n---\n# UI\n",
				})
			},
			wantViolated: true,
		},

		// --- SG004 ---
		{
			name:         "SG004 OK: all 5 UI states defined",
			ruleID:       specdef.RuleSG004,
			stage:        specdef.StageSpec,
			mutate:       func(t *testing.T, root string, cfg *config.Config) {},
			wantViolated: false,
		},
		{
			name:   "SG004 NG: missing Boundary state",
			ruleID: specdef.RuleSG004,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/ui.md": `---
id: feat-tasks-ui
status: draft
profile: standard
---
## Screen Items & Actions
| Item | DataRef | Constraints | Action |
| :--- | :--- | :--- | :--- |
| Title | Task.title | Required | Input |

## UI States
| State | Display / Behavior |
| :--- | :--- |
| Normal | ok |
| Empty | ok |
| Loading | ok |
| Error | ok |
`,
				})
			},
			wantViolated: true,
		},

		// --- SG005 ---
		{
			name:   "SG005 OK: Japanese column aliases accepted",
			ruleID: specdef.RuleSG005,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/ui.md": `---
id: feat-tasks-ui
status: draft
profile: standard
---
## 画面項目・操作インベントリ
| 項目 | データ参照 | 制約 | 操作 |
| :--- | :--- | :--- | :--- |
| タスク名 | Task.title | 必須 | 入力 |

## UI5状態マトリクス
| 状態 | 表示・挙動 |
| :--- | :--- |
| Normal | 通常表示 |
| Empty | 空表示 |
| Loading | スケルトン |
| Error | エラーバナー |
| Boundary | 120文字省略 |
`,
				})
			},
			wantViolated: false,
		},
		{
			name:   "SG005 NG: missing Action column",
			ruleID: specdef.RuleSG005,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/ui.md": `---
id: feat-tasks-ui
status: draft
profile: standard
---
## Screen Items & Actions
| Item | DataRef | Constraints |
| :--- | :--- | :--- |
| Title | Task.title | Required |

## UI States
| State | Display |
| :--- | :--- |
| Normal | ok |
| Empty | ok |
| Loading | ok |
| Error | ok |
| Boundary | ok |
`,
				})
			},
			wantViolated: true,
		},

		// --- SG006 ---
		{
			name:   "SG006 OK: error expectation in Then step without @error tag",
			ruleID: specdef.RuleSG006,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/spec.md": "---\nid: feat-tasks\nstatus: draft\nprofile: standard\n---\n## Behavior\n```gherkin\nFeature: Tasks\n  Scenario: Happy\n    When user submits\n    Then item is saved\n  Scenario: Validation\n    When user submits blank\n    Then エラーメッセージが表示される\n```\n",
				})
			},
			wantViolated: false,
		},
		{
			name:   "SG006 NG: only 1 scenario",
			ruleID: specdef.RuleSG006,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/spec.md": "---\nid: feat-tasks\nstatus: draft\nprofile: standard\n---\n## Behavior\n```gherkin\nFeature: Tasks\n  @error\n  Scenario: Only one\n    When user fails\n    Then error shown\n```\n",
				})
			},
			wantViolated: true,
		},
		{
			name:   "SG006 NG: 2 scenarios but no error case",
			ruleID: specdef.RuleSG006,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/spec.md": "---\nid: feat-tasks\nstatus: draft\nprofile: standard\n---\n## Behavior\n```gherkin\nFeature: Tasks\n  Scenario: One\n    When user clicks\n    Then succeeds\n  Scenario: Two\n    When user clicks again\n    Then succeeds again\n```\n",
				})
			},
			wantViolated: true,
		},

		// --- SG007 ---
		{
			name:   "SG007 OK: no state table is allowed",
			ruleID: specdef.RuleSG007,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/spec.md": "---\nid: feat-tasks\nstatus: draft\nprofile: standard\n---\n## Behavior\n```gherkin\nFeature: Tasks\n  Scenario: One\n    Then ok\n  @error\n  Scenario: Two\n    Then error\n```\n",
				})
			},
			wantViolated: false,
		},
		{
			name:   "SG007 NG: ambiguous dash in state transition table",
			ruleID: specdef.RuleSG007,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/spec.md": "---\nid: feat-tasks\nstatus: draft\nprofile: standard\n---\n## Behavior\n```gherkin\nFeature: Tasks\n  Scenario: One\n    Then ok\n  @error\n  Scenario: Two\n    Then error\n```\n\n## State Transitions\n| State | Start |\n| :--- | :--- |\n| Todo | - |\n",
				})
			},
			wantViolated: true,
		},

		// --- SG008 ---
		{
			name:   "SG008 OK: JSON Schema with $defs accepted",
			ruleID: specdef.RuleSG008,
			stage:  specdef.StageMock,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/schema.yaml": "$schema: https://json-schema.org/draft/2020-12/schema\n$defs:\n  Task:\n    type: object\n    properties:\n      title:\n        type: string\n      status:\n        type: string\n",
				})
			},
			wantViolated: false,
		},
		{
			name:   "SG008 NG: invalid schema structure",
			ruleID: specdef.RuleSG008,
			stage:  specdef.StageMock,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/schema.yaml": "hello: world\n",
				})
			},
			wantViolated: true,
		},
		{
			name:   "SG008 OK: skipped in spec stage",
			ruleID: specdef.RuleSG008,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				_ = os.Remove(filepath.Join(root, "specs/features/tasks/schema.yaml"))
			},
			wantViolated: false,
		},

		// --- SG009 ---
		{
			name:         "SG009 OK: DataRef matches schema and '-' is skipped",
			ruleID:       specdef.RuleSG009,
			stage:        specdef.StageMock,
			mutate:       func(t *testing.T, root string, cfg *config.Config) {},
			wantViolated: false,
		},
		{
			name:   "SG009 NG: DataRef points to non-existent field",
			ruleID: specdef.RuleSG009,
			stage:  specdef.StageMock,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/ui.md": `---
id: feat-tasks-ui
status: mock-approved
profile: standard
---
## Screen Items & Actions
| Item | DataRef | Constraints | Action |
| :--- | :--- | :--- | :--- |
| Priority | Task.nonexistent | Required | Select |

## UI States
| State | Display |
| :--- | :--- |
| Normal | ok |
| Empty | ok |
| Loading | ok |
| Error | ok |
| Boundary | ok |
`,
				})
			},
			wantViolated: true,
		},

		// --- SG010 ---
		{
			name:         "SG010 OK: valid flowchart mermaid",
			ruleID:       specdef.RuleSG010,
			stage:        specdef.StageSpec,
			mutate:       func(t *testing.T, root string, cfg *config.Config) {},
			wantViolated: false,
		},
		{
			name:   "SG010 NG: empty mermaid block",
			ruleID: specdef.RuleSG010,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/00_architecture/ui-conventions.md": "---\nid: arch-ui\nstatus: review\nprofile: standard\n---\n```mermaid\n\n```\n",
				})
			},
			wantViolated: true,
		},
		{
			name:   "SG010 NG: invalid mermaid header",
			ruleID: specdef.RuleSG010,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/00_architecture/ui-conventions.md": "---\nid: arch-ui\nstatus: review\nprofile: standard\n---\n```mermaid\nnotADiagram A --> B\n```\n",
				})
			},
			wantViolated: true,
		},

		// --- SG011 ---
		{
			name:         "SG011 OK: approved and hash matches at dev stage",
			ruleID:       specdef.RuleSG011,
			stage:        specdef.StageDev,
			mutate:       func(t *testing.T, root string, cfg *config.Config) {},
			wantViolated: false,
		},
		{
			name:   "SG011 NG: ui.md modified after approval",
			ruleID: specdef.RuleSG011,
			stage:  specdef.StageDev,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				uiPath := filepath.Join(root, "specs/features/tasks/ui.md")
				data, _ := os.ReadFile(uiPath)
				_ = os.WriteFile(uiPath, append(data, []byte("\nExtra unapproved change.\n")...), 0o644)
			},
			wantViolated: true,
		},
		{
			name:   "SG011 NG: triggered at spec stage when frontmatter status is ready-for-dev",
			ruleID: specdef.RuleSG011,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				_ = os.Remove(filepath.Join(root, "specs/features/tasks/mock-approved.yaml"))
				writeFiles(t, root, map[string]string{
					"specs/features/tasks/spec.md": "---\nid: feat-tasks\nstatus: ready-for-dev\nprofile: standard\n---\n## Behavior\n```gherkin\nFeature: Tasks\n  Scenario: One\n    Then ok\n  @error\n  Scenario: Two\n    Then error\n```\n",
				})
			},
			wantViolated: true,
		},

		// --- SG012 ---
		{
			name:         "SG012 OK: ADR file exists",
			ruleID:       specdef.RuleSG012,
			stage:        specdef.StageSpec,
			mutate:       func(t *testing.T, root string, cfg *config.Config) {},
			wantViolated: false,
		},
		{
			name:   "SG012 NG: no ADR files",
			ruleID: specdef.RuleSG012,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				_ = os.Remove(filepath.Join(root, "specs/00_architecture/adr/0001-tech-stack.md"))
			},
			wantViolated: true,
		},

		// --- SG013 ---
		{
			name:         "SG013 OK: Visual & Craft Guardrails with bullet",
			ruleID:       specdef.RuleSG013,
			stage:        specdef.StageSpec,
			mutate:       func(t *testing.T, root string, cfg *config.Config) {},
			wantViolated: false,
		},
		{
			name:   "SG013 NG: missing Visual & Craft Guardrails",
			ruleID: specdef.RuleSG013,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/00_architecture/ui-conventions.md": "---\nid: arch-ui\nstatus: review\nprofile: standard\n---\n# UI Conventions\nOnly component library.\n",
				})
			},
			wantViolated: true,
		},
		{
			name:   "SG013 NG: Visual & Craft Guardrails has no bullets",
			ruleID: specdef.RuleSG013,
			stage:  specdef.StageSpec,
			mutate: func(t *testing.T, root string, cfg *config.Config) {
				writeFiles(t, root, map[string]string{
					"specs/00_architecture/ui-conventions.md": "---\nid: arch-ui\nstatus: review\nprofile: standard\n---\n# UI Conventions\n## Visual & Craft Guardrails\nParagraph only, no bullets.\n",
				})
			},
			wantViolated: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := scaffoldValidWorkspace(t)
			cfg := config.Default()
			tc.mutate(t, root, cfg)

			diags, err := rules.Lint(cfg, root, filepath.Join(root, "specs"), tc.stage)
			if err != nil {
				t.Fatalf("Lint returned unexpected error: %v", err)
			}
			got := hasRule(diags, tc.ruleID)
			if got != tc.wantViolated {
				t.Errorf("rule %s violated=%v, want %v (diags: %+v)", tc.ruleID, got, tc.wantViolated, diags)
			}
		})
	}
}

func TestRuleSeverityOverride(t *testing.T) {
	root := scaffoldValidWorkspace(t)
	_ = os.Remove(filepath.Join(root, "specs/00_architecture/adr/0001-tech-stack.md"))

	cfg := config.Default()
	cfg.Rules[specdef.RuleSG012] = specdef.SeverityOff
	diags, err := rules.Lint(cfg, root, filepath.Join(root, "specs"), specdef.StageSpec)
	if err != nil {
		t.Fatalf("Lint error: %v", err)
	}
	if hasRule(diags, specdef.RuleSG012) {
		t.Fatalf("expected SG012 to be suppressed when set to off, got %+v", diags)
	}

	cfg.Rules[specdef.RuleSG012] = specdef.SeverityError
	diags, err = rules.Lint(cfg, root, filepath.Join(root, "specs"), specdef.StageSpec)
	if err != nil {
		t.Fatalf("Lint error: %v", err)
	}
	if len(diags) != 1 || diags[0].Severity != specdef.SeverityError {
		t.Fatalf("expected SG012 severity=error, got %+v", diags)
	}
}

func TestLiteProfileInSpecMD(t *testing.T) {
	root := scaffoldValidWorkspace(t)
	// Remove ui.md and embed UI sections inside spec.md.
	_ = os.Remove(filepath.Join(root, "specs/features/tasks/ui.md"))
	writeFiles(t, root, map[string]string{
		"specs/features/tasks/spec.md": `---
id: feat-tasks
status: mock-approved
profile: lite
---

# Tasks (Lite)

## Behavior
` + "```gherkin\nFeature: Tasks\n  Scenario: Create\n    When user submits\n    Then task is created\n  @error\n  Scenario: Empty title\n    When user submits empty\n    Then 400 error is returned\n```" + `

## Screen Items & Actions

| Item | DataRef | Constraints | Action |
| :--- | :--- | :--- | :--- |
| Title | Task.title | Required | Input |

## UI States

| State | Display / Behavior |
| :--- | :--- |
| Normal | Shows tasks |
| Empty | Empty state |
| Loading | Skeleton |
| Error | Error banner |
| Boundary | Ellipsis |
`,
	})
	if _, _, err := mock.ApproveFeature(filepath.Join(root, "specs/features/tasks"), "lite approval"); err != nil {
		t.Fatalf("ApproveFeature lite: %v", err)
	}

	diags, err := rules.Lint(config.Default(), root, filepath.Join(root, "specs"), specdef.StageDev)
	if err != nil {
		t.Fatalf("Lint error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("expected 0 diagnostics for valid lite profile, got %+v", diags)
	}
}
