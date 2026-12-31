# Designobo Animation Engineering & Prompting Guide

This guide breaks down how the pure-HTML/CSS agent-assisted animation is constructed, how the underlying state machine operates, and how to use specific AI prompts to recreate, customize, or generate this experience for any project.

---

## 1. Core Architecture: Why This Technique is Revolutionary

Most SaaS hero demos rely on heavy `.mp4` video players, `.gif` files (which are huge and blurry on Retina screens), or heavy JavaScript animation engines like GSAP/Lottie.

The Designobo demo is different:
- **Zero Video / Zero GIF**: 100% semantic HTML, Tailwind CSS, and lightweight SVG.
- **Tiny Footprint**: Less than 8KB of CSS + JS combined.
- **Retina Crisp & Scalable**: Vector-sharp on all screen pixel densities.
- **Inspectable & Accessible**: Real DOM elements that can be selected, copied, or modified on the fly.
- **Theme-Aware**: Automatically inherits CSS variables, fonts, and dark mode.

---

## 2. The 5 Core Animation Techniques

### Technique 1: Architectural Blueprint to HTML Paint (`clip-path`)
The right-hand preview card starts as an empty wireframe blueprint grid. As the agent "cogitates," each HTML section wipes into view like a scanner or drafting pen.

**How it works:**
```html
<!-- Base Element with Inactive Clip-Path -->
<div data-paint class="absolute opacity-0 [clip-path:inset(0_0_100%_0)] 
  transition-[opacity,clip-path] duration-[350ms,450ms] ease-[cubic-bezier(.2,.8,.2,1)] 
  data-in:opacity-100 data-in:[clip-path:inset(-20%)]">
  ... content ...
</div>
```
- When unrevealed: `clip-path: inset(0 0 100% 0)` clips the entire bottom 100% of the box and sets `opacity: 0`.
- When revealed (`data-in` attribute added): CSS transitions expand the clip-path to `inset(-20%)` and `opacity: 1` over 400ms.
- By staggering the addition of `data-in` across elements by `200ms`, the page appears to construct itself section by section.

---

### Technique 2: Dynamic Cursor Tracking (`getBoundingClientRect`)
Rather than hardcoding pixel coordinates (which breaks on different screen sizes or when text wraps), the cursor labeled **"You"** dynamically calculates offsets against the real live DOM element.

```javascript
function moveCursorTo(targetElement, offsetX = 0.5, offsetY = 0.5) {
  const containerRect = demoContainer.getBoundingClientRect();
  const targetRect = targetElement.getBoundingClientRect();

  // Calculate position relative to container
  const x = (targetRect.left - containerRect.left) + (targetRect.width * offsetX);
  const y = (targetRect.top - containerRect.top) + (targetRect.height * offsetY);

  cursorEl.style.left = `${x}px`;
  cursorEl.style.top = `${y}px`;
}
```
The cursor has CSS transition:
```css
transition: left 800ms cubic-bezier(.65,0,.35,1), top 800ms cubic-bezier(.65,0,.35,1);
```
When `moveCursorTo(heroSpan)` is called, the cursor glides across the screen with natural deceleration.

---

### Technique 3: Dynamic Selection Box Overlay
When the cursor reaches the target element, a blue selection rectangle matches the exact geometry of the element:

```javascript
function alignPickerBox(targetElement) {
  const cardRect = cardEl.getBoundingClientRect();
  const targetRect = targetElement.getBoundingClientRect();

  pickBox.style.left = `${targetRect.left - cardRect.left - 3}px`;
  pickBox.style.top = `${targetRect.top - cardRect.top - 1}px`;
  pickBox.style.width = `${targetRect.width + 6}px`;
  pickBox.style.height = `${targetRect.height + 2}px`;
}
```

---

### Technique 4: Simulated Terminal Typing & Thinking Shimmer
In the left pane, human typing and AI thinking are simulated:
1. **Character Typing**:
   ```javascript
   function typeText(targetEl, fullText, startDelay = 0, speedMs = 28) {
     const len = fullText.length;
     for (let i = 1; i <= len; i++) {
       setTimeout(() => {
         targetEl.textContent = fullText.slice(0, i);
       }, startDelay + (i * speedMs));
     }
   }
   ```
2. **Rotating Spinner Glyph**:
   Cycles through `["·", "✻", "✽", "✶", "✳", "✸", "✶", "✽", "✻", "·"]` every 120ms with animated text shimmer gradient.
3. **Simulated Token Counter**:
   Calculates elapsed milliseconds and displays token speed: `(2s · ↓ 420 tokens · thinking with medium effort)`.

---

### Technique 5: Attribute-Driven State Machine
The entire choreographed sequence is governed by data attributes on the root container:

