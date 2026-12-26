---
name: freehire
description: A job search that reads like a calm, dense working tool — canonical HireMeToday paper canvas, ink text, deep green structure, one lime voice for the action that matters.
colors:
  background: "#EDF1EA"
  foreground: "#101410"
  card: "#FFFFFF"
  card-foreground: "#101410"
  popover: "#FFFFFF"
  popover-foreground: "#101410"
  primary: "#101410"
  primary-foreground: "#FFFFFF"
  secondary: "#E7EDE8"
  secondary-foreground: "#101410"
  muted: "#E7EDE8"
  muted-foreground: "#4E5A51"
  accent: "#DCE8DE"
  accent-foreground: "#123524"
  border: "#D8DCD2"
  input: "#4E5A51"
  ring: "#123524"
  brand: "#C9F24E"
  brand-foreground: "#101410"
  brand-strong: "#123524"
  brand-muted: "#DCE8DE"
  brand-ring: "#123524"
  destructive: "#B42318"
  destructive-foreground: "#FFFFFF"
  destructive-strong: "#B42318"
  warning: "oklch(0.769 0.188 70.08)"
  warning-foreground: "oklch(0.279 0.077 45.635)"
  warning-strong: "oklch(0.555 0.163 48.998)"
  warning-muted: "oklch(0.962 0.059 95.617)"
  success: "#123524"
  success-foreground: "#FFFFFF"
  success-strong: "#123524"
  success-muted: "#DCE8DE"
  chart-1: "#2a78d6"
  chart-2: "#eb6834"
  chart-3: "#1baf7a"
  chart-4: "#eda100"
  chart-5: "#e87ba4"
typography:
  display:
    fontFamily: "ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, Arial, sans-serif"
    fontSize: "2.25rem"
    fontWeight: 700
    lineHeight: 1.25
  headline:
    fontFamily: "ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, Arial, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 700
    lineHeight: 1.25
  section:
    fontFamily: "ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, Arial, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 600
    lineHeight: 1.25
  card-title:
    fontFamily: "ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, Arial, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.25
  body:
    fontFamily: "ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, Arial, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
  body-sm:
    fontFamily: "ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, Arial, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Helvetica Neue, Arial, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: 1.5
  mono:
    fontFamily: "ui-monospace, SF Mono, SFMono-Regular, Menlo, Consolas, monospace"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
rounded:
  sm: "6px"
  md: "8px"
  lg: "10px"
  xl: "14px"
  full: "9999px"
spacing:
  "1": "4px"
  "2": "8px"
  "3": "12px"
  "4": "16px"
  "5": "20px"
  "6": "24px"
  "8": "32px"
  "10": "40px"
  "12": "48px"
  "16": "64px"
  "20": "80px"
  "24": "96px"
components:
  button-primary:
    backgroundColor: "{colors.brand}"
    textColor: "{colors.brand-foreground}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  button-cta:
    backgroundColor: "{colors.brand}"
    textColor: "{colors.brand-foreground}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.md}"
    padding: "0 24px"
    height: "44px"
  button-secondary:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  button-secondary-hover:
    backgroundColor: "{colors.accent}"
  button-outline:
    backgroundColor: "{colors.background}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  button-ghost:
    textColor: "{colors.foreground}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  button-ghost-hover:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.accent-foreground}"
  button-destructive:
    backgroundColor: "{colors.destructive}"
    textColor: "{colors.destructive-foreground}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  input:
    textColor: "{colors.foreground}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "36px"
  card:
    backgroundColor: "{colors.card}"
    textColor: "{colors.card-foreground}"
    rounded: "{rounded.lg}"
  badge:
    backgroundColor: "{colors.secondary}"
    textColor: "{colors.secondary-foreground}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "2px 8px"
  badge-brand:
    backgroundColor: "{colors.brand-muted}"
    textColor: "{colors.brand-strong}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "2px 8px"
  chip:
    backgroundColor: "{colors.muted}"
    textColor: "{colors.foreground}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "2px 10px"
  chip-brand:
    backgroundColor: "{colors.brand-muted}"
    textColor: "{colors.brand-strong}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "2px 10px"
  alert:
    typography: "{typography.body-sm}"
    rounded: "{rounded.lg}"
    padding: "16px"
