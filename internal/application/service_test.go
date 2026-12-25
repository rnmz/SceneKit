package application

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scenekit/internal/assets"
	"scenekit/internal/project"
	"scenekit/internal/storage"
)

type testEnv struct {
	svc   *Service
	media *assets.Registry
	now   time.Time
}

func newTestEnv() *testEnv {
	counter := 0
	fixed := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	media := assets.NewRegistry()
	return &testEnv{
		svc: NewService(Options{
			NewID: func() string {
				counter++
				return fmt.Sprintf("id%d", counter)
			},
			Now:   func() time.Time { return fixed },
			Media: media,
		}),
		media: media,
		now:   fixed,
	}
}

func examplePath(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", "..", "examples", "LockedDoor", "project.json"))
	if err != nil {
		t.Fatalf("resolve example path: %v", err)
	}
	return abs
}

func TestCreateProjectWritesAndReopens(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "MyStory")

	session, appErr := env.svc.CreateProject(root, "  Locked Door  ", project.Resolution{Width: 1280, Height: 720})
	if appErr != nil {
		t.Fatalf("create project: %v", appErr)
	}
	if session.WorkspaceID == "" || session.Revision == "" {
		t.Fatalf("session missing identifiers: %+v", session)
	}
	p := session.Project
	if p.Name != "Locked Door" || p.Resolution.Width != 1280 || p.Resolution.Height != 720 {
		t.Fatalf("unexpected project header: %+v", p)
	}
	if len(p.Scenes) != 1 || p.Scenes[0].Name != "Scene 1" || len(p.Scenes[0].Graph.Nodes) != 1 || p.Scenes[0].Graph.Nodes[0].Kind != project.NodeEnter {
		t.Fatalf("unexpected default scene: %+v", p.Scenes)
	}
	if len(p.Story.Nodes) != 1 || p.Story.Nodes[0].Kind != project.NodeVisit || p.Story.StartID != p.Story.Nodes[0].ID {
		t.Fatalf("unexpected default story: %+v", p.Story)
	}
	if p.Story.Nodes[0].Data["sceneId"] != p.Scenes[0].ID {
		t.Fatalf("default visit does not reference default scene")
	}
	if p.Assets == nil || p.Variables == nil || p.Scenes[0].Variables == nil || p.Scenes[0].Elements == nil || p.Scenes[0].Exits == nil {
		t.Fatalf("required collections must be non-nil empty arrays")
	}
	if p.SchemaVersion != project.SchemaVersionV2 {
		t.Fatalf("new project should use schema version 2, got %d", p.SchemaVersion)
	}
	if p.DialogueStyle != nil {
		t.Fatalf("new project should omit dialogueStyle until customized: %+v", p.DialogueStyle)
	}
	if effective := project.EffectiveDialogueStyle(p); effective != project.DefaultDialogueStyle(p.Resolution) {
		t.Fatalf("new project should use the default dialogue style: %+v", effective)
	}
	for _, rel := range []string{"assets/images", "assets/fonts", ".scenekit/conflicts"} {
		if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil || !info.IsDir() {
			t.Fatalf("expected project layout folder %s: %v", rel, err)
		}
	}

	path := storage.ProjectPath(root)
	disk, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read written project: %v", err)
	}
	if storage.Revision(disk) != session.Revision {
		t.Fatalf("session revision does not match written bytes")
	}
	parsed, err := project.Parse(disk)
	if err != nil {
		t.Fatalf("written project does not parse strictly: %v", err)
	}
	if parsed.Name != "Locked Door" {
		t.Fatalf("written project name mismatch")
	}
	draftDiags := project.Validate(parsed, project.ModeDraft)
	if len(draftDiags) == 0 {
		t.Fatalf("expected a draft warning for the unconnected enter root")
	}
	for _, diag := range draftDiags {
		if diag.Severity == project.SeverityError {
			t.Fatalf("new project must be a structurally valid draft: %+v", draftDiags)
		}
	}

	reopened, appErr := env.svc.OpenProject(path)
	if appErr != nil {
		t.Fatalf("reopen: %v", appErr)
	}
	if reopened.Revision != session.Revision {
		t.Fatalf("reopened revision differs")
	}
	if reopened.WorkspaceID == session.WorkspaceID {
		t.Fatalf("reopen should create a fresh workspace token")
	}
	if reopened.Project.Name != "Locked Door" || reopened.Project.ID != session.Project.ID {
		t.Fatalf("reopened project differs: %+v", reopened.Project)
	}
}

