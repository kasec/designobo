package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"real-time-design/internal/hub"
	"real-time-design/internal/store"
)

// Service encapsulates the MCP server and tool handlers.
type Service struct {
	mcpServer     *server.MCPServer
	sseServer     *server.SSEServer
	store         *store.ProjectStore
	hub           *hub.Hub
	activeProject string
	baseURL       string
}

// NewService configures and initializes the MCP service with default local settings.
func NewService(store *store.ProjectStore, hub *hub.Hub) *Service {
	return NewServiceWithBaseURL(store, hub, "")
}

// NewServiceWithBaseURL configures and initializes the MCP service with an optional public base URL.
func NewServiceWithBaseURL(store *store.ProjectStore, hub *hub.Hub, baseURL string) *Service {
	trimmedBase := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	s := &Service{
		store:         store,
		hub:           hub,
		activeProject: "default",
		baseURL:       trimmedBase,
	}

	mcpServer := server.NewMCPServer(
		"designobo",
		"1.2.0",
		server.WithToolCapabilities(true),
	)

	s.registerTools(mcpServer)
	s.mcpServer = mcpServer

	// Create SSE transport server with /mcp endpoint and keepalive pings for proxies (Cloudflare Tunnel).
	sseOpts := []server.SSEOption{
		server.WithBasePath("/mcp"),
		server.WithKeepAlive(true),
		server.WithKeepAliveInterval(25 * time.Second),
	}
	if trimmedBase != "" {
		sseOpts = append(sseOpts, server.WithBaseURL(trimmedBase))
	}
	sseServer := server.NewSSEServer(mcpServer, sseOpts...)
	s.sseServer = sseServer

	return s
}

// SetActiveProject updates the default project context.
func (s *Service) SetActiveProject(projID string) {
	s.activeProject = projID
}

// SSEServer returns the HTTP SSE server handler.
func (s *Service) SSEServer() *server.SSEServer {
	return s.sseServer
}

// MCPServer returns the underlying MCP server.
func (s *Service) MCPServer() *server.MCPServer {
	return s.mcpServer
}

