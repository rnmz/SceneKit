package application

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"scenekit/internal/assets"
	"scenekit/internal/project"
	"scenekit/internal/storage"
)

const (
	defaultCanvasWidth  = 1920
	defaultCanvasHeight = 1080
	maxProjectNameRunes = 120
)

// Options supplies test-controlled clocks, identifiers and media registry. Nil
// fields use production defaults.
type Options struct {
	NewID func() string
	Now   func() time.Time
	Media *assets.Registry
}

type workspace struct {
	id       string
	root     string
	revision string
	project  project.Project
}

// Service serializes workspace operations and owns in-memory sessions.
type Service struct {
	mu         sync.Mutex
	workspaces map[string]*workspace
	media      *assets.Registry
	newID      func() string
	now        func() time.Time
}

// NewService creates an empty workspace service.
func NewService(opts Options) *Service {
	svc := &Service{
		workspaces: map[string]*workspace{},
		media:      opts.Media,
		newID:      opts.NewID,
		now:        opts.Now,
	}
	if svc.media == nil {
		svc.media = assets.NewRegistry()
	}
	if svc.newID == nil {
		svc.newID = randomID
	}
	if svc.now == nil {
		svc.now = func() time.Time { return time.Now().UTC() }
	}
	return svc
}

func randomID() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic("scenekit: crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(buf[:])
}

// CreateProject creates a minimal draft in destination, writes it atomically and
// opens it as a session. destination must be an empty folder or a new folder.
func (s *Service) CreateProject(destination, name string, resolution project.Resolution) (*Session, *AppError) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name = strings.TrimSpace(name)
	if name == "" {
		return nil, invalidField("name", "Project name is required.")
	}
	if utf8.RuneCountInString(name) > maxProjectNameRunes {
		return nil, invalidField("name", fmt.Sprintf("Project name must be at most %d characters.", maxProjectNameRunes))
	}
	if resolution.Width == 0 && resolution.Height == 0 {
		resolution = project.Resolution{Width: defaultCanvasWidth, Height: defaultCanvasHeight}
	}
	if resolution.Width <= 0 || resolution.Width > project.MaxCanvasDimension {
		return nil, invalidField("resolution.width", fmt.Sprintf("Canvas width must be between 1 and %d.", project.MaxCanvasDimension))
	}
	if resolution.Height <= 0 || resolution.Height > project.MaxCanvasDimension {
		return nil, invalidField("resolution.height", fmt.Sprintf("Canvas height must be between 1 and %d.", project.MaxCanvasDimension))
	}

	root, ok := cleanAbsolutePath(destination)
	if !ok {
		return nil, &AppError{Code: CodeInvalidPath, Message: "Choose a valid destination folder.", FieldPath: "destination"}
	}
	if err := storage.PrepareNewProjectDir(root); err != nil {
		switch {
		case errors.Is(err, storage.ErrDestinationNotEmpty):
			return nil, &AppError{Code: CodeConflict, Message: "The selected folder is not empty. Choose an empty or new folder.", FieldPath: "destination"}
		case errors.Is(err, storage.ErrDestinationNotFolder):
			return nil, &AppError{Code: CodeInvalidPath, Message: "The selected destination is not a folder.", FieldPath: "destination"}
		default:
			return nil, &AppError{Code: CodeIOError, Message: "Could not prepare the destination folder.", FieldPath: "destination", Retryable: true}
		}
	}
	if err := storage.EnsureProjectLayout(root); err != nil {
		return nil, &AppError{Code: CodeIOError, Message: "Could not prepare the project folders.", FieldPath: "destination", Retryable: true}
	}

	p := buildDefaultProject(s.newID, name, resolution)
	if diag := firstError(project.Validate(p, project.ModeDraft)); diag != nil {
		return nil, &AppError{Code: CodeInvalidProject, Message: diag.Message, FieldPath: diag.FieldPath, EntityID: diag.EntityID}
	}
	data, err := project.Encode(p)
	if err != nil {
		return nil, &AppError{Code: CodeInvalidProject, Message: "Could not serialize the new project."}
	}
	if err := storage.WriteProjectFile(root, data); err != nil {
		return nil, &AppError{Code: CodeIOError, Message: "Could not write project.json in the selected folder.", Retryable: true}
	}

	revision := storage.Revision(data)
	ws := &workspace{id: s.newID(), root: root, revision: revision, project: *p}
	s.workspaces[ws.id] = ws
	s.registerWorkspaceAssets(ws)
	return &Session{WorkspaceID: ws.id, Revision: revision, Project: *p}, nil
}

