package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestProjectStore_Orgs(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "designobo-store-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	ps, err := NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}

	// 1. Create project with default org
	p1, err := ps.CreateProject("proj-1", "Project One", "")
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	if p1.Org != "samples" {
		t.Errorf("expected default org to be 'samples', got %q", p1.Org)
	}

	// 2. Create project with custom org
	p2, err := ps.CreateProject("proj-2", "Project Two", "Acme Corp")
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	if p2.Org != "Acme Corp" {
		t.Errorf("expected org to be 'Acme Corp', got %q", p2.Org)
	}

	p3, err := ps.CreateProject("proj-3", "Project Three", "Acme Corp")
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	if p3.Org != "Acme Corp" {
		t.Errorf("expected org to be 'Acme Corp', got %q", p3.Org)
	}

	// 3. Test ListOrgs
	orgs := ps.ListOrgs()
	if len(orgs) != 2 {
		t.Fatalf("expected 2 unique orgs, got %d: %v", len(orgs), orgs)
	}
	if orgs[0] != "Acme Corp" || orgs[1] != "samples" {
		t.Errorf("unexpected orgs list: %v", orgs)
	}

	// 4. Test ListProjects with filter
	allProjects := ps.ListProjects()
	if len(allProjects) != 3 {
		t.Errorf("expected 3 projects total, got %d", len(allProjects))
	}

	acmeProjects := ps.ListProjects("Acme Corp")
	if len(acmeProjects) != 2 {
		t.Errorf("expected 2 Acme Corp projects, got %d", len(acmeProjects))
	}

	sampleProjects := ps.ListProjects("samples")
	if len(sampleProjects) != 1 {
		t.Errorf("expected 1 samples project, got %d", len(sampleProjects))
	}

	// 5. Test UpdateProject
	updated, err := ps.UpdateProject("proj-1", "Project 1 Renamed", "Work")
	if err != nil {
		t.Fatalf("failed to update project: %v", err)
	}
	if updated.Name != "Project 1 Renamed" || updated.Org != "Work" {
		t.Errorf("unexpected updated project: %+v", updated)
	}

	// Verify persistence in meta.json
	metaPath := filepath.Join(tempDir, "proj-1", "meta.json")
	data, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatalf("failed to read meta.json: %v", err)
	}
	var reloaded Project
	if err := json.Unmarshal(data, &reloaded); err != nil {
		t.Fatalf("failed to parse meta.json: %v", err)
	}
	if reloaded.Org != "Work" {
		t.Errorf("expected persisted org to be 'Work', got %q", reloaded.Org)
	}
}

func TestProjectStore_BackwardCompatibility(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "designobo-legacy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Simulate old project folder with meta.json without org
	legacyDir := filepath.Join(tempDir, "legacy-proj")
	_ = os.MkdirAll(filepath.Join(legacyDir, "screens"), 0755)
	legacyMeta := `{"id":"legacy-proj","name":"Legacy Project","createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}`
	_ = os.WriteFile(filepath.Join(legacyDir, "meta.json"), []byte(legacyMeta), 0644)

	ps, err := NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}

	proj, err := ps.GetProject("legacy-proj")
	if err != nil {
		t.Fatalf("failed to get legacy project: %v", err)
	}
	if proj.Org != "samples" {
		t.Errorf("expected legacy project without org to default to 'samples', got %q", proj.Org)
	}
}

func TestProjectStore_SourceProvenance(t *testing.T) {
	tempDir := t.TempDir()
	ps, err := NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}

	_, err = ps.CreateProject("pos", "Punto de Venta", "demo-apps")
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}

	// 1. Save screen with explicit SourceInfo
	src := &SourceInfo{
		Repo:        "kasec/punto-de-venta",
		RepoURL:     "https://github.com/kasec/punto-de-venta",
		Branch:      "main",
		Commit:      "710a5d8deadbeef1234567890",
		CommitDate:  "2026-12-15T19:41:00-06:00",
		CommitTitle: "feat(ui): redesign POS UI with OKLCH",
		Route:       "/",
		CaptureMode: "live-dom",
		Dirty:       false,
	}
	scr, err := ps.SaveScreenWithSource("pos", "pos-terminal.html", "<!DOCTYPE html><html><head><title>POS</title><style>body{}</style></head><body>ok</body></html>", src)
	if err != nil {
		t.Fatalf("SaveScreenWithSource failed: %v", err)
	}
	if scr.Source == nil || scr.Source.ShortCommit() != "710a5d8" || scr.Source.CaptureMode != "live-dom" {
		t.Fatalf("unexpected screen source: %+v", scr.Source)
	}
	if scr.Source.InferredAt == "" {
		t.Errorf("expected InferredAt to be populated")
	}

	// 2. Save screen with embedded HTML <meta name="designobo:*"> tags via plain SaveScreen
	htmlWithMeta := `<!DOCTYPE html><html><head>
  <meta name="designobo:repo" content="kasec/punto-de-venta">
  <meta content="fb0fdf9abcdef" name="designobo:commit">
  <meta name="designobo:branch" content="main">
  <meta name="designobo:route" content="/inventory">
  <meta name="designobo:capture-mode" content="static-extract">
  <meta name="designobo:dirty" content="true">
  <title>Inventory</title>
</head><body>ok</body></html>`
	scr2, err := ps.SaveScreen("pos", "inventory.html", htmlWithMeta)
	if err != nil {
		t.Fatalf("SaveScreen failed: %v", err)
	}
	if scr2.Source == nil || scr2.Source.ShortCommit() != "fb0fdf9" || !scr2.Source.Dirty || scr2.Source.Route != "/inventory" {
		t.Fatalf("expected HTML meta provenance to be extracted, got %+v", scr2.Source)
	}

	// 3. Reload from disk into a fresh store instance and verify persistence
	psReloaded, err := NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	reloadedProj, err := psReloaded.GetProject("pos")
	if err != nil {
		t.Fatalf("GetProject failed: %v", err)
	}
	if reloadedProj.Source == nil || reloadedProj.Source.Repo != "kasec/punto-de-venta" {
		t.Errorf("expected project source repo persisted, got %+v", reloadedProj.Source)
	}
	if reloadedProj.Source.Route != "" {
		t.Errorf("expected project-level source not to store screen route, got %q", reloadedProj.Source.Route)
	}
	reloadedScr, err := psReloaded.GetScreen("pos", "pos-terminal.html")
	if err != nil {
		t.Fatalf("GetScreen failed: %v", err)
	}
	if reloadedScr.Source == nil || reloadedScr.Source.ShortCommit() != "710a5d8" || reloadedScr.Source.Route != "/" {
		t.Errorf("expected reloaded screen provenance, got %+v", reloadedScr.Source)
	}

	// 4. Deleting screen removes its ScreenMeta entry
	if err := psReloaded.DeleteScreen("pos", "inventory.html"); err != nil {
		t.Fatalf("DeleteScreen failed: %v", err)
	}
	projAfterDel, _ := psReloaded.GetProject("pos")
	if _, exists := projAfterDel.ScreenMeta["inventory.html"]; exists {
		t.Errorf("expected ScreenMeta entry for deleted screen to be removed")
	}
}

