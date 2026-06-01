# Project Structure

> **Note:** The project is in early stages. Update this file as the codebase grows.

## Current Layout

```
billing/
├── .kiro/
│   ├── steering/       # AI assistant context and rules
│   └── skills/         # Custom Kiro skills (if any)
├── docs/               # Project documentation and planning
│   └── plan.md
└── .git/
```

## Conventions

- `docs/` — planning documents, architecture decisions, and specs go here.
- `.kiro/steering/` — steering files that guide the AI assistant in this project.
- Source code directories should be added at the root level as the project grows (e.g., `src/`, `app/`, `services/`).

## Guidelines

- Keep related code co-located within feature or domain folders.
- Separate concerns: business logic, data access, and API/presentation layers should live in distinct modules.
- Document architectural decisions in `docs/` as ADRs (Architecture Decision Records) when relevant.
