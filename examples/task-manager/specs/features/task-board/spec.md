---
id: feat-task-board
status: ready-for-dev
profile: standard
---

# Feature: Task Board (List, Create & Status Transition)

## Behavior
```gherkin
Feature: Task Board Management

  Scenario: List existing tasks ordered by newest first
    Given the team workspace has 3 tasks
    When the user opens the Task Board screen
    Then all 3 tasks are displayed with title, status badge, and due date

  Scenario: Create a new task
    Given the user is on the Task Board screen
    When the user enters title "Ship SpecGate v0.1" with priority "high" and clicks "Add Task"
    Then POST /api/v1/tasks returns 201 Created
    And the new task appears at the top of the list with status "todo"

  Scenario: Transition a task from todo to in_progress and done
    Given a task "Ship SpecGate v0.1" exists with status "todo"
    When the user clicks "Start" on the task row
    Then PATCH /api/v1/tasks/{id}/status updates the status to "in_progress"
    When the user clicks "Complete" on the task row
    Then PATCH /api/v1/tasks/{id}/status updates the status to "done"

  @error
  Scenario: Reject task creation with blank title
    Given the user is on the Task Board screen
    When the user submits the creation form with an empty title
    Then an inline validation error "Title is required" is shown
    And no network request is sent

  @error
  Scenario: Handle invalid status transition from done to in_progress
    Given a task exists with status "done"
    When a stale client sends PATCH /api/v1/tasks/{id}/status with target "in_progress"
    Then the API returns 409 Conflict error
    And the UI shows a toast "Task is already completed" and refreshes the list
```

## State Transitions

| Current State \ Action | Start (`todo -> in_progress`) | Complete (`in_progress -> done`) | Reopen (`done -> todo`) |
| :--- | :--- | :--- | :--- |
| todo | in_progress | 409 Conflict | N/A |
| in_progress | N/A | done | 409 Conflict |
| done | 409 Conflict | N/A | todo |

## Sequence Flow
```mermaid
sequenceDiagram
  actor User
  participant UI as TaskBoard UI
  participant API as Task API
  User->>UI: Fill title & click Add Task
  UI->>API: POST /api/v1/tasks
  API-->>UI: 201 Created (Task)
  UI-->>User: Prepend Task to list
```
