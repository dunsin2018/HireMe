#!/usr/bin/env python3
"""Replayable visible-surface rebrand: upstream freehire -> HireMeToday.

Usage:
  python3 scripts/hireme-rebrand/rebrand.py [--check] [--root PATH]

Idempotent: running it on an already-rebranded tree changes nothing.
--check exits 1 if any transform would change a file (CI / sync review).
Writes scripts/hireme-rebrand/manifest.json describing what it did.

Scope is the user-visible surface only (see config.json). The Go module
path (github.com/strelov1/freehire), LICENSE, migrations, generated code
and lockfiles are deliberately untouched: keeping internal identity
upstream is what makes monthly syncs cheap. Fork credit lives in
README.md and the site footer; protected upstream references in
config.json are never rewritten.

The 2026-12-25 rename HireMe -> HireMeToday (matching hiremetoday.ca)
is part of the same replay: brand transforms now emit HireMeToday
directly, and rename transforms convert a tree rebranded under the old
name. Both use guards so only a bare brand word converts. Internal
identifiers stay as they are: hyphen compounds (HireMe-web,
X-HireMe-Signature, HIREME-WEB-26, HIREME_FEATURE_*), paths and imports
(/opt/HireMe, ./HireMe, ~/.HireMe), property names (row.HireMe), test
domains and upstream issue refs (HireMe.test, HireMe#2328), handles
(@HireMe, HireMe@HireMe-cli), user-agent tokens (HireMe/0.1),
key/prefix forms (HireMe:pause:all, HireMe:<uuid>) and the
exact identifier values listed in config.json "protected" (apply_mode
"HireMe", provider "HireMe", reserved username, event-id prefix, ...).
Competitor references (HireMe.org, HireMe Inc.) and the GitHub repo
name (dunsin2018/HireMe) are protected too. Dated historical records
(docs/superpowers/, docs/investigations/) are excluded entirely.

Roots in config.json "rename_only_roots" (typespec, openapi, generated
API code, design-system/src) get only the rename transforms: their
freehire prose and protocol identifiers (freehire.profile, apply_mode
"freehire") are upstream identity and must not be rewritten, but a
HireMe left by an earlier manual edit still becomes HireMeToday.

The canonical HireMeToday homepage palette (paper #EDF1EA, ink
#101410, deep #123524, lime #C9F24E, muted #4E5A51, line #D8DCD2,
white #FFFFFF, on-deep #DCE8DE, answer #E7EDE8, error #B42318) is
part of the same replay: config.json "palette" maps each visible
theme file to ordered exact [upstream, canonical] colour
replacements, context-scoped first where one upstream value maps two
ways (dark primary vs foreground, light ring vs brand). Palette-only
files (DESIGN.md, design-system tokens and dist) get no brand
transforms. Warning, chart, LinkedIn and dark destructive-strong
keep their semantic/provider tones for legibility. Colour values are
never internal identifiers or protocol strings, and the protected
list still wins over every brand transform.
"""

import argparse
import json
import re
import shutil
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / "config.json").read_text())
PROTECTED = CONFIG["protected"]
PALETTE = CONFIG.get("palette", {})
PALETTE_FILES = PALETTE.get("files", {})
PLACEHOLDER = "\x00PROTECTED{}\x00"

# A bare brand word: not glued to an identifier, path, handle or domain
# on either side. Sentence punctuation (including a full stop followed
# by space) still counts as bare; "HireMe.test" / "HireMe.org" do not.
BEFORE = r"(?<![\w@./-])"
AFTER = r"(?![\w#@/-]|\.[A-Za-z]|:[a-z0-9<])"  # :xxx is a key/prefix, ": " is prose


def bare(word):
    return re.compile(BEFORE + word + AFTER)


# Rename of the previous brand, plus the API title that was never
# rebranded. Applied on their own to rename_only_roots.
DOMAIN_ESCAPED = (
    "domain-escaped",
    re.compile(r"(?:freehire|HireMe)\\\.me\b"),
    r"hiremetoday\\.ca",
)