// OpenProject reads, strictly parses and validates a project.json file, then
// opens it as a session. Existing sessions are left untouched on failure.
func (s *Service) OpenProject(filePath string) (*Session, *AppError) {
	s.mu.Lock()
	defer s.mu.Unlock()

	abs, ok := cleanAbsolutePath(filePath)
	if !ok {
		return nil, &AppError{Code: CodeInvalidPath, Message: "Choose a valid project.json file.", FieldPath: "filePath"}
	}
	if filepath.Base(abs) != storage.ProjectFileName {
		return nil, &AppError{Code: CodeInvalidPath, Message: "Select a project.json file.", FieldPath: "filePath"}
	}
	info, err := os.Stat(abs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, &AppError{Code: CodeInvalidPath, Message: "The selected project file does not exist.", FieldPath: "filePath"}
		}
		return nil, &AppError{Code: CodeIOError, Message: "Could not inspect the selected project file.", FieldPath: "filePath", Retryable: true}
	}
	if info.IsDir() {
		return nil, &AppError{Code: CodeInvalidPath, Message: "Select a project.json file, not a folder.", FieldPath: "filePath"}
	}

	p, data, appErr := readProjectDocument(abs)
	if appErr != nil {
		return nil, appErr
	}

	revision := storage.Revision(data)
	ws := &workspace{id: s.newID(), root: filepath.Dir(abs), revision: revision, project: *p}
	s.workspaces[ws.id] = ws
	s.registerWorkspaceAssets(ws)
	return &Session{WorkspaceID: ws.id, Revision: revision, Project: *p}, nil
}

// ReloadProject re-reads the canonical file into an existing session. On
// failure the previous in-memory snapshot and revision stay untouched.
func (s *Service) ReloadProject(workspaceID string) (*Session, *AppError) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ws, ok := s.workspaces[workspaceID]
	if !ok {
		return nil, &AppError{Code: CodeStaleSession, Message: "This project session is no longer open. Reopen the project."}
	}
	path := storage.ProjectPath(ws.root)
	p, data, appErr := readProjectDocument(path)
	if appErr != nil {
		if appErr.Code == CodeInvalidPath {
			appErr.Code = CodeConflict
			appErr.Message = "The project file is missing on disk."
			appErr.FieldPath = ""
		}
		return nil, appErr
	}
	revision := storage.Revision(data)
	ws.revision = revision
	ws.project = *p
	s.registerWorkspaceAssets(ws)
	return &Session{WorkspaceID: ws.id, Revision: revision, Project: *p}, nil
}

// ValidateProject returns deterministic diagnostics for a snapshot.
func (s *Service) ValidateProject(snapshot project.Project, mode string) ([]project.Diagnostic, *AppError) {
	if mode != project.ModeDraft && mode != project.ModePlay {
		return nil, &AppError{Code: CodeInvalidProject, Message: `Validation mode must be "draft" or "play".`, FieldPath: "mode"}
	}
	if snapshot.SchemaVersion != project.SchemaVersionV1 && snapshot.SchemaVersion != project.SchemaVersionV2 {
		return []project.Diagnostic{{
			Severity:  project.SeverityError,
			Code:      "unsupported_version",
			Message:   fmt.Sprintf("Unsupported schema version %d; this app supports versions %d and %d.", snapshot.SchemaVersion, project.SchemaVersionV1, project.SchemaVersionV2),
			FieldPath: "schemaVersion",
		}}, nil
	}
	diags := project.Validate(&snapshot, mode)
	if diags == nil {
		diags = []project.Diagnostic{}
	}
	return diags, nil
}

