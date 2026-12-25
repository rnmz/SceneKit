# Project format v2 (with v1 compatibility)

The canonical v1 compatibility fixture is examples/LockedDoor/project.json. New projects use `schemaVersion: 2`. The reader accepts both versions; unsupported versions are rejected without rewriting the file. Use exact camelCase field names and JSON types. Required collections serialize as arrays, including empty ones. Omit optional fields when absent. Reject null in required fields, duplicate identifiers, unknown executable kinds and unsupported versions. Never discard unknown content during a write.

## Records

- Project {schemaVersion, id, name, resolution: {width, height}, assets[], variables[], scenes[], story, dialogueStyle?}. Dimensions are positive integers. Coordinates are finite logical pixels. `dialogueStyle` is a v2-only optional record.
- IDs are immutable nonempty opaque strings. Generate new IDs for new records. Use unique IDs project-wide for authored entities including ports, options and lines. Fixed port keys such as next are scoped to a node. All references use IDs. Names and labels may change.
- Asset {id, name, kind, path, mime, sizeBytes}. v1 kinds are image, audio and video. v2 adds `font`, stored under `assets/fonts/` with mime `font/ttf` and a `.ttf` path. Image assets allow `image/png`, `image/jpeg`, `image/webp`, `image/gif` and `image/svg+xml` metadata (the current importer accepts PNG, JPEG, WebP and GIF; SVG import is deferred). Audio allows `audio/mpeg`, `audio/wav`, `audio/x-wav` and `audio/ogg`; video allows `video/mp4` and `video/webm`. Path is relative to the project. Original filenames are display metadata only.
- Variable {id, name, type, initial, min?, max?}. v1 types are `boolean`, `number` and `string`. v2 types are `bool`, `integer` and `string`. A v2 `integer` requires inclusive `min` and `max` within the safe integer range ±9007199254740991 and an integral `initial` inside that range. `bool` and `string` omit `min` and `max`. Initial value must match exactly. Project variables live at root. Scene variables live on scene definitions. Require unique visible names within a scope and forbid shadowing. Use finite numbers and reject nonfinite results.
- Scene {id, name, variables[], elements[], exits[], graph}. Exit {id, label}. Elements are ordered back to front.
- Element {id, kind, name, x, y, width, height, visible, locked, opacity, props}. Kind is text, image, button or panel. Positive dimensions, opacity in [0,1]. Text props {text, fontSize, color}, button {label, background, color}, image {assetId, fit}, panel {background}. Colors use #RRGGBB. Fit is contain, cover or fill. Draft images may omit assetId.
- Graph {nodes[], edges[]}. Node {id, kind, x, y, data}. Edge {id, from, port, to} points to the target's single execution input. Layout coordinates never control execution. Story adds startId referencing a visit.
- Dialogue line {id, speaker, text}. Choice option {id, text, condition?, unavailable?}. Unavailable is hidden or disabled, default hidden.
- Condition {mode, rules[]}. Mode is all or any. Each rule {variableId, op, value} compares with a typed literal. Require at least one rule. Equality operators == and != support matching types. Ordering operators <, <=, >, >= require numbers in v1 and integers in v2. No coercion or nested expressions in v1 or v2.
- Text supports literal segments and {name} placeholders in dialogue, narration, choices and text elements. Double braces escape braces. Render as plain text in a single pass. Validate unknown names. Rename variables by updating parsed references in one transaction. Never evaluate text as code.

## Dialogue style (v2)

`dialogueStyle` is an optional project-owned record. Omitted fields use built-in defaults: `x` = round(width × 0.06), `y` = round(height × 0.68), `width` = round(width × 0.88), `height` = round(height × 0.26), `opacity` = 0.96, `visible` = true, `entrance` = `rise`, `durationMs` = 450. Assets are optional; omitted assets use the built-in box and Segoe UI font.

- `x`, `y`, `width`, `height`: finite logical pixels; width and height must be positive. These fields persist the Studio transform controls.
- `opacity`: 0 to 1.
- `visible`: boolean.
- `boxAssetId?`: reference to an image asset owned by the project.
- `fontAssetId?`: reference to a TTF font asset owned by the project.
- `entrance`: `none`, `fade`, `rise`, `slide` or `pop`.
- `durationMs`: integer 100–1600.

When every field equals its default and no assets are set, the writer omits `dialogueStyle`. Unknown fields, wrong types, nulls, dangling references and wrong asset kinds are rejected.

## Validity levels

Reject structural corruption, wrong types, dangling IDs and invalid cross-scope references on write. Allow incomplete but structurally intact drafts to save. Missing required connections, empty dialogue blocks and unassigned media are draft diagnostics. Require playable validation before playback. Unreachable nodes warn. Report paths, IDs and repair hints. Distinguish invalid on-disk input from a temporary inspector edit. Migrate copies one version at a time with fixtures and backup. Refuse newer files without rewriting them.

## Version compatibility and migration

- The v1 reader retains LockedDoor compatibility: v1 projects accept only `boolean`/`number`/`string` variables and image/audio/video assets, and reject `dialogueStyle` and `font` assets.
- v2 projects reject legacy `boolean`/`number` variable types and require bounded integers.
- `MigrateToV2` (Go `internal/project/migrate.go`, TypeScript `frontend/src/domain/migration.ts`) copies a v1 project and maps `boolean` → `bool`, integral `number` → `integer` with safe-integer bounds, and `string` → `string`. Fractional numbers and out-of-range values are rejected without mutating the source.
- v1 files remain schema version 1 until a v2-only field is written. Editing dialogue style or importing a font in the editor upgrades the in-memory copy to v2; saving writes v2. The editor never downgrades a v2 project to v1.
- Every new field has Go and TypeScript round-trip tests, including migration rejection cases.
