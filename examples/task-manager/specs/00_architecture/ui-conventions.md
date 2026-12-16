---
id: arch-ui-conventions
status: ready-for-dev
profile: standard
---

# UI Conventions

## Component Library
- Primary library: `shadcn/ui` (Radix UI primitives + Tailwind CSS).
- Forms must display inline validation errors beneath the corresponding input field.
- Status badges use semantic color tokens (`slate` for `todo`, `blue` for `in_progress`, `emerald` for `done`).

## Common Layout & Responsive Targets
- Desktop (`>= 1280px`): Max content width `1024px`, centered single-column task list with inline creation bar.
- Tablet (`768px - 1279px`): Full-width padded container (`px-6`).
- Mobile (`375px - 767px`): Stacked creation form and touch-friendly (`44px` minimum height) status action buttons.

## Visual & Craft Guardrails
- **Color Discipline**: Neutral slate surface tokens, single `blue-600` primary accent, and semantic status badges only; no decorative gradients.
- **Typography & Spacing**: Inter / system sans-serif with clear weight hierarchy (`600` headings, `400` body) on an 8px spacing grid and `rounded-md` corners.
- **AI-Slop Anti-Patterns**: Use clean divided rows rather than heavy nested cards; avoid decorative icons next to every label.
- **Micro-Interactions**: Crisp 150ms hover/focus-visible transitions and disabled states during async mutations.
