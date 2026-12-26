# HireMeToday

Find the job. Tailor the resume. Walk in ready.

HireMeToday is a job-search product being built by Kristo-Ray Inc. for
hiremetoday.ca. Basic job search is the free layer. Premium features,
pricing, and launch timing will be announced before launch; nothing in
this repository should be read as a live price, a live feature, or a
result claim until the deployed product proves it for that audience.

## Fork credit and licence

HireMeToday is a fork of [freehire](https://github.com/strelov1/freehire)
by Ilya Strelov and contributors, used under the MIT licence. The
upstream `LICENSE` and copyright notices are retained verbatim. The Go
module path intentionally stays `github.com/strelov1/freehire` so
upstream syncs stay mechanical; only the user-visible surface is
rebranded. Upstream's social accounts, store listings, sponsor,
analytics IDs, blog posts, and proof claims are not HireMeToday's and are
removed or gated off in this tree.

- Pinned upstream commit: `f07aaa96154541b91678f2947e6692b09854bd24`
  (also recorded in `scripts/hireme-rebrand/config.json`).
- Rebrand: `python3 scripts/hireme-rebrand/rebrand.py`
  (`--check` for CI; idempotent; writes `manifest.json`).

## Monthly upstream sync

1. Fetch upstream and pick a named commit. Record it in
   `scripts/hireme-rebrand/config.json`. Never chase `main` silently.
2. Merge upstream into a `vendor/upstream` branch first. Resolve
   conflicts there, keeping the upstream module path and `LICENSE`.
3. Run the rebrand script, then review its diff and `manifest.json`.
   Human review still owns positioning, pricing copy, legal copy, and
   any new upstream surface (gate it off by default, see below).
4. Re-verify the stop-ship fixes still hold (S-01, S-02, S-03, S-13,
   S-14, analytics env-gate, E-01 proration confirmation) and run the
   test suites. A sync is not done on a green merge alone.
5. Run the project security gate (Tier 3) before any deploy, publish,
   or share decision. Stop-ship findings block deploy.

Sync monthly, or sooner for an upstream security fix. Do not let the
gap reach two months.

## Feature gates

These upstream surfaces are off by default until their consent, legal,
and trust gates clear. See `docs/hireme-feature-gates.md`.

- Employer applicant inbox and candidate email conversations
- Sponsored clicks / paid placements
- Paid job-posting removal
- Reading ATS security codes from a candidate's Gmail
- Standing-consent acceptance of employer privacy terms in auto-apply
- Talent Network recruiter access

## Operator and legal status

Operator: Kristo-Ray Inc. A publishable mailing address is still
pending. Privacy and terms pages in this tree are inherited draft
material and must not be published as HireMeToday legal documents until the
mailing address is supplied and a lawyer has reviewed the launch
version. No placeholder legal text may go live.

## Development

Inspect `Makefile` and the `package.json` scripts before running
anything. Do not use one-line installers. Install JavaScript
dependencies with lifecycle scripts disabled where practical
(for example `pnpm install --ignore-scripts`), and never put production
secrets or personal data in this tree. `docker compose` refuses to
start until `POSTGRES_PASSWORD`, `MEILI_MASTER_KEY`, and `JWT_SECRET`
are set (see `.env.example`); published ports bind to loopback only.

Contact: team@hiremetoday.ca
