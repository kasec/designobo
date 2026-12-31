# Creative Director Templates & Schemas

## 1. Option Card HTML Structure (One Direction per Designobo Screen)

Push each option in a round as its own screen (`r1-opt-a-<slug>.html`, `r1-opt-b-<slug>.html`, `r1-opt-c-<slug>.html`) so Designobo's card-level **★ Favorite / 👍 Like / ✕ Reject + Note** bar maps 1:1 to that option.

Every option card should include:
1. **Top Header Strip:** Round tag (`Round 1 · Visual Direction`), plain-English title, and the **real design term** in a subtle badge (e.g. `Editorial Swiss Grid`, `Snappy Spring Physics`).
2. **Real Outside Reference Panel:** Captured thumbnail (`<img src="/api/projects/{project}/assets/ref-....png">`), creator/site attribution, and clickable external link (`target="_blank" rel="noopener"`). Clearly label it `Outside Reference`.
3. **Live Interactive Specimen Panel** (for Web/UI, Transitions, Logos, Pixel Sprites, Video Demos): A real hoverable/clickable/playable miniature built in HTML/CSS/SVG/Canvas so the user can *feel* the choice, labeled `Live Interactive Demo`.
4. **Plain-English Breakdown ("Why this works"):**
   - **Feeling it gives:** 1 sentence in everyday words.
   - **Key ingredients:** 3–4 concrete bullets (e.g. palette contrast, type pairing, corner radius, easing curve, outline thickness).
   - **Best when / Watch out for:** 1 honest tradeoff so the user can judge fit.

## 2. Persistent Decision Map (`decision-map.md`, stored via `save_asset`)

Update after every round so multi-session explorations resume seamlessly (like `/wayfinder`):

```markdown
# Creative Discovery Map — <Project Title>

## Destination
<1–2 lines: what asset/UI/animation we are defining and where it will be used.>

## Domain & Context
- **Domain Playbook:** <web-ui | transitions-motion | logos-brand | game-characters-sprites | video-demo-animations>
- **Audience & Platform:** <who uses it, desktop/mobile/game engine/social>
- **Designobo Project:** `<project-id>`

## Decisions So Far
- **Round 1 (<Dimension>):** Chose `<Option>` (`<design term>`) — <1-line reason from user feedback>.
  - Winning ref: <title> (<url>)
  - Rejected: `<Option>` — <why rejected>

## Open Dimensions (Frontier)
- [ ] <Next dimension to explore>
- [ ] <Remaining dimension>

## Not Yet Specified (Fog)
- <Coarser questions that depend on open dimensions>

## Out of Scope
- <Anything explicitly ruled out>
```

## 3. Final Machine-Readable Deliverable (`creative-brief.md`)

Save to Designobo (`save_asset` → `creative-brief.md`) and offer to copy into the user's repo:

```markdown
# Creative Brief — <Project Title>

## 1. Objective & Context
- **What we're creating:** <subject>
- **Audience & Tone:** <plain-English mood + 3–5 adjectives>
- **Target Medium / Constraints:** <web / mobile / pixel grid / 16:9 demo / print>

## 2. Chosen Design Direction & Vocabulary
- **Primary Style / Archetype:** <real design term> — <plain-English explanation>
- **Guiding Principles:**
  1. <Principle + concrete rule>
  2. <Principle + concrete rule>
  3. <Principle + concrete rule>

## 3. Concrete Visual & Motion Specs
- **Color System:** <exact oklch + hex tokens: surface, ink, accent, muted, contrast rules>
- **Typography / Silhouette / Grid:** <font pairings, scale, spacing rhythm, or sprite canvas/pixel/outline rules>
- **Motion & Pacing (if applicable):** <durations, easing curves/spring params, choreography beats, reduced-motion fallback>

## 4. Curated Outside References
| Reference | Source URL | What to Borrow | What to Ignore |
|---|---|---|---|
| <Name> | <URL> | <specific trait> | <specific trait> |

## 5. Explicit Anti-Patterns (Do NOT Do)
- <Rejected style/trait from ✕ cards and user notes>

## 6. Ready-to-Paste Execution Prompts

### Prompt A — For a Coding / UI / Animation Agent
> <Self-contained, concrete prompt embedding the tokens, principles, and anti-patterns above.>

### Prompt B — For an Image / Asset Generation Agent (if applicable)
> <Self-contained visual generation prompt with style, silhouette, lighting, palette, and negative constraints.>
```

## 4. Optional Personal Taste Profile (`~/.config/designobo/taste-profile.md`)

Only create or append to this file when the user opts in:

```markdown
# Personal Creative Taste Profile

## Recurring Likes
- <e.g. Warm editorial surfaces, high-contrast typography, snappy 220ms ease-out transitions>

## Recurring Dislikes (Default Anti-Patterns)
- <e.g. Generic neon purple/cyan SaaS gradients, bouncy cartoon overshoot on utility apps>

## Domain Notes
- **Web/UI:** ...
- **Transitions:** ...
- **Logos:** ...
- **Game Sprites:** ...
- **Video Demos:** ...
```
