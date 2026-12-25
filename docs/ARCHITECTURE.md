# Implementation boundaries

## Suggested tree

    main.go                    composition and lifecycle
    internal/project/          DTOs, versions, migration and validation
    internal/storage/          reliable writes, recovery, path containment
    internal/assets/           import, metadata, scoped media serving
    internal/application/      workspace service, revisions and errors
    frontend/src/bridge/       generated client adapter
    frontend/src/domain/       typed project views and pure commands
    frontend/src/runtime/      interpreter, guards, playback state
    frontend/src/editor/       canvas, graph and inspector
    frontend/src/stores/       document, history and UI state
    frontend/src/preview/      player and media effects
    tests/fixtures/            malformed and historical projects

Adjust paths to the verified generator. Maintain one Go module unless existing constraints require otherwise.

## Data flow

Native dialog → Go workspace service → validated snapshot → bridge adapter → document store → command reducer → rendered editor. A save captures a specific document generation. Acknowledgment only clears dirty state when the current content still matches that generation. Keep selections, camera positions and pending drags out of runtime state.

Preview deep-copies a validated document. The interpreter consumes an event and returns new state plus ordered effects. The player runs effects and reports completions. A fake clock and media adapter exercise the same interpreter in tests. No runtime import from Vue, Pinia, Wails, DOM or Vue Flow.

## Ownership

One active workspace per window for MVP. Serialize mutating disk operations through the service. Associate every asynchronous response with a workspace token. On project switch reject stale replies, release media, clear history and dispose subscriptions. Never clear a working session until its replacement has successfully opened.

Use explicit tagged unions for node payloads and runtime events. Exhaustive switches must fail on unknown kinds. Share the supplied JSON fixture between Go and TypeScript tests. Check generated serialization of optional fields, empty arrays and false values.
