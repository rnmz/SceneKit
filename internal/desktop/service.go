// Package desktop adapts the application workspace service to Wails bindings
// and native dialogs. It contains no project rules of its own.
package desktop

import (
	"path/filepath"
	"strings"
	"time"

	wails "github.com/wailsapp/wails/v3/pkg/application"

	appservice "scenekit/internal/application"
	"scenekit/internal/project"
)

// WorkspaceService is the Wails-bound service exposed to the frontend.
type WorkspaceService struct {
	app        *wails.App
	workspaces *appservice.Service
}

// NewWorkspaceService creates the bridge service for one application instance.
func NewWorkspaceService(app *wails.App, workspaces *appservice.Service) *WorkspaceService {
	return &WorkspaceService{app: app, workspaces: workspaces}
}

// CreateProject asks for a destination folder, then creates and opens a draft.
func (s *WorkspaceService) CreateProject(req appservice.CreateProjectRequest) appservice.CreateProjectResponse {
	destination, errInfo := s.chooseFolder("Choose a folder for the new project", "Create Project Here")
	if errInfo != nil {
		return appservice.CreateProjectResponse{Error: errInfo}
	}
	session, appErr := s.workspaces.CreateProject(destination, req.Name, req.Resolution)
	if appErr != nil {
		return appservice.CreateProjectResponse{Error: appErr.Info()}
	}
	return appservice.CreateProjectResponse{Session: session}
}

// OpenProject asks for a project.json file, then opens and validates it.
func (s *WorkspaceService) OpenProject() appservice.OpenProjectResponse {
	path, errInfo := s.chooseFile("Open project.json", "Open", "SceneKit project (project.json)", "*.json")
	if errInfo != nil {
		return appservice.OpenProjectResponse{Error: errInfo}
	}
	session, appErr := s.workspaces.OpenProject(path)
	if appErr != nil {
		return appservice.OpenProjectResponse{Error: appErr.Info()}
	}
	return appservice.OpenProjectResponse{Session: session}
}

// ReloadProject re-reads the canonical project file into the active session.
func (s *WorkspaceService) ReloadProject(req appservice.ReloadProjectRequest) appservice.ReloadProjectResponse {
	session, appErr := s.workspaces.ReloadProject(req.WorkspaceID)
	if appErr != nil {
		return appservice.ReloadProjectResponse{Error: appErr.Info()}
	}
	return appservice.ReloadProjectResponse{Session: session}
}

// ValidateProject validates a snapshot in draft or play mode.
func (s *WorkspaceService) ValidateProject(req appservice.ValidateProjectRequest) appservice.ValidateProjectResponse {
	diagnostics, appErr := s.workspaces.ValidateProject(req.Snapshot, req.Mode)
	if appErr != nil {
		return appservice.ValidateProjectResponse{Diagnostics: []project.Diagnostic{}, Error: appErr.Info()}
	}
	if diagnostics == nil {
		diagnostics = []project.Diagnostic{}
	}
	return appservice.ValidateProjectResponse{Diagnostics: diagnostics}
}

// SaveProject saves a snapshot when the expected revision still matches disk.
func (s *WorkspaceService) SaveProject(req appservice.SaveProjectRequest) appservice.SaveProjectResponse {
	revision, savedAt, appErr := s.workspaces.SaveProject(req.WorkspaceID, req.ExpectedRevision, req.Snapshot)
	if appErr != nil {
		return appservice.SaveProjectResponse{Error: appErr.Info()}
	}
	return appservice.SaveProjectResponse{
		Revision: revision,
		SavedAt:  savedAt.UTC().Format(time.RFC3339),
	}
}

// ImportAsset asks for a local media file, validates it and copies it into the
// project assets folder.
func (s *WorkspaceService) ImportAsset(req appservice.ImportAssetRequest) appservice.ImportAssetResponse {
	path, errInfo := s.chooseFile(
		"Import media",
		"Import",
		"Supported media (PNG, JPG, WebP, GIF, MP3, WAV, OGG, MP4, WebM, TTF)",
		"*.png;*.jpg;*.jpeg;*.webp;*.gif;*.mp3;*.wav;*.ogg;*.mp4;*.webm;*.ttf",
	)
	if errInfo != nil {
		return appservice.ImportAssetResponse{Error: errInfo}
	}
	asset, appErr := s.workspaces.ImportAsset(req.WorkspaceID, path)
	if appErr != nil {
		return appservice.ImportAssetResponse{Error: appErr.Info()}
	}
	return appservice.ImportAssetResponse{Asset: asset}
}

// ResolveAsset returns a scoped local media URL handle.
func (s *WorkspaceService) ResolveAsset(req appservice.ResolveAssetRequest) appservice.ResolveAssetResponse {
	handle, appErr := s.workspaces.ResolveAsset(req.WorkspaceID, req.AssetID)
	if appErr != nil {
		return appservice.ResolveAssetResponse{Error: appErr.Info()}
	}
	return appservice.ResolveAssetResponse{Handle: handle}
}

