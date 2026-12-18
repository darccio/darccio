# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Four audiences have equal standing:

- First-time visitors want to understand who Dario Castañé is and what he does.
- Developers need documentation, code and stable import paths for his open-source projects.
- Readers explore writing on technology, politics and society and follow new work through feeds.
- Professional contacts, potential collaborators and conference organizers look for relevant experience, talks and ways to get in touch.

## Product Purpose

dario.cat is Dario’s independent home on the web, professional portfolio and digital garden. It brings his professional work together with writing, interests and projects that evolve over time. Success means visitors can find what they came for without having to approach the site as a prospective employer, developer or regular reader first.

## Positioning

Dario publishes in his own voice on the same domain that serves documentation and Go import paths for software he maintains. A developer following a package path and a reader following an article can both discover the person behind the work.

## Brand Commitments

Catalan is the default language and an expression of Dario’s identity. Preserve personal authorship and a natural first-person voice. Personal pages also have English versions. The article archive includes Catalan, Spanish and English writing; project documentation is primarily in English.

## Capabilities and Constraints

- Zas builds Markdown and HTML into a static site using shared templates in `.zas/`. Cloudflare Pages currently publishes `.zas/deploy`. Keep the site portable and independent of proprietary platforms.
- Preserve existing URLs, feeds, microformats and Go import paths. Changes to personal pages must not break software imports or machine-readable content.
- Keep public writing distinct from personal data. Follow the CV processing restrictions in `README.md` and `CV/README.md`. Keep both CV URLs out of crawling, feeds, Standard.site and agent text collections.
- Respect the separate terms for site content, implementation code, project documentation and third-party material in `LICENSE` and `LICENSE-CODE`.

## Evidence on Hand

Use `about/`, `now/`, `posts/`, `projects/` and `talks/` for published background, current activity and work. Consult `en/` and `es/` for language-specific content and `.zas/projects.yml` for pinned project sources. Do not invent personal updates or professional claims.

## Product Principles

1. Give each audience a direct route to its task without making one audience the default.
2. Keep professional work in the context of Dario’s own writing and interests.
3. Let the collection grow while keeping old links, subscriptions and imports useful.
4. Protect reader access and personal privacy as publishing tools change.

## Accessibility & Inclusion

Keep pages fast and usable without browser JavaScript, including navigation and contact details. Preserve keyboard access, visible focus, skip links and language identification. Check reading order, contrast in light and dark modes, and reflow at 320px and with doubled text. Keep code readable without changing what readers copy.