func TestCreateProjectDefaultsAndValidation(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "DefaultSize")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}
	if session.Project.Resolution != (project.Resolution{Width: 1920, Height: 1080}) {
		t.Fatalf("expected default 1920x1080, got %+v", session.Project.Resolution)
	}

	if _, appErr := env.svc.CreateProject(filepath.Join(t.TempDir(), "x"), "   ", project.Resolution{}); appErr == nil || appErr.Code != CodeInvalidProject || appErr.FieldPath != "name" {
		t.Fatalf("expected invalid name error, got %v", appErr)
	}
	if _, appErr := env.svc.CreateProject(filepath.Join(t.TempDir(), "x"), "Story", project.Resolution{Width: -1, Height: 1080}); appErr == nil || appErr.FieldPath != "resolution.width" {
		t.Fatalf("expected invalid resolution error, got %v", appErr)
	}
	if _, appErr := env.svc.CreateProject(filepath.Join(t.TempDir(), "x"), "Story", project.Resolution{Width: 1920, Height: 999999}); appErr == nil || appErr.FieldPath != "resolution.height" {
		t.Fatalf("expected out-of-range resolution error, got %v", appErr)
	}
	if _, appErr := env.svc.CreateProject("relative/path", "Story", project.Resolution{}); appErr == nil || appErr.Code != CodeInvalidPath {
		t.Fatalf("expected invalid path error, got %v", appErr)
	}
}

func TestCreateProjectRejectsNonEmptyDestination(t *testing.T) {
	env := newTestEnv()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "existing.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	_, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr == nil || appErr.Code != CodeConflict {
		t.Fatalf("expected conflict error, got %v", appErr)
	}
	if _, err := os.Stat(storage.ProjectPath(root)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed create must not write project.json")
	}
}

func TestOpenExampleProject(t *testing.T) {
	env := newTestEnv()
	session, appErr := env.svc.OpenProject(examplePath(t))
	if appErr != nil {
		t.Fatalf("open example: %v", appErr)
	}
	if session.Project.Name != "Locked Door" || len(session.Project.Scenes) != 1 {
		t.Fatalf("unexpected example project: %+v", session.Project)
	}
	diags, appErr := env.svc.ValidateProject(session.Project, project.ModePlay)
	if appErr != nil {
		t.Fatalf("validate play: %v", appErr)
	}
	if len(diags) != 0 {
		t.Fatalf("example should be playable: %+v", diags)
	}
}

