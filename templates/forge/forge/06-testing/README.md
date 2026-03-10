# Stage 6: Testing & Quality Assurance

**Command:** `/test`
**Role:** QA Engineer + Security Researcher

## Purpose

Ensure the product is reliable, secure, and ready for production. Covers functional testing, security review, and performance assessment.

## Inputs

- Implemented source code from Stage 5
- MVP scope and acceptance criteria from Stage 3
- Architecture and API design from Stage 4

## Process

1. Create a test plan mapping user stories to test scenarios
2. Verify all features work as specified (functional testing)
3. Review code for security vulnerabilities
4. Assess performance under expected load
5. Track bugs found with severity and status

## Outputs

| File | Description |
|------|-------------|
| `test-plan.md` | Test strategy, scenarios, and coverage goals |
| `bug-tracker.md` | Issues found with severity, steps to reproduce, and status |
| `security-review.md` | Security checklist and findings |

## Tips

- Focus testing on the critical user journey first.
- Security review is critical before any public launch.
- Not every bug needs fixing for MVP — prioritize by impact on the core experience.
- Testing can happen in parallel with the final development sprint.

## Done When

All critical and high-severity bugs are resolved, the security review passes with no critical findings, and the core user journey works reliably.
