# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.3.0] - 2026-12-17

### Added
- Structured logging subsystem (`internal/logging`) using Go standard library `log/slog` with strict `stderr`-only output to keep `stdout` (`text`/`json`/`sarif`/`bundle`) clean.
- Global CLI flags `--log-level` (`error|warn|info|debug`), `--log-format` (`text|json`), `--verbose` (`-v`), `--quiet` (`-q`), and environment variables `SPECGATE_LOG_LEVEL` / `SPECGATE_LOG_FORMAT`.
- `rules.LintWithLogger` for debug-level scope and evaluation logging while preserving `rules.Lint` compatibility.
- Panic recovery (`recover()`) in `cli.Execute()` returning exit code `2` safely (printing stack traces only in `--verbose` / `debug` mode), plus sentinel error classification (`ErrKindConfig`, `ErrKindValidation`, `ErrKindIO`).

## [0.2.0] - 2026-12-17

### Added
- Slug validation (`^[a-z0-9][a-z0-9-]*$`) across `new`, `approve-mock`, and `bundle` to prevent path traversal.
- SHA-256 checksum verification in `scripts/install.sh` using `checksums.txt`, plus Windows PowerShell installer (`scripts/install.ps1`).
- Multi-stage, multi-arch `Dockerfile` (`gcr.io/distroless/static:nonroot`) and `.dockerignore`.
- Package manager manifest templates (`packaging/homebrew/`, `packaging/scoop/`, `packaging/winget/`) and `docs/packaging.md`.
- Standardized dev environment configs (`.devcontainer/devcontainer.json`, `mise.toml`).
- `THIRD_PARTY_LICENSES` bundle for distributed binaries.
- Strict `specgate.yaml` validation (`KnownFields(true)` and `version` check).
- Distinct CLI exit codes: `0` (pass), `1` (lint violations), `2` (usage/config/runtime errors).
- SARIF `driver.version`, `driver.informationUri`, `rules[].helpUri`, and `uriBaseId: "%SRCROOT%"`.
- Unit tests across `specdef`, `config`, `mock`, `bundle`, `reporter`, `template`, and `parser` packages (including UTF-8 BOM and `CR`/`CRLF` edge cases).
- Reusable GitHub Action (`action.yml`, Unix + Windows runners pinned to `github.action_path`), `.pre-commit-hooks.yaml`, `.goreleaser.yaml` (SBOM + Cosign), and per-rule documentation (`docs/rules/SG001.md`–`SG013.md`).
- Community & governance files (`CODE_OF_CONDUCT.md`, `SECURITY.md`, Issue/PR templates, `dependabot.yml`, `CODEOWNERS`, `.editorconfig`, `.gitattributes`).

### Changed
- **Breaking (`SG011` / `approve-mock`)**: `mock.HashFile` now strips optional UTF-8 BOM, normalizes line endings (`CRLF`/`CR` -> `LF`), and strips leading YAML frontmatter before computing `ui_sha256`. Existing `mock-approved.yaml` hashes must be regenerated via `specgate approve-mock <slug>`.
- `parser.ParseMarkdown` now also normalizes standalone `CR` (`\r`) line endings in addition to `CRLF` and UTF-8 BOM.
- `specgate sync-rules` now resolves the project root via `specgate.yaml` instead of writing to the current working directory.
- `go.mod` updated so direct dependencies are no longer marked `// indirect`.

## [0.1.6] - 2026-12-16
- Added `SG013` Visual & Craft Guardrails rule and anti-AI-slop design guidelines.
- Enhanced `sync-rules` agent guidelines (scope isolation, deterministic verification, human-readable mock review, option-first clarification).

## [0.1.0] - 2026-12-16
- Initial public release of SpecGate (`init`, `new`, `lint`, `approve-mock`, `bundle`, `sync-rules`) with rules `SG001`–`SG012`.
