// Package application owns workspace sessions, project lifecycle operations and
// the serializable request/response contract used by the native bridge.
package application

import "scenekit/internal/project"

// Stable error codes from docs/API_CONTRACT.md.
const (
	CodeCancelled          = "CANCELLED"
	CodeInvalidProject     = "INVALID_PROJECT"
	CodeUnsupportedVersion = "UNSUPPORTED_VERSION"
	CodeConflict           = "CONFLICT"
	CodeInvalidPath        = "INVALID_PATH"
	CodeMissingAsset       = "MISSING_ASSET"
	CodeUnsupportedMedia   = "UNSUPPORTED_MEDIA"
	CodeIOError            = "IO_ERROR"
	CodeStaleSession       = "STALE_SESSION"
)

// AppError is a normalized, user-facing failure. It never carries a stack trace.
type AppError struct {
	Code      string
	Message   string
	FieldPath string
	EntityID  string
	Retryable bool
}

func (e *AppError) Error() string {
	return e.Code + ": " + e.Message
}

// Info converts the error into its serializable bridge form.
func (e *AppError) Info() *ErrorInfo {
	if e == nil {
		return nil
	}
	return &ErrorInfo{
		Code:      e.Code,
		Message:   e.Message,
		FieldPath: e.FieldPath,
		EntityID:  e.EntityID,
		Retryable: e.Retryable,
	}
}

// ErrorInfo is the serializable form of AppError.
type ErrorInfo struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	FieldPath string `json:"fieldPath,omitempty"`
	EntityID  string `json:"entityId,omitempty"`
	Retryable bool   `json:"retryable"`
}

func newError(code, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

func invalidField(fieldPath, message string) *AppError {
	return &AppError{Code: CodeInvalidProject, Message: message, FieldPath: fieldPath}
}

// Session is an open workspace snapshot returned to the frontend.
type Session struct {
	WorkspaceID string          `json:"workspaceId"`
	Revision    string          `json:"revision"`
	Project     project.Project `json:"project"`
}

// CreateProjectRequest carries the authored fields for a new project. The
// destination folder is chosen through a native dialog by the bridge adapter.
type CreateProjectRequest struct {
	Name       string             `json:"name"`
	Resolution project.Resolution `json:"resolution"`
}

// CreateProjectResponse is the result of CreateProject.
type CreateProjectResponse struct {
	Session *Session   `json:"session,omitempty"`
	Error   *ErrorInfo `json:"error,omitempty"`
}

// OpenProjectResponse is the result of OpenProject.
type OpenProjectResponse struct {
	Session *Session   `json:"session,omitempty"`
	Error   *ErrorInfo `json:"error,omitempty"`
}

// ValidateProjectRequest asks for validation of a project snapshot.
type ValidateProjectRequest struct {
	Snapshot project.Project `json:"snapshot"`
	Mode     string          `json:"mode"`
}

// ValidateProjectResponse carries ordered diagnostics.
type ValidateProjectResponse struct {
	Diagnostics []project.Diagnostic `json:"diagnostics"`
	Error       *ErrorInfo           `json:"error,omitempty"`
}

// SaveProjectRequest captures the expected on-disk revision and snapshot.
type SaveProjectRequest struct {
	WorkspaceID      string          `json:"workspaceId"`
	ExpectedRevision string          `json:"expectedRevision"`
	Snapshot         project.Project `json:"snapshot"`
}

// SaveProjectResponse reports the committed revision.
type SaveProjectResponse struct {
	Revision string     `json:"revision,omitempty"`
	SavedAt  string     `json:"savedAt,omitempty"`
	Error    *ErrorInfo `json:"error,omitempty"`
}

// CloseProjectRequest releases one workspace.
type CloseProjectRequest struct {
	WorkspaceID string `json:"workspaceId"`
}

// CloseProjectResponse is the result of CloseProject.
type CloseProjectResponse struct {
	Error *ErrorInfo `json:"error,omitempty"`
}

// ImportAssetRequest imports a locally selected file into the active project.
type ImportAssetRequest struct {
	WorkspaceID string `json:"workspaceId"`
}

// ImportAssetResponse returns the copied asset metadata. The asset is not added
// to the project document until the frontend applies an editor command.
type ImportAssetResponse struct {
	Asset *project.Asset `json:"asset,omitempty"`
	Error *ErrorInfo     `json:"error,omitempty"`
}

// ResolveAssetRequest asks for a scoped local media handle.
type ResolveAssetRequest struct {
	WorkspaceID string `json:"workspaceId"`
	AssetID     string `json:"assetId"`
}

// ResolveAssetResponse carries a local-only URL handle for a registered asset.
type ResolveAssetResponse struct {
	Handle string     `json:"handle,omitempty"`
	Error  *ErrorInfo `json:"error,omitempty"`
}

// ReloadProjectRequest re-reads the canonical project file into the session.
type ReloadProjectRequest struct {
	WorkspaceID string `json:"workspaceId"`
}

// ReloadProjectResponse returns a fresh session for the reloaded document.
type ReloadProjectResponse struct {
	Session *Session   `json:"session,omitempty"`
	Error   *ErrorInfo `json:"error,omitempty"`
}

// ExportProjectJSONRequest exports a validated draft to a native destination.
type ExportProjectJSONRequest struct {
	WorkspaceID string          `json:"workspaceId"`
	Snapshot    project.Project `json:"snapshot"`
}

// ExportProjectJSONResponse lists the exported file name and relative asset
// dependencies. The export is JSON only, not a portable media bundle.
type ExportProjectJSONResponse struct {
	FileName     string     `json:"fileName,omitempty"`
	Dependencies []string   `json:"dependencies"`
	Error        *ErrorInfo `json:"error,omitempty"`
}

// ImportProjectJSONResponse returns the imported session and any asset paths
// that were missing beneath the selected source root.
type ImportProjectJSONResponse struct {
	Session       *Session   `json:"session,omitempty"`
	MissingAssets []string   `json:"missingAssets"`
	Error         *ErrorInfo `json:"error,omitempty"`
}