func TestOpenProjectReportsInvalidInputAndPreservesBytes(t *testing.T) {
	env := newTestEnv()
	dir := t.TempDir()
	path := filepath.Join(dir, "project.json")

	invalidJSON := []byte("{not json")
	if err := os.WriteFile(path, invalidJSON, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, appErr := env.svc.OpenProject(path)
	if appErr == nil || appErr.Code != CodeInvalidProject {
		t.Fatalf("expected invalid project, got %v", appErr)
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(invalidJSON) {
		t.Fatalf("failed open must not modify the file")
	}

	newer := []byte(`{"schemaVersion": 3, "id": "x"}`)
	if err := os.WriteFile(path, newer, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, appErr = env.svc.OpenProject(path)
	if appErr == nil || appErr.Code != CodeUnsupportedVersion || appErr.FieldPath != "schemaVersion" {
		t.Fatalf("expected unsupported version, got %v", appErr)
	}
	after, _ = os.ReadFile(path)
	if string(after) != string(newer) {
		t.Fatalf("unsupported version file must not be rewritten")
	}

	duplicate := []byte(`{
  "schemaVersion": 1,
  "id": "p",
  "name": "Dup",
  "resolution": {"width": 100, "height": 100},
  "assets": [],
  "variables": [],
  "scenes": [],
  "story": {
    "startId": "v",
    "nodes": [
      {"id": "v", "kind": "visit", "x": 0, "y": 0, "data": {"sceneId": "missing"}},
      {"id": "v", "kind": "ending", "x": 0, "y": 0, "data": {"title": "End"}}
    ],
    "edges": []
  }
}`)
	if err := os.WriteFile(path, duplicate, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, appErr = env.svc.OpenProject(path)
	if appErr == nil || appErr.Code != CodeInvalidProject || appErr.FieldPath == "" {
		t.Fatalf("expected structural invalid project with field path, got %v", appErr)
	}
	after, _ = os.ReadFile(path)
	if string(after) != string(duplicate) {
		t.Fatalf("structurally invalid file must not be rewritten")
	}
}

func TestOpenProjectRejectsWrongFileNameAndMissingFile(t *testing.T) {
	env := newTestEnv()
	dir := t.TempDir()
	other := filepath.Join(dir, "other.json")
	if err := os.WriteFile(other, []byte(`{}`), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, appErr := env.svc.OpenProject(other); appErr == nil || appErr.Code != CodeInvalidPath {
		t.Fatalf("expected invalid path for non-project.json, got %v", appErr)
	}
	if _, appErr := env.svc.OpenProject(filepath.Join(dir, "project.json")); appErr == nil || appErr.Code != CodeInvalidPath {
		t.Fatalf("expected invalid path for missing file, got %v", appErr)
	}
	if _, appErr := env.svc.OpenProject(""); appErr == nil || appErr.Code != CodeInvalidPath {
		t.Fatalf("expected invalid path for empty path, got %v", appErr)
	}
}

func TestFailedOpenKeepsExistingWorkspace(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "Story")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}

	badDir := t.TempDir()
	badPath := filepath.Join(badDir, "project.json")
	if err := os.WriteFile(badPath, []byte("{broken"), 0o644); err != nil {
		t.Fatalf("write bad: %v", err)
	}
	if _, appErr := env.svc.OpenProject(badPath); appErr == nil {
		t.Fatal("expected open failure")
	}

	snapshot := session.Project
	snapshot.Name = "Still Open"
	revision, _, appErr := env.svc.SaveProject(session.WorkspaceID, session.Revision, snapshot)
	if appErr != nil {
		t.Fatalf("existing workspace should remain usable after failed open: %v", appErr)
	}
	if revision == session.Revision {
		t.Fatalf("expected new revision after save")
	}
}

func TestSaveReopenRoundTrip(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "Story")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}

	snapshot := session.Project
	snapshot.Name = "Renamed Story"
	revision, savedAt, appErr := env.svc.SaveProject(session.WorkspaceID, session.Revision, snapshot)
	if appErr != nil {
		t.Fatalf("save: %v", appErr)
	}
	if revision == session.Revision || revision == "" {
		t.Fatalf("expected new revision, got %q", revision)
	}
	if !savedAt.Equal(env.now) {
		t.Fatalf("unexpected savedAt %v", savedAt)
	}

	disk, err := os.ReadFile(storage.ProjectPath(root))
	if err != nil {
		t.Fatalf("read disk: %v", err)
	}
	parsed, err := project.Parse(disk)
	if err != nil {
		t.Fatalf("parse saved: %v", err)
	}
	if parsed.Name != "Renamed Story" {
		t.Fatalf("saved name not persisted: %q", parsed.Name)
	}
	if storage.Revision(disk) != revision {
		t.Fatalf("returned revision does not match disk")
	}

	reopened, appErr := env.svc.OpenProject(storage.ProjectPath(root))
	if appErr != nil {
		t.Fatalf("reopen: %v", appErr)
	}
	if reopened.Project.Name != "Renamed Story" || reopened.Revision != revision {
		t.Fatalf("reopened project differs after save: %+v", reopened)
	}

	// A second save from the reopened session succeeds with the new revision.
	reopenedSnapshot := reopened.Project
	reopenedSnapshot.Name = "Third Name"
	if _, _, appErr := env.svc.SaveProject(reopened.WorkspaceID, reopened.Revision, reopenedSnapshot); appErr != nil {
		t.Fatalf("second save: %v", appErr)
	}
}

func TestSaveRejectsStaleRevisionAndExternalEdit(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "Story")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}

	snapshot := session.Project
	snapshot.Name = "First Save"
	revision, _, appErr := env.svc.SaveProject(session.WorkspaceID, session.Revision, snapshot)
	if appErr != nil {
		t.Fatalf("first save: %v", appErr)
	}

	// Stale expected revision while disk still matches the workspace.
	stale := session.Project
	stale.Name = "Stale"
	if _, _, appErr := env.svc.SaveProject(session.WorkspaceID, session.Revision, stale); appErr == nil || appErr.Code != CodeConflict {
		t.Fatalf("expected conflict for stale expected revision, got %v", appErr)
	}

	// External modification of the canonical file.
	external := []byte(`{"external": true}`)
	if err := os.WriteFile(storage.ProjectPath(root), external, 0o644); err != nil {
		t.Fatalf("external write: %v", err)
	}
	edited := snapshot
	edited.Name = "After External Edit"
	if _, _, appErr := env.svc.SaveProject(session.WorkspaceID, revision, edited); appErr == nil || appErr.Code != CodeConflict {
		t.Fatalf("expected conflict for external edit, got %v", appErr)
	}
	after, _ := os.ReadFile(storage.ProjectPath(root))
	if string(after) != string(external) {
		t.Fatalf("conflict must preserve the external file, got %q", after)
	}
}

