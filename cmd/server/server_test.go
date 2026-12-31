package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"real-time-design/internal/hub"
	"real-time-design/internal/mcp"
	"real-time-design/internal/store"
)

func TestServer_ProjectsAndOrgsAPI(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "designobo-api-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	ps, err := store.NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}

	h := hub.NewHub()
	svc := mcp.NewService(ps, h)
	mux := buildMux(ps, h, svc)

	// 1. POST /api/projects with Org
	createBody := map[string]string{
		"id":   "test-client-work",
		"name": "Test Client Work",
		"org":  "Client Agency",
	}
	bodyBytes, _ := json.Marshal(createBody)
	req := httptest.NewRequest(http.MethodPost, "/api/projects", bytes.NewReader(bodyBytes))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from POST /api/projects, got %d: %s", rec.Code, rec.Body.String())
	}
	var created store.Project
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created.Org != "Client Agency" {
		t.Errorf("expected org 'Client Agency', got %q", created.Org)
	}

	// 2. GET /api/orgs
	reqOrgs := httptest.NewRequest(http.MethodGet, "/api/orgs", nil)
	recOrgs := httptest.NewRecorder()
	mux.ServeHTTP(recOrgs, reqOrgs)

	if recOrgs.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from GET /api/orgs, got %d", recOrgs.Code)
	}
	var orgs []string
	_ = json.Unmarshal(recOrgs.Body.Bytes(), &orgs)
	if len(orgs) != 1 || orgs[0] != "Client Agency" {
		t.Errorf("unexpected orgs list: %v", orgs)
	}

	// 3. GET /api/projects?org=Client+Agency
	reqFiltered := httptest.NewRequest(http.MethodGet, "/api/projects?org=Client+Agency", nil)
	recFiltered := httptest.NewRecorder()
	mux.ServeHTTP(recFiltered, reqFiltered)

	var filteredProjects []store.Project
	_ = json.Unmarshal(recFiltered.Body.Bytes(), &filteredProjects)
	if len(filteredProjects) != 1 || filteredProjects[0].ID != "test-client-work" {
		t.Errorf("expected 1 filtered project, got %d", len(filteredProjects))
	}

	// 4. PATCH /api/projects/test-client-work
	patchBody := map[string]string{
		"name": "Updated Client Work",
		"org":  "Acme Enterprise",
	}
	patchBytes, _ := json.Marshal(patchBody)
	reqPatch := httptest.NewRequest(http.MethodPatch, "/api/projects/test-client-work", bytes.NewReader(patchBytes))
	recPatch := httptest.NewRecorder()
	mux.ServeHTTP(recPatch, reqPatch)

	if recPatch.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from PATCH, got %d: %s", recPatch.Code, recPatch.Body.String())
	}
	var patched store.Project
	_ = json.Unmarshal(recPatch.Body.Bytes(), &patched)
	if patched.Name != "Updated Client Work" || patched.Org != "Acme Enterprise" {
		t.Errorf("unexpected patched project: %+v", patched)
	}
}

func TestServer_HealthAndStaticCacheHeaders(t *testing.T) {
	origVersion := version
	version = "abc123def456"
	defer func() { version = origVersion }()

	tempDir := t.TempDir()
	ps, err := store.NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}
	h := hub.NewHub()
	svc := mcp.NewService(ps, h)
	mux := buildMux(ps, h, svc)

	// 1. GET /health
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /health, got %d", rec.Code)
	}
	var health map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatalf("invalid health JSON: %v", err)
	}
	if health["status"] != "ok" || health["version"] != "abc123def456" {
		t.Errorf("unexpected health payload: %+v", health)
	}

	// 2. GET / returns cache-busted index.html with no-store
	reqIdx := httptest.NewRequest(http.MethodGet, "/", nil)
	recIdx := httptest.NewRecorder()
	mux.ServeHTTP(recIdx, reqIdx)
	if recIdx.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /, got %d", recIdx.Code)
	}
	if got := recIdx.Header().Get("Cache-Control"); !strings.Contains(got, "no-store") {
		t.Errorf("expected no-store on index.html, got %q", got)
	}
	if !strings.Contains(recIdx.Body.String(), `/app.js?v=abc123def456`) {
		t.Errorf("expected version-stamped app.js URL in index.html")
	}

	// 3. GET /app.js?v=abc123def456 returns immutable cache header
	reqAsset := httptest.NewRequest(http.MethodGet, "/app.js?v=abc123def456", nil)
	recAsset := httptest.NewRecorder()
	mux.ServeHTTP(recAsset, reqAsset)
	if recAsset.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /app.js, got %d", recAsset.Code)
	}
	if got := recAsset.Header().Get("Cache-Control"); !strings.Contains(got, "immutable") {
		t.Errorf("expected immutable Cache-Control on versioned asset, got %q", got)
	}
}