func (s *Service) registerTools(srv *server.MCPServer) {
	// 1. save_screen
	saveTool := mcp.NewTool("save_screen",
		mcp.WithDescription("Save or update a standalone HTML screen on the Designobo canvas. Designobo is completely CSS- and framework-agnostic: preserve 1:1 visual parity with the codebase's real styles and markup (via live DOM+CSS capture or verbatim source extraction) across all discovered screens and UI states, and pass source_commit / source_repo / capture_mode so staleness is tracked."),
		mcp.WithString("project", mcp.Description("Target project ID (e.g., 'vinyl-sundays' or 'punto-de-venta'). If omitted, uses default.")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Screen filename, e.g., 'landing.html', 'pos-terminal.html'")),
		mcp.WithString("html", mcp.Required(), mcp.Description("Complete standalone HTML source code for the screen")),
		mcp.WithString("source_repo", mcp.Description("Optional source repository name or path (e.g., 'kasec/punto-de-venta')")),
		mcp.WithString("source_repo_url", mcp.Description("Optional HTTPS web URL of the git repository (e.g., 'https://github.com/owner/repo') for clickable commit links")),
		mcp.WithString("source_branch", mcp.Description("Optional git branch name (e.g., 'main')")),
		mcp.WithString("source_commit", mcp.Description("Optional git commit SHA the screen was inferred from (e.g., output of `git rev-parse HEAD`)")),
		mcp.WithString("source_commit_date", mcp.Description("Optional ISO-8601 commit timestamp (e.g., output of `git show -s --format=%cI HEAD`)")),
		mcp.WithString("source_commit_title", mcp.Description("Optional commit subject line (e.g., output of `git show -s --format=%s HEAD`)")),
		mcp.WithString("source_route", mcp.Description("Optional app route or state represented by this screen (e.g., '/', '/inventory')")),
		mcp.WithString("capture_mode", mcp.Description("Optional fidelity mode: 'live-dom' (1:1 Playwright/browser DOM+CSS snapshot), 'static-extract' (verbatim CSS + template extraction), or 'prototype' (spec/conceptual mockup)")),
		mcp.WithBoolean("source_dirty", mcp.Description("Optional: true if the source working tree had uncommitted changes when captured")),
	)
	srv.AddTool(saveTool, s.handleSaveScreen)

	// 2. get_screen
	getTool := mcp.NewTool("get_screen",
		mcp.WithDescription("Retrieve the current HTML content of a screen from the Designobo canvas."),
		mcp.WithString("project", mcp.Description("Target project ID. If omitted, uses default.")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Screen filename to retrieve, e.g., 'home.html'")),
	)
	srv.AddTool(getTool, s.handleGetScreen)

	// 3. list_screens
	listTool := mcp.NewTool("list_screens",
		mcp.WithDescription("List all prototype screens in a Designobo project, including recorded git commit provenance and capture mode so you can detect stale screens."),
		mcp.WithString("project", mcp.Description("Target project ID. If omitted, uses default.")),
	)
	srv.AddTool(listTool, s.handleListScreens)

	// 4. list_projects
	listProjTool := mcp.NewTool("list_projects",
		mcp.WithDescription("List all active projects on the Designobo canvas, optionally filtered by organization."),
		mcp.WithString("org", mcp.Description("Optional organization filter (e.g., 'Personal', 'Acme Corp', or 'all')")),
	)
	srv.AddTool(listProjTool, s.handleListProjects)

	// 5. create_project
	createProjTool := mcp.NewTool("create_project",
		mcp.WithDescription("Create a new project on the Designobo canvas with an optional organization category and linked git repository metadata."),
		mcp.WithString("id", mcp.Required(), mcp.Description("Project slug identifier, e.g., 'vinyl-sundays'")),
		mcp.WithString("name", mcp.Description("Human-readable title, e.g., 'Flor for Landscapers'")),
		mcp.WithString("org", mcp.Description("Organization or category name (e.g. 'Personal', 'Client Work', 'Acme Corp'). Defaults to 'samples'.")),
		mcp.WithString("source_repo", mcp.Description("Optional linked source repository name or path")),
		mcp.WithString("source_repo_url", mcp.Description("Optional HTTPS web URL of the git repository")),
		mcp.WithString("source_branch", mcp.Description("Optional default git branch name")),
		mcp.WithString("source_commit", mcp.Description("Optional latest inferred git commit SHA")),
	)
	srv.AddTool(createProjTool, s.handleCreateProject)

	// 6. update_project
	updateProjTool := mcp.NewTool("update_project",
		mcp.WithDescription("Update an existing project's display name, organization category, or linked git repository provenance on the Designobo canvas."),
		mcp.WithString("id", mcp.Required(), mcp.Description("Project slug identifier to update")),
		mcp.WithString("name", mcp.Description("New human-readable title for the project")),
		mcp.WithString("org", mcp.Description("New organization or category for the project")),
		mcp.WithString("source_repo", mcp.Description("Optional linked source repository name or path")),
		mcp.WithString("source_repo_url", mcp.Description("Optional HTTPS web URL of the git repository")),
		mcp.WithString("source_branch", mcp.Description("Optional git branch name")),
		mcp.WithString("source_commit", mcp.Description("Optional git commit SHA")),
		mcp.WithString("source_commit_date", mcp.Description("Optional ISO-8601 commit timestamp")),
		mcp.WithString("source_commit_title", mcp.Description("Optional commit subject line")),
	)
	srv.AddTool(updateProjTool, s.handleUpdateProject)

	// 7. list_orgs
	listOrgsTool := mcp.NewTool("list_orgs",
		mcp.WithDescription("List all unique organizations categorizing projects on the Designobo canvas."),
	)
	srv.AddTool(listOrgsTool, s.handleListOrgs)

	// 8. delete_screen
	deleteTool := mcp.NewTool("delete_screen",
		mcp.WithDescription("Delete a prototype screen from the Designobo canvas."),
		mcp.WithString("project", mcp.Description("Target project ID. If omitted, uses default.")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Screen filename to delete, e.g., 'home.html'")),
	)
	srv.AddTool(deleteTool, s.handleDeleteScreen)

	// 9. create_snapshot
	createSnapTool := mcp.NewTool("create_snapshot",
		mcp.WithDescription("Create a named manual snapshot checkpoint of a screen so you can visually compare or restore it later."),
		mcp.WithString("project", mcp.Description("Target project ID. If omitted, uses default.")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Screen filename, e.g., 'pos-terminal.html'")),
		mcp.WithString("label", mcp.Description("Optional human-readable snapshot label, e.g., 'Before checkout redesign'")),
	)
	srv.AddTool(createSnapTool, s.handleCreateSnapshot)

	// 10. list_snapshots
	listSnapTool := mcp.NewTool("list_snapshots",
		mcp.WithDescription("List saved snapshots and revision history for a screen, newest first."),
		mcp.WithString("project", mcp.Description("Target project ID. If omitted, uses default.")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Screen filename, e.g., 'pos-terminal.html'")),
	)
	srv.AddTool(listSnapTool, s.handleListSnapshots)

	// 11. restore_snapshot
	restoreSnapTool := mcp.NewTool("restore_snapshot",
		mcp.WithDescription("Restore a screen back to a previous snapshot revision (automatically preserves the current version in history first)."),
		mcp.WithString("project", mcp.Description("Target project ID. If omitted, uses default.")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Screen filename, e.g., 'pos-terminal.html'")),
		mcp.WithString("snapshot_id", mcp.Required(), mcp.Description("Snapshot ID returned by list_snapshots or create_snapshot")),
	)
	srv.AddTool(restoreSnapTool, s.handleRestoreSnapshot)

	// 12. save_asset
	saveAssetTool := mcp.NewTool("save_asset",
		mcp.WithDescription("Save a static media or document asset (png, jpg, webp, gif, svg, mp4, webm, md, json, css, txt) inside a Designobo project so HTML screens and moodboards can reference it at the returned URL (/api/projects/{project}/assets/{name}). Provide either data_base64 (for binary media) or text (for UTF-8 files like SVG/Markdown/JSON)."),
		mcp.WithString("project", mcp.Description("Target project ID. If omitted, uses default.")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Asset filename with allowed extension, e.g., 'ref-awwwards-01.png', 'logo-probe-a.svg', 'creative-brief.md'")),
		mcp.WithString("data_base64", mcp.Description("Base64-encoded binary content (optional data URI prefix is stripped automatically)")),
		mcp.WithString("text", mcp.Description("Plain UTF-8 text content for text assets (.svg, .md, .json, .css, .txt)")),
	)
	srv.AddTool(saveAssetTool, s.handleSaveAsset)

	// 13. list_assets
	listAssetsTool := mcp.NewTool("list_assets",
		mcp.WithDescription("List all stored static media and document assets in a Designobo project along with their embeddable URLs."),
		mcp.WithString("project", mcp.Description("Target project ID. If omitted, uses default.")),
	)
	srv.AddTool(listAssetsTool, s.handleListAssets)

	// 14. delete_asset
	deleteAssetTool := mcp.NewTool("delete_asset",
		mcp.WithDescription("Delete a stored static asset from a Designobo project."),
		mcp.WithString("project", mcp.Description("Target project ID. If omitted, uses default.")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Asset filename to delete, e.g., 'ref-awwwards-01.png'")),
	)
	srv.AddTool(deleteAssetTool, s.handleDeleteAsset)

	// 15. get_feedback
	getFeedbackTool := mcp.NewTool("get_feedback",
		mcp.WithDescription("Read user visual reactions (favorite, like, reject) and notes left on Designobo canvas cards. Use this during creative discovery interviews to inspect what the user picked or rejected on the visual board."),
		mcp.WithString("project", mcp.Description("Target project ID. If omitted, uses default.")),
		mcp.WithString("screen", mcp.Description("Optional screen filename to filter feedback to a single card.")),
	)
	srv.AddTool(getFeedbackTool, s.handleGetFeedback)

	// 16. clear_feedback
	clearFeedbackTool := mcp.NewTool("clear_feedback",
		mcp.WithDescription("Clear user reactions and notes for a single screen or an entire Designobo project."),
		mcp.WithString("project", mcp.Description("Target project ID. If omitted, uses default.")),
		mcp.WithString("screen", mcp.Description("Optional screen filename. If omitted, clears feedback across the whole project.")),
	)
	srv.AddTool(clearFeedbackTool, s.handleClearFeedback)
}

func extractSourceArgs(req mcp.CallToolRequest) *store.SourceInfo {
	src := &store.SourceInfo{
		Repo:        req.GetString("source_repo", ""),
		RepoURL:     req.GetString("source_repo_url", ""),
		Branch:      req.GetString("source_branch", ""),
		Commit:      req.GetString("source_commit", ""),
		CommitDate:  req.GetString("source_commit_date", ""),
		CommitTitle: req.GetString("source_commit_title", ""),
		Route:       req.GetString("source_route", ""),
		CaptureMode: req.GetString("capture_mode", ""),
		Dirty:       req.GetBool("source_dirty", false),
	}
	if src.IsEmpty() {
		return nil
	}
	return src
}

func (s *Service) resolveProject(req mcp.CallToolRequest) string {
	proj := req.GetString("project", "")
	if strings.TrimSpace(proj) != "" {
		return strings.TrimSpace(proj)
	}
	if s.activeProject != "" {
		return s.activeProject
	}
	return "default"
}

func (s *Service) handleSaveScreen(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)

	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError("name is required: " + err.Error()), nil
	}

	htmlContent, err := req.RequireString("html")
	if err != nil {
		return mcp.NewToolResultError("html is required: " + err.Error()), nil
	}

	// Notify canvas of active agent editing
	s.hub.Broadcast("agent:activity", map[string]any{
		"active":  true,
		"project": projectID,
		"screen":  name,
		"message": fmt.Sprintf("Agent is updating %s in %s...", name, projectID),
	})

	source := extractSourceArgs(req)
	screen, err := s.store.SaveScreenWithSource(projectID, name, htmlContent, source)
	if err != nil {
		s.hub.Broadcast("agent:activity", map[string]any{"active": false})
		return mcp.NewToolResultError("failed to save screen: " + err.Error()), nil
	}

	// Broadcast screen update event (and project metadata if provenance changed)
	s.hub.Broadcast("screen:updated", screen)
	if !screen.Source.IsEmpty() {
		if proj, projErr := s.store.GetProject(projectID); projErr == nil {
			s.hub.Broadcast("project:updated", proj)
		}
	}

	// Release busy status after brief delay
	go func() {
		time.Sleep(700 * time.Millisecond)
		s.hub.Broadcast("agent:activity", map[string]any{
			"active": false,
		})
	}()

	canvasBase := s.baseURL
	if canvasBase == "" {
		canvasBase = "http://localhost:8080"
	}
	provLine := ""
	if !screen.Source.IsEmpty() {
		parts := []string{}
		if screen.Source.Repo != "" {
			parts = append(parts, screen.Source.Repo)
		}
		if screen.Source.Branch != "" {
			parts = append(parts, "branch:"+screen.Source.Branch)
		}
		if sha := screen.Source.ShortCommit(); sha != "" {
			if screen.Source.Dirty {
				sha += "+dirty"
			}
			parts = append(parts, "@"+sha)
		}
		if screen.Source.CaptureMode != "" {
			parts = append(parts, "mode:"+screen.Source.CaptureMode)
		}
		if len(parts) > 0 {
			provLine = "\nProvenance: " + strings.Join(parts, " · ")
		}
	}
	msg := fmt.Sprintf("✓ Screen %q saved in project %q.%s\nLive file: %s\nCanvas URL: %s/?project=%s", screen.Name, projectID, provLine, screen.FilePath, canvasBase, projectID)
	return mcp.NewToolResultText(msg), nil
}

func (s *Service) handleGetScreen(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)

	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError("name is required"), nil
	}

	screen, err := s.store.GetScreen(projectID, name)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(screen.HTML), nil
}

func (s *Service) handleListScreens(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)

	screens, err := s.store.ListScreens(projectID)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	if len(screens) == 0 {
		return mcp.NewToolResultText(fmt.Sprintf("No screens in project %q. Use save_screen to create one.", projectID)), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d screen(s) in project %q:\n\n", len(screens), projectID))
	for _, scr := range screens {
		metaParts := []string{fmt.Sprintf("Title: %s", scr.Title), fmt.Sprintf("Updated: %s", scr.UpdatedAt.Format(time.Kitchen))}
		if !scr.Source.IsEmpty() {
			if sha := scr.Source.ShortCommit(); sha != "" {
				commitTag := "@" + sha
				if scr.Source.Dirty {
					commitTag += "+dirty"
				}
				if scr.Source.Branch != "" {
					commitTag = scr.Source.Branch + " " + commitTag
				}
				metaParts = append(metaParts, "Commit: "+commitTag)
			}
			if scr.Source.CommitDate != "" {
				metaParts = append(metaParts, "CommitDate: "+scr.Source.CommitDate)
			}
			if scr.Source.Route != "" {
				metaParts = append(metaParts, "Route: "+scr.Source.Route)
			}
			if scr.Source.CaptureMode != "" {
				metaParts = append(metaParts, "Mode: "+scr.Source.CaptureMode)
			}
		} else {
			metaParts = append(metaParts, "Commit: unrecorded")
		}
		sb.WriteString(fmt.Sprintf("- %s (%s)\n", scr.Name, strings.Join(metaParts, ", ")))
	}

	return mcp.NewToolResultText(sb.String()), nil
}

func (s *Service) handleListProjects(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	org := req.GetString("org", "")
	projects := s.store.ListProjects(org)
	if len(projects) == 0 {
		if org != "" {
			return mcp.NewToolResultText(fmt.Sprintf("No projects found for organization %q.", org)), nil
		}
		return mcp.NewToolResultText("No projects available."), nil
	}

	var sb strings.Builder
	if org != "" && strings.ToLower(org) != "all" {
		sb.WriteString(fmt.Sprintf("Projects in %q (%d):\n\n", org, len(projects)))
	} else {
		sb.WriteString(fmt.Sprintf("Available projects (%d):\n\n", len(projects)))
	}
	for _, p := range projects {
		orgStr := p.Org
		if orgStr == "" {
			orgStr = "samples"
		}
		srcTag := ""
		if !p.Source.IsEmpty() {
			parts := []string{}
			if p.Source.Repo != "" {
				parts = append(parts, p.Source.Repo)
			}
			if sha := p.Source.ShortCommit(); sha != "" {
				if p.Source.Dirty {
					sha += "+dirty"
				}
				parts = append(parts, "@"+sha)
			}
			if len(parts) > 0 {
				srcTag = fmt.Sprintf(" [Source: %s]", strings.Join(parts, " "))
			}
		}
		sb.WriteString(fmt.Sprintf("- %s (%s) [Org: %s]%s\n", p.ID, p.Name, orgStr, srcTag))
	}
	return mcp.NewToolResultText(sb.String()), nil
}

func (s *Service) handleCreateProject(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("id")
	if err != nil {
		return mcp.NewToolResultError("id is required"), nil
	}
	name := req.GetString("name", "")
	org := req.GetString("org", "samples")
	source := extractSourceArgs(req)

	proj, err := s.store.CreateProjectWithSource(id, name, org, source)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	s.hub.Broadcast("project:created", proj)
	return mcp.NewToolResultText(fmt.Sprintf("✓ Project %q (%s) in org %q created successfully.", proj.ID, proj.Name, proj.Org)), nil
}

func (s *Service) handleUpdateProject(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := req.RequireString("id")
	if err != nil {
		return mcp.NewToolResultError("id is required"), nil
	}
	name := req.GetString("name", "")
	org := req.GetString("org", "")
	source := extractSourceArgs(req)

	proj, err := s.store.UpdateProjectWithSource(id, name, org, source)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	s.hub.Broadcast("project:updated", proj)
	return mcp.NewToolResultText(fmt.Sprintf("✓ Project %q (%s) in org %q updated successfully.", proj.ID, proj.Name, proj.Org)), nil
}

func (s *Service) handleListOrgs(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	orgs := s.store.ListOrgs()
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Available organizations (%d):\n\n", len(orgs)))
	for _, o := range orgs {
		sb.WriteString(fmt.Sprintf("- %s\n", o))
	}
	return mcp.NewToolResultText(sb.String()), nil
}

func (s *Service) handleDeleteScreen(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)

	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError("name is required"), nil
	}

	if err := s.store.DeleteScreen(projectID, name); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	s.hub.Broadcast("screen:deleted", map[string]string{"project": projectID, "name": name})
	return mcp.NewToolResultText(fmt.Sprintf("Screen %q deleted from project %q.", name, projectID)), nil
}

func (s *Service) handleCreateSnapshot(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)
	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError("name is required"), nil
	}
	label := req.GetString("label", "")

	snap, err := s.store.CreateSnapshot(projectID, name, label)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	s.hub.Broadcast("snapshot:created", snap)
	return mcp.NewToolResultText(fmt.Sprintf("✓ Snapshot %q (%s) created for %s/%s.", snap.ID, snap.Label, projectID, snap.ScreenName)), nil
}

