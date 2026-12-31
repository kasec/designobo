package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"real-time-design/internal/hub"
	"real-time-design/internal/mcp"
	"real-time-design/internal/store"
	"real-time-design/web"
)

// version is stamped at build time via -ldflags "-X main.version=<git sha>".
var version = "dev"

type serverConfig struct {
	APIToken  string
	AuthScope string // "mcp" (default when APIToken is set) or "all" (protects /mcp/ and /api/)
}

var vinylSundaysHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Vinyl Sundays — Lo-Fi Record Club</title>
  <script src="https://cdn.tailwindcss.com"></script>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Instrument+Serif:ital@0;1&family=Inter:wght@400;500;600;700&display=swap" rel="stylesheet">
  <style>
    .font-serif-hero { font-family: 'Instrument Serif', Georgia, serif; }
  </style>
</head>
<body class="bg-[#f5efe6] text-[#221f1d] min-h-screen flex flex-col font-sans selection:bg-[#e2552d] selection:text-white">
  <header class="px-8 py-6 flex items-center justify-between border-b border-[#e5dcd0]">
    <div class="flex items-center gap-3">
      <div class="w-7 h-7 rounded-full bg-[#1e1c19] flex items-center justify-center text-white text-xs font-bold ring-2 ring-[#e2552d]">
        VS
      </div>
      <span class="font-bold text-lg tracking-tight">Vinyl Sundays</span>
    </div>
    <nav class="hidden md:flex items-center gap-8 text-sm font-medium text-[#6e675f]">
      <a href="#" class="hover:text-black transition">Club</a>
      <a href="#" class="hover:text-black transition">Records</a>
      <a href="#" class="hover:text-black transition">Journal</a>
      <a href="#" class="hover:text-black transition">Visit</a>
    </nav>
    <button class="bg-[#1e1c19] hover:bg-[#332f2b] text-[#f5efe6] px-5 py-2 rounded-full text-sm font-medium transition shadow-sm">
      Join Club
    </button>
  </header>

  <main class="flex-1 max-w-5xl mx-auto px-6 py-16 flex flex-col justify-center">
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-12 items-center">
      <div class="lg:col-span-7">
        <h1 class="font-serif-hero text-6xl sm:text-7xl leading-[1.05] tracking-tight mb-6">
          Slow records for <em class="not-italic text-[#e2552d] font-normal">slow</em> mornings.
        </h1>
        <p class="text-lg text-[#6e675f] leading-relaxed mb-8 max-w-lg">
          A Sunday listening club for lo-fi, jazz, and dusty soul. One record, start to finish, fresh coffee on.
        </p>
        <div class="flex items-center gap-4">
          <button class="bg-[#e2552d] hover:bg-[#c9451f] text-white px-7 py-3.5 rounded-full font-medium text-sm transition shadow-md shadow-[#e2552d]/25">
            Save My Seat
          </button>
          <a href="#" class="text-sm font-medium text-[#6e675f] hover:text-black underline underline-offset-4 ml-2">
            This week's record →
          </a>
        </div>
      </div>

      <div class="lg:col-span-5 flex justify-center">
        <div class="relative w-72 h-72 sm:w-80 sm:h-80 bg-[#e7ded2] rounded-2xl p-6 shadow-xl border border-[#ded3c5] flex flex-col justify-between overflow-hidden">
          <div class="absolute -right-16 -top-16 w-56 h-56 rounded-full bg-[#181614] border-[12px] border-[#2c2825] shadow-2xl flex items-center justify-center animate-spin" style="animation-duration: 16s;">
            <div class="w-20 h-20 rounded-full bg-[#e2552d] flex items-center justify-center text-white font-serif-hero text-xl">
              VS
            </div>
          </div>
          <div class="z-10">
            <span class="text-xs uppercase tracking-widest font-semibold text-[#8b8277]">Featured Vinyl</span>
            <h3 class="text-2xl font-bold font-serif-hero mt-1">Blue Train</h3>
            <p class="text-xs text-[#6e675f]">John Coltrane · 1957</p>
          </div>
          <div class="z-10 text-xs text-[#6e675f] pt-4 border-t border-[#ded3c5]">
            Sunday 10:00 AM · Barcelona Studio
          </div>
        </div>
      </div>
    </div>
  </main>