func TestSaveRejectsInvalidSnapshotAndStaleSession(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "Story")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}
	before, _ := os.ReadFile(storage.ProjectPath(root))

	invalid := session.Project
	invalid.Name = "   "
	_, _, appErr = env.svc.SaveProject(session.WorkspaceID, session.Revision, invalid)
	if appErr == nil || appErr.Code != CodeInvalidProject || appErr.FieldPath != "name" {
		t.Fatalf("expected invalid project error, got %v", appErr)
	}
	after, _ := os.ReadFile(storage.ProjectPath(root))
	if string(before) != string(after) {
		t.Fatalf("invalid save must not touch the file")
	}

	unsupported := session.Project
	unsupported.SchemaVersion = 3
	_, _, appErr = env.svc.SaveProject(session.WorkspaceID, session.Revision, unsupported)
	if appErr == nil || appErr.Code != CodeUnsupportedVersion {
		t.Fatalf("expected unsupported version error, got %v", appErr)
	}

	if _, _, appErr := env.svc.SaveProject("unknown-workspace", session.Revision, session.Project); appErr == nil || appErr.Code != CodeStaleSession {
		t.Fatalf("expected stale session error, got %v", appErr)
	}
}

func TestCloseProject(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "Story")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}
	env.svc.CloseProject(session.WorkspaceID)
	if _, _, appErr := env.svc.SaveProject(session.WorkspaceID, session.Revision, session.Project); appErr == nil || appErr.Code != CodeStaleSession {
		t.Fatalf("expected stale session after close, got %v", appErr)
	}
	env.svc.CloseProject(session.WorkspaceID) // idempotent
}