func (s *Service) handleListSnapshots(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)
	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError("name is required"), nil
	}

	snaps, err := s.store.ListSnapshots(projectID, name)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if len(snaps) == 0 {
		return mcp.NewToolResultText(fmt.Sprintf("No snapshots recorded yet for %s/%s.", projectID, name)), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Snapshots for %s/%s (%d):\n\n", projectID, name, len(snaps)))
	for _, sn := range snaps {
		kind := "manual"
		if sn.Auto {
			kind = "auto"
		}
		label := sn.Label
		if label == "" {
			label = "Auto revision"
		}
		commitPart := ""
		if !sn.Source.IsEmpty() && sn.Source.ShortCommit() != "" {
			commitPart = fmt.Sprintf(", Commit: @%s", sn.Source.ShortCommit())
		}
		sb.WriteString(fmt.Sprintf("- %s [%s] %s (%s, %d bytes%s)\n", sn.ID, kind, label, sn.CreatedAt.Format(time.RFC3339), sn.SizeBytes, commitPart))
	}
	return mcp.NewToolResultText(sb.String()), nil
}

func (s *Service) handleRestoreSnapshot(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)
	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError("name is required"), nil
	}
	snapID, err := req.RequireString("snapshot_id")
	if err != nil {
		return mcp.NewToolResultError("snapshot_id is required"), nil
	}

	screen, snap, err := s.store.RestoreSnapshot(projectID, name, snapID)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	s.hub.Broadcast("screen:updated", screen)
	if !screen.Source.IsEmpty() {
		if proj, projErr := s.store.GetProject(projectID); projErr == nil {
			s.hub.Broadcast("project:updated", proj)
		}
	}
	return mcp.NewToolResultText(fmt.Sprintf("✓ Restored %s/%s to snapshot %q (%s).", projectID, screen.Name, snap.ID, snap.Label)), nil
}

