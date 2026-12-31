package store

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// MaxAssetSizeBytes caps individual stored project assets at 16 MiB.
const MaxAssetSizeBytes = 16 << 20

// Asset represents a static media or document file stored alongside a project's screens.
type Asset struct {
	ProjectID   string    `json:"projectId"`
	Name        string    `json:"name"`
	ContentType string    `json:"contentType"`
	SizeBytes   int64     `json:"sizeBytes"`
	URL         string    `json:"url"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

var allowedAssetExtensions = map[string]string{
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".webp":  "image/webp",
	".gif":   "image/gif",
	".svg":   "image/svg+xml",
	".avif":  "image/avif",
	".ico":   "image/x-icon",
	".mp4":   "video/mp4",
	".webm":  "video/webm",
	".mov":   "video/quicktime",
	".mp3":   "audio/mpeg",
	".wav":   "audio/wav",
	".ogg":   "audio/ogg",
	".md":    "text/markdown; charset=utf-8",
	".json":  "application/json; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".txt":   "text/plain; charset=utf-8",
	".woff2": "font/woff2",
}

func (s *ProjectStore) projectAssetsDir(projectID string) string {
	return filepath.Join(s.baseDir, sanitizeID(projectID), "assets")
}

// SanitizeAssetName validates and normalizes an asset filename, returning an error
// if the name is empty, contains traversal attempts, or has a disallowed extension.
func SanitizeAssetName(name string) (string, string, error) {
	raw := strings.TrimSpace(name)
	if raw == "" {
		return "", "", fmt.Errorf("asset name cannot be empty")
	}
	if strings.ContainsAny(raw, `/\`) || strings.Contains(raw, "..") {
		return "", "", fmt.Errorf("asset name %q must be a plain filename without path separators", name)
	}
	base := filepath.Base(raw)
	if base == "." || base == ".." || strings.HasPrefix(base, ".") {
		return "", "", fmt.Errorf("invalid asset name %q", name)
	}

	var b strings.Builder
	for _, r := range base {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else if r == ' ' {
			b.WriteRune('-')
		}
	}
	cleaned := b.String()
	if cleaned == "" || strings.HasPrefix(cleaned, ".") {
		return "", "", fmt.Errorf("invalid asset name %q", name)
	}

	ext := strings.ToLower(filepath.Ext(cleaned))
	contentType, ok := allowedAssetExtensions[ext]
	if !ok {
		return "", "", fmt.Errorf("unsupported asset extension %q", ext)
	}
	return cleaned, contentType, nil
}

func assetURL(projectID, name string) string {
	return fmt.Sprintf("/api/projects/%s/assets/%s", url.PathEscape(projectID), url.PathEscape(name))
}

func (s *ProjectStore) ensureProjectLocked(cleanedID string) {
	if _, ok := s.projects[cleanedID]; ok {
		return
	}
	s.loadProjectDirLocked(cleanedID)
	if _, ok := s.projects[cleanedID]; ok {
		return
	}
	projDir := filepath.Join(s.baseDir, cleanedID)
	_ = os.MkdirAll(filepath.Join(projDir, "screens"), 0755)
	proj := &Project{
		ID:        cleanedID,
		Name:      formatProjectTitle(cleanedID),
		Org:       "samples",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	s.projects[cleanedID] = proj
	s.screens[cleanedID] = make(map[string]*Screen)
	metaPath := filepath.Join(projDir, "meta.json")
	if data, err := json.MarshalIndent(proj, "", "  "); err == nil {
		_ = writeFileAtomic(metaPath, data, 0644)
	}
}

// SaveAsset writes a binary or text asset to projects/{projectID}/assets/{name}.
func (s *ProjectStore) SaveAsset(projectID, name string, data []byte) (*Asset, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("asset data cannot be empty")
	}
	if len(data) > MaxAssetSizeBytes {
		return nil, fmt.Errorf("asset exceeds maximum size of %d bytes", MaxAssetSizeBytes)
	}

	cleanedName, contentType, err := SanitizeAssetName(name)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(projectID)
	if cleanedID == "" {
		cleanedID = "default"
	}
	s.ensureProjectLocked(cleanedID)

	assetsDir := s.projectAssetsDir(cleanedID)
	if err := os.MkdirAll(assetsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create assets dir: %w", err)
	}

	targetPath := filepath.Join(assetsDir, cleanedName)
	if err := writeFileAtomic(targetPath, data, 0644); err != nil {
		return nil, fmt.Errorf("failed to write asset: %w", err)
	}

	now := time.Now()
	if proj, ok := s.projects[cleanedID]; ok {
		proj.UpdatedAt = now
		metaPath := filepath.Join(s.baseDir, cleanedID, "meta.json")
		if metaData, err := json.MarshalIndent(proj, "", "  "); err == nil {
			_ = writeFileAtomic(metaPath, metaData, 0644)
		}
	}

	return &Asset{
		ProjectID:   cleanedID,
		Name:        cleanedName,
		ContentType: contentType,
		SizeBytes:   int64(len(data)),
		URL:         assetURL(cleanedID, cleanedName),
		UpdatedAt:   now,
	}, nil
}

// GetAsset loads an asset's metadata and raw bytes from disk.
func (s *ProjectStore) GetAsset(projectID, name string) (*Asset, []byte, error) {
	cleanedName, contentType, err := SanitizeAssetName(name)
	if err != nil {
		return nil, nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(projectID)
	s.loadProjectDirLocked(cleanedID)
	if _, ok := s.projects[cleanedID]; !ok {
		return nil, nil, fmt.Errorf("project %q not found", projectID)
	}

	targetPath := filepath.Join(s.projectAssetsDir(cleanedID), cleanedName)
	info, err := os.Stat(targetPath)
	if err != nil || info.IsDir() {
		return nil, nil, fmt.Errorf("asset %q not found in project %q", name, projectID)
	}
	data, err := os.ReadFile(targetPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read asset: %w", err)
	}

	return &Asset{
		ProjectID:   cleanedID,
		Name:        cleanedName,
		ContentType: contentType,
		SizeBytes:   info.Size(),
		URL:         assetURL(cleanedID, cleanedName),
		UpdatedAt:   info.ModTime(),
	}, data, nil
}

// ListAssets returns metadata for all stored assets in a project, sorted by name.
func (s *ProjectStore) ListAssets(projectID string) ([]*Asset, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(projectID)
	s.loadProjectDirLocked(cleanedID)
	if _, ok := s.projects[cleanedID]; !ok {
		return nil, fmt.Errorf("project %q not found", projectID)
	}

	assetsDir := s.projectAssetsDir(cleanedID)
	entries, err := os.ReadDir(assetsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []*Asset{}, nil
		}
		return nil, err
	}

	list := make([]*Asset, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		cleanedName, contentType, err := SanitizeAssetName(e.Name())
		if err != nil {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		list = append(list, &Asset{
			ProjectID:   cleanedID,
			Name:        cleanedName,
			ContentType: contentType,
			SizeBytes:   info.Size(),
			URL:         assetURL(cleanedID, cleanedName),
			UpdatedAt:   info.ModTime(),
		})
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].Name < list[j].Name
	})
	return list, nil
}

// DeleteAsset removes a stored asset from a project.
func (s *ProjectStore) DeleteAsset(projectID, name string) error {
	cleanedName, _, err := SanitizeAssetName(name)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(projectID)
	s.loadProjectDirLocked(cleanedID)
	if _, ok := s.projects[cleanedID]; !ok {
		return fmt.Errorf("project %q not found", projectID)
	}

	targetPath := filepath.Join(s.projectAssetsDir(cleanedID), cleanedName)
	if _, err := os.Stat(targetPath); err != nil {
		return fmt.Errorf("asset %q not found in project %q", name, projectID)
	}
	return os.Remove(targetPath)
}
