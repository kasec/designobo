# Domain Playbook: Video Demo Animations & Launch Teasers

Use when the user wants a product demo animation, SaaS hero loop, Twitter/X changelog video, or animated feature showcase — whether rendered as a **zero-video pure-HTML choreographed screen** (Designobo's specialty; see `docs/ANIMATION_AND_PROMPTS_GUIDE.md`) or exported via **Remotion / Playwright video capture / Motion Graphics**.

## 1. Interview Rounds (Walk in Order)

Every Stage 1 card MUST include a **playable looping miniature** inside Designobo (with Replay & Pause controls) paired with real outside launch-video/demo references!

### Round 1 — Storytelling Format (How the Product Is Shown)
Show 4 contrasting real-world product-demo formats:
- **A. Live UI Choreography / Simulated Cursor** (Linear / Vercel / Designobo `agent-live-demo` style) — simulated cursor glides to real DOM elements, clicks, triggers instant state changes, zero fluff, retina-crisp.
- **B. Kinetic Typography + Punchy UI Cuts** (Apple / Stripe / Raycast launch style) — big bold headline beats (`0.8s`–`1.4s`) alternating with tight cropped UI zoom-ins on key moments.
- **C. Terminal / Code-to-Result Split Screen** (Claude Code / Cursor / DevTools style) — live typing/thinking indicator on one side, real blueprint-to-painted visual result wiping into view on the other (`clip-path` reveals).
- **D. Stylized Abstract / Isometric Story** (Lottie / 3D / Illustrated flow) — metaphorical cards, connectors, and flowing pipelines explaining an invisible backend/AI concept.

### Round 2 — Pacing, Rhythm & Aspect Ratio
Show 3 playable pacing beats:
- **Rapid Social Hook (8–15s loop)** — zero slow intro; visual payoff within the first `1.5s`; built for X/Twitter/Product Hunt autoplay (muted by default → legible captions/callouts!).
- **Guided Feature Walkthrough (20–35s)** — 3 clear acts (Problem/Prompt → Action/Magic → Crisp Result), readable pause on the payoff frame before looping.
- **Ambient Hero Loop (6–10s seamless)** — subtle, calm background showcase sitting next to landing-page copy without competing for attention.
Plus aspect target: `16:9` wide (hero / YouTube / X), `1:1` or `4:5` (social feed), or `9:16` (vertical Reels/Shorts).

### Round 3 — Camera Craft, Transitions & Callouts
Choose the visual polish devices:
- **Dynamic Camera Zoom / Pan** (zoom 1.35× onto the clicked button/modal, then pull back to full frame)
- **Blueprint / Clip-Path Construction Wipe** (`clip-path: inset(0 0 100% 0)` → full reveal)
- **Cursor + Selection Box + Toast Callouts** (explicitly guides the viewer's eye without needing voiceover)
- **Output Engine:** Pure HTML/CSS/JS state-machine screen (embeddable directly on a website *and* recordable to MP4/GIF) vs Remotion React video project.

### Round 4 (Stage 2) — Tailored Playable Storyboard Probes
Build 2–3 real **live playable 10–20 second HTML/CSS/JS choreographed demo screens** on Designobo featuring the user's actual product name, key beats, timeline scrubber/replay button, and beat-by-beat timestamp bar!

## 2. Free Outside Reference Sources & Search Queries

| Source | Best For | Web Search Pattern |
|---|---|---|
| **X / Twitter** | Best-in-class SaaS launch videos & motion reels | `site:x.com ("launch video" OR "product demo" OR "motion design" OR "changelog video") SaaS` |
| **Remotion Showcase** (`remotion.dev/showcase`) | Programmatic React/HTML demo videos | `site:remotion.dev/showcase <topic>` |
| **Godly / Linear / Stripe / Raycast changelogs** | Live DOM hero demos & interactive showcases | `site:linear.app/changelog` / `site:raycast.com/changelog` |
| **Dribbble / Behance Motion** | Kinetic typography & UI reel transitions | `site:dribbble.com/shots "product demo" OR "saas video" OR "ui animation"` |
| **Reddit** | Indie launch video critiques & motion recipes | `site:reddit.com/r/MotionDesign OR site:reddit.com/r/SaaS OR site:reddit.com/r/AfterEffects "launch video" OR "product demo"` |

## 3. Live Interactive Specimen Recipe (Stage 1 Cards)
Each Stage 1 card runs a **real 6–8 second self-contained HTML/CSS/JS loop** showing that exact format (cursor glide vs kinetic type cut vs split-screen blueprint wipe) with a **Replay** button and visible beat timeline (`0s → 2s → 4s → 6s`) so the user feels rhythm and pacing firsthand.

## 4. Creative Brief Must Specify
- Format archetype, target aspect ratio, total duration, and muted-autoplay legibility rules.
- Exact **Beat-by-Beat Storyboard Table** (`Time`, `Visual Action`, `On-Screen Copy`, `Camera/Transition Technique`).
- Motion tokens (easings, zoom scale, cursor speed, stagger intervals) and visual styling tokens (surface, typography, callout badges).
- Delivery engine (`Designobo Pure-HTML State Machine` and/or `Remotion`) + export plan (live embed vs MP4/GIF capture) + rejected anti-patterns.
