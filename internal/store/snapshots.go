package store

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const maxAutoSnapshotsPerScreen = 50

// Snapshot represents an immutable historical revision of a screen.
type Snapshot struct {
	ID          string      `json:"id"`
	ProjectID   string      `json:"projectId"`
	ScreenName  string      `json:"screenName"`
	Label       string      `json:"label,omitempty"`
	Auto        bool        `json:"auto"`
	ContentHash string      `json:"contentHash"`
	SizeBytes   int         `json:"sizeBytes"`
	Source      *SourceInfo `json:"source,omitempty"`
	CreatedAt   time.Time   `json:"createdAt"`
	HTML        string      `json:"html,omitempty"`
}

func (s *ProjectStore) screenHistoryDir(projectID, screenName string) string {
	return filepath.Join(s.baseDir, sanitizeID(projectID), "history", sanitizeScreenName(screenName))
}

func sanitizeSnapshotID(id string) string {
	id = strings.TrimSpace(id)
	id = filepath.Base(id)
	id = strings.ReplaceAll(id, "..", "")
	var b strings.Builder
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func hashHTML(html string) string {
	sum := sha256.Sum256([]byte(html))
	return hex.EncodeToString(sum[:8]) // 16 hex chars, compact and collision-resistant for screen history
}

func newSnapshotID(now time.Time) string {
	var rnd [3]byte
	_, _ = rand.Read(rnd[:])
	return fmt.Sprintf("%s-%s", now.UTC().Format("20060102T150405Z"), hex.EncodeToString(rnd[:]))
}

func (s *ProjectStore) loadSnapshotIndexLocked(projectID, screenName string) ([]*Snapshot, error) {
	indexPath := filepath.Join(s.screenHistoryDir(projectID, screenName), "index.json")
	data, err := os.ReadFile(indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []*Snapshot{}, nil
		}
		return nil, err
	}
	var list []*Snapshot
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("failed to parse snapshot index: %w", err)
	}
	return list, nil
}

func (s *ProjectStore) saveSnapshotIndexLocked(projectID, screenName string, list []*Snapshot) error {
	histDir := s.screenHistoryDir(projectID, screenName)
	if err := os.MkdirAll(histDir, 0755); err != nil {
		return err
	}
	// Strip HTML before persisting metadata index
	metaOnly := make([]*Snapshot, len(list))
	for i, snap := range list {
		cp := *snap
		cp.HTML = ""
		metaOnly[i] = &cp
	}
	data, err := json.MarshalIndent(metaOnly, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(histDir, "index.json"), data, 0644)
}

func (s *ProjectStore) appendSnapshotLocked(
	projectID, screenName, html string,
	source *SourceInfo,
	label string,
	auto bool,
	now time.Time,
) (*Snapshot, error) {
	cleanedProj := sanitizeID(projectID)
	cleanedScreen := sanitizeScreenName(screenName)
	histDir := s.screenHistoryDir(cleanedProj, cleanedScreen)
	if err := os.MkdirAll(histDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create history dir: %w", err)
	}

	list, err := s.loadSnapshotIndexLocked(cleanedProj, cleanedScreen)
	if err != nil {
		list = []*Snapshot{}
	}

	contentHash := hashHTML(html)
	// For auto-snapshots, skip creating a duplicate if the latest snapshot already has identical HTML
	if auto && len(list) > 0 {
		latest := list[len(list)-1]
		if latest.ContentHash == contentHash {
			return latest, nil
		}
	}

	snap := &Snapshot{
		ID:          newSnapshotID(now),
		ProjectID:   cleanedProj,
		ScreenName:  cleanedScreen,
		Label:       strings.TrimSpace(label),
		Auto:        auto,
		ContentHash: contentHash,
		SizeBytes:   len(html),
		Source:      source.Clone(),
		CreatedAt:   now.UTC(),
	}

	snapPath := filepath.Join(histDir, snap.ID+".html")
	if err := writeFileAtomic(snapPath, []byte(html), 0644); err != nil {
		return nil, fmt.Errorf("failed to write snapshot html: %w", err)
	}

	list = append(list, snap)

	// Prune oldest auto snapshots beyond cap (never prune manual/labeled snapshots)
	autoCount := 0
	for _, item := range list {
		if item.Auto {
			autoCount++
		}
	}
	if autoCount > maxAutoSnapshotsPerScreen {
		toDrop := autoCount - maxAutoSnapshotsPerScreen
		pruned := make([]*Snapshot, 0, len(list)-toDrop)
		for _, item := range list {
			if toDrop > 0 && item.Auto {
				_ = os.Remove(filepath.Join(histDir, item.ID+".html"))
				toDrop--
				continue
			}
			pruned = append(pruned, item)
		}
		list = pruned
	}

	if err := s.saveSnapshotIndexLocked(cleanedProj, cleanedScreen, list); err != nil {
		return nil, fmt.Errorf("failed to save snapshot index: %w", err)
	}
	return snap, nil
}

