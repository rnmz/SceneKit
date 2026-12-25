# Storage and recovery

    MyStory/
      project.json
      assets/images/
      assets/audio/
      assets/video/
      assets/fonts/
      .scenekit/recovery/
      .scenekit/backups/
      .scenekit/conflicts/

Create inside an empty or newly created directory selected through a native dialog. Fail safely on collisions. Store UTF-8 JSON with deterministic serialization, stable array ordering and slash-separated project-relative media paths. Keep recovery metadata outside the canonical document.

## Implemented save and conflict behavior

1. Serialize writes per workspace. Check session identity, schema version, structural validity, asset references and expected revision. The revision is `sha256:` over the canonical project.json bytes.
2. Detect external modification before writing. On conflict write the attempted snapshot to `.scenekit/conflicts/conflict-<n>.json`, leave the canonical file untouched and return `CONFLICT` naming the relative conflict copy. The UI offers Reload from disk, Export to a new location and Dismiss; never force-overwrite.
3. Write through a uniquely created sibling temporary file and atomic replacement. Failed writes leave the previous canonical file in place and report a retryable `IO_ERROR`.
4. Return the committed revision and timestamp. Edits made while a save is in flight remain dirty because the frontend compares the saved snapshot with the current document.
5. New projects and opened projects prepare `assets/images`, `assets/audio`, `assets/video`, `assets/fonts`, `.scenekit/recovery`, `.scenekit/backups` and `.scenekit/conflicts` beneath the project root. Path containment rejects traversal, drive letters, UNC paths, alternate streams, reserved device names and symlink/junction/reparse points.
6. Previous-version backups under `.scenekit/backups/` and autosave recovery under `.scenekit/recovery/` are reserved for Phase 5; the current build creates the folders but does not yet write automatic backups or recovery envelopes.

## Asset import

`ImportAsset` detects media by content rather than trusting extensions, copies the file under a generated asset ID into the matching `assets/<kind>/` folder, validates metadata and registers the copy in the active workspace media allowlist immediately. The source file is never modified. The project document changes only when the editor adds the asset record through an undoable command. Undo can leave an unused copy on disk; files referenced by history or recovery are never deleted.

## Exchange

- JSON export validates the draft, refuses to overwrite the open project.json, writes the snapshot atomically to the chosen destination and returns the file name plus the relative asset dependency list. It is not a portable media bundle.
- Import reads and validates the selected source project, requires an empty or newly created destination, copies existing dependencies beneath the selected source root with containment checks, reports missing files as a missing-asset list with relink actions, writes project.json and opens the imported copy as a new session. The original input is unchanged.

## Migration

v1 files remain v1 until a v2-only field is written. When the editor upgrades a v1 copy to v2, it validates the migrated snapshot before replacing the file; fractional numbers and out-of-range values are rejected without mutating the source. The canonical `examples/LockedDoor/project.json` fixture is read-only and is never rewritten by the application.
