# HireMeToday rebrand script

Replayable visible-surface rebrand from upstream freehire to
HireMeToday (renamed from HireMe on 2026-12-25 to match
hiremetoday.ca; the rename is part of the same replay, so a tree
rebranded under the old name converts too).

```bash
python3 scripts/hireme-rebrand/rebrand.py          # apply + write manifest.json
python3 scripts/hireme-rebrand/rebrand.py --check  # exit 1 if changes pending
```

- Idempotent: a second run changes nothing.
- Scope and deletions live in `config.json`; transforms live in
  `rebrand.py`. The pinned upstream commit is recorded in both
  `config.json` and the root README.
- Only a bare brand word converts. Internal identifiers stay:
  hyphen compounds (`HireMe-web`, `X-HireMe-Signature`,
  `HIREME-WEB-26`, `HIREME_FEATURE_*`), paths and imports
  (`/opt/HireMe`, `./HireMe`, `~/.HireMe`), property names
  (`row.HireMe`), test domains and upstream issue refs (`HireMe.test`,
  `HireMe#2328`), handles (`@HireMe`), user-agent tokens
  (`HireMe/0.1`), and the exact identifier values in `config.json`
  `protected` (apply_mode/provider/reserved-username/event-prefix
  `"HireMe"`, root package name). Competitor references (`HireMe.org`,
  `HireMe Inc.`) and the repo name (`dunsin2018/HireMe`) are protected
  too, as are domain, email addresses and operator (Kristo-Ray Inc.).
- Deliberately untouched: Go module path
  (`github.com/strelov1/freehire`), `LICENSE`, migrations, lockfiles,
  and dated historical records (`docs/superpowers/`,
  `docs/investigations/`). Keeping internal identity upstream is what
  makes the monthly sync cheap.
- `rename_only_roots` in `config.json` (typespec, openapi, generated
  API code, design-system/src) get only the HireMe -> HireMeToday
  rename: their freehire prose and protocol identifiers
  (`freehire.profile`, apply_mode `"freehire"`) stay upstream.
- Canonical homepage palette is part of the replay: `palette` in
  `config.json` (paper `#EDF1EA`, ink `#101410`, deep `#123524`, lime
  `#C9F24E`, muted `#4E5A51`, line `#D8DCD2`, white `#FFFFFF`,
  on-deep `#DCE8DE`, answer `#E7EDE8`, error `#B42318`) maps each
  visible theme file (design-system tokens + dist, `DESIGN.md`,
  `web/src/app.html` theme-color, consent page, MCP widget, email
  palette constants, three.js fallback, extension reveal outline) to
  ordered exact colour replacements, context-scoped first where one
  upstream value maps two ways. Light: paper background, ink
  foreground/primary, white cards, answer secondary/muted, on-deep
  accent, line border, muted input/muted-foreground, deep
  ring/brand-strong, lime brand with ink text, error destructive.
  Dark: ink background/popover, deep cards/secondary/muted/accent,
  answer foreground, on-deep muted-foreground, lime
  primary/brand/ring, line-at-alpha border/input. Warning, chart,
  LinkedIn and dark destructive-strong keep semantic/provider tones
  (canonical error as text on ink is 2.8:1). Colour values are never
  internal identifiers or protocol strings; the protected list still
  wins (e.g. upstream repo `name: 'freehire'` in
  `web/scripts/build-contributors.mjs`, now in scope so the ChatGPT
  schema source rebrands with its generated yaml).
- Removed: upstream store listings, Discord/Product Hunt/Trendshift/
  Glama/Telegram/LinkedIn operator links, upstream blog posts,
  one-line CLI installer, ads/verification files, upstream operator
  images. Logo assets in `assets/` are copied to `web/static/`
  (filenames keep the internal `hireme-logo` name).
- After a sync, human review still owns: positioning and pricing
  copy, legal pages (operator Kristo-Ray Inc., mailing address
  pending, do not publish placeholders), new upstream surfaces
  (gate off by default, `docs/hireme-feature-gates.md`), and any
  empty-link follow-ups the script creates.
- Post-rebrand steps (the text-only rename lengthens strings, so
  formatting and generated files drift): after applying, run
  `gofmt -w` on changed Go files, `make gen-contracts`, the
  design-system formatter, `pnpm --dir design-system build` (tokens
  -> dist), `go run ./cmd/mail-preview` (email previews carry the
  palette by value), and `node scripts/check-file-size.mjs
  --all` (a longer brand can push a near-limit file over), then
  re-run `--check`. Token `$description` prose and `DESIGN.md`
  colour names are not rewritten by the palette replacements;
  refresh them in the same review. Internal package names (`freehire`,
  `freehire-web`, `freehire-extension`, `freehire-design-system`)
  are protected identifiers: renaming them without the lockfiles
  breaks every frozen pnpm install.