// CreateSnapshot saves a named manual checkpoint of the current screen HTML.
func (s *ProjectStore) CreateSnapshot(projectID, screenName, label string) (*Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedProj := sanitizeID(projectID)
	s.loadProjectDirLocked(cleanedProj)

	screenMap, ok := s.screens[cleanedProj]
	if !ok {
		return nil, fmt.Errorf("project %q not found", projectID)
	}

	cleanedScreen := sanitizeScreenName(screenName)
	scr, ok := screenMap[cleanedScreen]
	if !ok {
		return nil, fmt.Errorf("screen %q not found in project %q", screenName, projectID)
	}

	if strings.TrimSpace(label) == "" {
		label = "Snapshot " + time.Now().UTC().Format("2006-01-02 15:04")
	}
	snap, err := s.appendSnapshotLocked(cleanedProj, cleanedScreen, scr.HTML, scr.Source, label, false, time.Now())
	if err != nil {
		return nil, err
	}
	if list, listErr := s.loadSnapshotIndexLocked(cleanedProj, cleanedScreen); listErr == nil {
		scr.SnapshotCount = len(list)
	}
	return snap, nil
}

// ListSnapshots returns all snapshots for a screen, newest first (without HTML bodies).
func (s *ProjectStore) ListSnapshots(projectID, screenName string) ([]*Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedProj := sanitizeID(projectID)
	s.loadProjectDirLocked(cleanedProj)
	if _, ok := s.projects[cleanedProj]; !ok {
		return nil, fmt.Errorf("project %q not found", projectID)
	}

	cleanedScreen := sanitizeScreenName(screenName)
	list, err := s.loadSnapshotIndexLocked(cleanedProj, cleanedScreen)
	if err != nil {
		return nil, err
	}

	// Return newest first
	out := make([]*Snapshot, len(list))
	for i, snap := range list {
		cp := *snap
		cp.HTML = ""
		out[i] = &cp
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

// GetSnapshot loads a specific snapshot including its HTML content.
func (s *ProjectStore) GetSnapshot(projectID, screenName, snapID string) (*Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedProj := sanitizeID(projectID)
	s.loadProjectDirLocked(cleanedProj)
	if _, ok := s.projects[cleanedProj]; !ok {
		return nil, fmt.Errorf("project %q not found", projectID)
	}

	cleanedScreen := sanitizeScreenName(screenName)
	cleanedSnap := sanitizeSnapshotID(snapID)
	if cleanedSnap == "" {
		return nil, fmt.Errorf("invalid snapshot id %q", snapID)
	}

	list, err := s.loadSnapshotIndexLocked(cleanedProj, cleanedScreen)
	if err != nil {
		return nil, err
	}

	var found *Snapshot
	for _, item := range list {
		if item.ID == cleanedSnap {
			cp := *item
			found = &cp
			break
		}
	}
	if found == nil {
		return nil, fmt.Errorf("snapshot %q not found for screen %q", snapID, screenName)
	}

	htmlPath := filepath.Join(s.screenHistoryDir(cleanedProj, cleanedScreen), cleanedSnap+".html")
	htmlBytes, err := os.ReadFile(htmlPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read snapshot html: %w", err)
	}
	found.HTML = string(htmlBytes)
	return found, nil
}

// RestoreSnapshot replaces the live screen with the given snapshot's HTML and provenance.
// The previous live screen is preserved in history before restoring.
func (s *ProjectStore) RestoreSnapshot(projectID, screenName, snapID string) (*Screen, *Snapshot, error) {
	snap, err := s.GetSnapshot(projectID, screenName, snapID)
	if err != nil {
		return nil, nil, err
	}

	restoreLabel := "Restored from " + snap.ID
	if snap.Label != "" {
		restoreLabel = "Restored: " + snap.Label
	} else if snap.Source != nil && snap.Source.ShortCommit() != "" {
		restoreLabel = "Restored @" + snap.Source.ShortCommit()
	}

	screen, err := s.saveScreenInternal(projectID, screenName, snap.HTML, snap.Source, restoreLabel)
	if err != nil {
		return nil, nil, err
	}
	return screen, snap, nil
}

// DeleteSnapshot removes one snapshot from a screen's history.
func (s *ProjectStore) DeleteSnapshot(projectID, screenName, snapID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedProj := sanitizeID(projectID)
	cleanedScreen := sanitizeScreenName(screenName)
	cleanedSnap := sanitizeSnapshotID(snapID)
	if cleanedSnap == "" {
		return fmt.Errorf("invalid snapshot id %q", snapID)
	}

	list, err := s.loadSnapshotIndexLocked(cleanedProj, cleanedScreen)
	if err != nil {
		return err
	}

	idx := -1
	for i, item := range list {
		if item.ID == cleanedSnap {
			idx = i
			break
		}
	}
	if idx == -1 {
		return fmt.Errorf("snapshot %q not found", snapID)
	}

	histDir := s.screenHistoryDir(cleanedProj, cleanedScreen)
	_ = os.Remove(filepath.Join(histDir, cleanedSnap+".html"))
	list = append(list[:idx], list[idx+1:]...)
	if err := s.saveSnapshotIndexLocked(cleanedProj, cleanedScreen, list); err != nil {
		return err
	}
	if screenMap, ok := s.screens[cleanedProj]; ok {
		if scr, ok := screenMap[cleanedScreen]; ok {
			scr.SnapshotCount = len(list)
		}
	}
	return nil
}