// SaveProject validates the snapshot, rejects stale revisions and atomically
// replaces project.json. On conflict the attempted snapshot is preserved under
// .scenekit/conflicts and the canonical disk file is left untouched.
func (s *Service) SaveProject(workspaceID, expectedRevision string, snapshot project.Project) (string, time.Time, *AppError) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ws, ok := s.workspaces[workspaceID]
	if !ok {
		return "", time.Time{}, &AppError{Code: CodeStaleSession, Message: "This project session is no longer open. Reopen the project."}
	}
	if !writableSchema(snapshot.SchemaVersion) {
		return "", time.Time{}, &AppError{Code: CodeUnsupportedVersion, Message: fmt.Sprintf("Cannot save schema version %d; this app supports versions %d and %d.", snapshot.SchemaVersion, project.SchemaVersionV1, project.SchemaVersionV2), FieldPath: "schemaVersion"}
	}
	if ws.project.SchemaVersion == project.SchemaVersionV2 && snapshot.SchemaVersion == project.SchemaVersionV1 {
		return "", time.Time{}, &AppError{Code: CodeUnsupportedVersion, Message: "Cannot downgrade a schema version 2 project to version 1.", FieldPath: "schemaVersion"}
	}
	if diag := firstError(project.Validate(&snapshot, project.ModeDraft)); diag != nil {
		return "", time.Time{}, &AppError{Code: CodeInvalidProject, Message: diag.Message, FieldPath: diag.FieldPath, EntityID: diag.EntityID}
	}
	data, err := project.Encode(&snapshot)
	if err != nil {
		return "", time.Time{}, &AppError{Code: CodeInvalidProject, Message: "Could not serialize the project."}
	}

	conflict := func(message string) (string, time.Time, *AppError) {
		if rel, copyErr := storage.WriteConflictCopy(ws.root, data); copyErr == nil {
			message = message + " Your version was preserved at " + rel + "."
		} else {
			message = message + " Your version could not be preserved automatically."
		}
		return "", time.Time{}, &AppError{Code: CodeConflict, Message: message + " Reload or export to a new location."}
	}

	current, err := storage.ReadProjectFile(storage.ProjectPath(ws.root))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return conflict("The project file is missing on disk.")
		}
		return "", time.Time{}, &AppError{Code: CodeIOError, Message: "Could not check the project file before saving.", Retryable: true}
	}
	diskRevision := storage.Revision(current)
	if expectedRevision != ws.revision || diskRevision != ws.revision {
		return conflict("The project file changed on disk since it was opened.")
	}

	if err := storage.WriteProjectFile(ws.root, data); err != nil {
		return "", time.Time{}, &AppError{Code: CodeIOError, Message: "Could not save project.json. The previous file is unchanged.", Retryable: true}
	}

	revision := storage.Revision(data)
	ws.revision = revision
	ws.project = snapshot
	s.registerWorkspaceAssets(ws)
	return revision, s.now().UTC(), nil
}