// ExportProjectJSON asks for an explicit destination and writes the validated
// draft with a dependency list.
func (s *WorkspaceService) ExportProjectJSON(req appservice.ExportProjectJSONRequest) appservice.ExportProjectJSONResponse {
	if s.app == nil {
		return appservice.ExportProjectJSONResponse{Dependencies: []string{}, Error: ioError("The native dialog is not available.")}
	}
	filename := exportFileName(req.Snapshot.Name)
	dialog := s.app.Dialog.SaveFile()
	dialog.SetOptions(&wails.SaveFileDialogOptions{
		Title:    "Export project JSON",
		Filename: filename,
		Filters: []wails.FileFilter{
			{DisplayName: "SceneKit project JSON", Pattern: "*.json"},
		},
	})
	path, err := dialog.SetButtonText("Export").PromptForSingleSelection()
	if err != nil {
		return appservice.ExportProjectJSONResponse{Dependencies: []string{}, Error: ioError("Could not open the save dialog.")}
	}
	if path == "" {
		return appservice.ExportProjectJSONResponse{Dependencies: []string{}, Error: cancelledError()}
	}
	if !strings.EqualFold(filepath.Ext(path), ".json") {
		path += ".json"
	}
	fileName, dependencies, appErr := s.workspaces.ExportProjectJSON(req.WorkspaceID, req.Snapshot, path)
	if appErr != nil {
		return appservice.ExportProjectJSONResponse{Dependencies: []string{}, Error: appErr.Info()}
	}
	if dependencies == nil {
		dependencies = []string{}
	}
	return appservice.ExportProjectJSONResponse{FileName: fileName, Dependencies: dependencies}
}

// ImportProjectJSON asks for a project JSON file and a new destination folder,
// copies available assets and opens the imported project.
func (s *WorkspaceService) ImportProjectJSON() appservice.ImportProjectJSONResponse {
	source, errInfo := s.chooseFile("Import project JSON", "Open", "SceneKit project JSON", "*.json")
	if errInfo != nil {
		return appservice.ImportProjectJSONResponse{MissingAssets: []string{}, Error: errInfo}
	}
	destination, errInfo := s.chooseFolder("Choose an empty folder for the imported project", "Import Here")
	if errInfo != nil {
		return appservice.ImportProjectJSONResponse{MissingAssets: []string{}, Error: errInfo}
	}
	session, missing, appErr := s.workspaces.ImportProjectJSON(source, destination)
	if appErr != nil {
		return appservice.ImportProjectJSONResponse{MissingAssets: []string{}, Error: appErr.Info()}
	}
	if missing == nil {
		missing = []string{}
	}
	return appservice.ImportProjectJSONResponse{Session: session, MissingAssets: missing}
}

// CloseProject releases a workspace session.
func (s *WorkspaceService) CloseProject(req appservice.CloseProjectRequest) appservice.CloseProjectResponse {
	s.workspaces.CloseProject(req.WorkspaceID)
	return appservice.CloseProjectResponse{}
}

func (s *WorkspaceService) chooseFolder(title, buttonText string) (string, *appservice.ErrorInfo) {
	if s.app == nil {
		return "", ioError("The native dialog is not available.")
	}
	path, err := s.app.Dialog.OpenFile().
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true).
		SetTitle(title).
		SetButtonText(buttonText).
		PromptForSingleSelection()
	if err != nil {
		return "", ioError("Could not open the folder dialog.")
	}
	if path == "" {
		return "", cancelledError()
	}
	return path, nil
}

func (s *WorkspaceService) chooseFile(title, buttonText, filterName, pattern string) (string, *appservice.ErrorInfo) {
	if s.app == nil {
		return "", ioError("The native dialog is not available.")
	}
	path, err := s.app.Dialog.OpenFile().
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter(filterName, pattern).
		SetTitle(title).
		SetButtonText(buttonText).
		PromptForSingleSelection()
	if err != nil {
		return "", ioError("Could not open the file dialog.")
	}
	if path == "" {
		return "", cancelledError()
	}
	return path, nil
}

func exportFileName(projectName string) string {
	name := strings.TrimSpace(projectName)
	var b strings.Builder
	for _, r := range name {
		switch r {
		case '<', '>', ':', '"', '/', '\\', '|', '?', '*':
			b.WriteRune(' ')
		default:
			if r >= 0x20 {
				b.WriteRune(r)
			}
		}
	}
	clean := strings.Join(strings.Fields(b.String()), " ")
	if clean == "" {
		clean = "project"
	}
	return clean + ".json"
}

func cancelledError() *appservice.ErrorInfo {
	return &appservice.ErrorInfo{Code: appservice.CodeCancelled, Message: "Cancelled."}
}

func ioError(message string) *appservice.ErrorInfo {
	return &appservice.ErrorInfo{Code: appservice.CodeIOError, Message: message, Retryable: true}
}
