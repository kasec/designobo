package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestProjectScreens_Validation validates the integrity, structure, and HTML health
// of all prototype screens across all registered projects in the repository.
func TestProjectScreens_Validation(t *testing.T) {
	// Find repo root from current directory
	projectsDir := filepath.Join("..", "..", "projects")
	if _, err := os.Stat(projectsDir); err != nil {
		t.Skipf("projects dir not found at %s: skipping screen validation", projectsDir)
		return
	}

	entries, err := os.ReadDir(projectsDir)
	if err != nil {
		t.Fatalf("failed to read projects dir: %v", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		projID := entry.Name()
		projDir := filepath.Join(projectsDir, projID)

		// 1. Verify meta.json exists and is valid
		metaPath := filepath.Join(projDir, "meta.json")
		metaBytes, err := os.ReadFile(metaPath)
		if err != nil {
			t.Errorf("project %q is missing meta.json", projID)
			continue
		}

		var meta Project
		if err := json.Unmarshal(metaBytes, &meta); err != nil {
			t.Errorf("project %q has invalid meta.json: %v", projID, err)
			continue
		}

		if meta.Org == "" {
			t.Errorf("project %q has empty Org in meta.json", projID)
		}

		// 2. Validate screens if directory exists
		screensDir := filepath.Join(projDir, "screens")
		screenEntries, err := os.ReadDir(screensDir)
		if err != nil {
			// Some projects may have no screens dir yet
			continue
		}

		for _, se := range screenEntries {
			if se.IsDir() || !strings.HasSuffix(strings.ToLower(se.Name()), ".html") {
				continue
			}

			screenPath := filepath.Join(screensDir, se.Name())
			contentBytes, err := os.ReadFile(screenPath)
			if err != nil {
				t.Errorf("failed to read screen %s: %v", screenPath, err)
				continue
			}

			content := string(contentBytes)

			if len(strings.TrimSpace(content)) == 0 {
				t.Errorf("screen %s is empty", screenPath)
				continue
			}

			// Validate HTML structure
			if !strings.Contains(strings.ToLower(content), "<!doctype html") && !strings.Contains(strings.ToLower(content), "<html") {
				t.Errorf("screen %s is missing DOCTYPE/html tag", screenPath)
			}

			if !strings.Contains(content, "<title>") {
				t.Errorf("screen %s is missing <title> tag", screenPath)
			}

			lc := strings.ToLower(content)
			if !strings.Contains(lc, "<style") && !strings.Contains(lc, "stylesheet") && !strings.Contains(lc, "tailwindcss") {
				t.Errorf("screen %s is missing styles (expected inline <style> or stylesheet inclusion)", screenPath)
			}

			if !strings.Contains(strings.ToLower(content), "</html>") {
				t.Errorf("screen %s is missing closing </html> tag", screenPath)
			}
		}
	}
}