---

# Design System: freehire

> **This file is a summary, not the source of truth.** Token values come from
> `design-system/tokens/*.tokens.json` (compiled to `design-system/dist/`), and component
> styles come from the primitives in `design-system/src/*.svelte`. When they disagree with
> this file, they win — fix this file in the same change. The frontmatter mirrors the
> **light** theme; dark overrides live under `.dark` (see Colors).

## Overview

**Creative North Star: "The Quiet Workbench"**

freehire is a tool people use for long sessions while job hunting: scanning hundreds of
listings, tracking applications, filling in profiles. The interface stays out of the way.
One paper canvas, ink text, line hairlines, and the system font stack for instant paint.
Separation comes from spacing and hairlines, not from tinted panels or heavy shadow.

Colour is rationed to the canonical HireMeToday homepage palette: paper `#EDF1EA`, ink
`#101410`, deep `#123524`, lime `#C9F24E`, muted `#4E5A51`, line `#D8DCD2`, white
`#FFFFFF`, on-deep `#DCE8DE`, answer `#E7EDE8`, error `#B42318`. Lime (`brand`) marks the
action that moves the user forward and always carries ink text; it is never text on paper
or white. Deep carries structure, links and the light focus ring. The status colours
(`success`, `warning`, `destructive`) appear only when they carry a state; warning, chart
and LinkedIn tokens keep their semantic/provider colours.

**Key Characteristics:**
- Neutral, high-contrast, information-dense; light and dark themes with identical structure.
- One brand voice: lime with ink text, used for the primary action and small brand tints.
- Flat surfaces with hairline borders; shadow only as a faint lift.
- Every value comes from a token; WCAG contrast is measured, not assumed.

## Colors

The canonical homepage palette mapped onto the semantic tokens, plus a small status
palette. Values are hex except warning/chart/dark destructive-strong (OKLCH, kept for
legibility) and the dark hairlines (line at alpha). Each status colour comes as four roles:
the **fill**, the **-foreground** text on that fill, the **-strong** tone for text and
borders on the page, and the **-muted** soft tint behind `-strong` text.

