# SpecGate (`specgate`)

[![CI](https://github.com/whiteye8780/specgate/actions/workflows/ci.yml/badge.svg)](https://github.com/whiteye8780/specgate/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/whiteye8780/specgate)](https://github.com/whiteye8780/specgate/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/whiteye8780/specgate)](https://goreportcard.com/report/github.com/whiteye8780/specgate)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A deterministic quality-gate CLI that catches specification gaps, missing UI states, schema mismatches, and unapproved UI changes **before** coding begins—preventing UI rework and AI coding hallucinations.

Built in Go as a single static binary with zero runtime dependencies. No proprietary DSL, no LLM calls, no source-code AST lock-in: just standard Markdown tables, YAML frontmatter, OpenAPI 3.1 / JSON Schema, Gherkin, and Mermaid.

---

## Why SpecGate?

> **Side benefit for AI coding:** Because structural constraints and state coverage are enforced deterministically by the CLI rather than relying on massive system prompts, you don't need frontier/heavyweight models to get reliable results—even lightweight models perform well within these guardrails.

When AI agents or engineers implement directly from loose prose specs, three failure modes repeat:

1. **Missing UI States**: Only the happy path is built; `Empty`, `Loading`, `Error`, and `Boundary` states are guessed or omitted.
2. **Schema Drift & Hallucinated Fields**: UI tables reference `Order.missing_field` that does not exist in `schema.yaml`.
3. **Unapproved UI Rework**: `ui.md` changes after stakeholder review, or production code starts before the mock is signed off.

### Before & After Example

Running `specgate lint --stage dev` against an incomplete spec immediately pinpoints every gap with exact file paths, line numbers, rule IDs, and fix hints:

```text
$ specgate lint testdata/invalid --stage dev
specs/00_architecture/overview.md:1 [ERROR] SG001: missing `## Non-Goals` section in overview.md
  hint: Add a `## Non-Goals` heading with at least one bullet item listing explicit out-of-scope items.
specs/00_architecture/overview.md:3 [ERROR] SG003: invalid frontmatter `status`: "invalid-status"
  hint: Use one of: draft, review, mock-approved, ready-for-dev, done.
specs/00_architecture/overview.md:10 [ERROR] SG002: undecided placeholder "TBD" found
  hint: Replace undecided placeholders with concrete decisions before proceeding.
specs/features/broken-checkout/mock-approved.yaml:1 [ERROR] SG011: UI spec changed since mock approval (recorded "0000...0000", actual "7147...2455")
  hint: Re-review the updated mock and run `specgate approve-mock broken-checkout`.
specs/features/broken-checkout/spec.md:10 [ERROR] SG006: expected at least 2 Gherkin scenarios, found 1
  hint: Add both happy-path and error-path scenarios in the ```gherkin block.
specs/features/broken-checkout/spec.md:22 [ERROR] SG007: ambiguous or empty state transition cell in column "Pay" ("-")
  hint: Specify a target state name or an explicit prohibition such as `N/A`, `409`, or `Forbidden`.
specs/features/broken-checkout/ui.md:13 [ERROR] SG009: DataRef "Order.missing_field" does not exist in schema.yaml
  hint: Define the model/field in schema.yaml or fix the DataRef name to match.
specs/features/broken-checkout/ui.md:18 [ERROR] SG004: UI States matrix is missing required state(s): Error, Boundary
  hint: Add a row for each missing UI state in the UI States table.

Summary: 10 error(s), 2 warning(s)
# Exit Code: 1
```

Once resolved and approved with `specgate approve-mock`:

```text
$ specgate lint examples/task-manager --stage dev --strict
SpecGate: 0 issues found.
# Exit Code: 0
```

---

## Installation

### Quick Install (Linux / macOS, no Go required)

```bash
curl -fsSL https://raw.githubusercontent.com/whiteye8780/specgate/main/scripts/install.sh | sh
```

### Quick Install (Windows PowerShell, no Go required)

```powershell
irm https://raw.githubusercontent.com/whiteye8780/specgate/main/scripts/install.ps1 | iex
```

You can also download prebuilt archives directly from [GitHub Releases](https://github.com/whiteye8780/specgate/releases).

### Install via Go (Go 1.23+)

```bash
go install github.com/whiteye8780/specgate/cmd/specgate@latest
```

### Build from Source

```bash
git clone https://github.com/whiteye8780/specgate.git
cd specgate
make install   # installs to ~/.local/bin/specgate
```

### Run with Docker

```bash
docker build -t specgate .
docker run --rm -v "$PWD:/workspace:ro" specgate lint --stage dev
```

## Quick Start

```bash
# 1. Initialize project (generates specgate.yaml and specs/00_architecture/)
specgate init --profile standard --ui shadcn

# 2. Scaffold a new feature slice
specgate new task-board

# 3. Validate specs, UI 5-state matrix, and schema.yaml
specgate lint --stage mock

# 4. Record mock approval (saves SHA-256 of ui.md to mock-approved.yaml)
specgate approve-mock task-board --note "Approved by PM & tech lead"

# 5. Pre-dev gate (must pass with 0 errors before coding)
specgate lint --stage dev

# 6. Bundle minimal context & sync agent rules/skills
specgate bundle task-board --out /tmp/task-board-context.md --tokens
specgate sync-rules --target all --with-skills
```

---

## Managed Directory Layout

```text
.
├── specgate.yaml
└── specs/
    ├── 00_architecture/
    │   ├── overview.md              # Purpose, Non-Goals, System Boundary (C4)
    │   ├── ui-conventions.md        # UI library constraints, layout, responsive targets
    │   └── adr/
    │       └── 0001-tech-stack.md   # Initial architecture decision record
    └── features/
        └── <feature-slug>/
            ├── spec.md              # Gherkin behavior + State Transitions table
            ├── ui.md                # Screen Items & Actions + UI 5-State Matrix (merged into spec.md in lite profile)
            ├── mock-approved.yaml   # Mock approval record (approved, approved_at, ui_sha256, note)
            └── schema.yaml          # OpenAPI 3.1 fragment or JSON Schema
```

---

## CLI Commands

| Command | Description |
| :--- | :--- |
| `specgate init [--profile lite\|standard] [--ui shadcn\|mui\|tailwind\|custom] [--force]` | Scaffold `specgate.yaml` and `specs/00_architecture/` templates (won't overwrite without `--force`). |
| `specgate new <slug> [--profile lite\|standard] [--no-state-table] [--force]` | Create a new feature slice under `specs/features/<slug>/`. |
| `specgate lint [target] [--stage spec\|mock\|dev] [--strict] [--format text\|json\|sarif]` | Validate specs against core rules. Exits `0` on pass, `1` on lint violations, `2` on usage/config errors. |
| `specgate approve-mock <slug> [--note "..."]` | Hash `ui.md` (or `spec.md` in `lite`) with SHA-256 and record approval in `mock-approved.yaml`. |
| `specgate bundle <slug> [--out <path>] [--tokens]` | Output a minimal single-Markdown context bundle (`00_architecture/` summary + `<slug>` files) for AI agents. |
| `specgate sync-rules [--target gemini\|agents\|claude\|cursor\|all] [--with-skills]` | Idempotently generate/update `GEMINI.md`, `AGENTS.md`, `CLAUDE.md`, and `.cursor/rules/specgate.mdc` (and optionally sync the bundled `specgate-workflow` skill). |
| `specgate sync-skills [--target gemini\|agents\|claude\|cursor\|all]` | Idempotently write the bundled [`specgate-workflow` skill](skills/specgate-workflow/SKILL.md) into `.gemini/`, `.agents/`, `.claude/`, and `.cursor/` skill directories. |

### Exit Codes

| Code | Meaning |
| :--- | :--- |
| `0` | Success (no errors; warnings allowed unless `--strict` is set) |
| `1` | Lint violations found (`error` diagnostics, or `warn` with `--strict`) |
| `2` | CLI usage error, invalid `specgate.yaml`, or runtime I/O failure |

---

## Configuration (`specgate.yaml`)

Unknown keys in `specgate.yaml` are rejected to catch typos early.

```yaml
version: 1            # Required config schema version (must be 1)
specs_dir: specs      # Root directory for specs (default: specs)
profile: standard     # Default profile for new features: standard | lite
ui: shadcn            # UI convention preset: shadcn | mui | tailwind | custom
ui_states:            # Required rows in UI States matrix (SG004)
  - Normal
  - Empty
  - Loading
  - Error
  - Boundary
rules:                # Optional per-rule severity overrides: error | warn | off
  SG010: warn
  SG012: warn
```

---

## Core Linter Rules (`SG001`–`SG013`)

Every rule severity (`error`, `warn`, `off`) can be overridden in `specgate.yaml`.

| ID | Default | Stage | Check |
| :--- | :--- | :--- | :--- |
| [`SG001`](docs/rules/SG001.md) | `error` | all | `overview.md` contains `## Non-Goals` with at least 1 bullet item |
| [`SG002`](docs/rules/SG002.md) | `error` | all | No undecided tokens (`TBD`, `TODO`, `???`, `未定`) or empty table cells (code blocks excluded) |
| [`SG003`](docs/rules/SG003.md) | `error` | all | Required YAML frontmatter (`id`, `status`, `profile`) exists with allowed values |
| [`SG004`](docs/rules/SG004.md) | `error` | all | UI States matrix defines all configured `ui_states` (`Normal`, `Empty`, `Loading`, `Error`, `Boundary`) |
| [`SG005`](docs/rules/SG005.md) | `error` | all | Screen Items & Actions table has required columns (`Item`, `DataRef`, `Constraints`, `Action` or JP aliases) and ≥ 1 row |
| [`SG006`](docs/rules/SG006.md) | `error` | all | `spec.md` ` ```gherkin ` block has ≥ 2 scenarios including ≥ 1 error case (`@error` or error expectation) |
| [`SG007`](docs/rules/SG007.md) | `error` | all | If a State Transitions table exists, all cells specify a target state or explicit prohibition (`N/A`, `409`, `Forbidden`, etc.) |
| [`SG008`](docs/rules/SG008.md) | `error` | `mock`, `dev` | `schema.yaml` is valid YAML and parseable as OpenAPI 3.x (`components.schemas`) or JSON Schema (`properties`/`$defs`) |
| [`SG009`](docs/rules/SG009.md) | `error` | `mock`, `dev` | `DataRef` (`Model.field`) in Screen Items table exists in `schema.yaml` (`-`/`none`/`N/A` skipped) |
| [`SG010`](docs/rules/SG010.md) | `warn` | all | ` ```mermaid ` blocks are non-empty and start with a valid Mermaid diagram declaration |
| [`SG011`](docs/rules/SG011.md) | `error` | `dev` (or `status: ready-for-dev`) | `mock-approved.yaml` has `approved: true` and `ui_sha256` matches normalized body of `ui.md` (or `spec.md` in `lite`) |
| [`SG012`](docs/rules/SG012.md) | `warn` | all | `specs/00_architecture/adr/` contains at least 1 `.md` file |
| [`SG013`](docs/rules/SG013.md) | `warn` | all | `ui-conventions.md` defines `## Visual & Craft Guardrails` (Color, Typography/Spacing, Anti-Patterns) |

See [`examples/task-manager/`](examples/task-manager/) for a complete passing reference project and [`examples/workflows/specgate.yml`](examples/workflows/specgate.yml) for PR CI integration.

### Mock Approval Scope & Limitations (`SG011`)

- `ui_sha256` hashes the Markdown body after normalizing line endings (`CRLF` -> `LF`) and stripping leading YAML frontmatter, so updating `status: ready-for-dev` does not invalidate an approved mock.
- `SG011` is a **workflow hygiene check**, not a security boundary: any collaborator can re-run `specgate approve-mock`, and `schema.yaml` is not hashed. Use `CODEOWNERS` and PR branch protection on `mock-approved.yaml` when strict sign-off is required.

### AI Agent Rules (`specgate sync-rules`)

`specgate sync-rules` idempotently injects a `<!-- specgate:start -->` ... `<!-- specgate:end -->` block into `GEMINI.md`, `AGENTS.md`, `CLAUDE.md`, and `.cursor/rules/specgate.mdc` at the project root. The injected policy instructs coding agents to:

1. Never invent undocumented fields, states, or behaviors.
2. Clarify ambiguous specs with structured options and trade-offs.
3. Implement all 5 UI states (`Normal`, `Empty`, `Loading`, `Error`, `Boundary`).
4. Present human-readable mock previews for review (without exposing CLI gate internals).
5. Run `specgate lint --stage dev` silently and reach 0 errors before coding.
6. Run deterministic static analysis, type checks, and tests after coding.
7. Isolate scope: record unrelated feature ideas in `TASKS.md` instead of mixing them into bugfixes.
8. Follow `Visual & Craft Guardrails` in `ui-conventions.md`.

### Bundled Agent Skill (`specgate sync-skills`)

For an end-to-end step-by-step workflow (Bootstrap → Spec & Mock Gate → Human Mock Review & Dev Gate → `bundle` / Spec-to-TDD / 5-State Implementation / Verification), sync the bundled [`skills/specgate-workflow/SKILL.md`](skills/specgate-workflow/SKILL.md) into your agent's skill directory:

```bash
specgate sync-skills --target all
# Or sync both rules and skills in one command:
specgate sync-rules --target all --with-skills
```

### Recommended Companion Skills (Optional)

SpecGate has zero runtime dependencies and works standalone as a deterministic **specification quality gate** (*What* to build). For teams using AI coding agents, pairing SpecGate with optional workflow or design skills covers the rest of the lifecycle (*How* to build):

| Layer | Role | Tool / Skill |
| :--- | :--- | :--- |
| **Spec Quality Gate** | Deterministic validation of specs, UI 5-state coverage, schemas, and mock sign-off before coding | **SpecGate** (this CLI) |
| **Execution Workflow** | Disciplined task breakdown, TDD, subagent execution, and verification-before-completion | [Superpowers (`obra/superpowers`)](https://github.com/obra/superpowers) |
| **UI / Visual Craft** | Dedicated UI/UX design guidance paired with `ui-conventions.md` (`Visual & Craft Guardrails`) | Optional UI/UX skills (e.g., UI/UX Pro Max, Taste, Stitch) |

> **Tip**: Run `specgate bundle <slug>` to pass only the minimal slice context to your coding agent or subagents during implementation.

### JSON Output Schema (`--format json`)

```json
{
  "summary": { "errors": 0, "warnings": 0, "total": 0 },
  "diagnostics": [
    {
      "file": "specs/features/example/ui.md",
      "line": 12,
      "severity": "error",
      "rule_id": "SG009",
      "message": "...",
      "hint": "..."
    }
  ]
}
```

### CI / GitHub Action & pre-commit

Use the reusable GitHub Action in your workflow:

```yaml
- uses: whiteye8780/specgate@v0
  with:
    stage: dev
    sarif-file: specgate.sarif
```

Or add to `.pre-commit-config.yaml`:

```yaml
- repo: https://github.com/whiteye8780/specgate
  rev: v0.2.0
  hooks:
    - id: specgate-lint
```

---

## 日本語クイックスタート

SpecGate は、Markdown 表・YAML フロントマター・OpenAPI/JSON Schema・Gherkin・Mermaid で書かれた設計書を決定論的に検証し、**「UI 手戻り」と「AI 実装時のハルシネーション」を実装前に機械的に防ぐ** OSS CLI ツールです。

```bash
# 1. プロジェクト初期化（specgate.yaml と specs/00_architecture/ を生成）
specgate init --profile standard --ui shadcn

# 2. 機能スライスのテンプレートを作成
specgate new task-board

# 3. 仕様書・UI5状態・schema.yaml を記述して検証
specgate lint --stage mock

# 4. モック承認を記録（ui.md の SHA-256 を mock-approved.yaml へ保存）
specgate approve-mock task-board --note "PM・テックリード合意済み"

# 5. 実装着手前ゲート（エラー0件で合格）
specgate lint --stage dev

# 6. AI エージェントへ渡す最小コンテキストを結合＆ルール・専用スキルを同期
specgate bundle task-board --out /tmp/task-board-context.md --tokens
specgate sync-rules --target all --with-skills
```

> **併用おすすめの外部スキル（任意）**: SpecGate は実装前の「仕様品質ゲート」に特化しています。実装フェーズのタスク分解・TDD・サブエージェント運用・完了前検証まで規律を徹底したい場合は、[Superpowers (`obra/superpowers`)](https://github.com/obra/superpowers) などのエージェントスキルとの併用がおすすめです。

---

## Versioning & License

SpecGate follows [Semantic Versioning](https://semver.org/). Prior to `v1.0.0`, minor releases (`0.x.0`) may introduce breaking changes to rule defaults or hash formats, documented in [CHANGELOG.md](CHANGELOG.md).

MIT License — see [LICENSE](LICENSE) and [THIRD_PARTY_LICENSES](THIRD_PARTY_LICENSES).
