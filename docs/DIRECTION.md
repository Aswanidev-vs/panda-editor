---
project: Panda Editor landing page
date: 2026-12-25
domain: marketing-and-commerce
surface: explore / decide / build
tier: 3
status: active
dial: 3
move: artifact + argument
spatial_topology: asymmetric editorial stage -> workbench -> architecture -> gallery -> build
temperament: warm-technical, quiet-confident, tactile
value_key: low-key dark with warm ivory ink and sage light
color_mode: achromatic + sage accent (coral/amber/green only from logo window dots)
palette_source: project materials (Logo.png + current Graphite & Sage theme)
type_class: expressive grotesque display + humanist sans body + mono technical voice
motion: crisp architectural, scroll-coupled reveals, one living moment per section
engine: The panda peeks from behind the code window — every panel is a real tool, every flourish points at the GPU-rendered workspace.
borrowed_from: industrial product photography -> principle of staged object + negative space; leaving behind studio backdrops, price tags and glossy renders
---

# Direction — Panda Out of the Terminal

**For / Context:** Developers evaluating a Go-native desktop editor; first-time visitors arriving from a repo/README, on desktop or phone, low-light workspace.
**Job in 10s:** Understand that Panda Editor is a real GPU-drawn editor built in Go with Wails 3.2 FluidUI, see the product working, and know how to build it from source.
**Core tension:** Showing technical depth (Go, Wails, FluidUI, ConPTY) vs. making the page feel warm, human and immediate rather than a spec sheet.

## Modal Clichés & Decision
- Dark SaaS hero with purple glow and pill badges — **depart**: use the logo's graphite/ivory/sage and a real product stage.
- Three identical icon cards in a row — **depart**: use an asymmetric workbench grid with live palette and terminal demos.
- Fake logo wall, ratings and testimonials — **depart**: no invented proof; use real screenshots, real commands and real architecture.

## Concept Distribution (Selected vs. Explored)
1. [typicality: high] Centered headline + screenshot + feature cards — rejected: forgettable and hides the product's character.
2. [typicality: med] **SELECTED**: Editorial product stage with the panda peeking over a live app window, a tilted sage ribbon, then a workbench with interactive command palette and typed terminal, a node-and-line architecture diagram, screenshot gallery and build commands. Moves topology, information model, material, typography and motion (5/6 axes).
3. [typicality: low] Full-screen fake IDE that visitors must operate to read anything — rejected: obscures the pitch and breaks mobile comprehension.

## Identity & Morphological Coordinates
- **Topology / Info model:** Asymmetric hero stage → workbench (real UI demos with Flip-filtered palette and draggable window) → architecture diagram → screenshot gallery → CLI sibling → build/download.
- **Temperament / Material:** Warm-technical; graphite layers, ivory copy, sage light, paper-warm panda logo, hairline borders, small window-dot accents.
- **Dial 3:** Learn one interaction (palette demo, gallery tabs) vs. gain a felt sense of the editor; spend on hero stage and live demos, keep navigation and build steps conventional.
- **Engine / Making rule:** Everything behaves like a well-built desktop tool: panels reveal like windows opening, lines connect like architecture, and the panda is always peeking from behind the interface.
- **Signature detail:** The diagonal sage ribbon behind the app window and the three tiny window dots echoing the logo.
- **Voice register:** Terse, exact, lightly playful. No hype, no invented benchmarks.

## Identity Isolation Firewall
- **Borrowed principle:** From industrial product photography, take staged-object negative space and one directional light source — leaving behind studio backdrops, glossy renders and e-commerce chrome.
- **Alien sibling blocked:** Luxury watch boutique — zero gold serif, zero price tags, zero velvet, zero fake heritage.

## Color, Type & Motion
- **Palette:** Existing logo/theme materials. Ground `#0E1014`, elevated `#181C24`, ink `#F1F0EA`, muted `#A6ACB8`, sage `#9BCB99`, cream `#F4EFE4`; coral/amber/green only as window-dot details. Body text contrast checked against rendered surfaces.
- **Typography:** Bricolage Grotesque display (expressive, tight, large), Spline Sans body, Spline Sans Mono for commands, labels and architecture. Fluid `clamp()` scale; no unexamined default stack.
- **Motion:** GSAP + ScrollTrigger + Flip, Draggable/Inertia and Observer. Architectural timeline on load; scroll reveals vary by section; palette filtering uses Flip; hero window is draggable with inertia; gallery swipe uses Observer; all disabled or reduced under `prefers-reduced-motion`.

## Material, Proof & Navigation
- **Real material:** Logo.png, four real app screenshots in assets/, repo build commands, actual feature set.
- **Navigation & mobile re-composition:** Sticky compact header with sheet-style mobile menu; hero stacks copy before stage; workbench becomes single column; diagram scales; gallery tabs wrap; build commands stack.
- **State risks:** Missing screenshot fallback (alt + dark ground), palette zero-results status, CDN failure leaves static content visible, mobile menu escape/close, reduced-motion path.

## Checks & Assumptions
- **Swap test:** Replacing the name would break the panda-peek stage, window-dot accents, CLI sibling copy and Go/Wails/FluidUI architecture — not just copy.
- **Brand Fidelity Test:** Palette, logo and screenshots come from the actual project; Graphite & Sage matches the shipped app theme.
- **Anti-attractor check:** Not purple SaaS, not cream+terracotta editorial, not dark-instrument house style.
- **Assumptions / Open push points:** Repo URL assumed `github.com/Aswanidev-vs/panda-editor`; no binary download is offered yet, so the CTA leads to source/build steps.
