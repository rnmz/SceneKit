# Current state

## Phase status

Phase 1 (Foundation) is complete. Phase 2 (Projects and layout) is complete and verified on Windows 11 amd64 as of 2026-12-25. Phase 3 (Visual programming) is next.

The approved design handoff (DESIGN.md, Graph Studio and Studio prototypes, original logo) is implemented for the Studio scene workspace: warm light and dark themes, coral branching-S logo, scene thumbnails, layers, variables, fitted artboard, four element kinds, contextual inspector, dialogue transforms/skin/TTF/entrance controls, diagnostics drawer and status bar. Graph Studio workspaces, Play, the interpreter and choice consequences remain Phase 3.

## Module map

- `main.go` — Wails composition; embeds `frontend/dist`; registers `WorkspaceService`; no development/debug hooks.
- `internal/project/` — v1/v2 DTOs; strict parser rejecting nulls, unknown fields, wrong types, non-integer integers, unsupported versions and oversized/deep input; deterministic encoder; v1→v2 migration (`migrate.go`); placeholder parser; structural and draft/play validation; v2 font assets and project-level `dialogueStyle`.
- `internal/storage/` — bounded project reads, empty-folder preparation, `sha256:` content revisions, atomic sibling-temp writes, containment/reparse-point checks, conflict copies under `.scenekit/conflicts/`, exclusive asset copies.
- `internal/assets/` — content-based media detection and bounds (PNG/JPEG/WebP/GIF, MP3/WAV/OGG, MP4/WebM, TTF), dimension/font structure checks, workspace media allowlist and `/scenekit-assets/<workspace>/<asset>` HTTP handler.
- `internal/application/` — workspace sessions; `CreateProject`, `OpenProject`, `ReloadProject`, `ValidateProject`, `SaveProject`, `CloseProject`, `ImportAsset`, `ResolveAsset`, `ExportProjectJSON`, `ImportProjectJSON`; conflict copies and v1/v2 save rules; stable error codes.
- `internal/desktop/` — Wails-bound `WorkspaceService` with native folder/file dialogs and export/import selection.
- `frontend/src/bridge/` — typed Wails adapter for all 10 operations and normalized `BridgeError`.
- `frontend/src/domain/` — pure JSON equality/clone, theme preference, text placeholders, dialogue defaults/percent conversion, element validation, undoable document commands, project summaries and v1→v2 migration.
- `frontend/src/stores/` — Pinia workspace store with injected bridge, bounded undo/redo snapshots (100), saved-snapshot dirty checkpoint, asset handle resolution/missing tracking, import/export/relink flows; editor UI store for theme, selection, zoom and animation replay.
- `frontend/src/editor/` — `AppHeader`, `WelcomeView`, `CreateProjectForm`, `ConfirmDialog`, `ErrorBanner`, `DiagnosticsDrawer`, `StudioWorkspace`, `SceneCanvas`, `SceneElementView`, `DialogueBox`, `ScenePreview`, `InspectorPanel`, `UiIcon`.
- `frontend/src/style.css` — design tokens for both themes, layout, dotted canvas, element/dialogue rendering, selection handles, entrance keyframes, inspector, drawer, dialog and responsive rules.
- `frontend/bindings/` — generated TypeScript interfaces (do not edit).
- `docs/evidence/phase2/` — native WebView screenshots at 1280×720 and 1920×1080 in light/dark, plus 150% scaling captures.
- `build/` — Windows build configuration; `build/appicon.png` and `build/windows/icon.ico` use the approved logo.

## Verified commands (2026-12-25, Windows 11 amd64)

- `wails3 generate bindings -clean=true -ts -i` → 1 service, 10 methods, 33 interface models.
- `wails3 build` → `bin/scenekit.exe` (12,365,312 bytes). Icon regenerated from `build/appicon.png`.
- `gofmt -l .` clean; `go vet ./...` passed; `go test ./...` passed (`internal/project`, `internal/storage`, `internal/assets`, `internal/application`).
- `cd frontend && npm run typecheck` passed; `npm test` passed (7 files, 62 tests); `npm run lint` passed; `npm run build` passed.
- `python tools/check_example.py` printed both LockedDoor routes (take → Freedom, leave → Outside).
- Canonical `examples/LockedDoor/project.json` remains schema version 1 and unmodified.

