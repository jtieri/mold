# Security Review

> Run `/test` for a guided security assessment.

## OWASP Top 10 Checklist

| # | Vulnerability | Status | Notes |
|---|--------------|--------|-------|
| 1 | Broken Access Control | [ ] Not Reviewed | — |
| 2 | Cryptographic Failures | [ ] Not Reviewed | — |
| 3 | Injection | [ ] Not Reviewed | — |
| 4 | Insecure Design | [ ] Not Reviewed | — |
| 5 | Security Misconfiguration | [ ] Not Reviewed | — |
| 6 | Vulnerable Components | [ ] Not Reviewed | — |
| 7 | Auth Failures | [ ] Not Reviewed | — |
| 8 | Data Integrity Failures | [ ] Not Reviewed | — |
| 9 | Logging Failures | [ ] Not Reviewed | — |
| 10 | SSRF | [ ] Not Reviewed | — |

## Additional Checks

- [ ] No hardcoded secrets or credentials in code
- [ ] Environment variables used for configuration
- [ ] Dependencies checked for known vulnerabilities
- [ ] Input validation on all user-facing inputs
- [ ] Rate limiting on authentication endpoints
- [ ] HTTPS enforced in production
- [ ] CORS configured appropriately
- [ ] Error messages don't leak internal details

## Findings

| Severity | Finding | Recommendation | Status |
|----------|---------|---------------|--------|
| — | _No findings yet_ | — | — |
