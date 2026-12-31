# ✳ Designobo (Local Go + MCP Real-Time Canvas)

> **Real-time visual design canvas for AI coding agents.**  
> Create interactive UI prototype screens and dynamic choreographed animations in real-time using **Claude Code**, **Cursor**, **Windsurf**, or any **MCP-compatible** agent.

---

## 🌟 Overview

**Designobo** is a local-first, lightweight Go server and infinite canvas client that gives your AI coding assistant an interactive visual playground. 

Instead of imagining what UI code looks like or writing code blind, your AI agent creates, previews, and iterates on **screens** and **animations** in real-time.

```
┌─────────────────────────┐          HTTP/SSE MCP           ┌────────────────────────┐
│   AI Coding Assistant   │  ─────────────────────────────► │      Go Backend        │
│  (Claude Code / Cursor) │  ◄───────────────────────────── │    (Port 8080 / SSE)   │
└─────────────────────────┘          Tool Responses         └───────────┬────────────┘
                                                                        │
                                             Live Updates (SSE)         │ File Store
                                                                        ▼
                                                            ┌────────────────────────┐
                                                            │   Canvas Web Client    │
                                                            │  projects/{id}/screens │
                                                            └────────────────────────┘
```

---

## 💎 Core Architecture: Unified Screens & Animations

In Designobo, **everything is a screen**:
* 📄 **UI Prototypes**: Landing pages, dashboards, quote calculators, portfolio galleries.
* 🎬 **Choreographed Animations**: Multi-step state machine simulations, `clip-path` section wipes, cursor tracking animations, and terminal loops.

All screens are stored cleanly in isolated projects:
```
projects/
├── vinyl-sundays/
│   ├── meta.json
│   └── screens/
│       ├── landing.html
│       └── quote-calculator.html
├── agent-live-demo/
│   ├── meta.json
│   └── screens/
│       └── simulation.html          <-- Pure HTML/CSS choreographed animation
└── vinyl-sundays/
    ├── meta.json
    └── screens/
        └── home.html
```

### 🚀 Future Export Capabilities
Because every screen and animation is clean, self-contained semantic HTML5, CSS (Tailwind or Vanilla), and JavaScript, Designobo provides the foundation to export into multiple downstream formats:
1. **🎥 Video / MP4 & GIF**: Automated headless recording of choreographed animations for Twitter/X changelogs, marketing heroes, and landing page showcases.
2. **🧩 Component Frameworks**: Transpilation into production React, Vue, Svelte, or Next.js components.
3. **📦 Standalone Web Bundles**: Zero-dependency static zip distribution for client presentations.

---

## ⚡ Quick Start

