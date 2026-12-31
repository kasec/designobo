---
name: creative-director
description: Visual creative discovery interview for non-designers. Interviews you round-by-round like /grill-me + /wayfinder using real online references (galleries, Reddit, X, CodePen, Lospec, itch.io) and live interactive samples on Designobo to help you discover what you want across Web/UI design, UI transitions/motion, logos/brand identity, game characters/sprites, or video demo animations, then outputs a Creative Direction Board + creative-brief.md.
---

# Creative Director — Visual Discovery Interview

Help a user who does not know design jargon discover what they want by **showing real outside examples and interactive specimens** on Designobo, translating every visual choice into plain-English design principles, and converging on a concrete **Creative Direction Pack**.

Never ask the user to name styles or techniques they don't know ("What easing curve do you want?", "Brutalist or Swiss?"). Instead, **research real samples first, place 3–4 contrasting options side by side on Designobo**, explain the underlying principle in plain language, let the user react visually (★ Favorite / 👍 Like / ✕ Reject + notes on Designobo or in chat), and narrow the design tree round by round.

## Domain Playbooks (Read One Before Round 1)

Load the matching playbook as soon as the user states what they want to create:

| Trigger | Read |
|---|---|
| Web pages, dashboards, SaaS apps, landing pages, design systems | [`domains/web-ui.md`](domains/web-ui.md) |
| Hover effects, page transitions, springs, drawers, micro-interactions | [`domains/transitions-motion.md`](domains/transitions-motion.md) |
| Brand marks, app icons, wordmarks, monograms, mascots | [`domains/logos-brand.md`](domains/logos-brand.md) |
| Game characters, pixel art, sprite sheets, enemy/NPC design | [`domains/game-characters-sprites.md`](domains/game-characters-sprites.md) |
| Product launch demos, HTML choreographed animations, teaser videos | [`domains/video-demo-animations.md`](domains/video-demo-animations.md) |

Supporting references (load on demand):
- External sample research & capture CLI + optional paid connectors: [`references/research-tools.md`](references/research-tools.md)
- Moodboard HTML structure, decision map, taste profile, and brief schemas: [`references/templates.md`](references/templates.md)

## Workflow

### Step 1 — Orient, Load Memory & Open a Designobo Project
1. Clarify the **subject & audience** in one short question only if missing (what is this for, who sees it, where does it live). Skip if already stated.
2. Read the matching playbook in `domains/`.
3. Check for an existing personal taste profile at `~/.config/designobo/taste-profile.md`. If present, summarize any relevant standing preferences and ask whether to apply or ignore them for this project.
4. Create (or resume) a Designobo project via MCP `create_project` (e.g. `id: "discover-<slug>"`, `org: "creative-discovery"`).
   - If resuming an existing project, call `list_assets` and `list_screens` and read `decision-map.md` (stored as a project asset) + `get_feedback` to pick up cleanly at the current frontier.
   - If Designobo MCP is unavailable in the current environment, fall back to rendering visual boards inline with T3 `html_render` (or local HTML files) and reading reactions from chat.

**Done when:** Domain playbook is loaded, Designobo project exists, and `decision-map.md` is initialized with the Destination and open dimensions.

### Step 2 — Stage 1 Rounds: Real Outside References + Interactive Primitives (2–4 rounds)
Walk the playbook's decision dimensions from **broadest vibe/silhouette** down to **tactile craft details** (typically 3–4 rounds; never ask more than one core dimension per round):

1. **Research real outside samples** using the playbook's source list and [`references/research-tools.md`](references/research-tools.md):
   - Run targeted web searches across galleries, Reddit, X/Twitter, CodePen, Lospec, or itch.io.
   - Capture real thumbnails/screenshots into the Designobo project with `scripts/research-references.mjs capture --push ...` (or `save_asset`) so visuals render reliably from `/api/projects/{project}/assets/{name}` without broken hotlinks.
   - Always cite the original source URL and creator/site on each card.