func TestProjectStore_SnapshotsAndHistory(t *testing.T) {
	tempDir := t.TempDir()
	ps, err := NewProjectStore(tempDir)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}

	// 1. First save creates an auto baseline snapshot
	v1 := "<!DOCTYPE html><html><head><title>V1</title><style>body{color:red}</style></head><body><h1>V1</h1></body></html>"
	scr1, err := ps.SaveScreenWithSource("pos", "home.html", v1, &SourceInfo{Commit: "1111111aaa"})
	if err != nil {
		t.Fatalf("SaveScreen v1 failed: %v", err)
	}
	if scr1.SnapshotCount != 1 {
		t.Errorf("expected SnapshotCount=1 after first save, got %d", scr1.SnapshotCount)
	}

	// 2. Identical re-save should NOT create a duplicate auto snapshot
	scr1Dup, err := ps.SaveScreenWithSource("pos", "home.html", v1, &SourceInfo{Commit: "1111111aaa"})
	if err != nil {
		t.Fatalf("SaveScreen v1 dup failed: %v", err)
	}
	if scr1Dup.SnapshotCount != 1 {
		t.Errorf("expected deduplicated SnapshotCount=1, got %d", scr1Dup.SnapshotCount)
	}

	// 3. Create a named manual snapshot
	manualSnap, err := ps.CreateSnapshot("pos", "home.html", "Before redesign")
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}
	if manualSnap.Auto || manualSnap.Label != "Before redesign" {
		t.Fatalf("unexpected manual snapshot: %+v", manualSnap)
	}

	// 4. Overwrite with v2 -> auto snapshot added
	v2 := "<!DOCTYPE html><html><head><title>V2</title><style>body{color:blue}</style></head><body><h1>V2</h1></body></html>"
	scr2, err := ps.SaveScreenWithSource("pos", "home.html", v2, &SourceInfo{Commit: "2222222bbb"})
	if err != nil {
		t.Fatalf("SaveScreen v2 failed: %v", err)
	}
	if scr2.SnapshotCount != 3 {
		t.Errorf("expected SnapshotCount=3 (v1 auto, manual, v2 auto), got %d", scr2.SnapshotCount)
	}

	// 5. ListSnapshots returns newest first without HTML
	list, err := ps.ListSnapshots("pos", "home.html")
	if err != nil || len(list) != 3 {
		t.Fatalf("expected 3 snapshots, got %d (err=%v)", len(list), err)
	}
	if list[0].HTML != "" {
		t.Errorf("expected ListSnapshots to omit HTML body")
	}

	// 6. GetSnapshot returns full HTML
	fullManual, err := ps.GetSnapshot("pos", "home.html", manualSnap.ID)
	if err != nil || fullManual.HTML != v1 {
		t.Fatalf("GetSnapshot mismatch: err=%v, html=%q", err, fullManual.HTML)
	}

	// 7. Restore manual snapshot brings v1 back and updates live screen
	restoredScr, _, err := ps.RestoreSnapshot("pos", "home.html", manualSnap.ID)
	if err != nil {
		t.Fatalf("RestoreSnapshot failed: %v", err)
	}
	if restoredScr.HTML != v1 || restoredScr.Source == nil || restoredScr.Source.ShortCommit() != "1111111" {
		t.Errorf("expected restored v1 screen and provenance, got title=%q src=%+v", restoredScr.Title, restoredScr.Source)
	}

	// 8. DeleteSnapshot removes the snapshot
	if err := ps.DeleteSnapshot("pos", "home.html", manualSnap.ID); err != nil {
		t.Fatalf("DeleteSnapshot failed: %v", err)
	}
	if _, err := ps.GetSnapshot("pos", "home.html", manualSnap.ID); err == nil {
		t.Errorf("expected deleted snapshot to return error")
	}
}
