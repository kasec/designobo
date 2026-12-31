package store

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// SourceInfo tracks codebase provenance (git commit, branch, repo, capture mode)
// for a project or individual screen so stale screens are immediately identifiable.
type SourceInfo struct {
	Repo        string `json:"repo,omitempty"`
	RepoURL     string `json:"repoUrl,omitempty"`
	Branch      string `json:"branch,omitempty"`
	Commit      string `json:"commit,omitempty"`
	CommitDate  string `json:"commitDate,omitempty"`
	CommitTitle string `json:"commitTitle,omitempty"`
	Route       string `json:"route,omitempty"`
	CaptureMode string `json:"captureMode,omitempty"` // "live-dom", "static-extract", "prototype"
	InferredAt  string `json:"inferredAt,omitempty"`
	Dirty       bool   `json:"dirty,omitempty"`
}

// IsEmpty reports whether any provenance field is populated.
func (s *SourceInfo) IsEmpty() bool {
	if s == nil {
		return true
	}
	return strings.TrimSpace(s.Repo) == "" &&
		strings.TrimSpace(s.RepoURL) == "" &&
		strings.TrimSpace(s.Branch) == "" &&
		strings.TrimSpace(s.Commit) == "" &&
		strings.TrimSpace(s.CommitDate) == "" &&
		strings.TrimSpace(s.CommitTitle) == "" &&
		strings.TrimSpace(s.Route) == "" &&
		strings.TrimSpace(s.CaptureMode) == "" &&
		strings.TrimSpace(s.InferredAt) == "" &&
		!s.Dirty
}

// ShortCommit returns the first 7 characters of Commit, or the full string if shorter.
func (s *SourceInfo) ShortCommit() string {
	if s == nil {
		return ""
	}
	c := strings.TrimSpace(s.Commit)
	if len(c) > 7 {
		return c[:7]
	}
	return c
}

// Clone returns a shallow copy of SourceInfo (or nil if receiver is nil).
func (s *SourceInfo) Clone() *SourceInfo {
	if s == nil {
		return nil
	}
	cp := *s
	return &cp
}

func (s *SourceInfo) normalize() {
	if s == nil {
		return
	}
	s.Repo = strings.TrimSpace(s.Repo)
	s.RepoURL = strings.TrimRight(strings.TrimSpace(s.RepoURL), "/")
	s.Branch = strings.TrimSpace(s.Branch)
	s.Commit = strings.TrimSpace(s.Commit)
	s.CommitDate = strings.TrimSpace(s.CommitDate)
	s.CommitTitle = strings.TrimSpace(s.CommitTitle)
	s.Route = strings.TrimSpace(s.Route)
	s.CaptureMode = strings.ToLower(strings.TrimSpace(s.CaptureMode))
	s.InferredAt = strings.TrimSpace(s.InferredAt)
}

// MergeSourceInfo merges non-empty fields from override on top of base.
func MergeSourceInfo(base, override *SourceInfo) *SourceInfo {
	if base.IsEmpty() && override.IsEmpty() {
		return nil
	}
	out := &SourceInfo{}
	if !base.IsEmpty() {
		*out = *base
		out.normalize()
	}
	if !override.IsEmpty() {
		ov := override.Clone()
		ov.normalize()
		if ov.Repo != "" {
			out.Repo = ov.Repo
		}
		if ov.RepoURL != "" {
			out.RepoURL = ov.RepoURL
		}
		if ov.Branch != "" {
			out.Branch = ov.Branch
		}
		if ov.Commit != "" {
			out.Commit = ov.Commit
		}
		if ov.CommitDate != "" {
			out.CommitDate = ov.CommitDate
		}
		if ov.CommitTitle != "" {
			out.CommitTitle = ov.CommitTitle
		}
		if ov.Route != "" {
			out.Route = ov.Route
		}
		if ov.CaptureMode != "" {
			out.CaptureMode = ov.CaptureMode
		}
		if ov.InferredAt != "" {
			out.InferredAt = ov.InferredAt
		}
		if ov.Dirty {
			out.Dirty = true
		} else if ov.Commit != "" && (base == nil || base.Commit != ov.Commit) {
			// A fresh commit override resets dirty unless explicitly marked dirty.
			out.Dirty = false
		}
	}
	if out.IsEmpty() {
		return nil
	}
	return out
}