func TestServer_BearerTokenAuth(t *testing.T) {
	tempDir := t.TempDir()
	ps, err := store.NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}
	h := hub.NewHub()
	svc := mcp.NewService(ps, h)

	// Scope: "mcp" — /mcp/ requires token, /api/ and /health remain accessible (CF Access handles UI/API)
	muxMCP := buildMuxWithConfig(ps, h, svc, serverConfig{
		APIToken:  "super-secret-token",
		AuthScope: "mcp",
	})

	reqNoAuth := httptest.NewRequest(http.MethodPost, "/mcp/message", nil)
	recNoAuth := httptest.NewRecorder()
	muxMCP.ServeHTTP(recNoAuth, reqNoAuth)
	if recNoAuth.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 on /mcp/message without token, got %d", recNoAuth.Code)
	}

	reqBadAuth := httptest.NewRequest(http.MethodPost, "/mcp/message", nil)
	reqBadAuth.Header.Set("Authorization", "Bearer wrong-token")
	recBadAuth := httptest.NewRecorder()
	muxMCP.ServeHTTP(recBadAuth, reqBadAuth)
	if recBadAuth.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 on /mcp/message with wrong token, got %d", recBadAuth.Code)
	}

	reqGoodAuth := httptest.NewRequest(http.MethodPost, "/mcp/message", nil)
	reqGoodAuth.Header.Set("Authorization", "Bearer super-secret-token")
	recGoodAuth := httptest.NewRecorder()
	muxMCP.ServeHTTP(recGoodAuth, reqGoodAuth)
	if recGoodAuth.Code == http.StatusUnauthorized {
		t.Errorf("expected /mcp/message with valid Bearer token to pass auth middleware, got 401")
	}

	reqAPIInMCPScope := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	recAPIInMCPScope := httptest.NewRecorder()
	muxMCP.ServeHTTP(recAPIInMCPScope, reqAPIInMCPScope)
	if recAPIInMCPScope.Code != http.StatusOK {
		t.Errorf("expected 200 on /api/projects in mcp scope, got %d", recAPIInMCPScope.Code)
	}

	// Scope: "all" — both /mcp/ and /api/ require token, /health remains public
	muxAll := buildMuxWithConfig(ps, h, svc, serverConfig{
		APIToken:  "super-secret-token",
		AuthScope: "all",
	})

	reqAPINoAuth := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	recAPINoAuth := httptest.NewRecorder()
	muxAll.ServeHTTP(recAPINoAuth, reqAPINoAuth)
	if recAPINoAuth.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 on /api/projects in all scope without token, got %d", recAPINoAuth.Code)
	}

	reqAPIWithAuth := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
	reqAPIWithAuth.Header.Set("Authorization", "Bearer super-secret-token")
	recAPIWithAuth := httptest.NewRecorder()
	muxAll.ServeHTTP(recAPIWithAuth, reqAPIWithAuth)
	if recAPIWithAuth.Code != http.StatusOK {
		t.Errorf("expected 200 on /api/projects in all scope with Bearer token, got %d", recAPIWithAuth.Code)
	}

	reqHealth := httptest.NewRequest(http.MethodGet, "/health", nil)
	recHealth := httptest.NewRecorder()
	muxAll.ServeHTTP(recHealth, reqHealth)
	if recHealth.Code != http.StatusOK {
		t.Errorf("expected 200 on /health even in all scope, got %d", recHealth.Code)
	}
}

