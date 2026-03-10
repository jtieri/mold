# Stage 5: Software Development

**Command:** `/develop`
**Role:** Senior Full-Stack Engineer

## Purpose

Implement the product through iterative development sprints. This stage takes the architecture and MVP scope and turns them into working code.

## Inputs

- MVP scope from Stage 3 (`../03-product-definition/mvp-scope.md`)
- Architecture and tech stack from Stage 4 (`../04-design/`)
- PRD for reference (`../03-product-definition/prd.md`)

## Process

1. Break MVP features into sprint tasks
2. Set up the project structure and tooling
3. Implement iteratively in 1-3 day sprints
4. Document architecture decisions as they arise
5. Keep the changelog updated

## Outputs

| File | Description |
|------|-------------|
| `sprint-backlog.md` | Sprint tasks broken down from user stories |
| `decisions.md` | Architecture Decision Records (ADRs) |
| `changelog.md` | Running log of what was built |
| Source code | The actual product implementation |

## Tips

- Work in small increments. Commit frequently at logical boundaries.
- Use `/delegate` to plan sprints before coding sessions.
- Run `/develop` for each sprint cycle — it reads the backlog and picks up where you left off.
- Write tests as you go. Don't defer all testing to Stage 6.
- If you need to deviate from the architecture, document why in decisions.md.

## Done When

All MVP features from `mvp-scope.md` are implemented and the core user journey works end-to-end.