func TestValidateProjectModes(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "Story")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}
	draft, appErr := env.svc.ValidateProject(session.Project, project.ModeDraft)
	if appErr != nil {
		t.Fatalf("validate draft: %v", appErr)
	}
	if len(draft) == 0 || draft[0].Severity != project.SeverityWarning {
		t.Fatalf("expected draft warning, got %+v", draft)
	}
	play, appErr := env.svc.ValidateProject(session.Project, project.ModePlay)
	if appErr != nil {
		t.Fatalf("validate play: %v", appErr)
	}
	if len(play) == 0 || play[0].Severity != project.SeverityError {
		t.Fatalf("expected play error, got %+v", play)
	}
	if _, appErr := env.svc.ValidateProject(session.Project, "preview"); appErr == nil || appErr.FieldPath != "mode" {
		t.Fatalf("expected invalid mode error, got %v", appErr)
	}
}

func writeTestPNG(t *testing.T, path string) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 3))
	img.Set(0, 0, color.RGBA{R: 200, G: 100, B: 50, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("write png: %v", err)
	}
	return buf.Bytes()
}

func TestImportResolveAndServeAsset(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "Story")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}
	source := filepath.Join(t.TempDir(), "portrait.png")
	pngData := writeTestPNG(t, source)

	asset, appErr := env.svc.ImportAsset(session.WorkspaceID, source)
	if appErr != nil {
		t.Fatalf("import asset: %v", appErr)
	}
	if asset.Kind != project.AssetImage || asset.Mime != "image/png" || asset.Name != "portrait.png" || asset.SizeBytes != int64(len(pngData)) {
		t.Fatalf("unexpected asset metadata: %+v", asset)
	}
	if !strings.HasPrefix(asset.Path, "assets/images/") || !strings.HasSuffix(asset.Path, ".png") {
		t.Fatalf("unexpected asset path %q", asset.Path)
	}
	copied, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(asset.Path)))
	if err != nil || !bytes.Equal(copied, pngData) {
		t.Fatalf("copied asset differs: %v", err)
	}

	// The document is not modified until the editor adds the asset command.
	reloaded, _ := project.Parse(mustReadProject(t, root))
	if len(reloaded.Assets) != 0 {
		t.Fatalf("import must not mutate the project document on disk")
	}

	// A staged import is authorized immediately, before it is saved into the document.
	handle, appErr := env.svc.ResolveAsset(session.WorkspaceID, asset.ID)
	if appErr != nil {
		t.Fatalf("resolve staged asset: %v", appErr)
	}
	if handle != "/scenekit-assets/"+session.WorkspaceID+"/"+asset.ID {
		t.Fatalf("unexpected handle %q", handle)
	}

	snapshot := session.Project
	snapshot.Assets = append(snapshot.Assets, *asset)
	if _, _, appErr := env.svc.SaveProject(session.WorkspaceID, session.Revision, snapshot); appErr != nil {
		t.Fatalf("save with asset: %v", appErr)
	}

	if _, appErr := env.svc.ResolveAsset(session.WorkspaceID, asset.ID); appErr != nil {
		t.Fatalf("resolve saved asset: %v", appErr)
	}
	handler := env.media.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, handle, nil))
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), pngData) {
		t.Fatalf("media handler failed: %d", rec.Code)
	}

	if _, appErr := env.svc.ResolveAsset(session.WorkspaceID, "unknown"); appErr == nil || appErr.Code != CodeMissingAsset {
		t.Fatalf("expected missing asset for unknown id, got %v", appErr)
	}
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(asset.Path))); err != nil {
		t.Fatalf("remove copied asset: %v", err)
	}
	if _, appErr := env.svc.ResolveAsset(session.WorkspaceID, asset.ID); appErr == nil || appErr.Code != CodeMissingAsset {
		t.Fatalf("expected missing asset after file removal, got %v", appErr)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, handle, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing file, got %d", rec.Code)
	}

	env.svc.CloseProject(session.WorkspaceID)
	if _, appErr := env.svc.ResolveAsset(session.WorkspaceID, asset.ID); appErr == nil || appErr.Code != CodeStaleSession {
		t.Fatalf("expected stale session after close, got %v", appErr)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, handle, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after close, got %d", rec.Code)
	}
}

