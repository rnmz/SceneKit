# Engineering session log

## 2026-12-25 — Phase 1 Foundation (Windows 11, amd64)

- Starting condition: specifications, reference fixture and oracle only; no application code or build tooling.
- Intended behavior: verify the toolchain, scaffold Wails v3 with interface bindings, implement v1 project DTOs/validation/storage/service, deliver a dark desktop shell, and pass the Phase 1 gate.
- Toolchain observed: `go1.27.4 windows/amd64`, `wails3 v3.2.0`, `node v26.13.0`, `npm 12.2.3`, WebView2 Runtime `159.0.4402.78`, gcc `16.1.0`, Python `3.14.6`.
- Files or modules added: `main.go`, `go.mod`, `go.sum`, `Taskfile.yml`, `build/` (common + Windows tasks/config/resources), `internal/project/`, `internal/storage/`, `internal/application/`, `internal/desktop/`, `frontend/` (Vue 3 + TypeScript strict + Vite 8 + Pinia 4 + Vitest 5 + ESLint 10, generated interface bindings), `frontend/scripts/go-boundary.js`. Living docs and README updated.
- Scaffolding: ran `wails3 init -n SceneKit -t vue -mod scenekit -useinterfaces` into a temporary directory, reviewed output, copied only needed files and trimmed non-Windows build assets. Updated product metadata in `build/config.yml`, `build/windows/info.json` and window options.
- Commands and results:
  - `wails3 generate bindings -clean=true -ts -i` → 265 packages, 1 service, 5 methods, 23 models; generated models are `export interface` (0 classes).
  - `wails3 build` → `bin/scenekit.exe` (11,356,672 bytes); repeated from a fresh source-only temp copy (no `node_modules`, `dist`, `bindings`, `bin`) and succeeded.
  - `gofmt -l .` clean; `go vet ./...` pass; `go test ./...` pass (`internal/project`, `internal/storage`, `internal/application`; 0 test files in `internal/desktop`).
  - `cd frontend && npm run typecheck` pass; `npm test` → 3 files, 23 tests pass; `npm run lint` pass; `npm run build` pass.
  - `wails3 task dev` verified: Vite dev server on `127.0.0.1:9245`, app connected, window `SceneKit` opened.
  - `python tools/check_example.py` printed both routes (take → Freedom, leave → Outside).
- Failures, causes and corrections:
  - Initial validation rejected LockedDoor because two edges converge on `check`; GRAPH_SPEC permits convergence at non-root inputs, so only output-port cardinality is enforced.
  - `go test ./...` discovered a Go package inside `frontend/node_modules`; a nested `frontend/go.mod` broke `//go:embed all:frontend/dist` ("in different module"), so the boundary moved to `frontend/node_modules/go.mod` created by the frontend postinstall script.
  - `wails3 generate bindings` works without `frontend/dist`, but `go test ./...` requires `frontend/dist` to exist because `main.go` embeds it; documented build-before-Go-checks order.
  - Lint initially failed on CommonJS `require` in the boundary script and warned on Vue formatting rules; script converted to ESM and formatting-only Vue rules disabled.
  - First native malformed-file attempt did not run because no Open control existed while a project was open; added toolbar `Open…` with a dirty-document confirm and rebuilt.
- Manual checks and human intervention: no human intervention. Native GUI flows were exercised with scripted mouse/keyboard automation: launch, open example via native file dialog, play check, create draft via native folder dialog, draft warning display, rename → save → close → reopen, malformed-file error banner with session preserved, and external-edit conflict with disk bytes preserved. Canonical example file was not modified.
- Remaining risks and next step: Playwright e2e not yet exercised; dirty close/open uses a provisional confirm; conflict copies/reload/export UI deferred. Next: Phase 2 asset import/validation and conflict-copy handling.

## 2026-12-25 — Phase 2 Projects and layout (Windows 11, amd64)