2. **Build 3–4 contrasting option cards** on Designobo via `save_screen` (e.g. `r1-opt-a-editorial.html`, `r1-opt-b-tactile.html`, `r1-opt-c-kinetic.html`):
   - Each card presents **one clear visual direction** (never mash 4 unrelated styles onto one card — separate cards let the user react ★ / 👍 / ✕ and leave a note per direction!).
   - Include: real captured reference image(s), a **plain-English explanation** of the principle ("Why this feels the way it does" + the real design term in parentheses so the user builds vocabulary), a **live playable HTML/CSS/SVG/Canvas specimen** whenever the domain involves layout, typography, motion, logo geometry, or animation, and a link to the original outside sample.
3. **Collect visual feedback**:
   - Invite the user to click **★ Favorite / 👍 Like / ✕ Reject** and drop quick notes right on the Designobo cards (or reply directly in chat), then tell you "ready" (or answer via `ask_question`).
   - Call MCP `get_feedback(project)` to read every reaction and note before advancing.
4. **Update `decision-map.md`** (via `save_asset` with `name: "decision-map.md"`):
   - Record what was chosen, what was explicitly rejected (anti-patterns), and what dimensions remain on the frontier.

**Done when:** Every major dimension in the playbook is locked (visual direction, palette/mood, typography or silhouette/proportion, motion/pacing if applicable) with zero contradictions.

### Step 3 — Stage 2 Round: Tailored Concept Probes (1–2 rounds)
Now synthesize the user's winning Stage 1 ingredients into **2–4 concrete concepts applied to the user's actual subject**, placed side-by-side on Designobo (`probe-a.html`, `probe-b.html`, `probe-c.html`):

- **Web/UI, Transitions, Choreographed Video Demos:** Build real interactive HTML/CSS/SVG/JS prototypes tailored to the user's product copy and flow.
- **Logos/Brand:** Build crisp vector SVG marks shown on light, dark, favicon (`32px`), and wordmark lockups. If the user wants an illustrated/mascot mark and the host agent provides an image generator (e.g., `image-generator` subagent), invoke it and upload results via `save_asset`.
- **Game Characters/Sprites:** For pixel art, render zoomable HTML Canvas / SVG sprite sheets with live idle/walk frame playback and palette swatches. For painted/illustrated/3D concepts, invoke the host agent's image generator when available and upload concept sheets via `save_asset`; if unavailable, build an annotated silhouette/proportion/palette reference sheet.

Read final reactions via `get_feedback` and run one refinement pass if the user wants to remix elements ("A's silhouette with B's palette").

**Done when:** The user confirms a winning direction (or explicit remix) with no remaining ambiguities.

### Step 4 — Deliver the Dual-Format Creative Direction Pack
Produce both artifacts before ending:

1. **Visual Creative Direction Board (`creative-direction-board.html`)** saved on Designobo via `save_screen`:
   - Winning concept preview, curated winning outside references (with links), exact color swatches (`oklch` + hex), typography/proportion rules, live playable motion curves or animation loop, and a clear **"Do / Don't" anti-pattern strip**.
2. **Machine-Readable Brief (`creative-brief.md`)** saved both as a Designobo asset (`save_asset` → `creative-brief.md`) and in the user's target workspace if requested:
   - Uses the schema in [`references/templates.md`](references/templates.md): Project Context, Chosen Principles & Design Vocabulary, Visual & Motion Specifications (exact tokens, curves, grid/pixel dimensions), Annotated External Reference Links, Explicit Anti-Patterns (from rejected cards), and **Ready-to-Paste Execution Prompts** tailored to downstream agents (coding agent, image generator, or animator).
3. **Optional Taste Profile Update:** Ask once whether to append durable cross-project likes/dislikes to `~/.config/designobo/taste-profile.md`.

## Guardrails
- **Show before asking:** Never ask a purely abstract design question when a visual comparison card can demonstrate the difference in 3 seconds.
- **Real outside samples are mandatory:** Never fabricate fake external URLs or pretend synthetic cards are real external showcases. Always label real captured external references vs custom live specimens clearly.
- **Honest source handling:** Never attempt to bypass logins, paywalls, or anti-bot CAPTCHAs. If a site blocks automated capture, link directly to the discovered URL and use an alternative open gallery or OpenGraph preview.
- **Keep cards scannable:** One direction per Designobo screen card (`r1-opt-a-...html`, `r1-opt-b-...html`) so card-level ★ / 👍 / ✕ reactions map 1:1 to choices.
