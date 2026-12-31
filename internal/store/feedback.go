package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const maxFeedbackNoteLength = 2000

// ScreenFeedback records a user's visual reaction and optional note on a canvas card.
type ScreenFeedback struct {
	ProjectID string    `json:"projectId"`
	Screen    string    `json:"screen"`
	Reaction  string    `json:"reaction,omitempty"` // "", "favorite", "like", "reject"
	Note      string    `json:"note,omitempty"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func normalizeReaction(raw string) (string, error) {
	r := strings.ToLower(strings.TrimSpace(raw))
	switch r {
	case "", "favorite", "like", "reject":
		return r, nil
	default:
		return "", fmt.Errorf("invalid reaction %q: must be one of favorite, like, reject, or empty", raw)
	}
}

func (s *ProjectStore) feedbackFilePath(projectID string) string {
	return filepath.Join(s.baseDir, sanitizeID(projectID), "feedback.json")
}

func (s *ProjectStore) loadFeedbackMapLocked(projectID string) map[string]*ScreenFeedback {
	out := make(map[string]*ScreenFeedback)
	data, err := os.ReadFile(s.feedbackFilePath(projectID))
	if err != nil {
		return out
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return make(map[string]*ScreenFeedback)
	}
	cleanedID := sanitizeID(projectID)
	for k, v := range out {
		if v == nil {
			delete(out, k)
			continue
		}
		v.ProjectID = cleanedID
		v.Screen = k
	}
	return out
}

func (s *ProjectStore) saveFeedbackMapLocked(projectID string, fb map[string]*ScreenFeedback) error {
	path := s.feedbackFilePath(projectID)
	if len(fb) == 0 {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(fb, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data, 0644)
}

// SetFeedback creates, updates, or clears reaction + note feedback for a screen.
func (s *ProjectStore) SetFeedback(projectID, screenName, reaction, note string) (*ScreenFeedback, error) {
	normReaction, err := normalizeReaction(reaction)
	if err != nil {
		return nil, err
	}
	trimmedNote := strings.TrimSpace(note)
	if len(trimmedNote) > maxFeedbackNoteLength {
		trimmedNote = trimmedNote[:maxFeedbackNoteLength]
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(projectID)
	s.loadProjectDirLocked(cleanedID)
	screenMap, ok := s.screens[cleanedID]
	if !ok {
		return nil, fmt.Errorf("project %q not found", projectID)
	}
	cleanedScreen := sanitizeScreenName(screenName)
	scr, ok := screenMap[cleanedScreen]
	if !ok {
		return nil, fmt.Errorf("screen %q not found in project %q", screenName, projectID)
	}

	fbMap := s.loadFeedbackMapLocked(cleanedID)
	now := time.Now().UTC()

	var entry *ScreenFeedback
	if normReaction == "" && trimmedNote == "" {
		delete(fbMap, cleanedScreen)
		scr.Feedback = nil
		entry = &ScreenFeedback{
			ProjectID: cleanedID,
			Screen:    cleanedScreen,
			UpdatedAt: now,
		}
	} else {
		entry = &ScreenFeedback{
			ProjectID: cleanedID,
			Screen:    cleanedScreen,
			Reaction:  normReaction,
			Note:      trimmedNote,
			UpdatedAt: now,
		}
		fbMap[cleanedScreen] = entry
		cp := *entry
		scr.Feedback = &cp
	}

	if err := s.saveFeedbackMapLocked(cleanedID, fbMap); err != nil {
		return nil, fmt.Errorf("failed to persist feedback: %w", err)
	}
	return entry, nil
}

// ListFeedback returns all recorded screen feedback entries for a project, sorted by screen name.
func (s *ProjectStore) ListFeedback(projectID string) ([]*ScreenFeedback, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(projectID)
	s.loadProjectDirLocked(cleanedID)
	if _, ok := s.projects[cleanedID]; !ok {
		return nil, fmt.Errorf("project %q not found", projectID)
	}

	fbMap := s.loadFeedbackMapLocked(cleanedID)
	list := make([]*ScreenFeedback, 0, len(fbMap))
	for _, entry := range fbMap {
		if entry.Reaction == "" && entry.Note == "" {
			continue
		}
		cp := *entry
		list = append(list, &cp)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Screen < list[j].Screen
	})
	return list, nil
}

// ClearFeedback removes feedback for a single screen (when screenName is non-empty)
// or for the entire project (when screenName is empty).
func (s *ProjectStore) ClearFeedback(projectID, screenName string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(projectID)
	s.loadProjectDirLocked(cleanedID)
	if _, ok := s.projects[cleanedID]; !ok {
		return fmt.Errorf("project %q not found", projectID)
	}

	fbMap := s.loadFeedbackMapLocked(cleanedID)
	if strings.TrimSpace(screenName) != "" {
		cleanedScreen := sanitizeScreenName(screenName)
		delete(fbMap, cleanedScreen)
		if scr, ok := s.screens[cleanedID][cleanedScreen]; ok {
			scr.Feedback = nil
		}
	} else {
		fbMap = make(map[string]*ScreenFeedback)
		for _, scr := range s.screens[cleanedID] {
			scr.Feedback = nil
		}
	}

	return s.saveFeedbackMapLocked(cleanedID, fbMap)
}
