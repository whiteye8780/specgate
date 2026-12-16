---
id: feat-task-board-ui
status: ready-for-dev
profile: standard
---

# UI Specification: Task Board

## Screen Items & Actions

| Item | DataRef | Constraints | Action |
| :--- | :--- | :--- | :--- |
| Task Title Input | CreateTaskRequest.title | Required, 1..120 chars, trimmed | Text input in creation bar |
| Priority Select | CreateTaskRequest.priority | Enum: low, medium, high (default: medium) | Dropdown selection |
| Due Date Picker | CreateTaskRequest.due_date | Optional ISO-8601 date (`YYYY-MM-DD`) | Date picker input |
| Add Task Button | - | Disabled when title is empty or request is pending | Submit `POST /api/v1/tasks` |
| Task Row Title | Task.title | Single-line truncate with tooltip on hover | Display only |
| Task Status Badge | Task.status | Enum: todo, in_progress, done | Display semantic badge |
| Task Priority Tag | Task.priority | Enum: low, medium, high | Display priority pill |
| Status Action Button | UpdateTaskStatusRequest.status | Enabled according to State Transitions matrix | Submit `PATCH /api/v1/tasks/{id}/status` |
| Status Filter Tabs | - | Options: All, Todo, In Progress, Done | Filter visible task rows |

## UI States

| State | Display / Behavior |
| :--- | :--- |
| Normal | Renders creation bar above the task list ordered by `created_at` descending; each row shows title, priority pill, status badge, and valid next-state action button. |
| Empty | Displays centered illustration with message "No tasks yet" and focuses the Task Title Input so the user can add the first task immediately. |
| Loading | Displays 5 skeleton rows (`h-14 animate-pulse`) and disables the Add Task Button while initial `GET /api/v1/tasks` is in flight. |
| Error | Renders a destructive alert banner with the API error summary and a "Retry" button that re-executes `GET /api/v1/tasks`; preserves unsaved creation form input. |
| Boundary | Handles 120-character titles via CSS ellipsis + hover tooltip, caps rendered page size at 50 items with pagination, and stacks action buttons cleanly at 375px mobile width. |
