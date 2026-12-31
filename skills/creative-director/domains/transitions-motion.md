# Domain Playbook: UI Transitions & Motion

Use when the user wants hover effects, page/view transitions, drawer/modal reveals, micro-interactions, or tactile animation feel, and doesn't know motion vocabulary (easing curves, springs, choreography, interrupts).

## 1. Interview Rounds (Walk in Order)

Motion cannot be chosen from still screenshots — **every Stage 1 option card MUST include a clickable / hoverable / replayable live HTML/CSS/JS specimen** so the user physically clicks and feels each option on Designobo (remind them to switch Designobo to **Interact** mode!).

### Round 1 — Motion Personality (How It Moves)
Show 3–4 contrasting live playable cards (same UI action — e.g., opening a card/panel + clicking a button + switching tabs — driven by different physics):
- **A. Crisp & Invisible** (`Fast Ease-Out`, 150–200ms, `cubic-bezier(0.23, 1, 0.32, 1)`) — starts fast, settles cleanly with zero bounce. Feels like a precision instrument (Linear, Stripe, macOS).
- **B. Alive & Physical** (`Damped Spring`, subtle settle, ~280–360ms) — feels like objects have slight weight and momentum (iOS Dynamic Island, Framer, Emil Kowalski / Rauno craft).
- **C. Editorial & Cinematic** (`Measured Expo-Out + Clip-Path Reveal`, 350–500ms) — unhurried wipe/mask reveals, staggered typography, magazine-like calm.
- **D. Snappy & Playful** (`Bouncy Spring / Micro-Squash`, overshoot) — tactile pop and delight suited to consumer, creative, or game-adjacent products.

### Round 2 — Spatial Choreography (How Elements Enter & Relate)
Show 3 live interactive patterns for the user's specific transition trigger (e.g., list → detail, modal open, tab switch, card hover):
- **Shared-Element / Morph** (originates from the clicked trigger; smooth `transform` + `scale` or View Transitions API)
- **Layered Slide + Subtle Scale** (background dims/recedes slightly while foreground slides in smoothly)
- **Mask / Clip-Path Wipe** (`clip-path: inset(...)` reveal — sharp, zero layout jump)

### Round 3 — Micro-Interaction Feedback & Restraint Budget
Clarify *where* motion earns its keep vs where staying still is better:
- Pressable `:active` scale (`0.97` vs none), hover lift vs color-only shift, loading skeletons/shimmers, and `prefers-reduced-motion` behavior.

### Round 4 (Stage 2) — Tailored Interactive Prototypes
Build 2–3 full interactive HTML/CSS/JS prototypes of the user's actual component or flow (with a replay button and live speed/curve inspector readout) on Designobo.

## 2. Free Outside Reference Sources & Search Queries

| Source | Best For | Web Search Pattern |
|---|---|---|
| **Emil Kowalski / Rauno Freiberg / Jakub Krehel** | Gold-standard web interaction craft | `site:emilkowal.ski <motion topic>` / `site:rauno.me/craft` |
| **CodePen** (`codepen.io`) | Live inspectable CSS/JS transition demos | `site:codepen.io <transition type> css OR spring OR clip-path` |
| **Codrops** (`tympanus.net/codrops`) | Expressive page & hover transitions | `site:tympanus.net/codrops <transition> demo` |
| **Motion / Framer / CSS View Transitions** | Spring physics & View Transitions API patterns | `site:motion.dev/examples` / `"view-transition-name" demo` |
| **X / Twitter** | Design engineers sharing real UI motion clips | `site:x.com ("micro-interaction" OR "spring" OR "UI animation" OR "design engineering") <component>` |
| **Reddit** | CSS/JS animation critiques & showcases | `site:reddit.com/r/Frontend OR site:reddit.com/r/CSS OR site:reddit.com/r/webdev animation transition` |

## 3. Live Interactive Specimen Recipe (Stage 1 Cards)
Every Stage 1 card embeds:
1. A real captured outside reference + link ("See original in motion ↗").
2. A **playable sandbox** with at least 3 triggers: **Click / Toggle**, **Hover**, and **Replay at 0.3x Slow-Mo** so the user can literally watch the acceleration curve in slow motion!
3. Plain-English curve visualizer (tiny inline SVG curve + exact ms / cubic-bezier / spring numbers).

## 4. Creative Brief Must Specify
- Motion personality + exact tokens (fast micro `120–160ms`, UI transition `200–300ms`, reveal `350–450ms`, exact `cubic-bezier(...)` or spring `stiffness / damping / mass`).
- Strictly compositor-friendly properties (`transform`, `opacity`, `clip-path`) — never animating layout properties (`width`, `top`, `margin`).
- Trigger map (which elements animate, which stay instant) and `prefers-reduced-motion: reduce` fallback rule.