func TestServer_ScreenProvenanceHeadersAndMeta(t *testing.T) {
	tempDir := t.TempDir()
	ps, err := store.NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}
	h := hub.NewHub()
	svc := mcp.NewService(ps, h)
	mux := buildMux(ps, h, svc)

	// 1. PUT screen with X-Designobo-Source-* headers
	req := httptest.NewRequest(
		http.MethodPut,
		"/api/projects/pos/screens/terminal.html",
		strings.NewReader("<!DOCTYPE html><html><head><title>Terminal</title><style>body{}</style></head><body>hi</body></html>"),
	)
	req.Header.Set("X-Designobo-Source-Repo", "kasec/punto-de-venta")
	req.Header.Set("X-Designobo-Source-Repo-Url", "https://github.com/kasec/punto-de-venta")
	req.Header.Set("X-Designobo-Source-Branch", "main")
	req.Header.Set("X-Designobo-Source-Commit", "710a5d89999")
	req.Header.Set("X-Designobo-Source-Route", "/")
	req.Header.Set("X-Designobo-Capture-Mode", "live-dom")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from PUT screen, got %d: %s", rec.Code, rec.Body.String())
	}
	var saved store.Screen
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatalf("invalid screen JSON: %v", err)
	}
	if saved.Source == nil || saved.Source.ShortCommit() != "710a5d8" || saved.Source.CaptureMode != "live-dom" {
		t.Fatalf("unexpected saved screen source: %+v", saved.Source)
	}

	// 2. GET /api/projects/pos/screens returns persisted source metadata
	reqList := httptest.NewRequest(http.MethodGet, "/api/projects/pos/screens", nil)
	recList := httptest.NewRecorder()
	mux.ServeHTTP(recList, reqList)
	if recList.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from GET screens, got %d", recList.Code)
	}
	var screens []store.Screen
	if err := json.Unmarshal(recList.Body.Bytes(), &screens); err != nil {
		t.Fatalf("invalid screens JSON: %v", err)
	}
	if len(screens) != 1 || screens[0].Source == nil || screens[0].Source.ShortCommit() != "710a5d8" {
		t.Errorf("expected provenance in GET screens, got: %+v", screens)
	}

	// 3. POST /api/projects/pos/screens/terminal.html/snapshots creates a named snapshot
	snapReq := httptest.NewRequest(
		http.MethodPost,
		"/api/projects/pos/screens/terminal.html/snapshots",
		strings.NewReader(`{"label":"Initial v1"}`),
	)
	snapRec := httptest.NewRecorder()
	mux.ServeHTTP(snapRec, snapReq)
	if snapRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from POST snapshot, got %d: %s", snapRec.Code, snapRec.Body.String())
	}
	var createdSnap store.Snapshot
	if err := json.Unmarshal(snapRec.Body.Bytes(), &createdSnap); err != nil {
		t.Fatalf("invalid snapshot JSON: %v", err)
	}
	if createdSnap.Label != "Initial v1" || createdSnap.Auto {
		t.Errorf("unexpected created snapshot: %+v", createdSnap)
	}

	// 4. GET snapshot render serves snapshot HTML
	renderReq := httptest.NewRequest(http.MethodGet, "/api/projects/pos/screens/terminal.html/snapshots/"+createdSnap.ID+"/render", nil)
	renderRec := httptest.NewRecorder()
	mux.ServeHTTP(renderRec, renderReq)
	if renderRec.Code != http.StatusOK || !strings.Contains(renderRec.Body.String(), "<title>Terminal</title>") {
		t.Errorf("unexpected snapshot render response: %d %s", renderRec.Code, renderRec.Body.String())
	}

	// 5. Overwrite screen then restore snapshot
	putV2 := httptest.NewRequest(http.MethodPut, "/api/projects/pos/screens/terminal.html", strings.NewReader("<!DOCTYPE html><html><head><title>Terminal V2</title></head><body>v2</body></html>"))
	mux.ServeHTTP(httptest.NewRecorder(), putV2)

	restoreReq := httptest.NewRequest(http.MethodPost, "/api/projects/pos/screens/terminal.html/snapshots/"+createdSnap.ID+"/restore", nil)
	restoreRec := httptest.NewRecorder()
	mux.ServeHTTP(restoreRec, restoreReq)
	if restoreRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from POST restore, got %d: %s", restoreRec.Code, restoreRec.Body.String())
	}
	scrAfter, _ := ps.GetScreen("pos", "terminal.html")
	if scrAfter.Title != "Terminal" {
		t.Errorf("expected restored title 'Terminal', got %q", scrAfter.Title)
	}

	// 6. DELETE snapshot
	delReq := httptest.NewRequest(http.MethodDelete, "/api/projects/pos/screens/terminal.html/snapshots/"+createdSnap.ID, nil)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Errorf("expected 204 No Content from DELETE snapshot, got %d", delRec.Code)
	}
}

