package mcp

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"

	"real-time-design/internal/hub"
	"real-time-design/internal/store"
)

func TestMCPService_OrgTools(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "designobo-mcp-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	ps, err := store.NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}

	h := hub.NewHub()
	svc := NewService(ps, h)
	ctx := context.Background()

	// 1. Test create_project with custom org
	reqCreate := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "create_project",
			Arguments: map[string]interface{}{
				"id":   "client-portal",
				"name": "Client Portal",
				"org":  "Enterprise Clients",
			},
		},
	}
	res, err := svc.handleCreateProject(ctx, reqCreate)
	if err != nil || res.IsError {
		t.Fatalf("handleCreateProject failed: %v, res: %+v", err, res)
	}

	// 2. Test create_project with default org
	reqCreateDefault := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "create_project",
			Arguments: map[string]interface{}{
				"id":   "my-notes",
				"name": "My Notes",
			},
		},
	}
	res, err = svc.handleCreateProject(ctx, reqCreateDefault)
	if err != nil || res.IsError {
		t.Fatalf("handleCreateProject default failed: %v, res: %+v", err, res)
	}

	// 3. Test list_orgs
	reqListOrgs := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "list_orgs",
		},
	}
	res, err = svc.handleListOrgs(ctx, reqListOrgs)
	if err != nil || res.IsError {
		t.Fatalf("handleListOrgs failed: %v", err)
	}
	orgsText := res.Content[0].(mcp.TextContent).Text
	if !strings.Contains(orgsText, "Enterprise Clients") || !strings.Contains(orgsText, "samples") {
		t.Errorf("list_orgs text missing expected orgs: %s", orgsText)
	}

	// 4. Test list_projects with org filter
	reqListProjectsFilter := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "list_projects",
			Arguments: map[string]interface{}{
				"org": "Enterprise Clients",
			},
		},
	}
	res, err = svc.handleListProjects(ctx, reqListProjectsFilter)
	if err != nil || res.IsError {
		t.Fatalf("handleListProjects filter failed: %v", err)
	}
	filteredText := res.Content[0].(mcp.TextContent).Text
	if !strings.Contains(filteredText, "client-portal") || strings.Contains(filteredText, "my-notes") {
		t.Errorf("unexpected filtered projects output: %s", filteredText)
	}

	// 5. Test update_project org
	reqUpdate := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "update_project",
			Arguments: map[string]interface{}{
				"id":  "my-notes",
				"org": "Productivity",
			},
		},
	}
	res, err = svc.handleUpdateProject(ctx, reqUpdate)
	if err != nil || res.IsError {
		t.Fatalf("handleUpdateProject failed: %v", err)
	}
	proj, _ := ps.GetProject("my-notes")
	if proj.Org != "Productivity" {
		t.Errorf("expected updated org to be 'Productivity', got %q", proj.Org)
	}
}