</body>
</html>`

func buildUmamiSnippet() string {
	id := strings.TrimSpace(os.Getenv("UMAMI_WEBSITE_ID"))
	if id == "" {
		return ""
	}
	scriptURL := strings.TrimSpace(os.Getenv("UMAMI_SCRIPT_URL"))
	if scriptURL == "" {
		scriptURL = "https://analytics.example.com/script.js"
	}
	domains := strings.TrimSpace(os.Getenv("UMAMI_DOMAINS"))
	domainAttr := ""
	if domains != "" {
		domainAttr = fmt.Sprintf(` data-domains="%s"`, html.EscapeString(domains))
	}
	return fmt.Sprintf(`<script async fetchpriority="low" src="%s" data-website-id="%s"%s data-performance="true" data-errors="true" data-do-not-track="true"></script>`, html.EscapeString(scriptURL), html.EscapeString(id), domainAttr)
}

func main() {
	port := flag.Int("port", envInt("PORT", 8080), "HTTP server port (env PORT)")
	projectsDir := flag.String("dir", envString("DESIGNOBO_DATA_DIR", "./projects"), "Directory for projects (env DESIGNOBO_DATA_DIR)")
	baseURL := flag.String("base-url", envString("DESIGNOBO_BASE_URL", ""), "Public base URL, e.g. https://design.example.com (env DESIGNOBO_BASE_URL)")
	stdioMode := flag.Bool("stdio", false, "Run in MCP stdio mode for CLI agents")
	flag.Parse()

	// Initialize Project Store
	projectStore, err := store.NewProjectStore(*projectsDir)
	if err != nil {
		log.Fatalf("Failed to initialize project store: %v", err)
	}

	eventHub := hub.NewHub()
	mcpService := mcp.NewServiceWithBaseURL(projectStore, eventHub, *baseURL)

	// CLI Stdio Mode
	if *stdioMode {
		log.Println("Starting Designobo MCP server in stdio mode...")
		stdioServer := mcpserver.NewStdioServer(mcpService.MCPServer())
		if err := stdioServer.Listen(context.Background(), os.Stdin, os.Stdout); err != nil {
			log.Fatalf("Stdio server error: %v", err)
		}
		return
	}

	// Seed sample project if empty
	if len(projectStore.ListProjects()) == 0 {
		_, _ = projectStore.CreateProject("vinyl-sundays", "Vinyl Sundays", "samples")
		_, _ = projectStore.SaveScreen("vinyl-sundays", "home.html", vinylSundaysHTML)
	}

	cfg := serverConfig{
		APIToken:  strings.TrimSpace(os.Getenv("DESIGNOBO_API_TOKEN")),
		AuthScope: strings.ToLower(envString("DESIGNOBO_AUTH_SCOPE", "mcp")),
	}
	mux := buildMuxWithConfig(projectStore, eventHub, mcpService, cfg)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", *port),
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	printStartupBanner(*port, *projectsDir, *baseURL, cfg)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed: %v", err)
		}
	case <-ctx.Done():
		log.Println("Shutdown signal received, draining requests...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			// Long-lived SSE streams never finish on their own; force-close them.
			_ = srv.Close()
		}
		log.Println("Server stopped cleanly")
	}
}

func envString(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, err := strconv.Atoi(strings.TrimSpace(os.Getenv(key))); err == nil && v > 0 {
		return v
	}
	return def
}

func buildMux(projectStore *store.ProjectStore, eventHub *hub.Hub, mcpService *mcp.Service) *http.ServeMux {
	return buildMuxWithConfig(projectStore, eventHub, mcpService, serverConfig{})
}

func requireBearerToken(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	expected := []byte(token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var provided string
		if authHeader := strings.TrimSpace(r.Header.Get("Authorization")); len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
			provided = strings.TrimSpace(authHeader[7:])
		} else if apiKey := strings.TrimSpace(r.Header.Get("X-API-Key")); apiKey != "" {
			provided = apiKey
		}
		if len(provided) == 0 || subtle.ConstantTimeCompare([]byte(provided), expected) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="designobo"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func buildMuxWithConfig(projectStore *store.ProjectStore, eventHub *hub.Hub, mcpService *mcp.Service, cfg serverConfig) *http.ServeMux {
	mux := http.NewServeMux()

	// 1. Static Web UI files (embedded), with cache-busted asset URLs behind Cloudflare
	rawIndex, _ := fs.ReadFile(web.Assets, "index.html")
	umamiSnippet := buildUmamiSnippet()
	stampedIndex := strings.NewReplacer(
		`href="/styles.css"`, fmt.Sprintf(`href="/styles.css?v=%s"`, version),
		`src="/app.js"`, fmt.Sprintf(`src="/app.js?v=%s"`, version),
		`<!-- UMAMI_TELEMETRY -->`, umamiSnippet,
	).Replace(string(rawIndex))
	indexBytes := []byte(stampedIndex)
	assets := http.FileServerFS(web.Assets)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" && name != "index.html" {
			if st, err := fs.Stat(web.Assets, name); err == nil && !st.IsDir() {
				if v := r.URL.Query().Get("v"); v != "" && v == version && version != "dev" {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					w.Header().Set("Cache-Control", "no-cache")
				}
				assets.ServeHTTP(w, r)
				return
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write(indexBytes)
	})

	// Health check endpoint (always unauthenticated for Docker/Coolify zero-downtime swaps)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "version": version})
	})

	// 2. Real-Time SSE Hub for Browser Canvas
	mux.Handle("GET /events", eventHub)

	// 3. MCP SSE Server (/mcp/sse and /mcp/message) — protected by DESIGNOBO_API_TOKEN when set
	mux.Handle("/mcp/", requireBearerToken(cfg.APIToken, mcpService.SSEServer()))

	// Helper to optionally guard /api/* when DESIGNOBO_AUTH_SCOPE=all
	apiToken := ""
	if cfg.APIToken != "" && cfg.AuthScope == "all" {
		apiToken = cfg.APIToken
	}
	handleAPI := func(pattern string, fn http.HandlerFunc) {
		mux.Handle(pattern, requireBearerToken(apiToken, fn))
	}

	// 4. REST API: Projects & Orgs
	handleAPI("GET /api/orgs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(projectStore.ListOrgs())
	})

	handleAPI("GET /api/projects", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		org := r.URL.Query().Get("org")
		_ = json.NewEncoder(w).Encode(projectStore.ListProjects(org))
	})

	handleAPI("POST /api/projects", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     string            `json:"id"`
			Name   string            `json:"name"`
			Org    string            `json:"org"`
			Source *store.SourceInfo `json:"source,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		proj, err := projectStore.CreateProjectWithSource(req.ID, req.Name, req.Org, req.Source)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		eventHub.Broadcast("project:created", proj)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(proj)
	})

	handleUpdateProject := func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		var req struct {
			Name   string            `json:"name"`
			Org    string            `json:"org"`
			Source *store.SourceInfo `json:"source,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		proj, err := projectStore.UpdateProjectWithSource(projID, req.Name, req.Org, req.Source)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		eventHub.Broadcast("project:updated", proj)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(proj)
	}

	handleAPI("PATCH /api/projects/{projectId}", handleUpdateProject)
	handleAPI("PUT /api/projects/{projectId}", handleUpdateProject)

	// 5. REST API: Project Screens
	handleAPI("GET /api/projects/{projectId}/screens", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		screens, err := projectStore.ListScreens(projID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(screens)
	})

	// 6. REST API: Render Screen with Injected Inspector
	handleAPI("GET /api/projects/{projectId}/screens/{name}/render", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")

		screen, err := projectStore.GetScreen(projID, name)
		if err != nil {
			http.Error(w, "Screen not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		html := screen.HTML

		injection := fmt.Sprintf(`
<!-- Designobo Element Inspector Injected -->
<script>
  window.__DESIGNOBO_PROJECT_ID__ = %q;
  window.__DESIGNOBO_SCREEN_NAME__ = %q;
</script>
<script src="/inspector.js?v=%s"></script>
`, projID, screen.Name, version)

		if strings.Contains(strings.ToLower(html), "</body>") {
			re := regexp.MustCompile(`(?i)</body>`)
			html = re.ReplaceAllString(html, injection+"</body>")
		} else {
			html += injection
		}

		_, _ = w.Write([]byte(html))
	})

	// 7. REST API: Save/Update screen in project
	handleAPI("PUT /api/projects/{projectId}/screens/{name}", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")

		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		htmlContent := string(bodyBytes)
		if strings.TrimSpace(htmlContent) == "" {
			http.Error(w, "body cannot be empty", http.StatusBadRequest)
			return
		}

		eventHub.Broadcast("agent:activity", map[string]any{
			"active":  true,
			"project": projID,
			"screen":  name,
			"message": fmt.Sprintf("Agent is updating %s in %s...", name, projID),
		})

		src := extractSourceFromRequest(r)
		screen, err := projectStore.SaveScreenWithSource(projID, name, htmlContent, src)
		if err != nil {
			eventHub.Broadcast("agent:activity", map[string]any{"active": false})
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		eventHub.Broadcast("screen:updated", screen)
		if !screen.Source.IsEmpty() {
			if proj, projErr := projectStore.GetProject(projID); projErr == nil {
				eventHub.Broadcast("project:updated", proj)
			}
		}
		eventHub.Broadcast("agent:activity", map[string]any{"active": false})

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(screen)
	})

	// 8. REST API: Delete screen in project
	handleAPI("DELETE /api/projects/{projectId}/screens/{name}", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")

		if err := projectStore.DeleteScreen(projID, name); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		eventHub.Broadcast("screen:deleted", map[string]string{"project": projID, "name": name})
		w.WriteHeader(http.StatusNoContent)
	})

	// 9. REST API: Screen Snapshots & History
	handleAPI("GET /api/projects/{projectId}/screens/{name}/snapshots", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")
		snaps, err := projectStore.ListSnapshots(projID, name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(snaps)
	})

	handleAPI("POST /api/projects/{projectId}/screens/{name}/snapshots", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")
		var req struct {
			Label string `json:"label"`
		}
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&req)
		}
		snap, err := projectStore.CreateSnapshot(projID, name, req.Label)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		eventHub.Broadcast("snapshot:created", snap)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(snap)
	})

	handleAPI("GET /api/projects/{projectId}/screens/{name}/snapshots/{snapId}", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")
		snapID := r.PathValue("snapId")
		snap, err := projectStore.GetSnapshot(projID, name, snapID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(snap)
	})

	handleAPI("GET /api/projects/{projectId}/screens/{name}/snapshots/{snapId}/render", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")
		snapID := r.PathValue("snapId")
		snap, err := projectStore.GetSnapshot(projID, name, snapID)
		if err != nil {
			http.Error(w, "Snapshot not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		_, _ = w.Write([]byte(snap.HTML))
	})

	handleAPI("POST /api/projects/{projectId}/screens/{name}/snapshots/{snapId}/restore", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")
		snapID := r.PathValue("snapId")
		screen, snap, err := projectStore.RestoreSnapshot(projID, name, snapID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		eventHub.Broadcast("screen:updated", screen)
		if !screen.Source.IsEmpty() {
			if proj, projErr := projectStore.GetProject(projID); projErr == nil {
				eventHub.Broadcast("project:updated", proj)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"screen":   screen,
			"restored": snap.ID,
		})
	})

	handleAPI("DELETE /api/projects/{projectId}/screens/{name}/snapshots/{snapId}", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")
		snapID := r.PathValue("snapId")
		if err := projectStore.DeleteSnapshot(projID, name, snapID); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		eventHub.Broadcast("snapshot:deleted", map[string]string{
			"project": projID,
			"name":    name,
			"id":      snapID,
		})
		w.WriteHeader(http.StatusNoContent)
	})

	// 10. REST API: Project Static Assets (moodboard captures, sprites, logos, briefs)
	handleAPI("GET /api/projects/{projectId}/assets", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		assets, err := projectStore.ListAssets(projID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(assets)
	})

	handleAPI("GET /api/projects/{projectId}/assets/{name}", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")
		asset, data, err := projectStore.GetAsset(projID, name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", asset.ContentType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-cache")
		if asset.ContentType == "image/svg+xml" {
			w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
		}
		_, _ = w.Write(data)
	})

	handleAPI("PUT /api/projects/{projectId}/assets/{name}", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")

		r.Body = http.MaxBytesReader(w, r.Body, store.MaxAssetSizeBytes+1)
		defer r.Body.Close()

		data, err := io.ReadAll(r.Body)
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				http.Error(w, "asset exceeds maximum allowed size", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if len(data) > store.MaxAssetSizeBytes {
			http.Error(w, "asset exceeds maximum allowed size", http.StatusRequestEntityTooLarge)
			return
		}

		asset, err := projectStore.SaveAsset(projID, name, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		eventHub.Broadcast("asset:updated", asset)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(asset)
	})

	handleAPI("DELETE /api/projects/{projectId}/assets/{name}", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")
		if err := projectStore.DeleteAsset(projID, name); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		eventHub.Broadcast("asset:deleted", map[string]string{"project": projID, "name": name})
		w.WriteHeader(http.StatusNoContent)
	})

	// 11. REST API: Card Feedback (Reactions & Notes)
	handleAPI("GET /api/projects/{projectId}/feedback", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		items, err := projectStore.ListFeedback(projID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(items)
	})

	handleAPI("PUT /api/projects/{projectId}/screens/{name}/feedback", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		name := r.PathValue("name")
		var req struct {
			Reaction string `json:"reaction"`
			Note     string `json:"note"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fb, err := projectStore.SetFeedback(projID, name, req.Reaction, req.Note)
		if err != nil {
			status := http.StatusBadRequest
			if strings.Contains(err.Error(), "not found") {
				status = http.StatusNotFound
			}
			http.Error(w, err.Error(), status)
			return
		}
		eventHub.Broadcast("feedback:updated", fb)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(fb)
	})

	handleAPI("DELETE /api/projects/{projectId}/feedback", func(w http.ResponseWriter, r *http.Request) {
		projID := r.PathValue("projectId")
		screenName := strings.TrimSpace(r.URL.Query().Get("screen"))
		if err := projectStore.ClearFeedback(projID, screenName); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		eventHub.Broadcast("feedback:cleared", map[string]string{"project": projID, "screen": screenName})
		w.WriteHeader(http.StatusNoContent)
	})

	// Backward Compatibility: default screens
	handleAPI("GET /api/screens", func(w http.ResponseWriter, r *http.Request) {
		projs := projectStore.ListProjects()
		if len(projs) == 0 {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode([]store.Screen{})
			return
		}
		screens, _ := projectStore.ListScreens(projs[0].ID)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(screens)
	})

	return mux
}

