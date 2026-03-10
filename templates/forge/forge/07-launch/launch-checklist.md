# Launch Checklist

> Complete every item before going live. Run `/launch` for guided verification.

## Infrastructure

- [ ] Production environment provisioned
- [ ] CI/CD pipeline working (push to deploy)
- [ ] SSL/TLS configured and verified
- [ ] Domain DNS configured and propagated
- [ ] Database backups configured and tested
- [ ] Environment variables set in production

## Application

- [ ] Core user journey works end-to-end in production
- [ ] Error handling and fallback pages work
- [ ] Authentication flow works correctly
- [ ] All critical/high bugs from testing resolved
- [ ] Performance acceptable under expected load

## Security

- [ ] Security review completed (see `../06-testing/security-review.md`)
- [ ] No secrets in source code
- [ ] HTTPS enforced
- [ ] Rate limiting enabled
- [ ] CORS configured

## Monitoring

- [ ] Error tracking active (receiving test errors)
- [ ] Uptime monitoring configured
- [ ] Analytics tracking verified
- [ ] Alerting rules set up

## Legal & Compliance

- [ ] Privacy policy published (if collecting user data)
- [ ] Terms of service published (if applicable)
- [ ] Cookie consent (if applicable, EU users)

## Marketing

- [ ] Landing page live with clear value proposition
- [ ] Social/OG meta tags set up (link previews work)
- [ ] Launch announcement prepared
- [ ] Launch channels identified

## Final Verification

- [ ] Tested signup/onboarding as a new user
- [ ] Tested on mobile (if web app)
- [ ] Checked in multiple browsers (if web app)
- [ ] Team/stakeholders have reviewed