func TestMCPService_ProvenanceTracking(t *testing.T) {
	tempDir := t.TempDir()
	ps, err := store.NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}
	h := hub.NewHub()
	svc := NewService(ps, h)
	ctx := context.Background()

	// Save tracked screen
	reqSave := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "save_screen",
			Arguments: map[string]interface{}{
				"project":           "punto-de-venta",
				"name":              "pos-terminal.html",
				"html":              "<!DOCTYPE html><html><head><title>POS Terminal</title><style>body{}</style></head><body>ok</body></html>",
				"source_repo":       "kasec/punto-de-venta",
				"source_repo_url":   "https://github.com/kasec/punto-de-venta",
				"source_branch":     "main",
				"source_commit":     "710a5d8abcdef1234",
				"source_commit_date": "2026-12-15T19:41:00-06:00",
				"source_route":      "/",
				"capture_mode":      "live-dom",
				"source_dirty":      false,
			},
		},
	}
	res, err := svc.handleSaveScreen(ctx, reqSave)
	if err != nil || res.IsError {
		t.Fatalf("handleSaveScreen failed: %v, res: %+v", err, res)
	}
	saveText := res.Content[0].(mcp.TextContent).Text
	if !strings.Contains(saveText, "@710a5d8") || !strings.Contains(saveText, "mode:live-dom") {
		t.Errorf("expected provenance summary in save_screen response, got: %s", saveText)
	}

	// Save an untracked screen in the same project
	reqUntracked := mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "save_screen",
			Arguments: map[string]interface{}{
				"project": "punto-de-venta",
				"name":    "legacy.html",
				"html":    "<!DOCTYPE html><html><head><title>Legacy</title></head><body>ok</body></html>",
			},
		},
	}
	if _, err := svc.handleSaveScreen(ctx, reqUntracked); err != nil {
		t.Fatalf("handleSaveScreen untracked failed: %v", err)
	}

	// list_screens should report commit info and unrecorded status
	listRes, err := svc.handleListScreens(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      "list_screens",
			Arguments: map[string]interface{}{"project": "punto-de-venta"},
		},
	})
	if err != nil || listRes.IsError {
		t.Fatalf("handleListScreens failed: %v", err)
	}
	listText := listRes.Content[0].(mcp.TextContent).Text
	if !strings.Contains(listText, "Commit: main @710a5d8") || !strings.Contains(listText, "Mode: live-dom") {
		t.Errorf("expected tracked screen metadata in list_screens, got:\n%s", listText)
	}
	if !strings.Contains(listText, "Commit: unrecorded") {
		t.Errorf("expected unrecorded commit marker for legacy screen, got:\n%s", listText)
	}

	// list_projects should show [Source: repo @shortSha]
	projRes, err := svc.handleListProjects(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Name: "list_projects"},
	})
	if err != nil || projRes.IsError {
		t.Fatalf("handleListProjects failed: %v", err)
	}
	projText := projRes.Content[0].(mcp.TextContent).Text
	if !strings.Contains(projText, "[Source: kasec/punto-de-venta @710a5d8]") {
		t.Errorf("expected source tag in list_projects, got:\n%s", projText)
	}

	// Test create_snapshot, list_snapshots, restore_snapshot
	snapRes, err := svc.handleCreateSnapshot(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "create_snapshot",
			Arguments: map[string]interface{}{
				"project": "punto-de-venta",
				"name":    "pos-terminal.html",
				"label":   "Clean baseline",
			},
		},
	})
	if err != nil || snapRes.IsError {
		t.Fatalf("handleCreateSnapshot failed: %v, res: %+v", err, snapRes)
	}

	snapsRes, err := svc.handleListSnapshots(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "list_snapshots",
			Arguments: map[string]interface{}{
				"project": "punto-de-venta",
				"name":    "pos-terminal.html",
			},
		},
	})
	if err != nil || snapsRes.IsError {
		t.Fatalf("handleListSnapshots failed: %v", err)
	}
	snapsText := snapsRes.Content[0].(mcp.TextContent).Text
	if !strings.Contains(snapsText, "Clean baseline") || !strings.Contains(snapsText, "@710a5d8") {
		t.Errorf("unexpected list_snapshots output:\n%s", snapsText)
	}

	snaps, _ := ps.ListSnapshots("punto-de-venta", "pos-terminal.html")
	if len(snaps) == 0 {
		t.Fatalf("expected snapshots to exist")
	}
	restoreRes, err := svc.handleRestoreSnapshot(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "restore_snapshot",
			Arguments: map[string]interface{}{
				"project":     "punto-de-venta",
				"name":        "pos-terminal.html",
				"snapshot_id": snaps[0].ID,
			},
		},
	})
	if err != nil || restoreRes.IsError {
		t.Fatalf("handleRestoreSnapshot failed: %v, res: %+v", err, restoreRes)
	}
}