func TestImportAssetRejectsInvalidInput(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "Story")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}
	dir := t.TempDir()
	textFile := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(textFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write text: %v", err)
	}
	if _, appErr := env.svc.ImportAsset(session.WorkspaceID, textFile); appErr == nil || appErr.Code != CodeUnsupportedMedia {
		t.Fatalf("expected unsupported media, got %v", appErr)
	}
	fakePNG := filepath.Join(dir, "fake.png")
	if err := os.WriteFile(fakePNG, []byte("not a png"), 0o644); err != nil {
		t.Fatalf("write fake png: %v", err)
	}
	if _, appErr := env.svc.ImportAsset(session.WorkspaceID, fakePNG); appErr == nil || appErr.Code != CodeUnsupportedMedia {
		t.Fatalf("expected unsupported media for corrupt image, got %v", appErr)
	}
	if _, appErr := env.svc.ImportAsset(session.WorkspaceID, filepath.Join(dir, "missing.png")); appErr == nil || appErr.Code != CodeInvalidPath {
		t.Fatalf("expected invalid path for missing source, got %v", appErr)
	}
	if _, appErr := env.svc.ImportAsset(session.WorkspaceID, "relative.png"); appErr == nil || appErr.Code != CodeInvalidPath {
		t.Fatalf("expected invalid path for relative source, got %v", appErr)
	}
	if _, appErr := env.svc.ImportAsset("unknown-workspace", textFile); appErr == nil || appErr.Code != CodeStaleSession {
		t.Fatalf("expected stale session, got %v", appErr)
	}
}

func mustReadProject(t *testing.T, root string) []byte {
	t.Helper()
	data, err := os.ReadFile(storage.ProjectPath(root))
	if err != nil {
		t.Fatalf("read project: %v", err)
	}
	return data
}

func TestSaveConflictPreservesSnapshotCopy(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "Story")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}
	external := []byte(`{"external":true}`)
	if err := os.WriteFile(storage.ProjectPath(root), external, 0o644); err != nil {
		t.Fatalf("external write: %v", err)
	}
	edited := session.Project
	edited.Name = "My Unsaved Version"
	_, _, appErr = env.svc.SaveProject(session.WorkspaceID, session.Revision, edited)
	if appErr == nil || appErr.Code != CodeConflict {
		t.Fatalf("expected conflict, got %v", appErr)
	}
	if !strings.Contains(appErr.Message, ".scenekit/conflicts/") {
		t.Fatalf("conflict message should name the preserved copy: %q", appErr.Message)
	}
	disk, _ := os.ReadFile(storage.ProjectPath(root))
	if !bytes.Equal(disk, external) {
		t.Fatalf("conflict must leave canonical disk bytes untouched")
	}
	entries, err := os.ReadDir(filepath.Join(root, ".scenekit", "conflicts"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("expected one conflict copy, got %d (%v)", len(entries), err)
	}
	copyData, err := os.ReadFile(filepath.Join(root, ".scenekit", "conflicts", entries[0].Name()))
	if err != nil {
		t.Fatalf("read conflict copy: %v", err)
	}
	preserved, err := project.Parse(copyData)
	if err != nil {
		t.Fatalf("parse conflict copy: %v", err)
	}
	if preserved.Name != "My Unsaved Version" {
		t.Fatalf("conflict copy should preserve the attempted snapshot, got %q", preserved.Name)
	}
}