func (s *Service) handleSaveAsset(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)
	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError("name is required"), nil
	}

	b64 := strings.TrimSpace(req.GetString("data_base64", ""))
	txt := req.GetString("text", "")

	var data []byte
	switch {
	case b64 != "":
		if idx := strings.Index(b64, ","); idx != -1 && strings.HasPrefix(strings.ToLower(b64[:idx]), "data:") {
			b64 = b64[idx+1:]
		}
		decoded, decErr := base64.StdEncoding.DecodeString(b64)
		if decErr != nil {
			return mcp.NewToolResultError("invalid base64 data: " + decErr.Error()), nil
		}
		data = decoded
	case txt != "":
		data = []byte(txt)
	default:
		return mcp.NewToolResultError("either data_base64 or text is required"), nil
	}

	asset, err := s.store.SaveAsset(projectID, name, data)
	if err != nil {
		return mcp.NewToolResultError("failed to save asset: " + err.Error()), nil
	}

	s.hub.Broadcast("asset:updated", asset)
	payload, _ := json.MarshalIndent(asset, "", "  ")
	return mcp.NewToolResultText(fmt.Sprintf("✓ Asset %q saved to project %q.\nEmbed URL: %s\n\n%s", asset.Name, asset.ProjectID, asset.URL, string(payload))), nil
}