### Prerequisites
* [Go 1.22+](https://go.dev/dl/) installed.

### 1. Build and Run

```bash
# Clone the repository
git clone https://github.com/your-username/real-time-design.git
cd real-time-design

# Build the single Go binary
go build -o bin/designobo ./cmd/server

# Start the server (defaults to port 8080)
./bin/designobo
```

Open your browser to:
👉 **[http://localhost:8080](http://localhost:8080)**

---

## 🔌 Connecting Your AI Agent (MCP)

Designobo natively exposes the **Model Context Protocol (MCP)** over Streamable HTTP/SSE at `http://localhost:8080/mcp/sse`.

### Option A: Claude Code (CLI)
Run in your terminal to register the MCP toolset:
```bash
claude mcp add --transport http designobo http://localhost:8080/mcp/sse
```

### Option B: Cursor
Add the server configuration to `.cursor/mcp.json` (or global Cursor Settings → MCP):
```json
{
  "mcpServers": {
    "designobo": {
      "url": "http://localhost:8080/mcp/sse"
    }
  }
}
```

### Option C: Windsurf / Claude Desktop
Add to your `mcp_config.json`:
```json
{
  "mcpServers": {
    "designobo": {
      "url": "http://localhost:8080/mcp/sse"
    }
  }
}
```

---

## 🛠️ MCP Tools Reference

When connected, your agent gains access to 16 real-time tools:

| Tool | Parameters | Description |
| :--- | :--- | :--- |
| `save_screen` | `project` (str), `name` (str), `html` (str), provenance opts | Save or update an HTML screen/animation. Broadcasts instant live update to canvas. |
| `get_screen` | `project` (str), `name` (str) | Retrieve raw HTML of an existing screen. |
| `list_screens` | `project` (str) | List all screens in a project with titles, provenance, and update timestamps. |
| `list_projects`| `org` (optional str) | List projects, optionally filtered by organization. |
| `create_project`| `id` (str), `name` (optional str), `org` (optional str) | Create a new project under an organization (defaults to "samples"). |
| `update_project`| `id` (str), `name` (optional str), `org` (optional str) | Update an existing project's display title, organization, or source provenance. |
| `list_orgs` | *none* | List all unique organizations categorizing projects. |
| `delete_screen` | `project` (str), `name` (str) | Delete a screen from a project. |
| `create_snapshot` | `project` (str), `name` (str), `label` (optional str) | Pin a named snapshot checkpoint of a screen for visual compare & restore. |
| `list_snapshots` | `project` (str), `name` (str) | List saved revisions for a screen, newest first. |
| `restore_snapshot` | `project` (str), `name` (str), `snapshot_id` (str) | Roll a screen back to a previous snapshot revision. |
| `save_asset` | `project` (str), `name` (str), `data_base64` or `text` | Store static media/docs (`png`, `jpg`, `webp`, `gif`, `svg`, `mp4`, `md`, `json`, `css`) served at `/api/projects/{project}/assets/{name}`. |
| `list_assets` | `project` (str) | List all stored static assets and their embeddable URLs in a project. |
| `delete_asset` | `project` (str), `name` (str) | Delete a stored static asset from a project. |
| `get_feedback` | `project` (str), `screen` (optional str) | Read user card reactions (`favorite`, `like`, `reject`) and notes left on the canvas. |
| `clear_feedback` | `project` (str), `screen` (optional str) | Clear card reactions and notes for one screen or the whole project. |

### 🧭 Visual Creative Discovery (`skills/creative-director`)
Don't know design jargon yet? Use the bundled **`creative-director`** skill (`skills/creative-director/SKILL.md`) paired with the free-first reference researcher CLI (`scripts/research-references.mjs`):
* Interviews you round-by-round across **Web/UI**, **Transitions/Motion**, **Logos/Brand**, **Game Characters/Sprites**, and **Video Demo Animations**.
* Researches real outside references (galleries, CodePen, Lospec, itch.io, Reddit, X/Twitter), captures crisp thumbnails straight into Designobo's project asset store, and pairs them with live interactive HTML/CSS/SVG/Canvas specimens.
* React visually on any card (**★ Favorite / 👍 Like / ✕ Reject + Note**) — your agent reads your picks via `get_feedback` and finishes with a visual **Creative Direction Board** + machine-readable `creative-brief.md`.

---

## 🎨 Key Features & Workflows

### 1. ✨ Infer Screens from an Existing Codebase
Have an existing repository with backend or frontend code?
1. Click **✨ Infer from Codebase** in the top navigation bar.
2. Select your target project and optional feature focus (e.g., *hero services*, *quote estimator*).
3. Copy the generated prompt into Claude Code or Cursor.
4. The agent inspects your project files, infers styles and components, and calls `save_screen` to populate your canvas!

### 2. 🔍 Inspect & Copy Reference
* Switch to **🔍 Inspect & Copy** mode (or hold `⌘` / `Ctrl`).
* Hover over any element inside any screen card on the canvas.
* Click any button, heading, or card to copy a structured reference to your clipboard:
  ```text
  designobo project: vinyl-sundays, screen: quote-calculator.html
  element: #quoteForm > div.grid > div:nth-child(2) > label
  tag: <label>
  label: "Lawn Area (sq ft)"
  ```
* Paste back to your agent: *"Change the lawn area label to 'Estimated Yard Coverage (sq ft)' and make the font bolder."*

### 3. 🎬 Dynamic HTML Animations
Agents can build state machine animations as standalone screen files.
* **JS State Machine**: Choreograph timelines with sequential `setTimeout` delays.
* **Progressive Element Painting**: Set `opacity: 0; transform: translateY(12px);` and sequentially toggle attributes to stage an interface.
* **Live Element Hover & Wipe**: Animate simulated cursors (`getBoundingClientRect`) and dynamic CSS `clip-path` masks.
* Try selecting **"Live Agent Simulation"** (`agent-live-demo`) from the project dropdown to see a 24-second live agent loop in action.

### 4. 🏢 Organizations & Categorization
* Categorize projects under organizations such as **Personal**, **Client Work**, or specific company/client names.
* Use the **Org** dropdown in the top bar to filter projects by organization or view **All Orgs** (grouped cleanly into optgroups).
* Assign or edit an organization whenever creating a project or by clicking **⚙ (Edit Project)** in the navigation bar.
* AI agents can also list and filter by organization using `list_orgs`, `list_projects(org="...")`, and `update_project(id="...", org="...")`.

### 5. 📱 Viewport Switching & Canvas Pan/Zoom
* **Infinite Canvas**: Drag to pan, scroll to zoom (25% – 200%).
* **Responsive Presets**: Switch between **Desktop** (`1280px`), **Tablet** (`768px`), and **Mobile** (`390px`) on any card.

---

## 📁 Repository Structure

```
├── bin/
│   └── designobo            # Compiled Go binary
├── cmd/
│   └── server/
│       └── main.go          # HTTP router, static file server, MCP server host
├── docs/
│   ├── ARCHITECTURE.md      # C4 High-Level Design (HLD) & Low-Level Design (LLD)
│   └── ANIMATION_AND_PROMPTS_GUIDE.md # Animation techniques & prompt templates
├── internal/
│   ├── hub/
│   │   └── hub.go           # Real-time SSE browser broadcast hub
│   ├── mcp/
│   │   └── server.go        # MCP server tool definitions and handlers
│   └── store/
│       └── store.go         # File persistence & dynamic disk auto-sync
├── projects/                # Isolated project namespaces
│   ├── agent-live-demo/     # Live animation project
│   │   ├── meta.json
│   │   └── screens/
│   │       └── simulation.html
│   ├── vinyl-sundays/
│   │   ├── meta.json
│   │   └── screens/
│   │       ├── landing.html
│   │       └── quote-calculator.html
│   └── vinyl-sundays/
│       ├── meta.json
│       └── screens/
│           └── home.html
└── web/                     # Infinite Canvas Client (HTML / Vanilla CSS / JS)
    ├── app.js               # Canvas pan/zoom, project switcher, SSE listener
    ├── index.html           # Canvas dashboard UI & modal overlays
    ├── inspector.js         # Click-to-copy element picker injected into iframes
    └── styles.css           # Dark theme design system
```

---

## 💡 Example Prompts for AI Agents

### 1. Create a New Screen
> *"Connect to Designobo MCP. Create a new screen in project 'vinyl-sundays' named 'services-pricing.html'. Include modern cards for Lawn Care, Aeration, and Garden Design with Tailwind CSS and sleek dark styling."*

### 2. Create a Choreographed Animation Screen
> *"Using Designobo MCP, save an animation screen in project 'agent-live-demo' named 'checkout-flow.html'. Include a 3-step state machine with simulated cursor movement, progressive step reveals, and an auto-replay toggle after 15 seconds."*

### 3. Iterating on an Inspected Element
> *"In Designobo project 'vinyl-sundays', screen 'quote-calculator.html', update `#calculateBtn` to have an emerald glow shadow and add an estimated turnaround badge below it."*

---

## 📄 License
MIT
