---
name: dario.cat
description: An independent editorial site with the precision of a technical reference and the personal record of an almanac.
colors:
  plum-ink: "#983198"
  plum-hover: "#a843ac"
  plum-active: "#76257a"
  plum-link-dark: "#bd63c0"
  plum-hover-dark: "#cf8ad0"
  warm-paper: "#fbfaf7"
  printing-ink: "#211d22"
  midnight-plum: "#0f0b12"
  moonlit-paper: "#ece7ec"
  white: "#ffffff"
  sunken: "#f4f1ec"
  muted: "#6a6271"
  secondary: "#5d5560"
  hairline: "#e6e1e4"
  surface-dark: "#17121d"
  sunken-dark: "#0a0710"
  muted-dark: "#a79fac"
  secondary-dark: "#c9c3cd"
  hairline-dark: "#2a2431"
typography:
  display:
    fontFamily: '"Newsreader", "Newsreader Fallback", "Times New Roman", Georgia, serif'
    fontSize: "clamp(2.5rem, 1.9rem + 3vw, 4rem)"
    fontWeight: 600
    lineHeight: 1.12
    letterSpacing: "-0.015em"
  headline:
    fontFamily: '"Newsreader", "Newsreader Fallback", "Times New Roman", Georgia, serif'
    fontSize: "clamp(1.5rem, 1.3rem + 1vw, 1.875rem)"
    fontWeight: 600
    lineHeight: 1.12
  title:
    fontFamily: '"Newsreader", "Newsreader Fallback", "Times New Roman", Georgia, serif'
    fontSize: "clamp(1.25rem, 1.15rem + 0.5vw, 1.4375rem)"
    fontWeight: 600
    lineHeight: 1.12
  body:
    fontFamily: '"IBM Plex Sans", system-ui, -apple-system, "Segoe UI", sans-serif'
    fontSize: "clamp(1.0625rem, 1rem + 0.3vw, 1.1875rem)"
    fontWeight: 400
    lineHeight: 1.6
  meta:
    fontFamily: '"IBM Plex Mono", ui-monospace, "SFMono-Regular", Menlo, Consolas, monospace'
    fontSize: "0.8125rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: '"IBM Plex Mono", ui-monospace, "SFMono-Regular", Menlo, Consolas, monospace'
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: 1.2
    letterSpacing: "0.12em"
rounded:
  xs: 3px
  sm: 5px
spacing:
  space-1: 0.25rem
  space-2: 0.5rem
  space-3: 0.75rem
  space-4: 1rem
  space-5: 1.5rem
  space-6: 2rem
  space-7: 3rem
  space-8: 4rem
components:
  navigation: {backgroundColor: "{colors.plum-ink}", textColor: "{colors.white}", typography: "{typography.meta}", padding: "0.5rem 0"}
  navigation-current: {backgroundColor: "{colors.white}", textColor: "{colors.printing-ink}", rounded: "{rounded.xs}"}
  button: {backgroundColor: "{colors.plum-ink}", textColor: "{colors.white}", rounded: "{rounded.sm}", padding: "0.5rem 1rem"}
  button-hover: {backgroundColor: "{colors.plum-active}"}
  search-input: {backgroundColor: "{colors.white}", textColor: "{colors.printing-ink}", rounded: "{rounded.xs}", padding: "0.5rem 0.75rem"}
  search-submit: {backgroundColor: "{colors.white}", textColor: "{colors.plum-ink}", rounded: "{rounded.xs}", padding: "0.5rem 0.75rem"}
  archive-item: {padding: "0.75rem 0"}
  language-tag: {textColor: "{colors.muted}", typography: "{typography.label}", rounded: "{rounded.xs}", padding: "2px 6px"}
  code-block: {backgroundColor: "{colors.sunken}", textColor: "{colors.printing-ink}", rounded: "{rounded.sm}", padding: "1rem"}
---

# Design System: dario.cat

## Overview

**Creative North Star: "The Engineer’s Press"**

A personal almanac printed with an engineer’s precision. Newsreader gives Dario’s name and article titles a recognizable voice. IBM Plex keeps paragraphs easy to read and lines up dates for scanning across years of work.

The full-width plum band marks the site from a distance. Below it, the page stays quiet: a portrait, a title, a date and a few fine rules can distinguish a personal introduction from an archive or a technical guide. The same column holds all three.

