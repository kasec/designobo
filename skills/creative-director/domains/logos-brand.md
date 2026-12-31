# Domain Playbook: Logos & Brand Identity

Use when the user wants a new logo, app icon, favicon, wordmark, or brand mark and doesn't know what category of logo or visual metaphor fits their brand.

## 1. Interview Rounds (Walk in Order)

### Round 1 — Logo Structure (What Kind of Mark?)
Show 4 classic logo categories side by side with real iconic/indie examples + plain-English explanations:
- **A. Pure Symbol / Abstract Mark** (`Pictorial / Geometric Mark`) — a single unmistakable icon (works at 16px favicon & app icon; builds recognition through simple geometry).
- **B. Lettermark / Monogram** (`Monogram`) — 1–3 initials crafted into a custom interlocking or geometric shape (timeless, sharp for studios, dev tools, and personal brands).
- **C. Distinctive Wordmark** (`Logotype`) — the full name set in custom/modified typography with one clever visual twist (immediate readability, zero ambiguity).
- **D. Emblem / Mascot / Badge** (`Emblem / Character Mark`) — illustrated badge, crest, or memorable character (warm, storied, great for games, craft goods, communities).

### Round 2 — Visual Construction & Tone
Show 3–4 contrasting craft approaches for the chosen structure:
- **Geometric Minimal / Swiss** (constructed from circles, grids, and clean negative space; single color first)
- **Organic / Hand-Crafted / Ink** (subtle imperfections, brush/stamp warmth, artisanal feel)
- **Dimensional / Glossy / Tactile App Icon** (subtle lighting, bevels, layered depth suited to iOS/macOS app icons)
- **Sharp Neo-Retro / Cyber / Emblem** (bold line weights, high-contrast silhouette, pixel/arcade or industrial edge)

### Round 3 — Visual Metaphor & Color Restraint
Test 3 distinct concept metaphors (literal vs abstract vs clever negative-space pun) in **strict black-and-white first** (if a logo fails in 1-color monochrome, color won't save it!), then preview 2–3 focused color pairings (1–2 brand colors max + light/dark inversions).

### Round 4 (Stage 2) — Tailored Logo Lockup Probes
Put 3–4 custom candidates for the user's actual brand on Designobo (`probe-a.html`, `probe-b.html`, `probe-c.html`). Each card renders the candidate in **4 real stress tests**:
1. Large hero mark on light surface
2. Inverted mark on dark surface
3. Tiny `32×32` & `16×16` favicon/app-icon test
4. Horizontal navbar lockup (mark + brand name)

For geometric/monogram/wordmark logos, author crisp, clean inline SVG vectors directly. For illustrated mascots/emblems, invoke the host agent's image generator when available and upload via `save_asset` (falling back to clean SVG/annotated silhouette sheets if unavailable).

## 2. Free Outside Reference Sources & Search Queries

| Source | Best For | Web Search Pattern |
|---|---|---|
| **Logobook** (`logobook.com`) | Pure black-and-white geometric & negative-space marks | `site:logobook.com <shape OR concept>` |
| **Brand Archive / LogoArchive** | Timeless modernist & Swiss brand marks | `site:brandarchive.xyz <category>` / `site:logoarchive.shop <concept>` |
| **Brand New (UnderConsideration)** | Real rebrand case studies & before/after rationale | `site:underconsideration.com/brandnew <industry>` |
| **Dribbble / Behance** | Contemporary app icons, mascots, wordmarks | `site:dribbble.com/shots logo <style> <concept>` |
| **Reddit** | Real critiques & indie brand marks | `site:reddit.com/r/logodesign OR site:reddit.com/r/WillPatersonDesign <topic>` |
| **X / Twitter** | Indie studio & app icon designers | `site:x.com ("app icon" OR "logo design" OR "wordmark") <style>` |

## 3. Live Interactive Specimen Recipe (Stage 1 Cards)
Each card displays real captured external marks alongside a tiny interactive **Scale & Surface Stress Tester** (buttons to toggle Light / Dark / 16px Favicon / App Icon Squircle) so the user immediately learns why simplicity matters at small sizes.

## 4. Creative Brief Must Specify
- Logo structure (symbol, monogram, wordmark, mascot/emblem) + chosen visual metaphor.
- Construction rules (stroke weight, corner geometry, grid/symmetry, monochrome-first test).
- Exact color palette (primary mark color, light/dark inversions, monochrome fallback) + typography pairing for wordmark lockup.
- Minimum size constraints (favicon/app icon readability) and explicit cliché anti-patterns to avoid.