// ImportAsset validates and copies a locally selected file under the project's
// assets folder. The copy is registered in the workspace allowlist immediately;
// the project document changes only when the editor adds the asset command.
func (s *Service) ImportAsset(workspaceID, sourcePath string) (*project.Asset, *AppError) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ws, ok := s.workspaces[workspaceID]
	if !ok {
		return nil, &AppError{Code: CodeStaleSession, Message: "This project session is no longer open. Reopen the project."}
	}
	abs, ok := cleanAbsolutePath(sourcePath)
	if !ok {
		return nil, &AppError{Code: CodeInvalidPath, Message: "Choose a valid local file.", FieldPath: "filePath"}
	}
	detected, err := assets.DetectFile(abs)
	if err != nil {
		switch {
		case errors.Is(err, assets.ErrUnsupportedMedia), errors.Is(err, assets.ErrCorruptMedia), errors.Is(err, assets.ErrMediaTooLarge):
			return nil, &AppError{Code: CodeUnsupportedMedia, Message: "Could not import this file: " + err.Error(), FieldPath: "filePath"}
		case errors.Is(err, os.ErrNotExist):
			return nil, &AppError{Code: CodeInvalidPath, Message: "The selected file does not exist.", FieldPath: "filePath"}
		default:
			return nil, &AppError{Code: CodeIOError, Message: "Could not read the selected file.", FieldPath: "filePath", Retryable: true}
		}
	}
	folder := assetFolder(detected.Kind)
	if folder == "" {
		return nil, &AppError{Code: CodeUnsupportedMedia, Message: "Could not import this file: unsupported media kind."}
	}
	assetID := s.newID()
	relPath := "assets/" + folder + "/" + assetID + detected.Ext
	destination, err := storage.PrepareWithinRoot(ws.root, relPath)
	if err != nil {
		if errors.Is(err, storage.ErrOutsideRoot) || errors.Is(err, storage.ErrReparsePoint) {
			return nil, &AppError{Code: CodeInvalidPath, Message: "The project assets folder is not safe to write into."}
		}
		return nil, &AppError{Code: CodeIOError, Message: "Could not prepare the asset folder.", Retryable: true}
	}
	size, err := storage.CopyFileExclusive(abs, destination, detected.MaxBytes)
	if err != nil {
		if errors.Is(err, storage.ErrFileTooLarge) {
			_ = os.Remove(destination)
			return nil, &AppError{Code: CodeUnsupportedMedia, Message: "Could not import this file: it exceeds the size limit."}
		}
		return nil, &AppError{Code: CodeIOError, Message: "Could not copy the selected file into the project.", Retryable: true}
	}
	asset := &project.Asset{
		ID:        assetID,
		Name:      filepath.Base(abs),
		Kind:      detected.Kind,
		Path:      relPath,
		Mime:      detected.Mime,
		SizeBytes: size,
	}
	if diag := firstError(project.ValidateAssetMetadata(*asset)); diag != nil {
		_ = os.Remove(destination)
		return nil, &AppError{Code: CodeInvalidProject, Message: diag.Message, FieldPath: diag.FieldPath, EntityID: diag.EntityID}
	}
	s.media.Register(ws.id, ws.root, asset.ID, asset.Path, asset.Mime)
	return asset, nil
}

// ResolveAsset returns a scoped local URL handle for a registered project asset.
func (s *Service) ResolveAsset(workspaceID, assetID string) (string, *AppError) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ws, ok := s.workspaces[workspaceID]
	if !ok {
		return "", &AppError{Code: CodeStaleSession, Message: "This project session is no longer open. Reopen the project."}
	}
	// The media allowlist includes staged imports that are not yet part of the
	// saved project snapshot, so registering a copy authorizes it immediately.
	handle, err := s.media.Handle(ws.id, assetID)
	if err != nil {
		return "", &AppError{Code: CodeMissingAsset, Message: "The asset is not registered for this project or its file is missing.", FieldPath: "assetId", EntityID: assetID}
	}
	return handle, nil
}