**Key Characteristics:**

- Warm, understated editorial typography.
- A continuous plum navigation band aligned to the reading column.
- Flat, document-native components with visible links and precise metadata.

## Colors

Warm paper and dark ink trade places at night. The masthead keeps its color.

### Primary

**Plum Ink** marks the 5px top edge, navigation band, quotation rules and filled actions. In light mode it also colors links and focus outlines. Hover lightens links; pressing darkens them. In dark mode links start at plum-400 and move to plum-300 for hover, active and focus outlines.

**The Fixed Ink Rule.** Keep the band and filled buttons Plum Ink in both themes. Use `--link`, not `--accent`, for links on the page.

### Neutral

**Printing Ink** on **Warm Paper** becomes **Moonlit Paper** on **Midnight Plum**. Use `--text-secondary` for bylines and quotations, `--text-muted` for dates, `--surface` for inputs and `--surface-sunken` for code. Component colors above describe light mode; `static/tokens.css` supplies the semantic overrides for system dark mode and explicit themes.

## Typography

Self-hosted Newsreader sets headings, IBM Plex Sans carries prose and IBM Plex Mono marks navigation, dates, code and language labels. The families and fallbacks above follow `static/styles.css` and `static/tokens.css`.

### Hierarchy

- **Display:** H1, the only heading with tightened tracking.
- **Headline:** H2 and the masthead name. **Title:** H3. H4–H6 keep the serif at body size.
- **Archive title:** Title size, medium weight, 1.3 line height. Keep the date close beneath it.
- **Body:** Fluid 17–19px at a 16px root. Emphasis uses italic or weight 600.
- **Meta:** Navigation adds uppercase and 0.04em tracking. **Label:** reserved for language tags. Code uses 0.875em mono with 1.5 line height.

## Layout

Center a single 42rem content column with `clamp(1.25rem, 5vw, 4rem)` padding on each side. Leave 1rem between paragraphs, 3rem before major sections and 4rem before the ruled footer. Only the navigation paint extends beyond the column.

At 34rem and below, tighten navigation gaps, remove its tracking, reduce the masthead name to title size and hide the archive year rail. At 24rem and below, stack the 6rem portrait and introduction on home and CV pages. Let links wrap rather than hiding them.

## Elevation & Depth

Flat, typographic and document-native. Hairlines divide entries; a slight change in background sets code apart. The navigation’s `0 0 0 100vmax var(--accent)` shadow is clipped vertically to extend the band without widening the layout. It creates no apparent lift. The shared stylesheet uses no animated transitions.

## Shapes

Use 1px rules between rows and a 2px plum rule beside quotations. Small corners (3px) belong to inline code, navigation links, tags and search controls. The softer 5px corner belongs to portraits, filled buttons and code blocks.

## Components

- **Navigation:** White links sit on plum. Hover and press deepen the fill. The current page reverses to Printing Ink on white. Inset focus outlines are white, or dark on the current page. The separate CA/EN switch underlines the current language.
- **Links:** Keep the 1px underline 0.18em below the text. Default keyboard focus uses a 2px outline with 2px offset.
- **Filled action:** A compact mono label on plum, darkening on hover and press. Navigation links, buttons and search controls have a 44px minimum height.
- **Search:** A visible label precedes a wrapping input and outlined submit button. Hover gives the submit button a sunken background and the link hover color.
- **Archive row:** A 4.5ch year rail sits 1.5rem from the linked title. Keep the full date in the metadata even when the rail disappears. Pair the outlined language tag with a screen-reader language name.
- **Code:** Preserve whitespace and wrap long tokens visually. Inside a block, remove inline code padding and background so the sample reads as one surface.

## Do's and Don'ts

### Do:

- **Do** align the masthead, navigation text and article to the same 42rem column.
- **Do** keep the 2px keyboard focus indicator visible against its immediate background.
- **Do** keep the portrait, serif name and plum band as personal identifiers.

### Don't:

- **Don't** turn the archive into a grid of raised marketing cards or decorate it with gradients.
- **Don't** replace the author’s voice with terminal gimmicks or strip out identifying details for minimalism.
- **Don't** animate reading controls or ornament the page in ways that compete with the text.
