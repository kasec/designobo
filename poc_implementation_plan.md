# Real-Time Design Canvas (Designobo Go POC) Implementation Plan

## 1. Project Overview & Objective
Build a fast, self-hosted, lightweight Proof of Concept (POC) inspired by **[Designobo](https://designobo.com/)** in Go. 

The goal is to allow any AI coding agent (Claude Code, Cursor, ChatGPT, Codex, Antigravity) to design and iterate on HTML/CSS screens in real time via **Model Context Protocol (MCP)**, while rendering live on an interactive browser canvas with click-to-copy element references.

---

## 2. System Architecture

```
+-------------------------------------------------------+
|              AI Coding Agent (Client)                 |
|   (Claude Code / Cursor / Codex / Custom Agent)       |
+-------------------------------------------------------+
                           |
                           | MCP Protocol (Streamable HTTP / SSE / stdio)
                           v
+-------------------------------------------------------+
|               Go Backend Server (:8080)               |
|                                                       |
|  - MCP Server Engine (mark3labs/mcp-go)               |
|    * save_screen(name, html)                          |
|    * get_screen(name)                                 |
|    * list_screens()                                   |
|    * delete_screen(name)                              |
|  - Real-Time SSE Hub (/events)                        |
|  - REST Screen API (/api/screens)                     |
|  - Screen File Persister (./screens/*.html)           |
|  - Static Web UI Server (embed.FS or ./web)           |
+-------------------------------------------------------+
                           |
                           | Server-Sent Events (SSE) & WebSocket
                           v
+-------------------------------------------------------+
|             Web Browser Canvas Frontend               |
|                                                       |
|  - Infinite Pan / Zoom Canvas Layout                  |
|  - Multi-Screen Responsive Frames (iframe sandbox)    |
|  - Live Hot-Reload Engine without losing canvas state |
|  - Visual Element Inspector (Injected script)         |
|    * Hover outline & element tag label                |
|    * Click to copy structured selector reference      |
|  - Manual Edit / Device Preset Bar                    |
+-------------------------------------------------------+
```

---

## 3. Core Feature Specifications

### A. Go Backend (`server.go`, `mcp.go`, `hub.go`, `store.go`)
1. **MCP Server Integration**:
   - Implements tools conforming to MCP specs:
     - `save_screen`: writes/updates an HTML screen and immediately notifies the canvas.
     - `list_screens`: returns all active screens in project.
     - `get_screen`: retrieves current HTML source for context.
     - `delete_screen`: removes a screen.
   - Dual transport support:
     - Streamable HTTP/SSE transport on `http://localhost:8080/mcp` for remote agent connections (Cursor, Claude desktop, ChatGPT).
     - Standard I/O (stdio) mode runnable via `go run main.go -stdio` for direct command line agents.
2. **File Persistence**:
   - Saves screens directly to `./screens/<name>.html`.
   - Also includes a disk watcher so manual file edits in VS Code/Cursor immediately broadcast to the canvas.
3. **Real-time Event Hub**:
   - Lightweight SSE broadcast hub keeping connected browser tabs in sync with sub-50ms latency.

### B. Canvas Frontend (`web/index.html`, `web/style.css`, `web/canvas.js`)
1. **Designobo-style Sleek Canvas**:
   - Dark mode modern aesthetic (graph-paper dot grid, subtle ambient glows).
   - Pan and zoom (mouse drag canvas background, trackpad pinch or mouse wheel zoom, reset zoom button).
   - Screen cards with title bar, resolution toggle (Desktop `1280px`, Tablet `768px`, Mobile `390px`), and active status indicators.
2. **Interactive Element Inspector**:
   - Injected script running safely inside the preview iframe.
   - Hover: Draws an accent bounding box and shows the tag/class badge.
   - Click: Formats a rich context string and sends it to the host via `window.parent.postMessage`:
     ```text
     designobo screen: landing.html
     element: body > section.hero > h1 > span.highlight
     tag: <span>
     text: "Build faster with AI"
     ```
   - Automatically copies to clipboard with a visual toast notification.
3. **Agent Live Status Indicator**:
   - Visual badge ("Agent is updating...") with animated progress shimmer when an MCP tool call is modifying a screen.

---

## 4. Phased Execution Roadmap

### Phase 1: Go Module & Core Backend Foundation 
- [ ] Initialize project directory structure (`cmd/`, `internal/`, `web/`, `screens/`).
- [ ] Implement Screen Store with disk persistence in `./screens/`.
- [ ] Implement SSE Event Hub for real-time broadcasts.
- [ ] Implement HTTP REST API (`GET /api/screens`, `GET /api/screens/:name`, `PUT /api/screens/:name`).

### Phase 2: MCP Server Implementation
- [ ] Implement MCP tools using `github.com/mark3labs/mcp-go`.
- [ ] Expose MCP over HTTP / SSE transport on `/mcp`.
- [ ] Verify tool execution with sample calls.

### Phase 3: High-Fidelity Canvas Frontend
- [ ] Create sleek dark-mode canvas UI with pan & zoom and dot-grid background.
- [ ] Render sandboxed iframe cards with responsive preview viewports.
- [ ] Implement live SSE connection to update iframes smoothly without reloading the entire page or resetting zoom.
- [ ] Implement Injected Inspector script with hover highlight and click-to-copy context.

### Phase 4: Verification & Agent Connection Guide
- [ ] Add sample screens (e.g., modern landing page).
- [ ] Test end-to-end flow: Agent calls MCP tool -> screen updates live on canvas -> user clicks element -> reference copied -> agent updates targeted element.
- [ ] Provide setup instructions for Claude Code, Cursor, and ChatGPT.
