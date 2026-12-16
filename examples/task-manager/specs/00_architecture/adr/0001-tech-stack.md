# ADR 0001: Initial Tech Stack

## Status
Accepted

## Context
The Task Manager MVP must be simple to deploy as a single backend binary with a predictable component system for AI-assisted frontend implementation.

## Decision
- Frontend: React + TypeScript + `shadcn/ui`
- Backend: Go 1.23 REST API following OpenAPI 3.1 feature fragments
- Database: PostgreSQL 16

## Consequences
- Every feature UI specification must bind its `DataRef` entries directly to `schema.yaml`.
- All five UI states (`Normal`, `Empty`, `Loading`, `Error`, `Boundary`) must be reviewed in a clickable mock before backend/frontend implementation begins.
