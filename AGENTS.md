# Real-Time Design (Designobo) — Agent Guidelines

Real-time design canvas server written in Go, serving interactive UI screens via SSE, REST API, and Model Context Protocol (MCP).

---

## 1. Environment & Command Execution

- **Repository Root:** `.`
- When running commands via `run_command`, **always target this directory**:
  ```bash
  cd . && <command>
  ```
- **Run tests:**
  ```bash
  cd . && go test -count=1 ./...
  ```
- **Build binary:**
  ```bash
  cd . && go build -o bin/designobo ./cmd/server
  ```

---

## 2. Project Architecture & Organization Support

- Projects reside in `./projects/{projectId}/`.
- Each project must contain:
  - `meta.json`: Holds metadata including `id`, `name`, `org` (e.g. `samples`, `demo-apps`), and optional codebase provenance (`source` and per-screen `screenMeta` tracking git commit, branch, repo, route, and capture mode).
  - `screens/`: Folder containing standalone `.html` screens.
- **LLM-Driven Discovery + Styling-Agnostic 1:1 Parity (Preferred when inferring from an existing app):**
  - Designobo is **framework- and CSS-agnostic** — preserve whatever design system, CSS tokens, or stylesheet the target repo uses verbatim. Never reskin or substitute a different CSS framework.
  - Have the LLM inspect the codebase (routes, views/components, modals, error/empty/loading/auth states, E2E specs, seed data) to **discover all screens AND meaningful UI states**.
  - For 1:1 fidelity, write a Playwright manifest for all discovered screens/states and capture the real rendered DOM + inlined active CSS via `scripts/capture-screens.mjs` (`capture_mode: "live-dom"`), falling back to verbatim source CSS + template markup extraction (`capture_mode: "static-extract"`) for unreachable states.
  - Always record git provenance (`source_repo`, `source_repo_url`, `source_branch`, `source_commit`, `source_commit_date`, `source_route`, `capture_mode`) via MCP `save_screen`, HTTP `X-Designobo-Source-*` headers, or `<meta name="designobo:*">` tags so stale screens are immediately detectable.
- When creating conceptual/spec-only screens from Playwright E2E tests (before UI code exists):
  - Reuse the repo's own CSS tokens if available, or clean standalone `<style>` CSS.
  - Preserve all IDs and `data-testid` attributes asserted in E2E tests.
  - Screens are validated automatically by `TestProjectScreens_Validation` in `internal/store/screens_test.go` (requires valid HTML + styling).

---

## 3. Verification & State Grounding

- Before reporting any file as created or updated, verify it on disk with `test -f` or `git status`.
- Ensure all Go tests pass before committing:
  ```bash
  cd . && go test ./...
  ```

---

## 4. Production Deployment & UI Conventions

- **Live Deployment:** `https://design.example.com` on `your-vps-host` (Coolify + Pulumi in `infra/`, data bind-mounted at `/mnt/data/designobo -> /data`, auto-deployed on push to `main` via `.github/workflows/deploy.yml` using GitHub Environment `designobo-prod`).
- **Self-Contained Web Assets:** `web/embed.go` embeds `index.html`, `app.js`, `styles.css`, and `inspector.js` into the binary. Keep `href="/styles.css"` and `src="/app.js"` verbatim in `web/index.html` so `cmd/server/main.go` stamps `?v=<version>` for Cloudflare cache-busting.
- **Auth & Health:** Keep `GET /health` unauthenticated (`200 OK`). When `DESIGNOBO_API_TOKEN` is set, `/mcp/*` enforces Bearer token auth (and `/api/*` too if `DESIGNOBO_AUTH_SCOPE=all`), while Cloudflare Access guards the browser UI.
- **UI Styling:** `web/styles.css` uses `oklch()` + `light-dark()` tokens, logical properties, `(hover: hover)` and `prefers-reduced-motion` guards, and a hideable sidebar (`⌘B`) / mobile native vertical stack (`< 768px`). Preserve `0px` overflow across desktop and mobile.