// ExportProjectJSON writes a validated snapshot to an explicit destination and
// lists the relative asset dependencies. Media files are not bundled.
func (s *Service) ExportProjectJSON(workspaceID string, snapshot project.Project, destination string) (string, []string, *AppError) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ws, ok := s.workspaces[workspaceID]
	if !ok {
		return "", nil, &AppError{Code: CodeStaleSession, Message: "This project session is no longer open. Reopen the project."}
	}
	if !writableSchema(snapshot.SchemaVersion) {
		return "", nil, &AppError{Code: CodeUnsupportedVersion, Message: fmt.Sprintf("Cannot export schema version %d; this app supports versions %d and %d.", snapshot.SchemaVersion, project.SchemaVersionV1, project.SchemaVersionV2), FieldPath: "schemaVersion"}
	}
	if ws.project.SchemaVersion == project.SchemaVersionV2 && snapshot.SchemaVersion == project.SchemaVersionV1 {
		return "", nil, &AppError{Code: CodeUnsupportedVersion, Message: "Cannot downgrade a schema version 2 project to version 1.", FieldPath: "schemaVersion"}
	}
	if diag := firstError(project.Validate(&snapshot, project.ModeDraft)); diag != nil {
		return "", nil, &AppError{Code: CodeInvalidProject, Message: diag.Message, FieldPath: diag.FieldPath, EntityID: diag.EntityID}
	}
	data, err := project.Encode(&snapshot)
	if err != nil {
		return "", nil, &AppError{Code: CodeInvalidProject, Message: "Could not serialize the project."}
	}
	abs, ok := cleanAbsolutePath(destination)
	if !ok {
		return "", nil, &AppError{Code: CodeInvalidPath, Message: "Choose a valid export file path.", FieldPath: "destination"}
	}
	if info, err := os.Stat(abs); err == nil && info.IsDir() {
		return "", nil, &AppError{Code: CodeInvalidPath, Message: "Choose a file path, not a folder.", FieldPath: "destination"}
	}
	if filepath.Clean(abs) == filepath.Clean(storage.ProjectPath(ws.root)) {
		return "", nil, &AppError{Code: CodeInvalidPath, Message: "Choose a different file name to avoid overwriting the open project.", FieldPath: "destination"}
	}
	if info, err := os.Stat(filepath.Dir(abs)); err != nil || !info.IsDir() {
		return "", nil, &AppError{Code: CodeInvalidPath, Message: "The export folder does not exist.", FieldPath: "destination"}
	}
	if err := storage.WriteFileAtomic(abs, data); err != nil {
		return "", nil, &AppError{Code: CodeIOError, Message: "Could not write the export file.", Retryable: true}
	}
	dependencies := make([]string, 0, len(snapshot.Assets))
	for _, asset := range snapshot.Assets {
		dependencies = append(dependencies, asset.Path)
	}
	return filepath.Base(abs), dependencies, nil
}

