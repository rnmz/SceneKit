package assets

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"scenekit/internal/storage"
)

// ErrMissingAsset means a registered asset is unknown or its file is gone.
var ErrMissingAsset = errors.New("asset is unavailable")

// MediaURLPrefix is the local-only path prefix for scoped asset handles.
const MediaURLPrefix = "/scenekit-assets/"

type assetEntry struct {
	relPath string
	mime    string
}

type workspaceMedia struct {
	root   string
	assets map[string]assetEntry
}

// Registry tracks the allowlist of project assets per open workspace.
type Registry struct {
	mu         sync.RWMutex
	workspaces map[string]*workspaceMedia
}

// NewRegistry creates an empty media allowlist registry.
func NewRegistry() *Registry {
	return &Registry{workspaces: map[string]*workspaceMedia{}}
}

// RegisterWorkspace replaces the allowlist for one workspace and registers the
// given relative asset paths. Files are resolved only when served.
func (r *Registry) RegisterWorkspace(workspaceID, root string, entries map[string]MediaRecord) {
	ws := &workspaceMedia{root: filepath.Clean(root), assets: make(map[string]assetEntry, len(entries))}
	for id, record := range entries {
		ws.assets[id] = assetEntry{relPath: record.RelPath, mime: record.Mime}
	}
	r.mu.Lock()
	r.workspaces[workspaceID] = ws
	r.mu.Unlock()
}

// MediaRecord is the allowlist metadata for one asset.
type MediaRecord struct {
	RelPath string
	Mime    string
}

// Register adds or replaces one asset in an existing workspace allowlist.
func (r *Registry) Register(workspaceID, root, assetID, relPath, mime string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ws, ok := r.workspaces[workspaceID]
	if !ok {
		ws = &workspaceMedia{root: filepath.Clean(root), assets: map[string]assetEntry{}}
		r.workspaces[workspaceID] = ws
	}
	ws.assets[assetID] = assetEntry{relPath: relPath, mime: mime}
}

// RemoveWorkspace drops every handle for a closed workspace.
func (r *Registry) RemoveWorkspace(workspaceID string) {
	r.mu.Lock()
	delete(r.workspaces, workspaceID)
	r.mu.Unlock()
}

// Resolve returns the contained absolute path and MIME type for a registered
// asset. Unknown, escaped, missing or non-regular files fail closed.
func (r *Registry) Resolve(workspaceID, assetID string) (string, string, error) {
	r.mu.RLock()
	ws, ok := r.workspaces[workspaceID]
	if !ok {
		r.mu.RUnlock()
		return "", "", ErrMissingAsset
	}
	entry, ok := ws.assets[assetID]
	root := ws.root
	r.mu.RUnlock()
	if !ok {
		return "", "", ErrMissingAsset
	}
	path, err := storage.ResolveExistingFile(root, entry.relPath)
	if err != nil {
		return "", "", ErrMissingAsset
	}
	return path, entry.mime, nil
}

// Handle returns the scoped local URL for a registered asset, or ErrMissingAsset
// when the workspace, asset or file is unavailable.
func (r *Registry) Handle(workspaceID, assetID string) (string, error) {
	if _, _, err := r.Resolve(workspaceID, assetID); err != nil {
		return "", err
	}
	return MediaURLPrefix + workspaceID + "/" + assetID, nil
}

// Handler serves registered assets on MediaURLPrefix and delegates every other
// request to fallback (the embedded frontend server).
func (r *Registry) Handler(fallback http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if !strings.HasPrefix(req.URL.Path, MediaURLPrefix) {
			fallback.ServeHTTP(w, req)
			return
		}
		if req.Method != http.MethodGet && req.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		rest := strings.TrimPrefix(req.URL.Path, MediaURLPrefix)
		parts := strings.Split(rest, "/")
		if len(parts) != 2 || !validID(parts[0]) || !validID(parts[1]) {
			http.NotFound(w, req)
			return
		}
		path, mime, err := r.Resolve(parts[0], parts[1])
		if err != nil {
			http.NotFound(w, req)
			return
		}
		file, err := os.Open(path)
		if err != nil {
			http.NotFound(w, req)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", mime)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		http.ServeContent(w, req, filepath.Base(path), info.ModTime(), file)
	})
}

func validID(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}