func TestReloadProject(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "Story")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}
	snapshot := session.Project
	snapshot.Name = "Saved"
	revision, _, appErr := env.svc.SaveProject(session.WorkspaceID, session.Revision, snapshot)
	if appErr != nil {
		t.Fatalf("save: %v", appErr)
	}
	disk, _ := project.Parse(mustReadProject(t, root))
	disk.Name = "External Version"
	externalBytes, _ := project.Encode(disk)
	if err := os.WriteFile(storage.ProjectPath(root), externalBytes, 0o644); err != nil {
		t.Fatalf("external write: %v", err)
	}

	reloaded, appErr := env.svc.ReloadProject(session.WorkspaceID)
	if appErr != nil {
		t.Fatalf("reload: %v", appErr)
	}
	if reloaded.Project.Name != "External Version" || reloaded.Revision != storage.Revision(externalBytes) || reloaded.Revision == revision {
		t.Fatalf("unexpected reloaded session: %+v", reloaded)
	}

	// A broken reload keeps the session revision usable once disk is restored.
	if err := os.WriteFile(storage.ProjectPath(root), []byte("{broken"), 0o644); err != nil {
		t.Fatalf("write broken: %v", err)
	}
	if _, appErr := env.svc.ReloadProject(session.WorkspaceID); appErr == nil || appErr.Code != CodeInvalidProject {
		t.Fatalf("expected invalid project on broken reload, got %v", appErr)
	}
	if err := os.WriteFile(storage.ProjectPath(root), externalBytes, 0o644); err != nil {
		t.Fatalf("restore disk: %v", err)
	}
	next := reloaded.Project
	next.Name = "After Failed Reload"
	if _, _, appErr := env.svc.SaveProject(session.WorkspaceID, reloaded.Revision, next); appErr != nil {
		t.Fatalf("save after failed reload should still work: %v", appErr)
	}
	if _, appErr := env.svc.ReloadProject("unknown"); appErr == nil || appErr.Code != CodeStaleSession {
		t.Fatalf("expected stale session on reload, got %v", appErr)
	}
}

func TestExportProjectJSON(t *testing.T) {
	env := newTestEnv()
	root := filepath.Join(t.TempDir(), "Story")
	session, appErr := env.svc.CreateProject(root, "Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create: %v", appErr)
	}
	source := filepath.Join(t.TempDir(), "portrait.png")
	writeTestPNG(t, source)
	asset, appErr := env.svc.ImportAsset(session.WorkspaceID, source)
	if appErr != nil {
		t.Fatalf("import: %v", appErr)
	}
	snapshot := session.Project
	snapshot.Name = "Exported Story"
	snapshot.Assets = append(snapshot.Assets, *asset)

	outDir := t.TempDir()
	destination := filepath.Join(outDir, "Exported Story.json")
	fileName, dependencies, appErr := env.svc.ExportProjectJSON(session.WorkspaceID, snapshot, destination)
	if appErr != nil {
		t.Fatalf("export: %v", appErr)
	}
	if fileName != "Exported Story.json" {
		t.Fatalf("unexpected file name %q", fileName)
	}
	if len(dependencies) != 1 || dependencies[0] != asset.Path {
		t.Fatalf("unexpected dependencies %+v", dependencies)
	}
	exported, err := os.ReadFile(destination)
	if err != nil {
		t.Fatalf("read export: %v", err)
	}
	parsed, err := project.Parse(exported)
	if err != nil || parsed.Name != "Exported Story" || len(parsed.Assets) != 1 {
		t.Fatalf("exported project invalid: %v", err)
	}
	if data := mustReadProject(t, root); !strings.Contains(string(data), `"Story"`) {
		t.Fatalf("export modified the project file")
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatalf("export modified the source asset: %v", err)
	}

	if _, _, appErr := env.svc.ExportProjectJSON(session.WorkspaceID, snapshot, storage.ProjectPath(root)); appErr == nil || appErr.Code != CodeInvalidPath {
		t.Fatalf("expected refusal to overwrite the open project, got %v", appErr)
	}
	invalid := snapshot
	invalid.Name = "   "
	if _, _, appErr := env.svc.ExportProjectJSON(session.WorkspaceID, invalid, destination); appErr == nil || appErr.Code != CodeInvalidProject {
		t.Fatalf("expected invalid project on export, got %v", appErr)
	}
	if _, _, appErr := env.svc.ExportProjectJSON("unknown", snapshot, destination); appErr == nil || appErr.Code != CodeStaleSession {
		t.Fatalf("expected stale session, got %v", appErr)
	}
}

