# HireMeToday feature gates

Upstream freehire surfaces that move candidate data toward employers,
charge employers, or act on standing consent are **off by default** in
HireMeToday until their consent, legal, and trust gates clear. The server
gate is authoritative; the web flags only hide entry points.

| Feature | Server env (default `false`) | Web env | Enforcement |
| --- | --- | --- | --- |
| Employer applicant inbox + candidate email conversations | `HIREME_FEATURE_EMPLOYER_INBOX` | `PUBLIC_HIREME_FEATURE_EMPLOYER_INBOX` | `gate()` 404 on `/employer/applications*`, messages, CV, activity routes (`internal/api/handler/employer.go`). Employer claim and free job posting stay available. |
| Sponsored clicks / paid placements | `HIREME_FEATURE_SPONSORED_CLICKS` | `PUBLIC_HIREME_FEATURE_SPONSORED_CLICKS` | Campaign and click routes not mounted; sponsored click key withheld in `cmd/server` even if present in env. |
| Paid job-posting removal | `HIREME_FEATURE_PAID_POSTING_REMOVAL` | `PUBLIC_HIREME_FEATURE_PAID_POSTING_REMOVAL` | `/job-removals` route not mounted; footer link hidden. |
| Gmail ATS security-code entry | `HIREME_FEATURE_GMAIL_SECURITY_CODE` | `PUBLIC_HIREME_FEATURE_GMAIL_SECURITY_CODE` | `cmd/auto-apply` does not wire the Gmail code reader; a code prompt parks the attempt for the candidate. |
| Standing-consent auto-apply (employer privacy terms) | `HIREME_FEATURE_STANDING_CONSENT_AUTO_APPLY` | `PUBLIC_HIREME_FEATURE_STANDING_CONSENT_AUTO_APPLY` | Standing consent is neither projected into autofill fields nor resolved in `atsapply`; the question stays with the candidate per application. |
| Talent Network recruiter access | `HIREME_FEATURE_TALENT_RECRUITER_ACCESS` | `PUBLIC_HIREME_FEATURE_TALENT_RECRUITER_ACCESS` | Talent catalogue and membership routes not mounted; nav/footer links hidden. |

Enabling any gate is a product and legal decision, not a config flip:
it needs the matching privacy/terms copy, consent design, and a
Tier 3 project-security-gate run recorded before deploy.

Related hardening in this tree: S-01 (compose loopback ports, required
secrets), S-02 (MCP OAuth grants scoped to tracking on REST), S-03
(global Content-Encoding rejection), S-13 (same-origin consent POSTs),
S-14 (recent-auth always on, API keys expire by default), inherited GA
ID removed and env-gated, E-01 (billing checkout is POST with origin
checks upstream; an in-place plan change now also needs explicit
proration confirmation, `X-HireMe-Confirm-Proration: true`, after a
409 the web client shows to the user).