### Primary
- **Lime** (`brand`, #C9F24E): the fill of the primary and CTA buttons and the active-tab
  marker, always with ink text (14.4:1). On paper it is 1.1:1, so it is never text or a
  focus ring on light surfaces.
- **Deep** (`brand-strong`, `ring`, `brand-ring`, #123524): brand-coloured text and links,
  and the light focus ring — the homepage focus outline on light, 11.8:1 on paper and
  10.4:1 on lime.
- **On-deep** (`brand-muted`, #DCE8DE): soft tint behind `brand-strong` text in brand badges
  and chips.
- In dark, `brand-strong`, `ring` and `brand-ring` are lime: the homepage focus outline on
  dark, 14.4:1 on ink.

### Neutral
- **Paper** (`background`, #EDF1EA): the single page fill.
- **White** (`card`, `popover`, #FFFFFF): cards, popovers, the secondary button.
- **Ink** (`foreground`, `primary`, #101410): body text and the high-contrast neutral fill.
- **Muted** (`muted-foreground`, #4E5A51): captions, placeholders, section labels (6.3:1
  on paper).
- **Answer** (`secondary`, `muted`, #E7EDE8) and **On-deep** (`accent`, #DCE8DE): quiet
  fills and hover states.
- **Line** (`border`, #D8DCD2): dividers and container edges.
- **Field Edge** (`input`, #4E5A51): input borders — canonical muted, dark enough (6.3:1
  on paper) that an empty field reads as a control (WCAG 1.4.11); the line hairline alone
  measured 1.2:1.

### Status
- **Destructive** (#B42318, canonical error) / **destructive-strong**: irreversible actions,
  errors, "missing" badges. Errors only. In dark, `-strong` keeps a lighter red because
  #B42318 as text on ink is 2.8:1.
- **Warning** (oklch(0.769 0.188 70.08)) with `-strong` / `-muted`: something needs attention.
  Kept amber: the canonical palette has no caution hue.
- **Success** (#123524 deep in light, #C9F24E lime in dark) with `-strong` / `-muted`: a
  gain, a pass, a connected state. Status reads by shape, label and brightness before hue.

### Charts
`chart-1` … `chart-5` (blue, orange, aqua, yellow, magenta) are categorical slots used **in
fixed order, never cycled**. They are validated as a set for colour-vision deficiency. On light,
slots 3–5 fall under 3:1, so a chart that uses them also carries a legend and a table of its
figures.

### Dark theme
`.dark` on `<html>` overrides only the colour tokens (`design-system/dist/tokens-dark.css`):
ink background (#101410), deep cards/panels (#123524), answer text (#E7EDE8), on-deep
secondary text (#DCE8DE), borders at line 16% alpha, and the lime brand (#C9F24E) with ink
text and the lime focus ring.

### Named Rules
**The One Voice Rule.** Brand lime is for the action that moves the user forward and for
small brand tints. It is not decoration, not a section background, not a heading colour.

**The Four Roles Rule.** Text on a status fill uses `-foreground`; status text on the page or
on a tint uses `-strong`. Never put the fill colour itself on the page as text.

## Typography

**Body Font:** the system UI stack (`ui-sans-serif, system-ui, -apple-system, …`)
**Mono Font:** `ui-monospace, "SF Mono", Menlo, Consolas, monospace`

**Character:** no web fonts; the platform's own sans paints instantly and feels native.
Hierarchy comes from size and weight, never from a second display face.

### Hierarchy
- **Display** (700, 36px, 1.25): hero heading. Hero subheading is 30px.
- **Headline** (700, 24px, 1.25): page headings.
- **Section** (600, 20px, 1.25): section headings.
- **Card title** (600, 18px, 1.25): card titles.
- **Body** (400, 16px, 1.5): body text; 1.75 line-height for long-form reading (blog `prose`).
- **Body small** (400, 14px, 1.5): secondary text, buttons, and input text from `sm` up.
- **Label** (500, 12px): badges, chips, section labels, captions, fine print.

### Named Rules
**The 16px Field Rule.** Inputs are 16px below `sm` and 14px above it, set once in `app.css`.
Mobile Safari zooms into any focused field under 16px.

## Layout

A 4px spacing scale (`--spacing-1` … `--spacing-24`): 4px icon gaps, 8–12px compact padding,
16px base padding inside cards and inputs, 24px between sections, 32px between stacked cards,
48px between page sections, 96px for hero spacing. Mobile-first with Tailwind's breakpoints;
the main responsive switch is at `sm`. Scrolling strips (tab bars, board columns) scroll
horizontally with the scrollbar hidden. Bars pinned to the bottom edge use `pb-safe` /
`pt-safe` to clear the home indicator and status bar.

## Elevation & Depth

Mostly flat. Depth comes from a hairline border on a white card over the off-white canvas;
shadow is a faint lift, not a structural layer.

### Shadow Vocabulary
- **sm** (`0 1px 2px oklch(0 0 0 / 0.05)`): cards, the CTA button, dropdowns, tooltips.
- **md** (`0 2px 4px oklch(0 0 0 / 0.1)`): popovers.
- **lg** (`0 4px 12px oklch(0 0 0 / 0.15)`): dialogs and modals.
- **xl** (`0 8px 24px oklch(0 0 0 / 0.2)`): overlays and toasts.

Stacking uses the z-index tokens: dropdown 1000, sticky 1100, modal 1200, popover 1300,
toast 1400. Motion: 150ms for hover and focus, 250ms for colour and opacity, 400ms for a dialog
or panel opening; `ease-in-out` by default.

## Shapes

Soft, small radii derived from a 10px base: 6px for small inputs, 8px for buttons and badges,
10px for cards, dialogs, inputs and alerts, 14px for large containers. Chips and avatar dots
are fully round. Borders are always 1px hairlines; the one 2px stroke is the active-tab
underline.

## Components

App code imports every primitive from `#lib/ui`, never from `freehire-design-system` directly.

### Buttons
- **Shape:** 8px radius; 14px medium label; heights 32 / 36 / 44px (`sm` / `md` / `lg`),
  32px square icon button.
- **Secondary (default):** white with a hairline border and a faint lift; hover fills with `accent`.
  The one look for every non-primary action.
- **Primary:** lime `brand` fill with ink `brand-foreground` text; hover drops to 90% opacity.
- **CTA:** primary plus a soft shadow. **One per view**: create the account,
  show the results, pay, apply.
- **Outline / Ghost:** for tertiary actions and toolbars; hover fills with `accent`.
- **Destructive:** red fill, only for an irreversible action (account deletion). A reversible
  remove is a ghost button with destructive text.
- **Focus:** 2px `ring` (deep on light, lime on dark) with a 2px offset in the page colour. Disabled is 50% opacity.

### Badges and Chips
- **Badge:** 8px radius, 12px medium. `secondary` (answer tint), `outline`, `brand` (on-deep
  tint with deep text), `missing` (faint destructive tint).
- **Chip:** fully round, 12px medium. `default`, `primary`, `secondary`, `brand`, `destructive`.

### Cards / Containers
- 10px radius, white `card` fill, hairline `border`, `shadow-sm`. Padding comes from the call
  site, typically 16px.
- **Alert:** 10px radius, bordered, 16px padding, icon beside the text.

### Inputs / Fields
- 36px high, 10px radius, `input`-coloured border, transparent fill (`input / 30%` in dark),
  12px horizontal padding, muted placeholder. Text is 16px below `sm` and 14px from `sm` up,
  set globally in `app.css`; don't add a `text-sm` to an input.
- **Focus:** the border turns `ring` and a 2px ring appears. Wrap a control in `FormField` for its
  label, description, error and ARIA wiring.

### Navigation
- **TabStrip:** a row of 14px medium labels over a hairline; the active tab gets a 2px brand
  underline and `foreground` text, inactive tabs are `muted-foreground`. Scrolls horizontally on
  narrow screens. **Breadcrumbs** and **Pager** cover hierarchy and paging.

### Dialogs
- **Dialog** is a centred modal: `title` and `description` form the header, children the body,
  the action row is the last child. `ConfirmDialog` and `NoticeDialog` cover the common cases.
- There is no Sheet primitive yet: the job drawer, filter modal and cookie banner are hand-built.

### Icons
One icon set: `@lucide/svelte`, usually at 16px (`size-4`). Inline SVG only for a brand mark
or a chart.

## Do's and Don'ts

### Do:
- **Do** use a semantic token (`bg-brand`, `text-muted-foreground`, `border-border`) for every
  colour, radius and spacing value, so the dark theme and future changes reach it.
- **Do** reach for an existing primitive from `#lib/ui` before building markup by hand.
- **Do** use `-strong` for status text on the page and `-foreground` for text on a status fill.
- **Do** keep one CTA per view and make every other action `secondary`, `outline` or `ghost`.
- **Do** check new or moved primitives visually (Storybook, `pnpm storybook`): Tailwind drops
  unknown classes without failing the build.
- **Do** give charts a legend and a data table when they use chart slots 3–5.

### Don't:
- **Don't** use Tailwind's own palette (`text-amber-600`, `bg-blue-500`), colour literals
  (`#fff`, `rgb()`), or arbitrary values (`p-[13px]`) — `pnpm check:tokens` holds `web/src` to
  a per-file baseline and the package to zero.
- **Don't** use brand green as decoration, a background panel or a heading colour.
- **Don't** use a filled destructive button for a reversible action.
- **Don't** add a web font or a second display face.
- **Don't** set input text under 16px on mobile.
- **Don't** cycle chart colours or reorder the slots.
- **Don't** hand-edit `design-system/dist/`; edit `tokens/*.tokens.json` and run `pnpm build`.