// ImportProjectJSON validates a project JSON file, copies it and its available
// assets into a new empty folder and opens it as a session. Missing asset files
// are reported without modifying the original input.
func (s *Service) ImportProjectJSON(sourcePath, destinationDir string) (*Session, []string, *AppError) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sourceAbs, ok := cleanAbsolutePath(sourcePath)
	if !ok {
		return nil, nil, &AppError{Code: CodeInvalidPath, Message: "Choose a valid project JSON file.", FieldPath: "sourcePath"}
	}
	info, err := os.Stat(sourceAbs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, &AppError{Code: CodeInvalidPath, Message: "The selected project file does not exist.", FieldPath: "sourcePath"}
		}
		return nil, nil, &AppError{Code: CodeIOError, Message: "Could not inspect the selected project file.", FieldPath: "sourcePath", Retryable: true}
	}
	if info.IsDir() {
		return nil, nil, &AppError{Code: CodeInvalidPath, Message: "Select a project JSON file, not a folder.", FieldPath: "sourcePath"}
	}
	p, _, appErr := readProjectDocument(sourceAbs)
	if appErr != nil {
		return nil, nil, appErr
	}

	root, ok := cleanAbsolutePath(destinationDir)
	if !ok {
		return nil, nil, &AppError{Code: CodeInvalidPath, Message: "Choose a valid destination folder.", FieldPath: "destination"}
	}
	if err := storage.PrepareNewProjectDir(root); err != nil {
		switch {
		case errors.Is(err, storage.ErrDestinationNotEmpty):
			return nil, nil, &AppError{Code: CodeConflict, Message: "The selected folder is not empty. Choose an empty or new folder.", FieldPath: "destination"}
		case errors.Is(err, storage.ErrDestinationNotFolder):
			return nil, nil, &AppError{Code: CodeInvalidPath, Message: "The selected destination is not a folder.", FieldPath: "destination"}
		default:
			return nil, nil, &AppError{Code: CodeIOError, Message: "Could not prepare the destination folder.", FieldPath: "destination", Retryable: true}
		}
	}
	if err := storage.EnsureProjectLayout(root); err != nil {
		return nil, nil, &AppError{Code: CodeIOError, Message: "Could not prepare the project folders.", FieldPath: "destination", Retryable: true}
	}

	sourceRoot := filepath.Dir(sourceAbs)
	existing := map[string]string{}
	missing := []string{}
	seen := map[string]bool{}
	for _, asset := range p.Assets {
		if seen[asset.Path] {
			continue
		}
		seen[asset.Path] = true
		resolved, err := storage.ResolveExistingFile(sourceRoot, asset.Path)
		if err != nil {
			if errors.Is(err, storage.ErrOutsideRoot) || errors.Is(err, storage.ErrReparsePoint) {
				return nil, nil, &AppError{Code: CodeInvalidPath, Message: fmt.Sprintf("Asset path %q is not safely contained in the source folder.", asset.Path), FieldPath: "assets", EntityID: asset.ID}
			}
			if errors.Is(err, os.ErrNotExist) || strings.Contains(err.Error(), "not a regular file") || strings.Contains(err.Error(), "not a directory") {
				missing = append(missing, asset.Path)
				continue
			}
			return nil, nil, &AppError{Code: CodeIOError, Message: "Could not read a source asset file.", Retryable: true}
		}
		existing[asset.Path] = resolved
	}

	copied := []string{}
	for rel, src := range existing {
		destPath, err := storage.PrepareWithinRoot(root, rel)
		if err != nil {
			cleanupFiles(copied)
			if errors.Is(err, storage.ErrOutsideRoot) || errors.Is(err, storage.ErrReparsePoint) {
				return nil, nil, &AppError{Code: CodeInvalidPath, Message: "The destination assets folder is not safe to write into."}
			}
			return nil, nil, &AppError{Code: CodeIOError, Message: "Could not prepare an asset folder in the destination.", Retryable: true}
		}
		if _, err := storage.CopyFileExclusive(src, destPath, project.MaxAssetSizeBytes); err != nil {
			cleanupFiles(copied)
			return nil, nil, &AppError{Code: CodeIOError, Message: "Could not copy an asset into the destination project.", Retryable: true}
		}
		copied = append(copied, destPath)
	}

	data, err := project.Encode(p)
	if err != nil {
		cleanupFiles(copied)
		return nil, nil, &AppError{Code: CodeInvalidProject, Message: "Could not serialize the imported project."}
	}
	if err := storage.WriteProjectFile(root, data); err != nil {
		cleanupFiles(copied)
		return nil, nil, &AppError{Code: CodeIOError, Message: "Could not write project.json in the destination folder.", Retryable: true}
	}

	revision := storage.Revision(data)
	ws := &workspace{id: s.newID(), root: root, revision: revision, project: *p}
	s.workspaces[ws.id] = ws
	s.registerWorkspaceAssets(ws)
	return &Session{WorkspaceID: ws.id, Revision: revision, Project: *p}, missing, nil
}

// CloseProject releases a workspace and its media handles. Closing an unknown
// workspace is a no-op.
func (s *Service) CloseProject(workspaceID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.workspaces, workspaceID)
	s.media.RemoveWorkspace(workspaceID)
}

func cleanupFiles(paths []string) {
	for _, path := range paths {
		_ = os.Remove(path)
	}
}