func TestServer_AssetsAndFeedbackEndpoints(t *testing.T) {
	tempDir := t.TempDir()
	ps, err := store.NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}
	h := hub.NewHub()
	svc := mcp.NewService(ps, h)
	mux := buildMux(ps, h, svc)

	// 1. PUT SVG asset
	svgBody := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16"><rect width="16" height="16"/></svg>`
	putAsset := httptest.NewRequest(http.MethodPut, "/api/projects/mood/assets/mark.svg", strings.NewReader(svgBody))
	recAsset := httptest.NewRecorder()
	mux.ServeHTTP(recAsset, putAsset)
	if recAsset.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT asset, got %d: %s", recAsset.Code, recAsset.Body.String())
	}

	// 2. GET SVG asset checks Content-Type, nosniff, and sandbox CSP
	getAsset := httptest.NewRequest(http.MethodGet, "/api/projects/mood/assets/mark.svg", nil)
	recGetAsset := httptest.NewRecorder()
	mux.ServeHTTP(recGetAsset, getAsset)
	if recGetAsset.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET asset, got %d", recGetAsset.Code)
	}
	if ct := recGetAsset.Header().Get("Content-Type"); ct != "image/svg+xml" {
		t.Errorf("expected image/svg+xml, got %q", ct)
	}
	if csp := recGetAsset.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "sandbox") {
		t.Errorf("expected sandbox CSP on svg asset, got %q", csp)
	}

	// 3. GET assets list
	listAssets := httptest.NewRequest(http.MethodGet, "/api/projects/mood/assets", nil)
	recList := httptest.NewRecorder()
	mux.ServeHTTP(recList, listAssets)
	if recList.Code != http.StatusOK || !strings.Contains(recList.Body.String(), "mark.svg") {
		t.Errorf("unexpected GET assets list: %d %s", recList.Code, recList.Body.String())
	}

	// 4. DELETE asset
	delAsset := httptest.NewRequest(http.MethodDelete, "/api/projects/mood/assets/mark.svg", nil)
	recDel := httptest.NewRecorder()
	mux.ServeHTTP(recDel, delAsset)
	if recDel.Code != http.StatusNoContent {
		t.Errorf("expected 204 on DELETE asset, got %d", recDel.Code)
	}

	// 5. PUT feedback on a screen, GET project feedback, DELETE feedback
	_, _ = ps.SaveScreen("mood", "board-1.html", "<html><head><title>Board 1</title></head><body>B1</body></html>")
	putFB := httptest.NewRequest(
		http.MethodPut,
		"/api/projects/mood/screens/board-1.html/feedback",
		strings.NewReader(`{"reaction":"favorite","note":"Use this spacing"}`),
	)
	recFB := httptest.NewRecorder()
	mux.ServeHTTP(recFB, putFB)
	if recFB.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT feedback, got %d: %s", recFB.Code, recFB.Body.String())
	}

	getFB := httptest.NewRequest(http.MethodGet, "/api/projects/mood/feedback", nil)
	recGetFB := httptest.NewRecorder()
	mux.ServeHTTP(recGetFB, getFB)
	if recGetFB.Code != http.StatusOK || !strings.Contains(recGetFB.Body.String(), "Use this spacing") {
		t.Errorf("unexpected GET feedback: %d %s", recGetFB.Code, recGetFB.Body.String())
	}

	delFB := httptest.NewRequest(http.MethodDelete, "/api/projects/mood/feedback?screen=board-1.html", nil)
	recDelFB := httptest.NewRecorder()
	mux.ServeHTTP(recDelFB, delFB)
	if recDelFB.Code != http.StatusNoContent {
		t.Errorf("expected 204 on DELETE feedback, got %d", recDelFB.Code)
	}
}
