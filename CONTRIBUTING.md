# Contributing to SpecGate

Thank you for your interest in contributing to SpecGate!

## Core Design Principles

1. **Deterministic & Zero-LLM**: All lint rules must be deterministic, fast, and offline. Do not add LLM calls or non-deterministic heuristics.
2. **Standard Notation Only**: Do not invent proprietary DSLs. Rely on standard Markdown, YAML frontmatter, OpenAPI 3.1 / JSON Schema, Gherkin, and Mermaid.
3. **Single Source of Truth**: Any heading, column name, alias, or frontmatter key expected by a rule MUST be defined in `internal/specdef/specdef.go` and referenced by both `internal/template` and `internal/rules`.
4. **AST / Structured Parsing**: Prefer AST (`yuin/goldmark`) and structured YAML (`gopkg.in/yaml.v3`) parsing over brittle regular expressions.
5. **Minimal Permissive Dependencies**: Keep third-party dependencies minimal and restricted to MIT, BSD, or Apache-2.0 licenses.

## Local Development

```bash
# Run all unit and E2E tests
go test -count=1 -v ./...

# Run static analysis
go vet ./...

# Build binary and dogfood against the reference example
go build -o ./specgate ./cmd/specgate
./specgate lint examples/task-manager --stage dev --strict
```

## Adding or Modifying a Rule

1. Register rule metadata and shared constants in `internal/specdef/specdef.go`.
2. Implement the rule check in `internal/rules/rules.go` and wire it in `internal/rules/engine.go`.
3. Add both **NG (violation detected)** and **OK (no false positive)** table-driven test cases in `internal/rules/rules_test.go`.
4. Ensure generated templates in `internal/template/template.go` pass the new rule out of the box.

## Pull Request Checklist

- [ ] `go test -count=1 ./...` passes
- [ ] `go vet ./...` passes
- [ ] `examples/task-manager` passes `specgate lint --stage dev --strict`
- [ ] Documentation in `README.md` is updated if CLI flags or rules changed