func (s *Service) registerWorkspaceAssets(ws *workspace) {
	entries := make(map[string]assets.MediaRecord, len(ws.project.Assets))
	for _, asset := range ws.project.Assets {
		entries[asset.ID] = assets.MediaRecord{RelPath: asset.Path, Mime: asset.Mime}
	}
	s.media.RegisterWorkspace(ws.id, ws.root, entries)
}

func readProjectDocument(path string) (*project.Project, []byte, *AppError) {
	data, err := storage.ReadProjectFile(path)
	if err != nil {
		if errors.Is(err, storage.ErrProjectTooLarge) {
			return nil, nil, &AppError{Code: CodeInvalidProject, Message: fmt.Sprintf("The project file exceeds the %d MiB limit.", project.MaxProjectBytes>>20)}
		}
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, &AppError{Code: CodeInvalidPath, Message: "The selected project file does not exist.", FieldPath: "filePath"}
		}
		return nil, nil, &AppError{Code: CodeIOError, Message: "Could not read the selected project file.", FieldPath: "filePath", Retryable: true}
	}
	p, err := project.Parse(data)
	if err != nil {
		var parseErr *project.ParseError
		if errors.As(err, &parseErr) {
			return nil, nil, parseErrorToAppError(parseErr)
		}
		return nil, nil, &AppError{Code: CodeInvalidProject, Message: "Project file is invalid."}
	}
	if diag := firstError(project.Validate(p, project.ModeDraft)); diag != nil {
		return nil, nil, &AppError{Code: CodeInvalidProject, Message: diag.Message, FieldPath: diag.FieldPath, EntityID: diag.EntityID}
	}
	return p, data, nil
}

func assetFolder(kind string) string {
	switch kind {
	case project.AssetImage:
		return "images"
	case project.AssetAudio:
		return "audio"
	case project.AssetVideo:
		return "video"
	case project.AssetFont:
		return "fonts"
	default:
		return ""
	}
}

func cleanAbsolutePath(path string) (string, bool) {
	if path == "" || strings.ContainsRune(path, 0) {
		return "", false
	}
	if !filepath.IsAbs(path) {
		return "", false
	}
	return filepath.Clean(path), true
}

func firstError(diags []project.Diagnostic) *project.Diagnostic {
	for i := range diags {
		if diags[i].Severity == project.SeverityError {
			return &diags[i]
		}
	}
	return nil
}

func parseErrorToAppError(parseErr *project.ParseError) *AppError {
	if parseErr.UnsupportedVersion {
		return &AppError{Code: CodeUnsupportedVersion, Message: parseErr.Message, FieldPath: parseErr.FieldPath}
	}
	message := "Project file is invalid: " + parseErr.Message
	return &AppError{Code: CodeInvalidProject, Message: message, FieldPath: parseErr.FieldPath}
}

func writableSchema(version int) bool {
	return version == project.SchemaVersionV1 || version == project.SchemaVersionV2
}

func buildDefaultProject(newID func() string, name string, resolution project.Resolution) *project.Project {
	projectID := newID()
	sceneID := newID()
	visitID := newID()
	enterID := newID()
	return &project.Project{
		SchemaVersion: project.SchemaVersion,
		ID:            projectID,
		Name:          name,
		Resolution:    resolution,
		Assets:        []project.Asset{},
		Variables:     []project.Variable{},
		Scenes: []project.Scene{{
			ID:        sceneID,
			Name:      "Scene 1",
			Variables: []project.Variable{},
			Elements:  []project.Element{},
			Exits:     []project.Exit{},
			Graph: project.Graph{
				Nodes: []project.Node{{
					ID:   enterID,
					Kind: project.NodeEnter,
					X:    0,
					Y:    0,
					Data: map[string]any{},
				}},
				Edges: []project.Edge{},
			},
		}},
		Story: project.Story{
			StartID: visitID,
			Nodes: []project.Node{{
				ID:   visitID,
				Kind: project.NodeVisit,
				X:    0,
				Y:    0,
				Data: map[string]any{"sceneId": sceneID},
			}},
			Edges: []project.Edge{},
		},
	}
}