RENAME_TRANSFORMS = [
    DOMAIN_ESCAPED,
    ("rename-api-title", re.compile(r'"freehire API"'), '"HireMeToday API"'),
    # Prose adjectives, not identifiers (every other HireMe-* compound
    # is a package, unit, header or similar and stays).
    ("rename-hosted", re.compile(r"\bHireMe-hosted\b"), "HireMeToday-hosted"),
    ("rename-only-adj", re.compile(r"\bHireMe-only\b"), "HireMeToday-only"),
    ("rename-title", bare("HireMe"), "HireMeToday"),
    ("rename-upper", bare("HIREME"), "HIREMETODAY"),
]

# Ordered transforms. Each is (name, regex, replacement). Replacements
# must not re-match their own pattern (idempotence).
TRANSFORMS = [
    # Upstream operator surfaces first: store listings, socials, badges.
    (
        "extension-store-chrome",
        re.compile(r"https://chromewebstore\.google\.com/detail/[^'\"\s)]+"),
        "",
    ),
    (
        "extension-store-firefox",
        re.compile(r"https://addons\.mozilla\.org/[^'\"\s)]+"),
        "",
    ),
    ("app-store", re.compile(r"https://apps\.apple\.com/[^'\"\s)]+"), ""),
    ("discord-invite", re.compile(r"https://discord\.gg/[A-Za-z0-9]+"), ""),
    (
        "producthunt",
        re.compile(r"https://(?:www\.|api\.)?producthunt\.com/[^'\"\s)]+"),
        "",
    ),
    ("trendshift", re.compile(r"https://trendshift\.io/[^'\"\s)]+"), ""),
    ("glama", re.compile(r"https://glama\.ai/[^'\"\s)]+"), ""),
    ("telegram-upstream", re.compile(r"https://t\.me/freehiredev\b"), ""),
    (
        "linkedin-upstream",
        re.compile(r"https://(?:www\.)?linkedin\.com/company/freehire[^'\"\s)]*"),
        "",
    ),
    (
        "github-upstream-org-repos",
        re.compile(
            r"https://github\.com/strelov1/(?!freehire(?:\.git)?(?:['\"\s)]|$))[^'\"\s)]+"
        ),
        "https://hiremetoday.ca",
    ),
    # Domains and email.
    (
        "email-domain",
        re.compile(r"([\w.+-]+)@(?:[\w-]+\.)?freehire\.me\b"),
        r"team@hiremetoday.ca",
    ),
    ("subdomain", re.compile(r"\b([\w-]+)\.freehire\.me\b"), r"\1.hiremetoday.ca"),
    ("domain", re.compile(r"\bfreehire\.me\b"), "hiremetoday.ca"),
    DOMAIN_ESCAPED,
    # Brand name, bare-word only (see BEFORE/AFTER): identifiers
    # (freehireCLI, x_freehire, ./freehire, freehire-ops, freehire#123,
    # freehire.test) and the protected module path are untouched.
    ("brand-title", bare("Freehire"), "HireMeToday"),
    ("brand-camel", bare("FreeHire"), "HireMeToday"),
    ("brand-lower", bare("freehire"), "HireMeToday"),
    ("brand-upper", bare("FREEHIRE"), "HIREMETODAY"),
    *RENAME_TRANSFORMS,
]


def protect(text):
    saved = []
    for i, needle in enumerate(PROTECTED):
        if needle in text:
            text = text.replace(needle, PLACEHOLDER.format(i))
            saved.append(i)
    return text, saved


def unprotect(text, saved):
    for i in saved:
        text = text.replace(PLACEHOLDER.format(i), PROTECTED[i])
    return text