func TestMCP_AssetsAndFeedback(t *testing.T) {
	tempDir := t.TempDir()
	ps, err := store.NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}
	h := hub.NewHub()
	svc := NewService(ps, h)
	ctx := context.Background()

	// 1. save_asset with text (.svg) and base64 (.png)
	svgRes, err := svc.handleSaveAsset(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "save_asset",
			Arguments: map[string]interface{}{
				"project": "creative-lab",
				"name":    "logo-a.svg",
				"text":    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><circle cx="5" cy="5" r="4"/></svg>`,
			},
		},
	})
	if err != nil || svgRes.IsError {
		t.Fatalf("handleSaveAsset svg failed: %v, res: %+v", err, svgRes)
	}
	if !strings.Contains(svgRes.Content[0].(mcp.TextContent).Text, "/api/projects/creative-lab/assets/logo-a.svg") {
		t.Errorf("expected embed URL in save_asset response, got: %s", svgRes.Content[0].(mcp.TextContent).Text)
	}

	pngRes, err := svc.handleSaveAsset(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "save_asset",
			Arguments: map[string]interface{}{
				"project":     "creative-lab",
				"name":        "ref-01.png",
				"data_base64": "data:image/png;base64,iVBORw0KGgo=",
			},
		},
	})
	if err != nil || pngRes.IsError {
		t.Fatalf("handleSaveAsset png failed: %v, res: %+v", err, pngRes)
	}

	// 2. list_assets
	listRes, err := svc.handleListAssets(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      "list_assets",
			Arguments: map[string]interface{}{"project": "creative-lab"},
		},
	})
	if err != nil || listRes.IsError {
		t.Fatalf("handleListAssets failed: %v", err)
	}
	listText := listRes.Content[0].(mcp.TextContent).Text
	if !strings.Contains(listText, "logo-a.svg") || !strings.Contains(listText, "ref-01.png") {
		t.Errorf("expected both assets in list_assets, got:\n%s", listText)
	}

	// 3. delete_asset
	delRes, err := svc.handleDeleteAsset(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: "delete_asset",
			Arguments: map[string]interface{}{
				"project": "creative-lab",
				"name":    "ref-01.png",
			},
		},
	})
	if err != nil || delRes.IsError {
		t.Fatalf("handleDeleteAsset failed: %v", err)
	}

	// 4. get_feedback & clear_feedback
	if _, err := ps.SaveScreen("creative-lab", "round-1.html", "<html><head><title>Round 1</title></head><body>R1</body></html>"); err != nil {
		t.Fatalf("SaveScreen failed: %v", err)
	}
	if _, err := ps.SetFeedback("creative-lab", "round-1.html", "favorite", "Crisp spring motion"); err != nil {
		t.Fatalf("SetFeedback failed: %v", err)
	}

	fbRes, err := svc.handleGetFeedback(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      "get_feedback",
			Arguments: map[string]interface{}{"project": "creative-lab"},
		},
	})
	if err != nil || fbRes.IsError {
		t.Fatalf("handleGetFeedback failed: %v", err)
	}
	fbText := fbRes.Content[0].(mcp.TextContent).Text
	if !strings.Contains(fbText, "round-1.html [favorite]") || !strings.Contains(fbText, "Crisp spring motion") {
		t.Errorf("unexpected get_feedback output:\n%s", fbText)
	}

	clrRes, err := svc.handleClearFeedback(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      "clear_feedback",
			Arguments: map[string]interface{}{"project": "creative-lab"},
		},
	})
	if err != nil || clrRes.IsError {
		t.Fatalf("handleClearFeedback failed: %v", err)
	}

	fbAfter, _ := svc.handleGetFeedback(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      "get_feedback",
			Arguments: map[string]interface{}{"project": "creative-lab"},
		},
	})
	if !strings.Contains(fbAfter.Content[0].(mcp.TextContent).Text, "No user reactions") {
		t.Errorf("expected empty feedback after clear, got: %s", fbAfter.Content[0].(mcp.TextContent).Text)
	}
}
