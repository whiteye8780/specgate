# SpecGate (`specgate`)

A deterministic quality-gate CLI that catches specification gaps, missing UI states, schema mismatches, and unapproved UI changes **before** coding begins—preventing UI rework and AI coding hallucinations.

Built in Go as a single dependency-free binary. No proprietary DSL, no LLM calls, no source-code AST lock-in: just standard Markdown tables, YAML frontmatter, OpenAPI 3.1 / JSON Schema, Gherkin, and Mermaid.

---

## Why SpecGate?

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

You can also download prebuilt archives directly from [GitHub Releases](https://github.com/whiteye8780/specgate/releases).

### Install via Go (Go 1.22+)

```bash
go install github.com/whiteye8780/specgate/cmd/specgate@latest
```

### Build from Source

```bash
git clone https://github.com/whiteye8780/specgate.git
cd specgate
make install   # installs to ~/.local/bin/specgate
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
| `specgate lint [target] [--stage spec\|mock\|dev] [--strict] [--format text\|json\|sarif]` | Validate specs against core rules. Exits `1` on errors (or warnings with `--strict`), `0` otherwise. |
| `specgate approve-mock <slug> [--note "..."]` | Hash `ui.md` (or `spec.md` in `lite`) with SHA-256 and record approval in `mock-approved.yaml`. |
| `specgate bundle <slug> [--out <path>] [--tokens]` | Output a minimal single-Markdown context bundle (`00_architecture/` summary + `<slug>` files) for AI agents. |
| `specgate sync-rules [--target gemini\|agents\|claude\|cursor\|all]` | Idempotently generate/update `GEMINI.md`, `AGENTS.md`, `CLAUDE.md`, and `.cursor/rules/specgate.mdc`. |

---

## Core Linter Rules (`SG001`–`SG013`)

Every rule severity (`error`, `warn`, `off`) can be overridden in `specgate.yaml`.

| ID | Default | Stage | Check |
| :--- | :--- | :--- | :--- |
| `SG001` | `error` | all | `overview.md` contains `## Non-Goals` with at least 1 bullet item |
| `SG002` | `error` | all | No undecided tokens (`TBD`, `TODO`, `???`, `未定`) or empty table cells (code blocks excluded) |
| `SG003` | `error` | all | Required YAML frontmatter (`id`, `status`, `profile`) exists with allowed values |
| `SG004` | `error` | all | UI States matrix defines all configured `ui_states` (`Normal`, `Empty`, `Loading`, `Error`, `Boundary`) |
| `SG005` | `error` | all | Screen Items & Actions table has required columns (`Item`, `DataRef`, `Constraints`, `Action` or JP aliases) and ≥ 1 row |
| `SG006` | `error` | all | `spec.md` ` ```gherkin ` block has ≥ 2 scenarios including ≥ 1 error case (`@error` or error expectation) |
| `SG007` | `error` | all | If a State Transitions table exists, all cells specify a target state or explicit prohibition (`N/A`, `409`, `Forbidden`, etc.) |
| `SG008` | `error` | `mock`, `dev` | `schema.yaml` is valid YAML and parseable as OpenAPI 3.x (`components.schemas`) or JSON Schema (`properties`/`$defs`) |
| `SG009` | `error` | `mock`, `dev` | `DataRef` (`Model.field`) in Screen Items table exists in `schema.yaml` (`-`/`none`/`N/A` skipped) |
| `SG010` | `warn` | all | ` ```mermaid ` blocks are non-empty and start with a valid Mermaid diagram declaration |
| `SG011` | `error` | `dev` (or `status: ready-for-dev`) | `mock-approved.yaml` has `approved: true` and `ui_sha256` matches current `ui.md` (or `spec.md` in `lite`) |
| `SG012` | `warn` | all | `specs/00_architecture/adr/` contains at least 1 `.md` file |
| `SG013` | `warn` | all | `ui-conventions.md` defines `## Visual & Craft Guardrails` (Color, Typography/Spacing, Anti-Patterns) |

See [`examples/task-manager/`](examples/task-manager/) for a complete passing reference project and [`.github/workflows/specgate-example.yml`](.github/workflows/specgate-example.yml) for PR CI integration.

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

# 6. AI エージェントへ渡す最小コンテキストを結合＆ルールファイルを同期
specgate bundle task-board --out /tmp/task-board-context.md --tokens
specgate sync-rules --target all
```

---

## License

MIT License — see [LICENSE](LICENSE).