func TestImportProjectJSONCopiesAssetsAndReportsMissing(t *testing.T) {
	env := newTestEnv()
	sourceRoot := filepath.Join(t.TempDir(), "SourceStory")
	source, appErr := env.svc.CreateProject(sourceRoot, "Source Story", project.Resolution{})
	if appErr != nil {
		t.Fatalf("create source: %v", appErr)
	}
	sourcePNG := filepath.Join(t.TempDir(), "scene.png")
	pngData := writeTestPNG(t, sourcePNG)
	asset, appErr := env.svc.ImportAsset(source.WorkspaceID, sourcePNG)
	if appErr != nil {
		t.Fatalf("import source asset: %v", appErr)
	}
	snapshot := source.Project
	snapshot.Assets = append(snapshot.Assets, *asset)
	if _, _, appErr := env.svc.SaveProject(source.WorkspaceID, source.Revision, snapshot); appErr != nil {
		t.Fatalf("save source: %v", appErr)
	}
	sourceBytes := mustReadProject(t, sourceRoot)

	destRoot := filepath.Join(t.TempDir(), "Imported")
	imported, missing, appErr := env.svc.ImportProjectJSON(storage.ProjectPath(sourceRoot), destRoot)
	if appErr != nil {
		t.Fatalf("import project: %v", appErr)
	}
	if len(missing) != 0 {
		t.Fatalf("expected no missing assets, got %v", missing)
	}
	if imported.Project.Name != "Source Story" || len(imported.Project.Assets) != 1 {
		t.Fatalf("unexpected imported session: %+v", imported.Project)
	}
	copied, err := os.ReadFile(filepath.Join(destRoot, filepath.FromSlash(asset.Path)))
	if err != nil || !bytes.Equal(copied, pngData) {
		t.Fatalf("asset was not copied to destination: %v", err)
	}
	if _, appErr := env.svc.ResolveAsset(imported.WorkspaceID, asset.ID); appErr != nil {
		t.Fatalf("resolve imported asset: %v", appErr)
	}
	if !bytes.Equal(sourceBytes, mustReadProject(t, sourceRoot)) {
		t.Fatalf("import modified the original project")
	}
	if _, err := os.Stat(sourcePNG); err != nil {
		t.Fatalf("import modified the original media file: %v", err)
	}

	otherDest := filepath.Join(t.TempDir(), "Other")
	if err := os.MkdirAll(otherDest, 0o755); err != nil {
		t.Fatalf("mkdir other: %v", err)
	}
	if err := os.WriteFile(filepath.Join(otherDest, "existing.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write existing: %v", err)
	}
	if _, _, appErr := env.svc.ImportProjectJSON(storage.ProjectPath(sourceRoot), otherDest); appErr == nil || appErr.Code != CodeConflict {
		t.Fatalf("expected conflict for non-empty destination, got %v", appErr)
	}
	if _, err := os.Stat(storage.ProjectPath(otherDest)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed import must not write project.json")
	}

	// Missing source media is reported while the project still imports.
	if err := os.Remove(filepath.Join(sourceRoot, filepath.FromSlash(asset.Path))); err != nil {
		t.Fatalf("remove source asset: %v", err)
	}
	missingDest := filepath.Join(t.TempDir(), "MissingMedia")
	importedMissing, missing, appErr := env.svc.ImportProjectJSON(storage.ProjectPath(sourceRoot), missingDest)
	if appErr != nil {
		t.Fatalf("import with missing asset: %v", appErr)
	}
	if len(missing) != 1 || missing[0] != asset.Path {
		t.Fatalf("expected missing asset report, got %v", missing)
	}
	if importedMissing.Project.Name != "Source Story" {
		t.Fatalf("unexpected session for missing-media import")
	}
	if _, appErr := env.svc.ResolveAsset(importedMissing.WorkspaceID, asset.ID); appErr == nil || appErr.Code != CodeMissingAsset {
		t.Fatalf("expected missing asset resolve, got %v", appErr)
	}
}