## Verified native behavior

- Production `bin/scenekit.exe` launches offline with the approved logo, light-first theme and dark toggle. Theme choice persisted across a production restart; toggling theme did not dirty the open project.
- Created `V2 Studio` through the native folder dialog; `project.json` was written as schema version 2 with empty arrays and no `dialogueStyle`. Added a dialogue line, imported a PNG box image and a TTF font through native file dialogs, set entrance `fade` and duration 600 ms, saved, and verified `dialogueStyle` fields (`boxAssetId`, `fontAssetId`, `entrance`, `durationMs`) plus `assets/images` and `assets/fonts` copies on disk.
- Opened the v1 LockedDoor copy through the native dialog: loaded as v1 with `hasKey boolean false`. Changed dialogue entrance, which upgraded the in-memory copy to v2; saving wrote `schemaVersion: 2`, `hasKey bool false` and `dialogueStyle`. The canonical example stayed v1.
- Export JSON wrote a validated exchange file and reported 3 asset dependencies; Import Project JSON copied the exchange file and existing image/font assets into an empty destination, opened the imported session and reported no missing media.
- Deleted an asset file, reopened the project: missing-media notice and placeholder appeared; inspector Relink opened the native file dialog, copied a replacement under a new asset ID, rewrote the element reference, removed the old asset record and saved cleanly.
- External edit conflict: Save produced `CONFLICT` naming `.scenekit/conflicts/conflict-<n>.json`; disk kept the external version, the conflict copy kept the attempted in-app version, and Reload from disk restored the external version with dirty false.
- Studio element flows were verified natively before the v2 refactor and remain covered by the current tests: all four element kinds, drag/resize geometry and constant-size handles, undo/redo, lock/visibility, duplicate/delete confirmation, dialogue speaker/text, entrance replay and save/reopen persistence.
- Visual review captured in `docs/evidence/phase2/`:
  - `scene-1280x720-light.png`, `scene-1280x720-dark.png`
  - `scene-1920x1080-light.png`, `scene-1920x1080-dark.png`
  - `scene-1280x720-light-150.png`, `scene-1280x720-dark-150.png` (device scale factor 1.5)
  - Checked: no horizontal overflow at 1280×720 or 1920×1080, 62px header and 30px status bar, 16:9 fitted artboard, all four element kinds, dialogue skin/TTF, variables list, selection frame, light/dark token contrast, 150% crispness and no clipping. Graph Studio screenshots are pending Phase 3.

## Known failures and gaps

- No known failures within Phase 2 scope.
- Graph Studio (Scene Graph and Story Graph), Play, interpreter, choice consequences, variable editing and node creation are Phase 3.
- Audio/video playback, fades and fullscreen/inline video are Phase 4; Phase 2 implements import detection and serving only.
- Autosave recovery, `.scenekit/backups` previous-version copies, close safeguards beyond the current confirm dialog and migration backup envelopes are Phase 5. `MigrateToV2` rejects fractional numbers without mutating the source, but the app does not yet write an automatic backup before an in-place v1→v2 save.
- SVG import is rejected (deferred); GIF is accepted.
- All five entrance presets share CSS/reduced-motion rules and unit validation; native replay was exercised for fade and rise, while none/slide/pop were not separately captured.
- Studio edits the first dialogue node only until the graph editor lands.
- Playwright dependency and `test:e2e` script exist, but no browser e2e tests run yet.
- 150% scaling was inspected through WebView device-scale emulation, not by changing Windows display scaling.
- Only Windows build assets remain; other platforms are untested.

## Next executable step

Start Phase 3 with Graph Studio foundations: read GRAPH_SPEC.md, NODE_CATALOG.md, DESIGN.md and RUNTIME.md; then implement workspace navigation, the infinite graph canvas (pan/zoom around pointer, 222px cards, typed ports, cubic wires, selection, minimap, creation palette and undoable graph commands) for Scene Graph and Story Graph, followed by typed variable editing and the pure interpreter with preview/trace.
