# Domain Playbook: Web & App UI Design

Use when the user wants a landing page, SaaS dashboard, portfolio, store, or web app redesign and doesn't know how to describe the aesthetic, layout, or visual hierarchy they want.

## 1. Interview Rounds (Walk in Order)

### Round 1 — Visual Archetype & Mood (The "Room Feel")
Show 3–4 sharply contrasting real-world aesthetics (never 4 clones of generic dark purple SaaS):
- **A. Warm Editorial / Craft** (`Editorial Minimalism`) — warm paper/stone canvas, expressive serif headlines + clean sans body, generous whitespace, calm authority.
- **B. Precision Technical / Studio** (`Swiss / Linear Utility`) — crisp 1px hairlines, subtle neutral surfaces, tabular monospace accents, dense scannable clarity.
- **C. Tactile Playful / Neo-Physical** (`Tactile / Soft-Skeuomorphic`) — subtle surface elevation, friendly rounded geometry, warm accent pops, approachable energy.
- **D. High-Contrast Bold / Expressive** (`Neo-Brutalist / Poster`) — oversized display type, bold color blocking, crisp borders, unforgettable personality.

### Round 2 — Color Surface, Contrast & Accent Restraint
Test 3 concrete palettes applied to the winning archetype:
- **Light & Airy** (warm off-white or cool studio white + single restrained accent)
- **Low-Glare Dark Studio** (near-black neutral gray in `oklch`, zero muddy blues, crisp high-contrast ink)
- **High-Personality Dual Tone** (distinct brand surface or editorial tint + strong primary action)

### Round 3 — Information Density, Navigation & Typography Voice
Show 3 live mini-layouts with real content:
- **Spacious Narrative** (marketing / storytelling, wide margins, 1 focus per viewport)
- **Balanced Workspace** (hideable sidebar + clean topbar + airy cards, great for SaaS tools)
- **Compact Power-User** (tight row height, keyboard-first hierarchy, tabular data)

### Round 4 (Stage 2) — Tailored Hero / Primary Screen Probes
Build 2–3 real responsive HTML/CSS prototypes of the user's actual main screen on Designobo (using `oklch()`, fluid `clamp()` type, and realistic copy — never lorem ipsum) so the user can inspect desktop (`1280px`) and mobile (`390px`) side by side.

## 2. Free Outside Reference Sources & Search Queries

| Source | Best For | Web Search Pattern |
|---|---|---|
| **Godly** (`godly.website`) | Cutting-edge marketing sites & typography | `site:godly.website <category> minimal OR editorial OR dark` |
| **Landing Gallery / Lapa.ninja / Saaspo** | SaaS landing pages & pricing structures | `site:saaspo.com <topic>` / `site:lapa.ninja <topic>` |
| **Awwwards** (`awwwards.com`) | Expressive web craft & creative layouts | `site:awwwards.com/sites <style> <industry>` |
| **Component Gallery / Refero / Mobbin** | Real app UI patterns, dashboards, nav | `site:refero.design <pattern>` / `site:mobbin.com <app type>` |
| **Reddit** | Real critiques & indie redesigns | `site:reddit.com/r/web_design OR site:reddit.com/r/UI_Design <topic>` |
| **X / Twitter** | Current craft trends & design engineers | `site:x.com "landing page" OR "redesign" UI design <style>` |

## 3. Live Interactive Specimen Recipe (Stage 1 Cards)
Each Round 1–3 Designobo card pairs a real captured gallery screenshot with a **live interactive mini-component** (a tiny card + button + badge + headline in that exact style) so the user sees real typography rendering, hover response, and surface contrast right inside the canvas.

## 4. Creative Brief Must Specify
- Surface & ink palette in `oklch()` + hex (canvas, surface, border, primary ink, muted ink, single accent).
- Typography pairing (display font + body font + mono font) and scale rhythm.
- Corner radius system, elevation strategy (hairline borders vs soft shadows), and density target.
- Navigation shell (topbar-only vs hideable sidebar vs mobile bottom/stack) and rejected anti-patterns.