- Starting condition: Phase 1 verified; owner approved DESIGN.md and the Graph Studio/Studio references; schema and storage still v1-only with no media/import/export.
- Intended behavior: apply the approved logo, warm light/dark tokens and Studio scene workspace; implement the v2 schema with v1 compatibility, project-owned dialogue box images and TTF fonts; scoped storage, conflict copies, JSON exchange, media import/validation/serving, missing-asset relink, canvas editing for four element kinds, undo/redo, dirty checkpoints and Save/Discard/Cancel; verify both themes and the production build.
- Files or modules changed: `internal/project/` (v2 types/parser/validation/dialogue/migration tests), `internal/storage/` (containment, conflict copies, exclusive copies), new `internal/assets/` (detect, registry/handler, tests), `internal/application/` (10 operations, tests), `internal/desktop/` (dialogs, import/export), `main.go` (media handler), `frontend/src/bridge/`, `frontend/src/domain/` (theme, dialogue, elements, commands, migration, project), `frontend/src/stores/` (workspace, editor), `frontend/src/editor/` (Studio components), `frontend/src/style.css`, `frontend/public/scenekit.png`, `build/appicon.png`/`build/windows/icon.ico`, generated bindings, `docs/evidence/phase2/`, living docs.
- Commands and results:
  - `wails3 generate bindings -clean=true -ts -i` → 1 service, 10 methods, 33 interface models.
  - `wails3 build` → `bin/scenekit.exe` (12,365,312 bytes); icon generated from the approved logo.
  - `gofmt -l .` clean; `go vet ./...` pass; `go test ./...` pass (`internal/project`, `internal/storage`, `internal/assets`, `internal/application`).
  - `cd frontend && npm run typecheck` pass; `npm test` → 7 files, 62 tests pass; `npm run lint` pass; `npm run build` pass.
  - `python tools/check_example.py` printed both LockedDoor routes.
- Failures, causes and corrections:
  - Initial v1 validation rejected converging branches in LockedDoor; output-port single-edge cardinality is enforced while non-root nodes accept multiple incoming edges (Phase 1 decision 9).
  - A nested `frontend/go.mod` broke `//go:embed all:frontend/dist`; the module boundary lives at `frontend/node_modules/go.mod` via postinstall (Phase 1 decision 12).
  - `ResolveAsset` originally checked the saved project snapshot, so a freshly imported staged asset returned `MISSING_ASSET` until save. Changed it to resolve through the media allowlist directly; the media handler already authorized staged copies.
  - The first appearance implementation used an additive v1 `scene.dialogue` field with `skinAssetId`/`entranceMs`; review against DOMAIN_MODEL/EDITOR_SPEC showed the required contract is `schemaVersion: 2` with project-level `dialogueStyle`, `boxAssetId`, `fontAssetId`, `entrance` and `durationMs`, plus bounded integer/bool variables and migration. Reworked Go/TS schema, bindings, UI and tests; v1 reader and LockedDoor remain compatible.
  - `parseInteger` used a 9e15 bound that was slightly below the JS safe-integer maximum; changed to ±9007199254740991 shared by Go and TypeScript.
  - FontFace loading added a duplicate family after reopening; stale faces for the family are now removed before adding the freshly loaded face. Removed the unused template font from `frontend/public/` so only the approved logo ships.
  - Native UI automation notes: PowerShell `SendKeys` does not fire Vue input events in WebView2; CDP `Input.insertText`/`dispatchMouseEvent` was used for in-page editing. Native file/folder dialogs sometimes opened behind the app window; automation focused the dialog by title before pasting paths. These were harness issues, not application defects.
  - The template Wails icon was replaced with the approved logo via `wails3 generate icons -input build/appicon.png -windowsfilename build/windows/icon.ico` (the command also attempts a missing macOS path, but the Windows icon was written).
- Manual checks and human intervention: no human intervention. Native production flows verified: create project (v2 file), import PNG box and TTF font, edit dialogue entrance/duration, save/reopen, open v1 LockedDoor copy and migrate on edit/save without touching the example, export JSON with 3 dependencies, import into an empty folder with assets copied, delete/reopen/relink a missing image, external-edit conflict copy + reload, light/dark toggle persistence across restart without dirtying the project. Visual evidence captured from the native WebView at 1280×720 and 1920×1080 in light and dark, plus 150% scaling emulation, under `docs/evidence/phase2/`; compared against Studio reference for layout, logo, tokens, typography, artboard fit, dialogue controls and overflow.
- Differences and remaining risks: Graph Studio workspaces, Play, interpreter and choice consequences are Phase 3; audio/video playback is Phase 4; autosave/backups/migration backup envelopes are Phase 5; SVG import deferred; 150% scaling was emulated via WebView device scale rather than changing Windows DPI; Playwright e2e tests not yet written. Four-kind element geometry/drag/undo native checks were performed before the v2 refactor; the current build re-verified the four kinds rendering, dialogue style persistence, schema migration and production launch, with the refactored dialogue transform path covered by unit tests. All five entrance presets are implemented with shared CSS/reduced-motion rules and unit validation; native replay was exercised for fade and the default rise, while slide, pop and none were not separately captured natively.
- Next step: Phase 3 Graph Studio foundations.

## Entry template

- Date, platform and phase
- Intended behavior and starting condition
- Files or modules changed
- Commands run and observed results
- Failure, cause and corrective action
- Manual checks and human intervention
- Remaining risks and next step

Record observable engineering facts only. Do not include private reasoning, secrets or machine-specific personal information.
