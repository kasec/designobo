package store

import (
	"bytes"
	"strings"
	"testing"
)

func TestAssets_CRUDAndValidation(t *testing.T) {
	dir := t.TempDir()
	ps, err := NewProjectStore(dir)
	if err != nil {
		t.Fatalf("NewProjectStore failed: %v", err)
	}

	// Valid PNG save auto-creates project
	pngBytes := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3}
	asset, err := ps.SaveAsset("moodboard-demo", "ref-01.png", pngBytes)
	if err != nil {
		t.Fatalf("SaveAsset failed: %v", err)
	}
	if asset.ContentType != "image/png" || asset.SizeBytes != int64(len(pngBytes)) {
		t.Fatalf("unexpected asset metadata: %+v", asset)
	}
	if asset.URL != "/api/projects/moodboard-demo/assets/ref-01.png" {
		t.Fatalf("unexpected asset URL: %q", asset.URL)
	}

	// Valid markdown doc asset
	briefBytes := []byte("# Creative Brief\n\nMinimalist Swiss grid.")
	if _, err := ps.SaveAsset("moodboard-demo", "creative-brief.md", briefBytes); err != nil {
		t.Fatalf("SaveAsset .md failed: %v", err)
	}

	// ListAssets returns sorted entries
	list, err := ps.ListAssets("moodboard-demo")
	if err != nil {
		t.Fatalf("ListAssets failed: %v", err)
	}
	if len(list) != 2 || list[0].Name != "creative-brief.md" || list[1].Name != "ref-01.png" {
		t.Fatalf("unexpected asset list: %+v", list)
	}

	// GetAsset returns exact bytes
	gotMeta, gotBytes, err := ps.GetAsset("moodboard-demo", "ref-01.png")
	if err != nil {
		t.Fatalf("GetAsset failed: %v", err)
	}
	if gotMeta.Name != "ref-01.png" || !bytes.Equal(gotBytes, pngBytes) {
		t.Fatalf("unexpected asset payload")
	}

	// Reject traversal, hidden files, and disallowed extensions
	badNames := []string{
		"",
		"../secret.png",
		"nested/ref.png",
		".hidden.png",
		"script.sh",
		"payload.html",
		"binary.exe",
	}
	for _, bad := range badNames {
		if _, err := ps.SaveAsset("moodboard-demo", bad, []byte("x")); err == nil {
			t.Errorf("expected error for invalid asset name %q, got nil", bad)
		}
	}

	// Reject empty payload
	if _, err := ps.SaveAsset("moodboard-demo", "empty.png", nil); err == nil {
		t.Errorf("expected error for empty asset payload")
	}

	// DeleteAsset removes file
	if err := ps.DeleteAsset("moodboard-demo", "ref-01.png"); err != nil {
		t.Fatalf("DeleteAsset failed: %v", err)
	}
	if _, _, err := ps.GetAsset("moodboard-demo", "ref-01.png"); err == nil {
		t.Errorf("expected GetAsset error after deletion")
	}
}

func TestFeedback_LifecycleAndPersistence(t *testing.T) {
	dir := t.TempDir()
	ps, err := NewProjectStore(dir)
	if err != nil {
		t.Fatalf("NewProjectStore failed: %v", err)
	}

	if _, err := ps.CreateProject("logo-lab", "Logo Lab", "personal"); err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}
	if _, err := ps.SaveScreen("logo-lab", "option-a.html", "<html><head><title>Option A</title></head><body>A</body></html>"); err != nil {
		t.Fatalf("SaveScreen failed: %v", err)
	}
	if _, err := ps.SaveScreen("logo-lab", "option-b.html", "<html><head><title>Option B</title></head><body>B</body></html>"); err != nil {
		t.Fatalf("SaveScreen failed: %v", err)
	}

	// Invalid reaction rejected
	if _, err := ps.SetFeedback("logo-lab", "option-a.html", "meh", "nope"); err == nil {
		t.Fatalf("expected error for invalid reaction")
	}

	// Set favorite + note
	fbA, err := ps.SetFeedback("logo-lab", "option-a.html", "favorite", "Love the geometric mark")
	if err != nil {
		t.Fatalf("SetFeedback failed: %v", err)
	}
	if fbA.Reaction != "favorite" || fbA.Note != "Love the geometric mark" {
		t.Fatalf("unexpected feedback: %+v", fbA)
	}

	// Set reject without note
	if _, err := ps.SetFeedback("logo-lab", "option-b.html", "reject", ""); err != nil {
		t.Fatalf("SetFeedback reject failed: %v", err)
	}

	// Feedback survives re-saving screen HTML
	if _, err := ps.SaveScreen("logo-lab", "option-a.html", "<html><head><title>Option A v2</title></head><body>A2</body></html>"); err != nil {
		t.Fatalf("SaveScreen v2 failed: %v", err)
	}
	scrA, err := ps.GetScreen("logo-lab", "option-a.html")
	if err != nil || scrA.Feedback == nil || scrA.Feedback.Reaction != "favorite" {
		t.Fatalf("expected feedback preserved across SaveScreen, got: %+v", scrA)
	}

	// Feedback survives store reload from disk
	ps2, err := NewProjectStore(dir)
	if err != nil {
		t.Fatalf("reload NewProjectStore failed: %v", err)
	}
	items, err := ps2.ListFeedback("logo-lab")
	if err != nil || len(items) != 2 {
		t.Fatalf("expected 2 persisted feedback entries, got %d (%v)", len(items), err)
	}
	if items[0].Screen != "option-a.html" || items[0].Reaction != "favorite" {
		t.Fatalf("unexpected persisted feedback[0]: %+v", items[0])
	}

	// Deleting a screen cleans up its feedback
	if err := ps2.DeleteScreen("logo-lab", "option-b.html"); err != nil {
		t.Fatalf("DeleteScreen failed: %v", err)
	}
	itemsAfterDel, _ := ps2.ListFeedback("logo-lab")
	if len(itemsAfterDel) != 1 || itemsAfterDel[0].Screen != "option-a.html" {
		t.Fatalf("expected option-b feedback removed on DeleteScreen, got: %+v", itemsAfterDel)
	}

	// Clearing feedback empties project feedback
	if err := ps2.ClearFeedback("logo-lab", ""); err != nil {
		t.Fatalf("ClearFeedback failed: %v", err)
	}
	itemsAfterClear, _ := ps2.ListFeedback("logo-lab")
	if len(itemsAfterClear) != 0 {
		t.Fatalf("expected 0 feedback entries after clear, got %d", len(itemsAfterClear))
	}

	// Long notes are truncated cleanly rather than failing
	longNote := strings.Repeat("a", maxFeedbackNoteLength+100)
	fbLong, err := ps2.SetFeedback("logo-lab", "option-a.html", "like", longNote)
	if err != nil {
		t.Fatalf("SetFeedback long note failed: %v", err)
	}
	if len(fbLong.Note) != maxFeedbackNoteLength {
		t.Errorf("expected note truncated to %d, got %d", maxFeedbackNoteLength, len(fbLong.Note))
	}
}