func extractSourceFromRequest(r *http.Request) *store.SourceInfo {
	get := func(header, query string) string {
		if v := strings.TrimSpace(r.Header.Get(header)); v != "" {
			return v
		}
		return strings.TrimSpace(r.URL.Query().Get(query))
	}
	dirtyRaw := strings.ToLower(get("X-Designobo-Source-Dirty", "source_dirty"))
	src := &store.SourceInfo{
		Repo:        get("X-Designobo-Source-Repo", "source_repo"),
		RepoURL:     get("X-Designobo-Source-Repo-Url", "source_repo_url"),
		Branch:      get("X-Designobo-Source-Branch", "source_branch"),
		Commit:      get("X-Designobo-Source-Commit", "source_commit"),
		CommitDate:  get("X-Designobo-Source-Commit-Date", "source_commit_date"),
		CommitTitle: get("X-Designobo-Source-Commit-Title", "source_commit_title"),
		Route:       get("X-Designobo-Source-Route", "source_route"),
		CaptureMode: get("X-Designobo-Capture-Mode", "capture_mode"),
		Dirty:       dirtyRaw == "true" || dirtyRaw == "1" || dirtyRaw == "yes",
	}
	if src.IsEmpty() {
		return nil
	}
	return src
}

func printStartupBanner(port int, projectsDir, baseURL string, cfg serverConfig) {
	displayBase := strings.TrimRight(baseURL, "/")
	if displayBase == "" {
		displayBase = fmt.Sprintf("http://localhost:%d", port)
	}
	authLabel := "disabled (local mode)"
	if cfg.APIToken != "" {
		authLabel = fmt.Sprintf("enabled (scope=%s)", cfg.AuthScope)
	}
	fmt.Println()
	fmt.Println("  ╭─────────────────────────────────────────────────────────────╮")
	fmt.Printf("  │  ✳  DESIGNOBO (Go Multi-Project Canvas) [%s]\n", version)
	fmt.Println("  ├─────────────────────────────────────────────────────────────┤")
	fmt.Printf("  │  ▸ Listen:       :%d\n", port)
	fmt.Printf("  │  ▸ Canvas UI:    %s\n", displayBase)
	fmt.Printf("  │  ▸ MCP Endpoint: %s/mcp/sse\n", displayBase)
	fmt.Printf("  │  ▸ Projects Dir: %s\n", projectsDir)
	fmt.Printf("  │  ▸ Bearer Auth:  %s\n", authLabel)
	fmt.Println("  ╰─────────────────────────────────────────────────────────────╯")
	fmt.Println()
	fmt.Println("  Ready for Claude Code, Cursor, Codex & custom agents.")
	fmt.Println()
}
