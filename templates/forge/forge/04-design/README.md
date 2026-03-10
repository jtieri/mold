# Stage 4: Prototyping & Design

**Command:** `/design`
**Role:** System Architect + UX Designer

## Purpose

Design the technical architecture, select the technology stack, and create wireframes/prototypes that will guide implementation.

## Inputs

- PRD and MVP scope from Stage 3
- User personas from Stage 2 (for UX decisions)
- Tech stack preference (if selected at scaffold time)

## Process

1. Select and justify the tech stack (if not already chosen)
2. Design the system architecture: components, data flow, integrations
3. Define the data model and API contracts
4. Create wireframe descriptions and user flow diagrams
5. Update ARCHITECTURE.md with the final design

## Outputs

| File | Description |
|------|-------------|
| `architecture.md` | System architecture: components, interactions, patterns |
| `tech-stack.md` | Technology choices with rationale for each decision |
| `wireframes.md` | UI wireframes, user flows, and navigation structure |
| `api-design.md` | API endpoints, data models, and integration contracts |

Also updates: `ARCHITECTURE.md` in the project root.

## Tips

- Prefer boring, proven technology. Innovation should be in the product, not the stack.
- For MVP: a monolith is almost always the right starting architecture.
- Design for the MVP scope, not hypothetical future requirements.
- If the project was scaffolded with a specific stack, use it as the starting point.

## Done When

You have a clear architecture that the user approves, a justified tech stack, and enough design detail to start implementing without ambiguity.
