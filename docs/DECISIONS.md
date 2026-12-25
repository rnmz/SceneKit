# Decision log

These are initial implementation defaults. Record changes with date, context, alternatives considered, decision, consequences and migration impact.

1. Two graph scopes keep long scripts local. Visits reference reusable definitions. Stable named exits preserve routing across label changes.
2. One execution cursor makes user input and replay deterministic. Explicit waitForClick arms click handlers. Independent concurrent handlers and parallel joins are deferred.
3. Inline typed conditions and a unified modify action cover initial variable logic. Data wires and reusable functions are deferred.
4. Story and scene variables reset at run and visit boundaries respectively. No persistence of player progress in v1.
5. The project is local and English-only. Preserve authored Unicode. JSON exchange lists dependencies separately.
6. Windows is the initial verification target. The owner selected Wails v3 with TypeScript interfaces in the installer. Treat bridge DTOs as plain data and keep behavior in separate modules.
7. Keep the three living progress records under docs alongside stable contracts. Avoid duplicate root copies.
8. (2026-12-25) Deterministic writes use struct field order, sorted map keys and a trailing newline; the canonical example is a read-only compatibility fixture and is not rewritten to match writer formatting. Context: fixture map key order differs from sorted output while typed round-trip and stable serialization are required. Consequences: G01 compares typed values, ports and array order rather than raw fixture bytes.
9. (2026-12-25) v1 graph validation allows multiple incoming edges at any non-root node (converging branches) while each node output port accepts at most one edge. Context: LockedDoor routes `pick.leave` and `acquire.next` both into `check`; GRAPH_SPEC permits convergence at non-root inputs.
10. (2026-12-25) A revision is a `sha256:` hash of canonical `project.json` bytes. Saves require the caller's expected revision to match both the open session revision and current disk bytes; otherwise `CONFLICT` leaves disk untouched and the in-memory document dirty. No silent overwrite or merge.
11. (2026-12-25) The build pipeline keeps only common and Windows tasks; unused template platform assets were removed. Other platforms require a tested build before support is claimed.
12. (2026-12-25) Frontend install creates a Go module boundary at `frontend/node_modules/go.mod` via postinstall so root `go vet ./...` and `go test ./...` skip JavaScript dependencies while `frontend/dist` stays embeddable from the root module.
13. (2026-12-25) The Phase 1 shell exposes project rename as the first editable document action (validated, dirty-tracked, persisted) and a provisional `window.confirm` discard prompt on Close/Open. The full Save/Discard/Cancel flow and undo history arrive with Phase 2 history work.

## Approved editor direction

The owner selected Graph Studio for visual programming and Studio for scene editing. DESIGN.md defines the handoff. Preserve both themes and the supplied branching S icon. Use stable IDs and native persistence across graph scopes. Introduce new variable types and appearance fields through a versioned migration. Reference prototypes remain independent examples.

## Phase 2 implementation decisions (2026-12-25)

14. New projects write `schemaVersion: 2`; the v1 reader remains for `examples/LockedDoor` and existing files. v2 adds `bool`/`integer`/`string` variables, the `font` asset kind and an optional project-level `dialogueStyle` record (`boxAssetId`, `fontAssetId`, `entrance`, `durationMs`, plus `x`, `y`, `width`, `height`, `opacity`, `visible` so Studio's dialogue transform controls persist). Omitted dialogueStyle fields use the built-in 6%/68%/88%/26%, 0.96 opacity, rise, 450 ms defaults; a default style is omitted from saved JSON. Context: DOMAIN_MODEL and EDITOR_SPEC require a versioned contract before writing new fields while DESIGN requires editable dialogue transforms. Consequence: v1 files stay v1 until a v2-only field is written; v2 projects cannot be downgraded; LockedDoor is unchanged.
15. Migration maps legacy `boolean` to `bool`, integral `number` to `integer` with the shared safe-integer bounds ±9007199254740991, and `string` to `string`. Fractional or out-of-range numbers are rejected without mutating the source. Context: DOMAIN_MODEL requires explicit migration without silent rounding. Consequence: the Go and TypeScript migration helpers are covered by round-trip and rejection tests; automatic backup/recovery envelopes remain Phase 5 work.
16. Asset import stages a copy under a generated ID and authorizes it in the workspace media allowlist immediately, before the project document is saved. Context: API_CONTRACT requires staged imports to resolve; an earlier implementation checked only saved assets and showed freshly imported media as missing. Consequence: ResolveAsset uses the media allowlist directly; unused staged files may remain after undo.
17. Relinking an asset is one undoable document command that registers the replacement asset, rewrites element, dialogueStyle and graph-node references from the old ID to the new ID, and removes the old record. The replacement file is imported and copied first; failures leave the document unchanged.
18. Theme preference is stored in `localStorage` under `scenekit.theme`; first launch uses light mode and toggling theme never touches the project document, saved checkpoint or history.
19. Studio's dialogue inspector edits the first `dialogue` node in the active scene's graph until the Graph Studio editor arrives in Phase 3. Dialogue appearance is project-level `dialogueStyle`; speaker and text remain node data.
20. The explicit Save button commits the dirty checkpoint; autosave recovery and `.scenekit/backups` remain Phase 5. Dirty Close/Import uses the Save/Discard/Cancel dialog (superseding the provisional confirm in decision 13); a failed save keeps the dialog open.
21. SVG import is rejected in Phase 2 even though image metadata allows `image/svg+xml`; untrusted SVG must never be inlined. GIF import is accepted as a raster image.
22. Playwright remains installed with a `test:e2e` script, but browser-harness tests start with the graph workspaces in Phase 3. Phase 2 visual evidence was captured from the native WebView at 1280×720 and 1920×1080 in both themes, and 150% display scaling was inspected via WebView device-scale emulation at 1280×720.