func (s *Service) handleListAssets(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)
	assets, err := s.store.ListAssets(projectID)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if len(assets) == 0 {
		return mcp.NewToolResultText(fmt.Sprintf("No assets stored in project %q.", projectID)), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Assets in project %q (%d):\n\n", projectID, len(assets)))
	for _, a := range assets {
		sb.WriteString(fmt.Sprintf("- %s (%s, %d bytes) -> %s\n", a.Name, a.ContentType, a.SizeBytes, a.URL))
	}
	return mcp.NewToolResultText(sb.String()), nil
}

func (s *Service) handleDeleteAsset(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)
	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError("name is required"), nil
	}
	if err := s.store.DeleteAsset(projectID, name); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	s.hub.Broadcast("asset:deleted", map[string]string{"project": projectID, "name": name})
	return mcp.NewToolResultText(fmt.Sprintf("Asset %q deleted from project %q.", name, projectID)), nil
}

func (s *Service) handleGetFeedback(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)
	screenFilter := strings.TrimSpace(req.GetString("screen", ""))

	items, err := s.store.ListFeedback(projectID)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if screenFilter != "" {
		if !strings.HasSuffix(strings.ToLower(screenFilter), ".html") {
			screenFilter += ".html"
		}
		var filtered []*store.ScreenFeedback
		for _, item := range items {
			if strings.EqualFold(item.Screen, screenFilter) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	if len(items) == 0 {
		return mcp.NewToolResultText(fmt.Sprintf("No user reactions or notes recorded yet for project %q.", projectID)), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Canvas feedback for project %q (%d):\n\n", projectID, len(items)))
	for _, item := range items {
		reaction := item.Reaction
		if reaction == "" {
			reaction = "note-only"
		}
		sb.WriteString(fmt.Sprintf("- %s [%s]", item.Screen, reaction))
		if item.Note != "" {
			sb.WriteString(fmt.Sprintf(" — %q", item.Note))
		}
		sb.WriteString(fmt.Sprintf(" (updated %s)\n", item.UpdatedAt.Format(time.RFC3339)))
	}
	return mcp.NewToolResultText(sb.String()), nil
}

func (s *Service) handleClearFeedback(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	projectID := s.resolveProject(req)
	screenName := strings.TrimSpace(req.GetString("screen", ""))

	if err := s.store.ClearFeedback(projectID, screenName); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	s.hub.Broadcast("feedback:cleared", map[string]string{"project": projectID, "screen": screenName})
	if screenName != "" {
		return mcp.NewToolResultText(fmt.Sprintf("Cleared feedback for %s/%s.", projectID, screenName)), nil
	}
	return mcp.NewToolResultText(fmt.Sprintf("Cleared all feedback for project %q.", projectID)), nil
}