// Project represents a group of prototype screens.
type Project struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	Org        string                 `json:"org"`
	Source     *SourceInfo            `json:"source,omitempty"`
	ScreenMeta map[string]*SourceInfo `json:"screenMeta,omitempty"`
	CreatedAt  time.Time              `json:"createdAt"`
	UpdatedAt  time.Time              `json:"updatedAt"`
}

// Screen represents a single UI prototype screen within a project.
type Screen struct {
	ProjectID     string          `json:"projectId"`
	Name          string          `json:"name"`
	Title         string          `json:"title"`
	HTML          string          `json:"html"`
	Source        *SourceInfo     `json:"source,omitempty"`
	Feedback      *ScreenFeedback `json:"feedback,omitempty"`
	SnapshotCount int             `json:"snapshotCount,omitempty"`
	UpdatedAt     time.Time       `json:"updatedAt"`
	FilePath      string          `json:"filePath"`
}

var (
	titleRegex   = regexp.MustCompile(`(?i)<title>(.*?)</title>`)
	metaTagRegex = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
	metaAttrRe   = regexp.MustCompile(`(?i)\b(name|content)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

// ProjectStore manages projects and screens persisted to disk.
type ProjectStore struct {
	mu          sync.RWMutex
	baseDir     string
	projects    map[string]*Project
	screens     map[string]map[string]*Screen // projectID -> screenName -> Screen
}

// NewProjectStore initializes the store and loads existing projects and screens.
func NewProjectStore(baseDir string) (*ProjectStore, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create projects base dir: %w", err)
	}

	ps := &ProjectStore{
		baseDir:  baseDir,
		projects: make(map[string]*Project),
		screens:  make(map[string]map[string]*Screen),
	}

	if err := ps.loadFromDisk(); err != nil {
		return nil, err
	}

	return ps, nil
}

func (s *ProjectStore) loadProjectDirLocked(projectID string) {
	cleanedID := sanitizeID(projectID)
	if cleanedID == "" {
		return
	}
	projDir := filepath.Join(s.baseDir, cleanedID)
	if fi, err := os.Stat(projDir); err != nil || !fi.IsDir() {
		return
	}

	screensDir := filepath.Join(projDir, "screens")
	_ = os.MkdirAll(screensDir, 0755)

	// Read meta.json
	metaPath := filepath.Join(projDir, "meta.json")
	proj := &Project{
		ID:        cleanedID,
		Name:      formatProjectTitle(cleanedID),
		Org:       "samples",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if data, err := os.ReadFile(metaPath); err == nil {
		if err := json.Unmarshal(data, proj); err != nil {
			log.Printf("[store] warning: ignoring corrupt meta.json for project %q: %v", cleanedID, err)
		} else if strings.TrimSpace(proj.Org) == "" {
			proj.Org = "samples"
			if metaData, err := json.MarshalIndent(proj, "", "  "); err == nil {
				_ = writeFileAtomic(metaPath, metaData, 0644)
			}
		}
	} else if os.IsNotExist(err) {
		// Write default meta only if missing
		if metaData, err := json.MarshalIndent(proj, "", "  "); err == nil {
			_ = writeFileAtomic(metaPath, metaData, 0644)
		}
	}

	s.projects[cleanedID] = proj
	if s.screens[cleanedID] == nil {
		s.screens[cleanedID] = make(map[string]*Screen)
	}

	// Read screens
	screenEntries, err := os.ReadDir(screensDir)
	if err != nil {
		return
	}
	fbMap := s.loadFeedbackMapLocked(cleanedID)

	for _, se := range screenEntries {
		if se.IsDir() || !strings.HasSuffix(strings.ToLower(se.Name()), ".html") {
			continue
		}

		filePath := filepath.Join(screensDir, se.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		info, _ := se.Info()
		modTime := time.Now()
		if info != nil {
			modTime = info.ModTime()
		}

		name := se.Name()
		htmlStr := string(data)
		title := extractTitle(htmlStr, name)

		var metaSrc *SourceInfo
		if proj.ScreenMeta != nil {
			metaSrc = proj.ScreenMeta[name]
		}
		htmlSrc := ExtractSourceFromHTML(htmlStr)
		screenSrc := MergeSourceInfo(htmlSrc, metaSrc)
		snaps, _ := s.loadSnapshotIndexLocked(cleanedID, name)

		var fb *ScreenFeedback
		if entry, ok := fbMap[name]; ok && (entry.Reaction != "" || entry.Note != "") {
			cp := *entry
			fb = &cp
		}

		s.screens[cleanedID][name] = &Screen{
			ProjectID:     cleanedID,
			Name:          name,
			Title:         title,
			HTML:          htmlStr,
			Source:        screenSrc,
			Feedback:      fb,
			SnapshotCount: len(snaps),
			UpdatedAt:     modTime,
			FilePath:      filePath,
		}
	}
}

func (s *ProjectStore) loadFromDisk() error {
	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		s.loadProjectDirLocked(entry.Name())
	}

	return nil
}

// ListProjects returns all available projects, optionally filtered by org.
func (s *ProjectStore) ListProjects(org ...string) []*Project {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.loadFromDisk()

	orgFilter := ""
	if len(org) > 0 && strings.TrimSpace(org[0]) != "" && strings.ToLower(strings.TrimSpace(org[0])) != "all" {
		orgFilter = strings.ToLower(strings.TrimSpace(org[0]))
	}

	var list []*Project
	for _, p := range s.projects {
		if orgFilter != "" && strings.ToLower(p.Org) != orgFilter {
			continue
		}
		list = append(list, p)
	}
	return list
}

// ListOrgs returns a sorted list of unique organization names.
func (s *ProjectStore) ListOrgs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.loadFromDisk()

	seen := make(map[string]bool)
	var orgs []string

	for _, p := range s.projects {
		org := strings.TrimSpace(p.Org)
		if org == "" {
			org = "samples"
		}
		if !seen[org] {
			seen[org] = true
			orgs = append(orgs, org)
		}
	}

	if len(orgs) == 0 {
		orgs = append(orgs, "samples")
	}

	sort.Strings(orgs)
	return orgs
}

// GetProject returns a single project by ID.
func (s *ProjectStore) GetProject(id string) (*Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(id)
	s.loadProjectDirLocked(cleanedID)

	p, ok := s.projects[cleanedID]
	if !ok {
		return nil, fmt.Errorf("project %q not found", id)
	}
	return p, nil
}

// CreateProject creates a new project directory and metadata.
func (s *ProjectStore) CreateProject(id, name, org string) (*Project, error) {
	return s.CreateProjectWithSource(id, name, org, nil)
}

// CreateProjectWithSource creates a new project directory with optional source provenance.
func (s *ProjectStore) CreateProjectWithSource(id, name, org string, source *SourceInfo) (*Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(id)
	if cleanedID == "" {
		cleanedID = "project-" + fmt.Sprintf("%d", time.Now().Unix()%10000)
	}

	name = strings.TrimSpace(name)
	if name == "" {
		name = formatProjectTitle(cleanedID)
	}

	org = strings.TrimSpace(org)
	if org == "" {
		org = "samples"
	}

	if existing, exists := s.projects[cleanedID]; exists {
		changed := false
		if org != "" && existing.Org != org {
			existing.Org = org
			changed = true
		}
		if !source.IsEmpty() {
			existing.Source = MergeSourceInfo(existing.Source, projectLevelSource(source))
			changed = true
		}
		if changed {
			existing.UpdatedAt = time.Now()
			projDir := filepath.Join(s.baseDir, cleanedID)
			metaPath := filepath.Join(projDir, "meta.json")
			if data, err := json.MarshalIndent(existing, "", "  "); err == nil {
				_ = writeFileAtomic(metaPath, data, 0644)
			}
		}
		return existing, nil
	}

	projDir := filepath.Join(s.baseDir, cleanedID)
	screensDir := filepath.Join(projDir, "screens")
	if err := os.MkdirAll(screensDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create project directory: %w", err)
	}

	now := time.Now()
	proj := &Project{
		ID:        cleanedID,
		Name:      name,
		Org:       org,
		Source:    projectLevelSource(source),
		CreatedAt: now,
		UpdatedAt: now,
	}

	metaPath := filepath.Join(projDir, "meta.json")
	if data, err := json.MarshalIndent(proj, "", "  "); err == nil {
		_ = writeFileAtomic(metaPath, data, 0644)
	}

	s.projects[cleanedID] = proj
	s.screens[cleanedID] = make(map[string]*Screen)
	return proj, nil
}

// UpdateProject updates an existing project's name and/or org.
func (s *ProjectStore) UpdateProject(id, name, org string) (*Project, error) {
	return s.UpdateProjectWithSource(id, name, org, nil)
}

// UpdateProjectWithSource updates an existing project's name, org, and/or source provenance.
func (s *ProjectStore) UpdateProjectWithSource(id, name, org string, source *SourceInfo) (*Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(id)
	s.loadProjectDirLocked(cleanedID)

	proj, exists := s.projects[cleanedID]
	if !exists {
		return nil, fmt.Errorf("project %q not found", id)
	}

	name = strings.TrimSpace(name)
	if name != "" {
		proj.Name = name
	}

	org = strings.TrimSpace(org)
	if org != "" {
		proj.Org = org
	}

	if !source.IsEmpty() {
		proj.Source = MergeSourceInfo(proj.Source, projectLevelSource(source))
	}

	proj.UpdatedAt = time.Now()

	projDir := filepath.Join(s.baseDir, cleanedID)
	metaPath := filepath.Join(projDir, "meta.json")
	if data, err := json.MarshalIndent(proj, "", "  "); err == nil {
		_ = writeFileAtomic(metaPath, data, 0644)
	}

	return proj, nil
}

// DeleteProject deletes a project and all its screens.
func (s *ProjectStore) DeleteProject(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(id)
	if _, ok := s.projects[cleanedID]; !ok {
		return fmt.Errorf("project %q not found", id)
	}

	projDir := filepath.Join(s.baseDir, cleanedID)
	_ = os.RemoveAll(projDir)

	delete(s.projects, cleanedID)
	delete(s.screens, cleanedID)
	return nil
}

// ListScreens returns all screens for a given project.
func (s *ProjectStore) ListScreens(projectID string) ([]*Screen, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(projectID)
	s.loadProjectDirLocked(cleanedID)

	screenMap, ok := s.screens[cleanedID]
	if !ok {
		return nil, fmt.Errorf("project %q not found", projectID)
	}

	var list []*Screen
	for _, sc := range screenMap {
		list = append(list, sc)
	}
	return list, nil
}

// GetScreen retrieves a screen by name within a project.
func (s *ProjectStore) GetScreen(projectID, name string) (*Screen, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(projectID)
	s.loadProjectDirLocked(cleanedID)

	screenMap, ok := s.screens[cleanedID]
	if !ok {
		return nil, fmt.Errorf("project %q not found", projectID)
	}

	cleanedName := sanitizeScreenName(name)
	screen, ok := screenMap[cleanedName]
	if !ok {
		return nil, fmt.Errorf("screen %q not found in project %q", name, projectID)
	}
	return screen, nil
}

// SaveScreen creates or updates an HTML screen in a project.
func (s *ProjectStore) SaveScreen(projectID, name, html string) (*Screen, error) {
	return s.SaveScreenWithSource(projectID, name, html, nil)
}

// SaveScreenWithSource creates or updates an HTML screen with optional codebase provenance.
// Any <meta name="designobo:..."> tags embedded in the HTML are extracted automatically
// and merged with the explicit source argument (explicit fields take precedence).
func (s *ProjectStore) SaveScreenWithSource(projectID, name, html string, source *SourceInfo) (*Screen, error) {
	return s.saveScreenInternal(projectID, name, html, source, "")
}

func (s *ProjectStore) saveScreenInternal(projectID, name, html string, source *SourceInfo, autoLabel string) (*Screen, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(projectID)
	if cleanedID == "" {
		cleanedID = "default"
	}

	// Ensure project exists
	if _, ok := s.projects[cleanedID]; !ok {
		projDir := filepath.Join(s.baseDir, cleanedID)
		screensDir := filepath.Join(projDir, "screens")
		_ = os.MkdirAll(screensDir, 0755)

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

	cleanedName := sanitizeScreenName(name)
	if cleanedName == "" {
		cleanedName = "screen.html"
	}

	screensDir := filepath.Join(s.baseDir, cleanedID, "screens")
	_ = os.MkdirAll(screensDir, 0755)

	filePath := filepath.Join(screensDir, cleanedName)
	now := time.Now()

	// Preserve existing legacy on-disk screen as a baseline snapshot before first overwrite
	if prevBytes, readErr := os.ReadFile(filePath); readErr == nil && len(prevBytes) > 0 {
		existingSnaps, _ := s.loadSnapshotIndexLocked(cleanedID, cleanedName)
		if len(existingSnaps) == 0 {
			var prevSrc *SourceInfo
			if existingScr, ok := s.screens[cleanedID][cleanedName]; ok {
				prevSrc = existingScr.Source
			} else {
				prevSrc = ExtractSourceFromHTML(string(prevBytes))
			}
			_, _ = s.appendSnapshotLocked(cleanedID, cleanedName, string(prevBytes), prevSrc, "Previous version", true, now.Add(-time.Second))
		}
	}

	if err := writeFileAtomic(filePath, []byte(html), 0644); err != nil {
		return nil, fmt.Errorf("failed to write screen file: %w", err)
	}

	title := extractTitle(html, cleanedName)

	// Merge HTML-embedded provenance with explicit caller provenance.
	htmlSrc := ExtractSourceFromHTML(html)
	mergedSrc := MergeSourceInfo(htmlSrc, source)
	if !mergedSrc.IsEmpty() && mergedSrc.InferredAt == "" {
		mergedSrc.InferredAt = now.UTC().Format(time.RFC3339)
	}

	proj := s.projects[cleanedID]
	if !mergedSrc.IsEmpty() {
		if proj.ScreenMeta == nil {
			proj.ScreenMeta = make(map[string]*SourceInfo)
		}
		proj.ScreenMeta[cleanedName] = mergedSrc.Clone()
		proj.Source = MergeSourceInfo(proj.Source, projectLevelSource(mergedSrc))
	}

	// Auto-record snapshot of the new version (deduplicated by content hash)
	_, _ = s.appendSnapshotLocked(cleanedID, cleanedName, html, mergedSrc, autoLabel, true, now)
	snaps, _ := s.loadSnapshotIndexLocked(cleanedID, cleanedName)

	var existingFB *ScreenFeedback
	if prevScr, ok := s.screens[cleanedID][cleanedName]; ok && prevScr.Feedback != nil {
		cp := *prevScr.Feedback
		existingFB = &cp
	} else {
		fbMap := s.loadFeedbackMapLocked(cleanedID)
		if entry, ok := fbMap[cleanedName]; ok && (entry.Reaction != "" || entry.Note != "") {
			cp := *entry
			existingFB = &cp
		}
	}

	screen := &Screen{
		ProjectID:     cleanedID,
		Name:          cleanedName,
		Title:         title,
		HTML:          html,
		Source:        mergedSrc,
		Feedback:      existingFB,
		SnapshotCount: len(snaps),
		UpdatedAt:     now,
		FilePath:      filePath,
	}

	s.screens[cleanedID][cleanedName] = screen
	proj.UpdatedAt = now
	metaPath := filepath.Join(s.baseDir, cleanedID, "meta.json")
	if data, err := json.MarshalIndent(proj, "", "  "); err == nil {
		_ = writeFileAtomic(metaPath, data, 0644)
	}
	return screen, nil
}

// DeleteScreen removes a screen from a project.
func (s *ProjectStore) DeleteScreen(projectID, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cleanedID := sanitizeID(projectID)
	screenMap, ok := s.screens[cleanedID]
	if !ok {
		return fmt.Errorf("project %q not found", projectID)
	}

	cleanedName := sanitizeScreenName(name)
	if _, ok := screenMap[cleanedName]; !ok {
		return fmt.Errorf("screen %q not found in project %q", name, projectID)
	}

	filePath := filepath.Join(s.baseDir, cleanedID, "screens", cleanedName)
	_ = os.Remove(filePath)
	delete(screenMap, cleanedName)

	fbMap := s.loadFeedbackMapLocked(cleanedID)
	if _, hasFB := fbMap[cleanedName]; hasFB {
		delete(fbMap, cleanedName)
		_ = s.saveFeedbackMapLocked(cleanedID, fbMap)
	}

	if proj, exists := s.projects[cleanedID]; exists && proj.ScreenMeta != nil {
		if _, hasMeta := proj.ScreenMeta[cleanedName]; hasMeta {
			delete(proj.ScreenMeta, cleanedName)
			proj.UpdatedAt = time.Now()
			metaPath := filepath.Join(s.baseDir, cleanedID, "meta.json")
			if data, err := json.MarshalIndent(proj, "", "  "); err == nil {
				_ = writeFileAtomic(metaPath, data, 0644)
			}
		}
	}
	return nil
}

func sanitizeID(id string) string {
	id = strings.TrimSpace(strings.ToLower(id))
	id = strings.ReplaceAll(id, " ", "-")
	id = regexp.MustCompile(`[^a-z0-9\-_]`).ReplaceAllString(id, "")
	return id
}

func sanitizeScreenName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, "..", "")
	if !strings.HasSuffix(strings.ToLower(name), ".html") {
		name += ".html"
	}
	return name
}

func formatProjectTitle(id string) string {
	parts := strings.Split(id, "-")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, " ")
}

func extractTitle(html, defaultTitle string) string {
	matches := titleRegex.FindStringSubmatch(html)
	if len(matches) > 1 {
		title := strings.TrimSpace(matches[1])
		if title != "" {
			return title
		}
	}
	return strings.TrimSuffix(defaultTitle, ".html")
}

// projectLevelSource strips per-screen fields (like Route) before storing on Project.Source.
func projectLevelSource(src *SourceInfo) *SourceInfo {
	if src.IsEmpty() {
		return nil
	}
	cp := src.Clone()
	cp.Route = ""
	cp.normalize()
	if cp.IsEmpty() {
		return nil
	}
	return cp
}

// ExtractSourceFromHTML parses optional <meta name="designobo:..." content="..."> tags
// from an HTML screen so provenance persists even when files are saved directly or via cURL.
func ExtractSourceFromHTML(html string) *SourceInfo {
	if !strings.Contains(strings.ToLower(html), "designobo:") {
		return nil
	}
	tags := metaTagRegex.FindAllString(html, -1)
	if len(tags) == 0 {
		return nil
	}

	src := &SourceInfo{}
	for _, tag := range tags {
		attrs := metaAttrRe.FindAllStringSubmatch(tag, -1)
		var name, content string
		for _, a := range attrs {
			if len(a) < 4 {
				continue
			}
			key := strings.ToLower(a[1])
			val := a[2]
			if val == "" {
				val = a[3]
			}
			switch key {
			case "name":
				name = strings.ToLower(strings.TrimSpace(val))
			case "content":
				content = strings.TrimSpace(val)
			}
		}
		if !strings.HasPrefix(name, "designobo:") || content == "" {
			continue
		}
		switch name {
		case "designobo:repo":
			src.Repo = content
		case "designobo:repo-url":
			src.RepoURL = content
		case "designobo:branch":
			src.Branch = content
		case "designobo:commit":
			src.Commit = content
		case "designobo:commit-date":
			src.CommitDate = content
		case "designobo:commit-title":
			src.CommitTitle = content
		case "designobo:route":
			src.Route = content
		case "designobo:capture-mode":
			src.CaptureMode = content
		case "designobo:inferred-at":
			src.InferredAt = content
		case "designobo:dirty":
			lc := strings.ToLower(content)
			src.Dirty = lc == "true" || lc == "1" || lc == "yes"
		}
	}
	src.normalize()
	if src.IsEmpty() {
		return nil
	}
	return src
}

// writeFileAtomic writes data to a temporary file in the target directory,
// fsyncs it, and atomically renames it into place so crashes never corrupt state.
func writeFileAtomic(targetPath string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(targetPath)
	tmpFile, err := os.CreateTemp(dir, ".designobo-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, perm); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}
