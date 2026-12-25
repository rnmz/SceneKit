# Native service contract

Names below describe the public Go service. Use generated bindings for actual signatures. Keep transport details in a typed frontend adapter. Use request structs and serializable response structs. Normalize errors there into code, message, optional fieldPath, entityId and retryable. Never expose a stack trace in UI.

| Operation | Input | Success |
| --- | --- | --- |
| CreateProject | name, resolution, native destination selection | session |
| OpenProject | native project selection | session and optional recovery metadata |
| ReloadProject | workspaceId | session re-read from disk |
| ValidateProject | snapshot, mode draft or play | ordered diagnostics |
| SaveProject | workspaceId, expectedRevision, snapshot | new revision, savedAt |
| ImportAsset | workspaceId, native file selection | copied asset metadata |
| ResolveAsset | workspaceId, assetId | scoped local media handle |
| ImportProjectJSON | native source and new destination selection | new validated session and missing asset paths |
| ExportProjectJSON | workspaceId, snapshot, native destination | exported file name and dependency list |
| CloseProject | workspaceId | resources released |

Session contains opaque workspaceId, revision and project. A revision detects external edits to the canonical file. On conflict preserve both copies, explain the conflict and offer reload or export to a new location. Never retry by silently forcing overwrite. Cancellation is a normal outcome distinct from failure. Disable duplicate submissions while a dialog is active.

Use stable error codes CANCELLED, INVALID_PROJECT, UNSUPPORTED_VERSION, CONFLICT, INVALID_PATH, MISSING_ASSET, UNSUPPORTED_MEDIA, IO_ERROR and STALE_SESSION. Diagnostics carry severity, code, message, entityId and fieldPath where available. Sort deterministically. Keep path details local and redact sensitive directories from reports.

Imported files are staged under generated IDs. Register the copy immediately in the active workspace allowlist. Add metadata via an undoable editor command. Save commits the snapshot. Undo may leave an unused copy on disk. Never remove a file still referenced by history or recovery.

## Implemented details

- `CreateProject` accepts the resolved destination path from the native folder dialog; the desktop adapter owns the dialog. New projects are written as schema version 2 with one scene, one enter root and one start visit.
- `OpenProject` reads a v1 or v2 `project.json` strictly, validates it in draft mode and registers the project's asset records in the workspace media allowlist. Unsupported versions (3 and later) return `UNSUPPORTED_VERSION` without rewriting the file.
- `ReloadProject` re-reads the canonical file into the same workspace after a conflict; failures keep the previous in-memory snapshot.
- `ValidateProject` accepts v1 or v2 snapshots and returns deterministic diagnostics. Unsupported versions produce an `unsupported_version` error diagnostic.
- `SaveProject` accepts a v1 snapshot for a v1 session and a v2 snapshot for either session (upgrading a v1 session on write), but rejects downgrading a v2 session to v1. It writes a conflict copy under `.scenekit/conflicts/` before returning `CONFLICT` and never touches the canonical file on conflict or validation failure.
- `ImportAsset` validates media by content, copies it under a generated asset ID into `assets/<kind>/`, validates metadata and registers the copy in the allowlist immediately. It does not mutate the project document; the frontend adds the asset record in an undoable command.
- `ResolveAsset` returns `/scenekit-assets/<workspaceId>/<assetId>` for registered assets only, including staged imports not yet saved. Missing or unregistered assets return `MISSING_ASSET`. The asset handler serves GET/HEAD only, uses `http.ServeContent`, sets `X-Content-Type-Options: nosniff` and `Cache-Control: no-store`, returns 404 for unknown IDs and 405 for other methods.
- `ExportProjectJSON` validates and writes the snapshot atomically to an explicit destination, refuses to overwrite the open project.json and returns the exported file name and relative asset dependencies. It does not bundle media.
- `ImportProjectJSON` reads the selected source strictly, requires an empty destination folder, copies existing dependencies with containment checks, reports missing relative paths, writes `project.json` and opens the imported session. The source remains unchanged.
- `CloseProject` removes the workspace and unregisters its media allowlist.
