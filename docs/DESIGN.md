# Brand & design — Signal Chamber / Blue

## Identity
TG Sandbox is an independent local developer environment, not an official Telegram product.
The owner requested blue Studio and landing surfaces. Signal Chamber is our original
geometric identity: an open hexagonal enclosure represents a controlled sandbox, and an
internal pulse represents bot traffic. Retain this motif across the project; no paper plane,
official Telegram logo, company mark or affiliation implication. The mark is authored SVG
geometry, not a copied brand asset. No trademark clearance is claimed.

The primary mark is a 64-unit square with rounded ink container, open cyan chamber and
paper-colored signal. Use the exact supplied SVG for favicons and app marks at 16–64 px.
Use at least 8 px clear space at 40 px. Do not rotate, stretch, recolor arbitrarily,
add gradients, or place it inside a Telegram-like circular icon. The wordmark uses plain
text **TG Sandbox** (Studio suffix only in the local product). Keep the independent-project
disclaimer on public pages.

## Shared tokens
The identical `brand.css` copies in `site/assets/` and `internal/runtime/studio/`
are a deliberate dependency-free distribution boundary, guarded by byte-parity tests.
Use semantic aliases in surface-specific styles; do not duplicate new brand values.
- Ink #112841, paper #F2F8FF, surface #FFFFFF.
- Primary action #116FBA, signal #229ED9, mark #62C7FF, sky #D7EDFF, highlight #9EDBFF.
- Muted #49647E, line #CADBEA.
- Success #176B46, warning #805200, danger #B42336. Pair status colors with words/icons.
- System sans, monospace only for IDs, logs, payload fixtures and code. No external fonts.
- Spacing 4/8/12/16/24/32 px; radius 8/12/18 px; restrained shadows.
Primary text, muted text and white-on-primary meet the 4.5:1 normal-text target on their
intended backgrounds (automated contrast checks). Signal and highlight are accents, not
body text on white.

## Studio next
Preserve all actual runtime controls and tests. Replace the long stacked debug page
with a consistent workspace shell: chat, automation, inspector, bot configuration,
Business, Mini App and Stars. Make bot/user scope and connection state immediately visible.
Use accessible navigation, real form labels, empty states, error text, keyboard support,
responsive layout and reduced motion. Keep all secrets memory-only; no iframe or remote
assets. No fake metrics, disabled feature claims or imitation of official client branding.

## Public site next
Editorial headline, real Studio screenshots only after verification, source-backed
capabilities and semantic English documentation. No fake install command or public
release claim. Preserve canonical metadata, preview noindex, robots, sitemap and llms.txt.
Public site never includes live control API. Social image and deployment audit remain open.

This foundation refines the pre-existing mark and establishes shared tokens; final
layout, accessibility and visual browser review are not complete.

## Workspace shell implemented
Persistent local connection bar and seven explicit workspace destinations; selected view uses URL hash and back/forward navigation. Three-column conversation view on desktop, two-column at intermediate sizes, stacked cards on narrow screens. Only the selected view is visible; state and Control API remain unchanged. Shared brand tokens, keyboard focus and responsive layout used throughout. Browser layout/functional verification pending; no visual signoff yet.

## Public landing implemented
Replaced stale concept chat with an explicitly labeled static architecture illustration, seven-workspace capability grid, source quickstart, pinned compatibility evidence and release gates. Updated all four public pages to current source-only scope. No invented screenshots or metrics; browser visual inspection remains pending. No production deployment.

## Owner Relay integration (2026-12-13)
The owner's latest public design at 88a1328 supersedes Signal Chamber for the website. Retain Relay Gate mark, deep ink #080C14, icy blue #A0C6FF, white #F3F5F9 and secondary #9DAABD; original geometric mark, deterministic WebGL morph with Canvas2D and static fallback, one four-step walkthrough, responsive static documentation portal. See the imported design plans. Source runtime and SDK evidence remain canonical; the public animation is an illustration, not actual bot execution. Studio preserves the existing functional layout and accessible light tokens; shares Relay Gate on a dark tile. No official Telegram logos, no new fonts or remote dependencies. Integration CI and owner visual review pending.


## Owner Studio Relay alignment (2026-12-13)
The owner requested the desktop landing's design and original Relay Gate logo in the actual emulator. Studio now uses shared dark Relay tokens, light primary actions, restrained panel borders, icy-blue accents and a neutral dark conversation grid. Keep the seven real workspaces, DOM IDs, JS, API boundaries and responsive layout intact; no remote resources or decorative scroll animation in the working console. Existing light tokens remain for public components. Logo bytes already matched the landing and remain unchanged. Automated contrast and computed-style checks added; visual browser review pending.
