---
id: arch-overview
status: ready-for-dev
profile: standard
---

# Task Manager — System Overview

## Purpose
Provide a lightweight web task manager for small engineering teams to list tasks, create new tasks, and track task lifecycle transitions without spreadsheet drift.

## Non-Goals
- Native iOS or Android mobile applications in v1
- Real-time collaborative rich-text editing (CRDT)
- External calendar or Jira two-way synchronization
- Offline-first local database replication

## System Boundary
```mermaid
C4Context
  title System Context — Task Manager
  Person(member, "Team Member", "Creates and updates tasks via browser")
  System(web, "Task Manager Web App", "React SPA + Go REST API")
  SystemDb(db, "PostgreSQL", "Stores tasks and audit timestamps")
  Rel(member, web, "Uses", "HTTPS/JSON")
  Rel(web, db, "Reads/Writes", "SQL")
```
