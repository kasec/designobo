# Domain Playbook: Game Characters & Sprites

Use when the user wants game characters, heroes, NPCs, enemies, or sprite sheets (pixel art, 2D vector/painted, or stylized 3D) and doesn't know art direction terms (resolution, perspective, palette discipline, silhouette readability, animation frame budgets).

## 1. Interview Rounds (Walk in Order)

### Round 1 — Visual Medium & Resolution Tier
Show 4 genuinely distinct game-art directions with real outside examples + plain-English readability & effort tradeoffs:
- **A. Chunky Micro Pixel Art** (`8×8` to `16×16` — PICO-8 / Celeste / Game Boy) — huge charm, fast to animate, every single pixel carries silhouette meaning.
- **B. Detailed Classic Pixel Art** (`24×24` to `48×48` — Stardew / Hyper Light Drifter / Blasphemous / SNES-GBA) — expressive faces, readable gear, richer shading & capes/hair motion.
- **C. Clean Hand-Drawn / Vector 2D** (Hollow Knight / Hades / Cult of the Lamb / Cuphead) — crisp linework, bold cel-shading, expressive fluid poses.
- **D. Stylized Painterly / Low-Poly / Diorama** (Tunic / Animal Crossing / Zelda Link's Awakening) — chunky toy-like silhouettes, soft lighting, readable shapes from afar.

### Round 2 — Camera Perspective & Proportions
Show 3 concrete proportion & angle options matching the user's game genre:
- **Side-View Platformer** (clean profile readability, strong run/jump/attack silhouettes)
- **Top-Down 3/4 RPG** (Zelda / Stardew angle — head/shoulders prominent, 4-direction walk readability)
- **Isometric / Tactical** (angled 2:1 grid — strong ground shadow & clear facing direction)
Plus **head-to-body ratio**: Chibi/Cute (`1:2`), Stylized Heroic (`1:3.5`–`1:4`), Realistic/Gritty (`1:6`+).

### Round 3 — Outline Style, Shading & Palette Mood
Show 3–4 real palette + rendering treatments (pull real curated palettes from **Lospec**!):
- **Bold Black Outline + High-Contrast Cel** (reads instantly against busy backgrounds)
- **Colored / Selective Outlines (`Selout`) + Soft Hue-Shifted Shading** (warm highlights shifted toward yellow, cool shadows shifted toward blue/purple — avoids muddy gray shading)
- **Lineless / Painterly / Silhouette-Driven** (no dark outlines; relies on value contrast against the world, e.g. Hyper Light Drifter / Gris)
- **Restricted Retro Palette** (e.g. 4–16 fixed colors for instant visual cohesion)

### Round 4 (Stage 2) — Tailored Character & Sprite Probes
Generate 2–3 tailored concept probes for the user's character on Designobo:
- **Pixel Art:** Render zoomable HTML `<canvas>` (`image-rendering: pixelated`) sprite probes at `1×`, `4×`, and `8×` zoom, with a **live playable Idle / Walk frame toggle**, **Silhouette Check button** (fills sprite solid black to verify instant shape readability), and **Background Contrast switcher** (grass / dungeon / night).
- **Hand-Drawn / Illustrated / Stylized 3D:** Invoke the host agent's image generator (when available) to produce clean turnaround/concept sheets on neutral backgrounds and upload via `save_asset`; fall back to annotated silhouette + palette + proportion spec sheets if no image generator exists.

## 2. Free Outside Reference Sources & Search Queries

| Source | Best For | Web Search Pattern |
|---|---|---|
| **Lospec** (`lospec.com`) | Curated pixel palettes, pixel art gallery & tutorials | `site:lospec.com/palette-list <mood>` / `site:lospec.com/gallery <character>` |
| **itch.io Game Assets** (`itch.io/game-assets`) | Real playable sprite sheets, tilesets, animations | `site:itch.io/game-assets <genre> character sprite <16x16 OR 32x32 OR 2d>` |
| **The Spriters Resource / OpenGameArt** | Classic reference proportions & animation frame counts | `site:opengameart.org <character> sprite` |
| **Reddit** | Indie pixel art & character design showcases | `site:reddit.com/r/PixelArt OR site:reddit.com/r/IndieDev OR site:reddit.com/r/characterdesign <topic>` |
| **X / Twitter** | Indie game artists (`#pixelart`, `#gamedev`, `#indiedev`) | `site:x.com ("#pixelart" OR "#gamedev") sprite character <genre>` |

## 3. Live Interactive Specimen Recipe (Stage 1 Cards)
For pixel-art rounds, embed a tiny HTML `<canvas>` widget demonstrating the **exact pixel grid size (`16×16` vs `32×32`)**, **hue-shifted shading vs flat shading**, and a **1-click Black Silhouette Test** so a non-artist immediately understands why pro game artists care about silhouette and value contrast!

## 4. Creative Brief Must Specify
- Medium, canvas/tile dimensions (e.g. `32×32px` sprite in `16×16` world tiles), perspective, and head-to-body proportion ratio.
- Silhouette hooks (2–3 unmistakable visual landmarks: hat, cape, weapon, glowing eyes, asymmetric shoulder).
- Outline rule (black / colored selout / lineless), light direction (e.g. top-left 45°), and exact fixed color palette (with hex/Lospec reference).
- Animation scope & frame budget (e.g. Idle 4f @ 6fps, Run 6f @ 10fps, Attack 4f with 1 anticipation + 1 smear frame) + anti-patterns.
