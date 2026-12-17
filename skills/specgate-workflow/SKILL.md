---
name: specgate-workflow
description: End-to-end SpecGate workflow for AI coding agents. Use when designing, specifying, reviewing mocks, or implementing features in a SpecGate-managed repository (or when asked to design and develop following SpecGate). Enforces specgate init/new, option-first clarification, 5 UI states, human mock approval, specgate lint gates, bundle-scoped implementation, Spec-to-TDD from Gherkin, and deterministic code verification.
---

# SpecGate Workflow

Follow this end-to-end workflow whenever designing or implementing a feature with SpecGate. Do not skip gates or start writing production code before `specgate lint --stage dev` passes with 0 errors.

## Phase 0: Bootstrap & Architecture Context

1. Check whether `specgate.yaml` exists at the repository root.
   - If missing, confirm the desired profile (`standard` or `lite`) and UI preset (`shadcn`, `mui`, `tailwind`, or `custom`) with the user using concise options + Pros/Cons, then run:
     ```bash
     specgate init --profile <profile> --ui <ui>
     ```
2. Inspect `specs/00_architecture/overview.md`, `specs/00_architecture/ui-conventions.md`, and `specs/00_architecture/adr/`.
   - Fill any placeholder (`TBD`, `TODO`, `???`, `未定`) before proceeding.
   - In an existing codebase, read the repository structure first so `overview.md`, `ui-conventions.md`, and `adr/0001-tech-stack.md` reflect reality.

## Phase 1: Feature Spec & Mock Gate

1. Create a feature slice (kebab-case slug):
   ```bash
   specgate new <slug>
   ```
2. **Option-First Clarification (No Guessing)**:
   - Never invent undocumented fields, states, or behaviors.
   - When requirements, edge cases, or trade-offs are ambiguous, present each option's **Pros, Cons, and downstream impact** first, then ask the user to choose (recommended option first).
3. Complete the slice files under `specs/features/<slug>/`:
   - `spec.md`: Gherkin scenarios (at least 2 scenarios including at least 1 `@error` / failure case) and State Transitions table (no empty/ambiguous cells; use explicit target state or `N/A` / `409` / `Forbidden`).
   - `ui.md` (or merged into `spec.md` in `lite` profile):
     - `Screen Items & Actions` table with valid `DataRef` (`Model.field`) matching `schema.yaml`.
     - `UI States` matrix covering all configured states (`Normal`, `Empty`, `Loading`, `Error`, `Boundary`).
   - `schema.yaml`: Valid OpenAPI 3.x (`components.schemas`) or JSON Schema (`properties`/`$defs`) defining every referenced `Model.field`.
4. Run the mock-stage gate silently and fix every error:
   ```bash
   specgate lint --stage mock
   ```
   - Surface only actionable design gaps to the user (never raw gate mechanics).
   - If a `WARN` appears, resolve it with the user or configure the rule severity in `specgate.yaml` if not applicable.

## Phase 2: Human Mock Review & Dev Gate

1. Present a **human-readable UI mock/preview** or plain-language summary of the screen, interactions, and all 5 UI states (`Normal`, `Empty`, `Loading`, `Error`, `Boundary`).
   - Do **not** ask the user to run `specgate approve-mock` or inspect `mock-approved.yaml` unless they explicitly manage sign-off via PR/CODEOWNERS.
2. Only **after** the user approves the mock, record the approval yourself:
   ```bash
   specgate approve-mock <slug> --note "Approved by user"
   ```
3. Run the pre-implementation gate and confirm **0 errors** before touching application code:
   ```bash
   specgate lint --stage dev
   ```

## Phase 3: Slice Implementation & Verification

1. **Minimize Context with `bundle`**:
   - Generate or read the minimal slice context so implementation (or delegated subagents) stays focused on the approved contract:
     ```bash
     specgate bundle <slug> --tokens
     ```
2. **Spec-to-TDD**:
   - Translate the Gherkin scenarios in `spec.md` (both happy-path and error-path) and the boundary conditions in `ui.md` into automated tests first, or alongside each implementation unit.
3. **Implement All 5 UI States & Visual Craft**:
   - Implement `Normal`, `Empty`, `Loading`, `Error`, and `Boundary` states faithfully as documented.
   - Follow `Visual & Craft Guardrails` in `specs/00_architecture/ui-conventions.md` (and any dedicated UI/UX design skills installed in the workspace).
4. **Deterministic Verification (No LLM-Only Review)**:
   - Run the project's deterministic static analysis, type checks, and test suites for the target stack (e.g., `go vet` + `go test`, `tsc` + `eslint` + tests, `ruff` + `mypy` + `pytest`, `cargo clippy` + `cargo test`).
   - Report completion only after observing passing command outputs.

## Guardrails

- **Scope Isolation**: If a new feature idea comes up during a bugfix or unrelated slice, do **not** mix it into the current change. Record it in `TASKS.md` as a follow-up item and recommend starting a separate `specgate new <slug>` slice after verifying the current work.
- **Keep Specs and Code Aligned**: If implementation reveals a required UI or schema change, update `ui.md`/`schema.yaml`, re-confirm with the user, re-run `specgate approve-mock <slug>`, and re-verify `specgate lint --stage dev`.