def transform(text, rename_only=False, rel=None):
    # rename_only is True (rename transforms only), False (full
    # rebrand) or "palette" (no brand transforms; palette files that
    # sit outside the brand scope, e.g. DESIGN.md and the tokens).
    text, saved = protect(text)
    counts = {}
    transforms = (
        []
        if rename_only == "palette"
        else RENAME_TRANSFORMS
        if rename_only
        else TRANSFORMS
    )
    for name, pattern, repl in transforms:
        text, n = pattern.subn(repl, text)
        if n:
            counts[name] = n
    text = unprotect(text, saved)
    # Palette replacements are exact colour values, applied after the
    # brand transforms so context strings match the final text. They
    # are idempotent: no canonical value contains an upstream one.
    for old, new in PALETTE_FILES.get(rel, []):
        n = text.count(old)
        if n:
            text = text.replace(old, new)
            counts[f"palette:{rel}"] = counts.get(f"palette:{rel}", 0) + n
    return text, counts


def iter_files(root):
    """Yield (path, rename_only) for every in-scope text file."""
    seen = set()
    out = []

    def add(p, rename_only):
        if p.is_file() and p not in seen:
            seen.add(p)
            out.append((p, rename_only))

    for rel in CONFIG["include_files"]:
        add(root / rel, False)
    for rel in CONFIG["include_roots"]:
        base = root / rel
        if not base.is_dir():
            continue
        for p in sorted(base.rglob("*")):
            if not p.is_file():
                continue
            rel_posix = p.relative_to(root).as_posix()
            if any(rel_posix.startswith(x) for x in CONFIG["exclude_prefixes"]):
                continue
            if p.suffix not in CONFIG["text_extensions"] and p.name not in (
                ".env.example",
            ):
                continue
            add(p, False)
    # Palette files outside every brand root still need their colour
    # replacements; files already in scope keep their brand mode and
    # pick the palette up in transform() by path.
    for rel in PALETTE_FILES:
        p = root / rel
        if p.is_file() and p not in seen:
            add(p, "palette")
    # Rename-only roots are explicit, so exclude_prefixes (which keep
    # generated code out of the full rebrand) do not apply to them.
    for rel in CONFIG.get("rename_only_roots", []):
        base = root / rel
        if not base.is_dir():
            continue
        for p in sorted(base.rglob("*")):
            if not p.is_file():
                continue
            if p.suffix not in CONFIG["text_extensions"]:
                continue
            add(p, True)
    return sorted(out)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument(
        "--check",
        action="store_true",
        help="report only; exit 1 if changes are pending",
    )
    ap.add_argument("--root", default=str(HERE.parents[1]))
    args = ap.parse_args()
    root = Path(args.root).resolve()

    changed, totals = [], {}
    for p, rename_only in iter_files(root):
        try:
            original = p.read_text(encoding="utf-8")
        except (UnicodeDecodeError, OSError):
            continue
        rel = p.relative_to(root).as_posix()
        new, counts = transform(original, rename_only=rename_only, rel=rel)
        if new != original:
            changed.append(p.relative_to(root).as_posix())
            for k, n in counts.items():
                totals[k] = totals.get(k, 0) + n
            if not args.check:
                p.write_text(new, encoding="utf-8")

    deleted = []
    for rel in CONFIG["delete_paths"]:
        p = root / rel
        if p.exists():
            deleted.append(rel)
            if not args.check:
                p.unlink()

    for pattern in CONFIG.get("delete_globs", []):
        for p in sorted(root.glob(pattern)):
            if p.is_file():
                deleted.append(p.relative_to(root).as_posix())
                if not args.check:
                    p.unlink()

    copied = []
    for item in CONFIG["asset_copies"]:
        src, dst = root / item["from"], root / item["to"]
        if src.is_file() and (
            not dst.is_file() or src.read_bytes() != dst.read_bytes()
        ):
            copied.append(item["to"])
            if not args.check:
                dst.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(src, dst)

    manifest = {
        "upstream": CONFIG["upstream"],
        "brand": CONFIG["brand"],
        "palette": PALETTE.get("canonical", {}),
        "files_changed": changed,
        "files_deleted": deleted,
        "assets_copied": copied,
        "transform_counts": totals,
    }
    if not args.check:
        (HERE / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")
    print(
        json.dumps(
            {k: (len(v) if isinstance(v, list) else v) for k, v in manifest.items()},
            indent=2,
        )
    )
    if args.check and (changed or deleted or copied):
        print("rebrand check: changes pending", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