| State Attribute | Visual Reaction in CSS |
| :--- | :--- |
| `data-card` | Scales up preview card from 0.96 to 1.0 and fades in. |
| `data-busy` | Displays the glowing blue active editing outline and progress bar. |
| `data-painted` | Fades out the blue wireframe blueprint background. |
| `data-user` | Fades in the animated SVG "You" cursor. |
| `data-hover` | Changes picker border to dashed. |
| `data-picked` | Changes picker border to solid with blue accent tint. |
| `data-copied` | Shows the floating "✓ Copied" toast badge next to the cursor. |
| `data-click` | Scales down cursor temporarily to simulate mouse click pressure. |
| `data-recolored`| Transitions targeted text to the new requested color/style. |

---

## 3. The 24-Second Choreographed Sequence

```
Time (ms)  Action
─────────────────────────────────────────────────────────────────────────────
0ms        Reset all states, clear terminal input, position cursor offscreen.
300ms      Terminal types prompt: "Design a living landscape hero for Flor..."
1,800ms    Enter key simulated; prompt submitted; thinking spinner starts.
2,700ms    Terminal shows: "Called designobo 1 time..."
3,800ms    Card fades in with glowing progress bar (data-card, data-busy).
4,700ms    Terminal displays: "Uploading landing.html to Designobo..."
7,000ms    Wireframe fades (data-painted); HTML elements wipe down with clip-path.
10,200ms   Terminal shows: "Done. landing.html is on your canvas."
12,000ms   User cursor appears (data-user) and glides smoothly to target heading.
13,000ms   Hover state active (data-hover). Picker aligns with target element.
13,700ms   Click simulated (data-click); element selected (data-picked); Copied toast.
14,700ms   Cursor moves back to terminal prompt line.
15,900ms   Cursor label changes to "⌘V"; context snippet pastes into terminal.
16,500ms   Terminal types user prompt: "make 'enduring beauty' emerald green".
17,300ms   Enter key simulated; agent starts thinking again (data-busy).
19,700ms   Canvas text recolors to radiant emerald green (data-recolored).
20,500ms   Terminal displays: "Done. 'enduring beauty' in hero is emerald green now."
24,000ms   Loop restarts seamlessly.
```

---

## 4. Copy-Paste AI Prompts to Generate Similar Animations

You can use these exact prompts in **Claude Code, Cursor, ChatGPT, or Antigravity** to generate this animation for any other project or website.

### Prompt 1: Generate the Split-Pane Component Markup
> **Copy & Paste this into your AI Agent:**
> ```text
> Create a split-pane interactive demo component in Tailwind CSS and semantic HTML inspired by Designobo.
> 
> Left Pane: Dark macOS-style terminal window (titlebar with red/yellow/green dots, monospaced font, active command line prompt, and thinking spinner with animated shimmer).
> Right Pane: A browser canvas card with a titlebar, resolution preview, and a preview of [YOUR_PRODUCT_HERO_HERE].
> 
> Include:
> 1. An SVG cursor element labeled "You" with absolute positioning and transition-[left,top].
> 2. An element picker overlay div with border-accent and an tag badge.
> 3. An animated toast badge labeled "Copied".
> 4. Use [clip-path:inset(0_0_100%_0)] on sections of the preview card with transition-[opacity,clip-path] for progressive architectural reveal.
> 5. Responsive layout: stacked on mobile, 5fr:7fr grid on desktop.
> ```

---

### Prompt 2: Generate the JavaScript Timeline State Machine
> **Copy & Paste this into your AI Agent:**
> ```text
> Write a vanilla JavaScript state machine for an interactive terminal + preview canvas demo.
> 
> Requirements:
> 1. Zero external animation dependencies (pure setTimeout timeline and getBoundingClientRect).
> 2. Timeline steps:
>    - Type out user prompt in terminal character by character.
>    - Show simulated AI reasoning spinner with cycling Unicode glyphs (·, ✻, ✽, ✶, ✳).
>    - Trigger progressive reveal of preview card elements by adding 'data-in' attribute with 200ms stagger.
>    - Calculate targetElement.getBoundingClientRect() and smoothly glide user cursor SVG to the element.
>    - Simulate click: show picker outline box around element, show "Copied" badge for 1s.
>    - Move cursor back to terminal input, paste formatted element selector reference, and type change request.
>    - Trigger recolor state on target element.
>    - Loop the entire sequence every 24 seconds with clean timeout cancellations.
> ```

---

### Prompt 3: Target a Custom Project Screen (e.g., Flor for Landscapers)
> **Copy & Paste this into your AI Agent:**
> ```text
> Adapt the Designobo interactive demo for my project 'Flor for Landscapers':
> - Terminal Prompt 1: "Design a luxury landscape architecture hero for Flor with stat counters. Put it in Designobo."
> - Preview Card: Render Flor Landscaper hero with dark forest green background (#0e1612), native garden headline, and stat badges.
> - Click Target: The phrase "enduring beauty" inside the main h1 heading.
> - Terminal Prompt 2:
>   designobo project: vinyl-sundays
>   screen: landing.html
>   element: body > main > h1 > span
>   tag: <span>
>   label: "enduring beauty"
>   make "enduring beauty" radiant emerald green with glowing gradient
> - Result: Headline smoothly shifts from white to emerald gradient.
> ```
